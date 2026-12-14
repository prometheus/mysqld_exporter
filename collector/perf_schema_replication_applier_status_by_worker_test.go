// Copyright 2019 The Prometheus Authors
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
	"fmt"
	"math"
	"os"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/go-sql-driver/mysql"
	"github.com/prometheus/client_golang/prometheus"
	dto "github.com/prometheus/client_model/go"
	"github.com/prometheus/common/promslog"
	"github.com/smartystreets/goconvey/convey"
)

func TestScrapePerfReplicationApplierStatsByWorker(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("error opening a stub database connection: %s", err)
	}
	defer db.Close()
	inst := &instance{db: db}

	columns := []string{
		"CHANNEL_NAME",
		"WORKER_ID",
		"UNIX_TIMESTAMP(LAST_APPLIED_TRANSACTION_ORIGINAL_COMMIT_TIMESTAMP)",
		"UNIX_TIMESTAMP(LAST_APPLIED_TRANSACTION_IMMEDIATE_COMMIT_TIMESTAMP)",
		"UNIX_TIMESTAMP(LAST_APPLIED_TRANSACTION_START_APPLY_TIMESTAMP)",
		"UNIX_TIMESTAMP(LAST_APPLIED_TRANSACTION_END_APPLY_TIMESTAMP)",
		"UNIX_TIMESTAMP(APPLYING_TRANSACTION_ORIGINAL_COMMIT_TIMESTAMP)",
		"UNIX_TIMESTAMP(APPLYING_TRANSACTION_IMMEDIATE_COMMIT_TIMESTAMP)",
		"UNIX_TIMESTAMP(APPLYING_TRANSACTION_START_APPLY_TIMESTAMP)",
	}

	// UNIX_TIMESTAMP() of a zero TIMESTAMP is 0. The other values are what
	// MySQL returns for 2019-03-14 00:00:00.001 UTC plus 0 to 6 minutes,
	// whatever the session time zone is.
	timeZero := "0.000000"

	stubTime := time.Date(2019, 3, 14, 0, 0, 0, int(time.Millisecond), time.UTC)
	unix := func(d time.Duration) string {
		t := stubTime.Add(d)
		return fmt.Sprintf("%d.%06d", t.Unix(), t.Nanosecond()/1000)
	}
	rows := sqlmock.NewRows(columns).
		AddRow("dummy_0", "0", timeZero, timeZero, timeZero, timeZero, timeZero, timeZero, timeZero).
		AddRow("dummy_1", "1", unix(0), unix(1*time.Minute), unix(2*time.Minute), unix(3*time.Minute), unix(4*time.Minute), unix(5*time.Minute), unix(6*time.Minute))
	mock.ExpectQuery(sanitizeQuery(perfReplicationApplierStatsByWorkerQuery)).WillReturnRows(rows)

	ch := make(chan prometheus.Metric)
	go func() {
		if err = (ScrapePerfReplicationApplierStatsByWorker{}).Scrape(context.Background(), inst, ch, promslog.NewNopLogger()); err != nil {
			t.Errorf("error calling function on test: %s", err)
		}
		close(ch)
	}()

	metricExpected := []MetricResult{
		{labels: labelMap{"channel_name": "dummy_0", "member_id": "0"}, value: 0, metricType: dto.MetricType_GAUGE},
		{labels: labelMap{"channel_name": "dummy_0", "member_id": "0"}, value: 0, metricType: dto.MetricType_GAUGE},
		{labels: labelMap{"channel_name": "dummy_0", "member_id": "0"}, value: 0, metricType: dto.MetricType_GAUGE},
		{labels: labelMap{"channel_name": "dummy_0", "member_id": "0"}, value: 0, metricType: dto.MetricType_GAUGE},
		{labels: labelMap{"channel_name": "dummy_0", "member_id": "0"}, value: 0, metricType: dto.MetricType_GAUGE},
		{labels: labelMap{"channel_name": "dummy_0", "member_id": "0"}, value: 0, metricType: dto.MetricType_GAUGE},
		{labels: labelMap{"channel_name": "dummy_0", "member_id": "0"}, value: 0, metricType: dto.MetricType_GAUGE},
		{labels: labelMap{"channel_name": "dummy_1", "member_id": "1"}, value: 1.552521600001e+9, metricType: dto.MetricType_GAUGE},
		{labels: labelMap{"channel_name": "dummy_1", "member_id": "1"}, value: 1.552521660001e+9, metricType: dto.MetricType_GAUGE},
		{labels: labelMap{"channel_name": "dummy_1", "member_id": "1"}, value: 1.552521720001e+9, metricType: dto.MetricType_GAUGE},
		{labels: labelMap{"channel_name": "dummy_1", "member_id": "1"}, value: 1.552521780001e+9, metricType: dto.MetricType_GAUGE},
		{labels: labelMap{"channel_name": "dummy_1", "member_id": "1"}, value: 1.552521840001e+9, metricType: dto.MetricType_GAUGE},
		{labels: labelMap{"channel_name": "dummy_1", "member_id": "1"}, value: 1.552521900001e+9, metricType: dto.MetricType_GAUGE},
		{labels: labelMap{"channel_name": "dummy_1", "member_id": "1"}, value: 1.552521960001e+9, metricType: dto.MetricType_GAUGE},
	}
	convey.Convey("Metrics comparison", t, func() {
		for _, expect := range metricExpected {
			got := readMetric(<-ch)
			convey.So(got, convey.ShouldResemble, expect)
		}
	})

	// Ensure all SQL queries were executed
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("there were unfulfilled exceptions: %s", err)
	}
}

func TestScrapePerfReplicationApplierStatsByWorkerIntegration(t *testing.T) {
	connDSN := os.Getenv("TEST_MYSQL_DSN")
	if connDSN == "" {
		t.Skip("TEST_MYSQL_DSN is not set")
	}

	// Use a session time zone other than UTC, so that a conversion that
	// depends on the time zone gives a wrong value.
	cfg, err := mysql.ParseDSN(connDSN)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Params == nil {
		cfg.Params = map[string]string{}
	}
	cfg.Params["time_zone"] = "'+06:00'"

	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	t.Cleanup(cancel)

	inst, err := newInstance(ctx, cfg.FormatDSN(), 1, 1, 0, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = inst.Close() })

	if inst.flavor != FlavorMySQL || inst.versionMajorMinor < (ScrapePerfReplicationApplierStatsByWorker{}).Version() {
		t.Skip("replication_applier_status_by_worker timestamp columns require MySQL 8.0 or newer")
	}

	// The scraped columns are TIMESTAMP(6). Check that UNIX_TIMESTAMP() of
	// such a column gives the UTC value in a +06:00 session, and NULL for NULL.
	db := inst.getDB()
	for _, query := range []string{
		"CREATE DATABASE IF NOT EXISTS mysqld_exporter_test",
		"DROP TABLE IF EXISTS mysqld_exporter_test.applier_timestamps",
		"CREATE TABLE mysqld_exporter_test.applier_timestamps (id INT PRIMARY KEY, ts TIMESTAMP(6) NULL)",
		"INSERT INTO mysqld_exporter_test.applier_timestamps VALUES (1, '2023-11-15 04:13:20.123456'), (2, NULL)",
	} {
		if _, err := db.ExecContext(ctx, query); err != nil {
			t.Fatal(err)
		}
	}
	t.Cleanup(func() {
		_, _ = db.ExecContext(context.Background(), "DROP TABLE IF EXISTS mysqld_exporter_test.applier_timestamps")
	})

	rows, err := db.QueryContext(ctx, "SELECT UNIX_TIMESTAMP(ts) FROM mysqld_exporter_test.applier_timestamps ORDER BY id")
	if err != nil {
		t.Fatal(err)
	}
	var got []sql.NullFloat64
	for rows.Next() {
		var v sql.NullFloat64
		if err := rows.Scan(&v); err != nil {
			t.Fatal(err)
		}
		got = append(got, v)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	_ = rows.Close()
	// 2023-11-15 04:13:20.123456 +06:00 is 2023-11-14 22:13:20.123456 UTC.
	if len(got) != 2 || !got[0].Valid || math.Abs(got[0].Float64-1700000000.123456) > 1e-6 || got[1].Valid {
		t.Fatalf("UNIX_TIMESTAMP() of TIMESTAMP(6) values: got %v, want [1700000000.123456 NULL]", got)
	}

	// Run the collector query itself. Without replication the table has
	// no rows; on a replica, no timestamp may be in the future.
	ch := make(chan prometheus.Metric)
	errCh := make(chan error, 1)
	go func() {
		errCh <- ScrapePerfReplicationApplierStatsByWorker{}.Scrape(ctx, inst, ch, promslog.NewNopLogger())
		close(ch)
	}()
	maxTimestamp := float64(time.Now().Add(time.Minute).Unix())
	for m := range ch {
		got := readMetric(m)
		if got.value > maxTimestamp {
			t.Errorf("%v: timestamp %f is in the future", got.labels, got.value)
		}
	}
	if err := <-errCh; err != nil {
		t.Fatal(err)
	}
}
