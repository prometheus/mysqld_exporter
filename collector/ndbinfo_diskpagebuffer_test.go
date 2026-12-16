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

func TestScrapeNDBInfoDiskPageBuffer(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("error opening a stub database connection: %s", err)
	}
	defer db.Close()
	inst := &instance{db: db}

	columns := []string{
		"node_id",
		"block_instance",
		"pages_written",
		"pages_written_lcp",
		"pages_read",
		"log_waits",
		"page_requests_direct_return",
		"page_requests_wait_queue",
		"page_requests_wait_io",
	}
	rows := sqlmock.NewRows(columns).
		AddRow("2", "0", 5, 26, 2, 20, 15754, 0, 11)
	mock.ExpectQuery(sanitizeQuery(ndbinfoDiskPageBufferQuery)).WillReturnRows(rows)

	ch := make(chan prometheus.Metric)
	go func() {
		if err = (ScrapeNDBInfoDiskPageBuffer{}).Scrape(context.Background(), inst, ch, promslog.NewNopLogger()); err != nil {
			t.Errorf("error calling function on test: %s", err)
		}
		close(ch)
	}()

	expected := []MetricResult{
		{
			labels:     labelMap{"node_id": "2", "block_instance": "0"},
			value:      5,
			metricType: dto.MetricType_COUNTER,
		},
		{
			labels:     labelMap{"node_id": "2", "block_instance": "0"},
			value:      26,
			metricType: dto.MetricType_COUNTER,
		},
		{
			labels:     labelMap{"node_id": "2", "block_instance": "0"},
			value:      2,
			metricType: dto.MetricType_COUNTER,
		},
		{
			labels:     labelMap{"node_id": "2", "block_instance": "0"},
			value:      20,
			metricType: dto.MetricType_COUNTER,
		},
		{
			labels:     labelMap{"node_id": "2", "block_instance": "0"},
			value:      15754,
			metricType: dto.MetricType_COUNTER,
		},
		{
			labels:     labelMap{"node_id": "2", "block_instance": "0"},
			value:      0,
			metricType: dto.MetricType_COUNTER,
		},
		{
			labels:     labelMap{"node_id": "2", "block_instance": "0"},
			value:      11,
			metricType: dto.MetricType_COUNTER,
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
