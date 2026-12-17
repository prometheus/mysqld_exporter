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

func TestScrapeNDBInfoClusterOperations(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("error opening a stub database connection: %s", err)
	}
	defer db.Close()
	inst := &instance{db: db}

	columns := []string{"node_id", "operation_type", "state", "tableid", "count"}
	rows := sqlmock.NewRows(columns).
		AddRow("2", "SCAN", "", "40", 3).
		AddRow("3", "SCAN", "", "40", 5)
	mock.ExpectQuery(sanitizeQuery(ndbinfoClusterOperationsQuery)).WillReturnRows(rows)

	ch := make(chan prometheus.Metric)
	go func() {
		if err = (ScrapeNDBInfoClusterOperations{}).Scrape(context.Background(), inst, ch, promslog.NewNopLogger()); err != nil {
			t.Errorf("error calling function on test: %s", err)
		}
		close(ch)
	}()

	expected := []MetricResult{
		{
			labels: labelMap{
				"node_id":        "2",
				"operation_type": "SCAN",
				"state":          "",
				"tableid":        "40",
			},
			value:      3,
			metricType: dto.MetricType_GAUGE,
		},
		{
			labels: labelMap{
				"node_id":        "3",
				"operation_type": "SCAN",
				"state":          "",
				"tableid":        "40",
			},
			value:      5,
			metricType: dto.MetricType_GAUGE,
		},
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
