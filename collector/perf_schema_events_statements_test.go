// Copyright 2025 The Prometheus Authors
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
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/blang/semver/v4"
	"github.com/prometheus/client_golang/prometheus"
	dto "github.com/prometheus/client_model/go"
	"github.com/prometheus/common/promslog"
	"github.com/prometheus/mysqld_exporter/config"
	"github.com/smartystreets/goconvey/convey"
)

func TestScrapePerfEventsStatements(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("error opening a stub database connection: %s", err)
	}
	defer db.Close()

	columns := []string{
		"SCHEMA_NAME", "DIGEST", "DIGEST_TEXT",
		"COUNT_STAR", "SUM_TIMER_WAIT", "SUM_ERRORS", "SUM_WARNINGS",
		"SUM_ROWS_AFFECTED", "SUM_ROWS_SENT", "SUM_ROWS_EXAMINED",
		"SUM_CREATED_TMP_DISK_TABLES", "SUM_CREATED_TMP_TABLES", "SUM_SORT_MERGE_PASSES",
		"SUM_SORT_ROWS", "SUM_NO_INDEX_USED",
	}

	rows := sqlmock.NewRows(columns).
		AddRow(
			"db1", "digest1", "SELECT * FROM test",
			100, 1000, 1, 2,
			50, 100, 150,
			1, 2, 3,
			100, 1)

	scraper := ScrapePerfEventsStatements{
		DigestTextLimit: config.DefaultPerfSchemaEventsStatementsDigestTextLimit,
		TimeLimit:       config.DefaultPerfSchemaEventsStatementsTimeLimit,
		Limit:           config.DefaultPerfSchemaEventsStatementsLimit,
	}
	query := fmt.Sprintf(perfEventsStatementsQuery, scraper.DigestTextLimit, buildExcludedSchemasList(scraper.ExcludeSchemas), scraper.TimeLimit, scraper.Limit)
	mock.ExpectQuery(sanitizeQuery(query)).WillReturnRows(rows)

	ch := make(chan prometheus.Metric)
	go func() {
		if err = scraper.Scrape(context.Background(), &instance{db: db}, ch, promslog.NewNopLogger()); err != nil {
			t.Errorf("error calling function on test: %s", err)
		}
		close(ch)
	}()

	expected := []MetricResult{
		{labels: labelMap{"schema": "db1", "digest": "digest1", "digest_text": "SELECT * FROM test"}, value: 100, metricType: dto.MetricType_COUNTER},
		{labels: labelMap{"schema": "db1", "digest": "digest1", "digest_text": "SELECT * FROM test"}, value: 1000 / picoSeconds, metricType: dto.MetricType_COUNTER},
		{labels: labelMap{"schema": "db1", "digest": "digest1", "digest_text": "SELECT * FROM test"}, value: 0, metricType: dto.MetricType_COUNTER},
		{labels: labelMap{"schema": "db1", "digest": "digest1", "digest_text": "SELECT * FROM test"}, value: 0, metricType: dto.MetricType_COUNTER},
		{labels: labelMap{"schema": "db1", "digest": "digest1", "digest_text": "SELECT * FROM test"}, value: 1, metricType: dto.MetricType_COUNTER},
		{labels: labelMap{"schema": "db1", "digest": "digest1", "digest_text": "SELECT * FROM test"}, value: 2, metricType: dto.MetricType_COUNTER},
		{labels: labelMap{"schema": "db1", "digest": "digest1", "digest_text": "SELECT * FROM test"}, value: 50, metricType: dto.MetricType_COUNTER},
		{labels: labelMap{"schema": "db1", "digest": "digest1", "digest_text": "SELECT * FROM test"}, value: 100, metricType: dto.MetricType_COUNTER},
		{labels: labelMap{"schema": "db1", "digest": "digest1", "digest_text": "SELECT * FROM test"}, value: 150, metricType: dto.MetricType_COUNTER},
		{labels: labelMap{"schema": "db1", "digest": "digest1", "digest_text": "SELECT * FROM test"}, value: 2, metricType: dto.MetricType_COUNTER},
		{labels: labelMap{"schema": "db1", "digest": "digest1", "digest_text": "SELECT * FROM test"}, value: 1, metricType: dto.MetricType_COUNTER},
		{labels: labelMap{"schema": "db1", "digest": "digest1", "digest_text": "SELECT * FROM test"}, value: 3, metricType: dto.MetricType_COUNTER},
		{labels: labelMap{"schema": "db1", "digest": "digest1", "digest_text": "SELECT * FROM test"}, value: 100, metricType: dto.MetricType_COUNTER},
		{labels: labelMap{"schema": "db1", "digest": "digest1", "digest_text": "SELECT * FROM test"}, value: 1, metricType: dto.MetricType_COUNTER},
		{labels: labelMap{"schema": "db1", "digest": "digest1", "digest_text": "SELECT * FROM test"}, value: 1000 / picoSeconds, metricType: dto.MetricType_SUMMARY},
	}

	convey.Convey("Metrics comparison", t, func() {
		for _, expect := range expected {
			got := readMetric(<-ch)
			convey.So(expect, convey.ShouldResemble, got)
		}
	})

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("there were unfulfilled expectations: %s", err)
	}
}

func TestScrapePerfEventsStatementsMySQL8028(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("error opening a stub database connection: %s", err)
	}
	defer db.Close()

	inst := &instance{
		db:      db,
		flavor:  FlavorMySQL,
		version: semver.MustParse("8.0.28"),
	}

	columns := []string{
		"SCHEMA_NAME", "DIGEST", "DIGEST_TEXT",
		"COUNT_STAR", "SUM_TIMER_WAIT",
		"SUM_LOCK_TIME", "SUM_CPU_TIME",
		"SUM_ERRORS", "SUM_WARNINGS",
		"SUM_ROWS_AFFECTED", "SUM_ROWS_SENT", "SUM_ROWS_EXAMINED",
		"SUM_CREATED_TMP_DISK_TABLES", "SUM_CREATED_TMP_TABLES", "SUM_SORT_MERGE_PASSES",
		"SUM_SORT_ROWS", "SUM_NO_INDEX_USED",
		"QUANTILE_95", "QUANTILE_99", "QUANTILE_999",
	}

	rows := sqlmock.NewRows(columns).
		AddRow(
			"db1", "digest1", "SELECT * FROM test",
			100, 1000,
			30, 50,
			1, 2,
			50, 100, 150,
			1, 2, 3,
			100, 1,
			100, 150, 200)

	scraper := ScrapePerfEventsStatements{
		DigestTextLimit: config.DefaultPerfSchemaEventsStatementsDigestTextLimit,
		TimeLimit:       config.DefaultPerfSchemaEventsStatementsTimeLimit,
		Limit:           config.DefaultPerfSchemaEventsStatementsLimit,
	}
	query := fmt.Sprintf(perfEventsStatementsQueryMySQL, scraper.DigestTextLimit, buildExcludedSchemasList(scraper.ExcludeSchemas), scraper.TimeLimit, scraper.Limit)
	mock.ExpectQuery(sanitizeQuery(query)).WillReturnRows(rows)

	ch := make(chan prometheus.Metric)
	go func() {
		if err = scraper.Scrape(context.Background(), inst, ch, promslog.NewNopLogger()); err != nil {
			t.Errorf("error calling function on test: %s", err)
		}
		close(ch)
	}()

	expected := []MetricResult{
		{labels: labelMap{"schema": "db1", "digest": "digest1", "digest_text": "SELECT * FROM test"}, value: 100, metricType: dto.MetricType_COUNTER},
		{labels: labelMap{"schema": "db1", "digest": "digest1", "digest_text": "SELECT * FROM test"}, value: 1000 / picoSeconds, metricType: dto.MetricType_COUNTER},
		{labels: labelMap{"schema": "db1", "digest": "digest1", "digest_text": "SELECT * FROM test"}, value: 30 / picoSeconds, metricType: dto.MetricType_COUNTER},
		{labels: labelMap{"schema": "db1", "digest": "digest1", "digest_text": "SELECT * FROM test"}, value: 50 / picoSeconds, metricType: dto.MetricType_COUNTER},
		{labels: labelMap{"schema": "db1", "digest": "digest1", "digest_text": "SELECT * FROM test"}, value: 1, metricType: dto.MetricType_COUNTER},
		{labels: labelMap{"schema": "db1", "digest": "digest1", "digest_text": "SELECT * FROM test"}, value: 2, metricType: dto.MetricType_COUNTER},
		{labels: labelMap{"schema": "db1", "digest": "digest1", "digest_text": "SELECT * FROM test"}, value: 50, metricType: dto.MetricType_COUNTER},
		{labels: labelMap{"schema": "db1", "digest": "digest1", "digest_text": "SELECT * FROM test"}, value: 100, metricType: dto.MetricType_COUNTER},
		{labels: labelMap{"schema": "db1", "digest": "digest1", "digest_text": "SELECT * FROM test"}, value: 150, metricType: dto.MetricType_COUNTER},
		{labels: labelMap{"schema": "db1", "digest": "digest1", "digest_text": "SELECT * FROM test"}, value: 2, metricType: dto.MetricType_COUNTER},
		{labels: labelMap{"schema": "db1", "digest": "digest1", "digest_text": "SELECT * FROM test"}, value: 1, metricType: dto.MetricType_COUNTER},
		{labels: labelMap{"schema": "db1", "digest": "digest1", "digest_text": "SELECT * FROM test"}, value: 3, metricType: dto.MetricType_COUNTER},
		{labels: labelMap{"schema": "db1", "digest": "digest1", "digest_text": "SELECT * FROM test"}, value: 100, metricType: dto.MetricType_COUNTER},
		{labels: labelMap{"schema": "db1", "digest": "digest1", "digest_text": "SELECT * FROM test"}, value: 1, metricType: dto.MetricType_COUNTER},
		{labels: labelMap{"schema": "db1", "digest": "digest1", "digest_text": "SELECT * FROM test"}, value: 1000 / picoSeconds, metricType: dto.MetricType_SUMMARY},
	}

	convey.Convey("MySQL 8.0.28+ metrics comparison", t, func() {
		for _, expect := range expected {
			got := readMetric(<-ch)
			convey.So(expect, convey.ShouldResemble, got)
		}
	})

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("there were unfulfilled expectations: %s", err)
	}
}

func TestScrapePerfEventsStatementsNoDefaultSchemaIntegration(t *testing.T) {
	connDSN := os.Getenv("TEST_MYSQL_DSN")
	if connDSN == "" {
		t.Skip("TEST_MYSQL_DSN is not set")
	}

	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	t.Cleanup(cancel)

	inst, err := newInstance(ctx, connDSN, 1, 1, 0)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = inst.Close() })

	if inst.versionMajorMinor < (ScrapePerfEventsStatements{}).Version() {
		t.Skip("statement digest collector requires MySQL 5.6 or newer")
	}
	var performanceSchema bool
	if err := inst.getDB().QueryRowContext(ctx, "SELECT @@performance_schema").Scan(&performanceSchema); err != nil {
		t.Fatal(err)
	}
	if !performanceSchema {
		t.Skip("performance_schema is disabled")
	}
	var digestConsumer bool
	if err := inst.getDB().QueryRowContext(ctx, `
		SELECT ENABLED = 'YES'
		FROM performance_schema.setup_consumers
		WHERE NAME = 'statements_digest'
	`).Scan(&digestConsumer); err != nil {
		t.Fatal(err)
	}
	if !digestConsumer {
		t.Skip("statements_digest consumer is disabled")
	}

	conn, err := inst.getDB().Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var defaultSchema *string
	if err := conn.QueryRowContext(ctx, "SELECT DATABASE()").Scan(&defaultSchema); err != nil {
		t.Fatal(err)
	}
	if defaultSchema != nil {
		t.Skip("TEST_MYSQL_DSN selects a default database")
	}

	// Statements run without a default database have a NULL SCHEMA_NAME.
	// The alias is unique per run, so the digest is new and its count is exact.
	alias := fmt.Sprintf("no_default_schema_%d", time.Now().UnixNano())
	for range 3 {
		if _, err := conn.ExecContext(ctx, "SELECT 1 AS "+alias); err != nil {
			t.Fatal(err)
		}
	}
	// A full digest table counts further statements in one row whose
	// SCHEMA_NAME and DIGEST are NULL.
	var overflowRows int
	if err := conn.QueryRowContext(ctx, `
		SELECT COUNT(*)
		FROM performance_schema.events_statements_summary_by_digest
		WHERE DIGEST IS NULL
	`).Scan(&overflowRows); err != nil {
		t.Fatal(err)
	}
	// Release the instance's only connection for the scrape.
	if err := conn.Close(); err != nil {
		t.Fatal(err)
	}

	scraper := ScrapePerfEventsStatements{
		DigestTextLimit: config.DefaultPerfSchemaEventsStatementsDigestTextLimit,
		TimeLimit:       config.DefaultPerfSchemaEventsStatementsTimeLimit,
		Limit:           100000,
	}
	ch := make(chan prometheus.Metric)
	result := make(chan error, 1)
	go func() {
		result <- scraper.Scrape(ctx, inst, ch, promslog.NewNopLogger())
		close(ch)
	}()
	var got []MetricResult
	for m := range ch {
		metric := readMetric(m)
		if metric.labels["digest"] == "" {
			t.Errorf("exported a series without a digest: %+v", metric)
		}
		if m.Desc() == performanceSchemaEventsStatementsDesc && strings.Contains(metric.labels["digest_text"], alias) {
			got = append(got, metric)
		}
	}
	if err := <-result; err != nil {
		t.Fatalf("scraping statement digests: %v", err)
	}
	if overflowRows != 0 {
		t.Skip("statement digest table is full, so the statement was counted in its overflow row")
	}

	if len(got) != 1 {
		t.Fatalf("got %d mysql_perf_schema_events_statements_total series for the statement, want 1", len(got))
	}
	if got[0].labels["schema"] != "" || got[0].value != 3 || got[0].metricType != dto.MetricType_COUNTER {
		t.Fatalf("got %+v, want counter with an empty schema and value 3", got[0])
	}
}
