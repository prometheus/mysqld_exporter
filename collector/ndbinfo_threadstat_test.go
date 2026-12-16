// Copyright The Prometheus Authors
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
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/prometheus/client_golang/prometheus"
	dto "github.com/prometheus/client_model/go"
	"github.com/prometheus/common/promslog"
	"github.com/smartystreets/goconvey/convey"
)

func TestScrapeNDBInfoThreadstat(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("error opening a stub database connection: %s", err)
	}
	defer db.Close()
	inst := &instance{db: db}

	columns := []string{
		"node_id", "thr_no", "thr_nm",
		"c_loop", "c_exec", "c_wait",
		"c_l_sent_prioa", "c_l_sent_priob", "c_r_sent_prioa", "c_r_sent_priob",
		"os_tid",
		"os_now", "os_ru_utime", "os_ru_stime", "os_ru_minflt", "os_ru_majflt", "os_ru_nvcsw", "os_ru_nivcsw",
	}
	rows := sqlmock.NewRows(columns).
		AddRow(2, 0, "main", 0, 0, 0, 0, 0, 0, 0, 0, 46089639, 835551439, 320505989, 51677, 6, 8428573, 132539)
	mock.ExpectQuery(sanitizeQuery(ndbinfoThreadstatQuery)).WillReturnRows(rows)

	ch := make(chan prometheus.Metric)
	go func() {
		if err = (ScrapeNDBInfoThreadstat{}).Scrape(context.Background(), inst, ch, promslog.NewNopLogger()); err != nil {
			t.Errorf("error calling function on test: %s", err)
		}
		close(ch)
	}()

	labels := labelMap{
		"node_id": "2",
		"thr_no":  "0",
		"thr_nm":  "main",
		"os_tid":  "0",
	}

	expected := []MetricResult{
		{labels: labels, value: 0, metricType: dto.MetricType_COUNTER},         // c_loop
		{labels: labels, value: 0, metricType: dto.MetricType_COUNTER},         // c_exec
		{labels: labels, value: 0, metricType: dto.MetricType_COUNTER},         // c_wait
		{labels: labels, value: 0, metricType: dto.MetricType_COUNTER},         // c_l_sent_prioa
		{labels: labels, value: 0, metricType: dto.MetricType_COUNTER},         // c_l_sent_priob
		{labels: labels, value: 0, metricType: dto.MetricType_COUNTER},         // c_r_sent_prioa
		{labels: labels, value: 0, metricType: dto.MetricType_COUNTER},         // c_r_sent_priob
		{labels: labels, value: 46089639, metricType: dto.MetricType_COUNTER},  // os_now
		{labels: labels, value: 835551439, metricType: dto.MetricType_COUNTER}, // os_ru_utime
		{labels: labels, value: 320505989, metricType: dto.MetricType_COUNTER}, // os_ru_stime
		{labels: labels, value: 51677, metricType: dto.MetricType_COUNTER},     // os_ru_minflt
		{labels: labels, value: 6, metricType: dto.MetricType_COUNTER},         // os_ru_majflt
		{labels: labels, value: 8428573, metricType: dto.MetricType_COUNTER},   // os_ru_nvcsw
		{labels: labels, value: 132539, metricType: dto.MetricType_COUNTER},    // os_ru_nivcsw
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
