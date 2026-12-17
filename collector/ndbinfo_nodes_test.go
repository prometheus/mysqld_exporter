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

func TestScrapeNDBInfoNodes(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("error opening a stub database connection: %s", err)
	}
	defer db.Close()
	inst := &instance{db: db}

	columns := []string{"node_id", "uptime", "status", "start_phase", "config_generation"}
	rows := sqlmock.NewRows(columns).
		AddRow("2", 1068, "STARTED", 0, 1).
		AddRow("3", 50, "STARTING", 3, 1)
	mock.ExpectQuery(sanitizeQuery(ndbinfoNodesQuery)).WillReturnRows(rows)

	ch := make(chan prometheus.Metric)
	go func() {
		if err = (ScrapeNDBInfoNodes{}).Scrape(context.Background(), inst, ch, promslog.NewNopLogger()); err != nil {
			t.Errorf("error calling function on test: %s", err)
		}
		close(ch)
	}()

	expected := []MetricResult{
		// Node 2
		{labels: labelMap{"node_id": "2"}, value: 1068, metricType: dto.MetricType_COUNTER},
		{labels: labelMap{"node_id": "2"}, value: 3, metricType: dto.MetricType_GAUGE},
		{labels: labelMap{"node_id": "2"}, value: 1, metricType: dto.MetricType_GAUGE},
		// Node 3 (STARTING with start_phase = 3 -> 2.3)
		{labels: labelMap{"node_id": "3"}, value: 50, metricType: dto.MetricType_COUNTER},
		{labels: labelMap{"node_id": "3"}, value: 2.3, metricType: dto.MetricType_GAUGE},
		{labels: labelMap{"node_id": "3"}, value: 1, metricType: dto.MetricType_GAUGE},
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
