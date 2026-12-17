// Copyright 2018 The Prometheus Authors
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
// http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package collector

import (
	"context"
	"database/sql"
	"os"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/prometheus/client_golang/prometheus"
	dto "github.com/prometheus/client_model/go"
	"github.com/prometheus/common/promslog"
	"github.com/smartystreets/goconvey/convey"
)

func TestScrapeInnodbCmpMem(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("error opening a stub database connection: %s", err)
	}
	defer db.Close()
	inst := &instance{db: db}

	columns := []string{"page_size", "buffer_pool", "pages_used", "pages_free", "relocation_ops", "relocation_time"}
	rows := sqlmock.NewRows(columns).
		AddRow("1024", "0", 30, 40, 50, 6000)
	mock.ExpectQuery(sanitizeQuery(innodbCmpMemQuery)).WillReturnRows(rows)

	ch := make(chan prometheus.Metric)
	go func() {
		if err = (ScrapeInnodbCmpMem{}).Scrape(context.Background(), inst, ch, promslog.NewNopLogger()); err != nil {
			t.Errorf("error calling function on test: %s", err)
		}
		close(ch)
	}()

	expected := []MetricResult{
		{labels: labelMap{"page_size": "1024", "buffer_pool": "0"}, value: 30, metricType: dto.MetricType_COUNTER},
		{labels: labelMap{"page_size": "1024", "buffer_pool": "0"}, value: 40, metricType: dto.MetricType_COUNTER},
		{labels: labelMap{"page_size": "1024", "buffer_pool": "0"}, value: 50, metricType: dto.MetricType_COUNTER},
		// relocation_time is already reported in seconds by both MySQL and
		// MariaDB, so it is exported unchanged.
		{labels: labelMap{"page_size": "1024", "buffer_pool": "0"}, value: 6000, metricType: dto.MetricType_COUNTER},
	}
	convey.Convey("Metrics comparison", t, func() {
		for _, expect := range expected {
			got := readMetric(<-ch)
			convey.So(expect, convey.ShouldResemble, got)
		}
	})

	// Ensure all SQL queries were executed
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("there were unfulfilled exceptions: %s", err)
	}
}

// scrapeInnodbCmpMemMetrics drains the scraper into a slice so a test can look at
// every series it produced rather than at a fixed order.
func scrapeInnodbCmpMemMetrics(ctx context.Context, inst *instance) ([]prometheus.Metric, error) {
	ch := make(chan prometheus.Metric)
	result := make(chan error, 1)

	go func() {
		result <- (ScrapeInnodbCmpMem{}).Scrape(ctx, inst, ch, promslog.NewNopLogger())
		close(ch)
	}()

	var metrics []prometheus.Metric
	for metric := range ch {
		metrics = append(metrics, metric)
	}

	return metrics, <-result
}

// innodbCmpMemKey identifies a table row the way the scraper labels its series.
type innodbCmpMemKey struct {
	pageSize   string
	bufferPool string
}

type innodbCmpMemCounters struct {
	relocationOps  float64
	relocationTime float64
}

// readInnodbCmpMem reads the two monotonic columns straight from the server, so a
// test can compare them against what the scraper exported.
func readInnodbCmpMem(ctx context.Context, t *testing.T, db *sql.DB) map[innodbCmpMemKey]innodbCmpMemCounters {
	t.Helper()

	rows, err := db.QueryContext(ctx, `
		SELECT page_size, buffer_pool_instance, relocation_ops, relocation_time
		FROM information_schema.innodb_cmpmem
	`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()

	got := make(map[innodbCmpMemKey]innodbCmpMemCounters)
	for rows.Next() {
		var (
			key      innodbCmpMemKey
			counters innodbCmpMemCounters
		)
		if err := rows.Scan(&key.pageSize, &key.bufferPool, &counters.relocationOps, &counters.relocationTime); err != nil {
			t.Fatal(err)
		}
		if _, ok := got[key]; ok {
			t.Fatalf("duplicate row for page_size=%s buffer_pool=%s", key.pageSize, key.bufferPool)
		}
		got[key] = counters
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return got
}

// TestScrapeInnodbCmpMemIntegration runs the scraper against a real server, which covers
// two things a stub connection cannot: that the six-column query binds and scans on every
// MySQL, Percona and MariaDB version in the integration matrix, and that both monotonic
// columns reach their metrics with no scale factor applied.
//
// RELOCATION_TIME counts whole seconds, so it reads 0 until a server has spent a full
// second relocating compressed blocks, and 0 is the same number under any scale factor.
// The bracket below pins the exported value to the column, so it catches a reintroduced
// conversion once the counter moves, but it cannot tell seconds from microseconds while
// the counter is 0. The readings are logged so that case is visible.
func TestScrapeInnodbCmpMemIntegration(t *testing.T) {
	connDSN := os.Getenv("TEST_MYSQL_DSN")
	if connDSN == "" {
		t.Skip("TEST_MYSQL_DSN is not set")
	}

	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	t.Cleanup(cancel)

	inst, err := newInstance(ctx, connDSN, 1, 1, 0, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = inst.Close() })

	// relocation_ops and relocation_time only ever rise, so reading the table on either
	// side of the scrape brackets whatever value the scraper saw.
	db := inst.getDB()
	before := readInnodbCmpMem(ctx, t, db)
	if len(before) == 0 {
		t.Fatal("information_schema.innodb_cmpmem returned no rows")
	}

	metrics, err := scrapeInnodbCmpMemMetrics(ctx, inst)
	if err != nil {
		t.Fatal(err)
	}

	after := readInnodbCmpMem(ctx, t, db)
	if len(after) != len(before) {
		t.Fatalf("innodb_cmpmem row count changed from %d to %d during the scrape", len(before), len(after))
	}

	if want := 4 * len(before); len(metrics) != want {
		t.Errorf("got %d metrics for %d rows, want %d", len(metrics), len(before), want)
	}

	type exported struct {
		relocationOps  []float64
		relocationTime []float64
	}
	got := make(map[innodbCmpMemKey]*exported, len(before))
	for _, metric := range metrics {
		result := readMetric(metric)
		key := innodbCmpMemKey{pageSize: result.labels["page_size"], bufferPool: result.labels["buffer_pool"]}
		if _, ok := before[key]; !ok {
			t.Errorf("series for page_size=%s buffer_pool=%s has no matching table row", key.pageSize, key.bufferPool)
			continue
		}
		if result.metricType != dto.MetricType_COUNTER {
			t.Errorf("page_size=%s buffer_pool=%s metric type = %v, want counter", key.pageSize, key.bufferPool, result.metricType)
		}
		if got[key] == nil {
			got[key] = &exported{}
		}
		switch metric.Desc() {
		case infoSchemaInnodbCmpMemRelocationOps:
			got[key].relocationOps = append(got[key].relocationOps, result.value)
		case infoSchemaInnodbCmpMemRelocationTime:
			got[key].relocationTime = append(got[key].relocationTime, result.value)
		case infoSchemaInnodbCmpMemPagesRead, infoSchemaInnodbCmpMemPagesFree:
			// Page counts move in both directions as the buffer pool fills and drains,
			// so there is no stable value to compare them against from out here.
		default:
			t.Errorf("unexpected metric: %s", metric.Desc())
		}
	}

	for key, counters := range before {
		series := got[key]
		if series == nil {
			t.Errorf("no series for page_size=%s buffer_pool=%s", key.pageSize, key.bufferPool)
			continue
		}
		upper, ok := after[key]
		if !ok {
			t.Errorf("row for page_size=%s buffer_pool=%s disappeared during the scrape", key.pageSize, key.bufferPool)
			continue
		}
		if len(series.relocationOps) != 1 || len(series.relocationTime) != 1 {
			t.Errorf("page_size=%s buffer_pool=%s exported %d relocation_ops and %d relocation_time series, want 1 of each",
				key.pageSize, key.bufferPool, len(series.relocationOps), len(series.relocationTime))
			continue
		}

		if ops := series.relocationOps[0]; ops < counters.relocationOps || ops > upper.relocationOps {
			t.Errorf("page_size=%s buffer_pool=%s relocation_ops = %v, want between %v and %v",
				key.pageSize, key.bufferPool, ops, counters.relocationOps, upper.relocationOps)
		}
		// A division would drop this below the column value the server reported just
		// before the scrape.
		if seconds := series.relocationTime[0]; seconds < counters.relocationTime || seconds > upper.relocationTime {
			t.Errorf("page_size=%s buffer_pool=%s relocation_time = %v seconds, want between %v and %v",
				key.pageSize, key.bufferPool, seconds, counters.relocationTime, upper.relocationTime)
		}
		t.Logf("page_size=%s buffer_pool=%s relocation_ops=%v relocation_time=%vs",
			key.pageSize, key.bufferPool, series.relocationOps[0], series.relocationTime[0])
	}
}
