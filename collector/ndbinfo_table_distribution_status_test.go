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

func TestScrapeNDBInfoTableDistribution(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("error opening a stub database connection: %s", err)
	}
	defer db.Close()
	inst := &instance{db: db}

	columns := []string{
		"node_id",
		"table_id",
		"tab_copy_status",
		"tab_update_status",
		"tab_lcp_status",
		"tab_status",
		"tab_partitions",
		"tab_fragments",
		"current_scan_count",
		"scan_count_wait",
		"is_reorg_ongoing",
	}
	rows := sqlmock.NewRows(columns).
		AddRow("2", "2", "IDLE", "IDLE", "COMPLETED", "ACTIVE", 2, 2, 0, 0, 0).
		AddRow("2", "22", "LCP_READ_TABLE", "LOCAL_CHECKPOINT", "wRITING_TO_FILE", "ACTIVE", 1, 2, 0, 0, 0)
	mock.ExpectQuery(sanitizeQuery(ndbinfoTableDistributionQuery)).WillReturnRows(rows)

	ch := make(chan prometheus.Metric)
	go func() {
		if err = (ScrapeNDBInfoTableDistribution{}).Scrape(context.Background(), inst, ch, promslog.NewNopLogger()); err != nil {
			t.Errorf("error calling function on test: %s", err)
		}
		close(ch)
	}()

	expected := []MetricResult{
		// Row 1 (table_id = 2)
		{labels: labelMap{"node_id": "2", "table_id": "2"}, value: 0, metricType: dto.MetricType_GAUGE}, // copy_status: IDLE -> 0
		{labels: labelMap{"node_id": "2", "table_id": "2"}, value: 0, metricType: dto.MetricType_GAUGE}, // update_status: IDLE -> 0
		{labels: labelMap{"node_id": "2", "table_id": "2"}, value: 3, metricType: dto.MetricType_GAUGE}, // lcp_status: COMPLETED -> 3
		{labels: labelMap{"node_id": "2", "table_id": "2"}, value: 1, metricType: dto.MetricType_GAUGE}, // status: ACTIVE -> 1
		{labels: labelMap{"node_id": "2", "table_id": "2"}, value: 2, metricType: dto.MetricType_GAUGE}, // partitions: 2
		{labels: labelMap{"node_id": "2", "table_id": "2"}, value: 2, metricType: dto.MetricType_GAUGE}, // fragments: 2
		{labels: labelMap{"node_id": "2", "table_id": "2"}, value: 0, metricType: dto.MetricType_GAUGE}, // scans_current: 0
		{labels: labelMap{"node_id": "2", "table_id": "2"}, value: 0, metricType: dto.MetricType_GAUGE}, // scans_waiting: 0
		{labels: labelMap{"node_id": "2", "table_id": "2"}, value: 0, metricType: dto.MetricType_GAUGE}, // reorg_ongoing: 0

		// Row 2 (table_id = 22)
		{labels: labelMap{"node_id": "2", "table_id": "22"}, value: 5, metricType: dto.MetricType_GAUGE}, // copy_status: LCP_READ_TABLE -> 5
		{labels: labelMap{"node_id": "2", "table_id": "22"}, value: 1, metricType: dto.MetricType_GAUGE}, // update_status: LOCAL_CHECKPOINT -> 1
		{labels: labelMap{"node_id": "2", "table_id": "22"}, value: 2, metricType: dto.MetricType_GAUGE}, // lcp_status: wRITING_TO_FILE -> 2
		{labels: labelMap{"node_id": "2", "table_id": "22"}, value: 1, metricType: dto.MetricType_GAUGE}, // status: ACTIVE -> 1
		{labels: labelMap{"node_id": "2", "table_id": "22"}, value: 1, metricType: dto.MetricType_GAUGE}, // partitions: 1
		{labels: labelMap{"node_id": "2", "table_id": "22"}, value: 2, metricType: dto.MetricType_GAUGE}, // fragments: 2
		{labels: labelMap{"node_id": "2", "table_id": "22"}, value: 0, metricType: dto.MetricType_GAUGE}, // scans_current: 0
		{labels: labelMap{"node_id": "2", "table_id": "22"}, value: 0, metricType: dto.MetricType_GAUGE}, // scans_waiting: 0
		{labels: labelMap{"node_id": "2", "table_id": "22"}, value: 0, metricType: dto.MetricType_GAUGE}, // reorg_ongoing: 0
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
