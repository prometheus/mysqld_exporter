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

func TestScrapeNDBInfoLogBuffers(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("error opening a stub database connection: %s", err)
	}
	defer db.Close()
	inst := &instance{db: db}

	columns := []string{"node_id", "log_type", "log_id", "log_part", "total", "used"}
	rows := sqlmock.NewRows(columns).
		AddRow("2", "REDO", "0", "0", 33554432, 65536).
		AddRow("3", "DD-UNDO", "13", "0", 8376320, 468)
	mock.ExpectQuery(sanitizeQuery(ndbinfoLogBuffersQuery)).WillReturnRows(rows)

	ch := make(chan prometheus.Metric)
	go func() {
		if err = (ScrapeNDBInfoLogBuffers{}).Scrape(context.Background(), inst, ch, promslog.NewNopLogger()); err != nil {
			t.Errorf("error calling function on test: %s", err)
		}
		close(ch)
	}()

	expected := []MetricResult{
		{
			labels: labelMap{"node_id": "2", "log_type": "REDO", "log_id": "0", "log_part": "0"},
			value:  33554432, metricType: dto.MetricType_GAUGE,
		},
		{
			labels: labelMap{"node_id": "2", "log_type": "REDO", "log_id": "0", "log_part": "0"},
			value:  65536, metricType: dto.MetricType_GAUGE,
		},
		{
			labels: labelMap{"node_id": "3", "log_type": "DD-UNDO", "log_id": "13", "log_part": "0"},
			value:  8376320, metricType: dto.MetricType_GAUGE,
		},
		{
			labels: labelMap{"node_id": "3", "log_type": "DD-UNDO", "log_id": "13", "log_part": "0"},
			value:  468, metricType: dto.MetricType_GAUGE,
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
