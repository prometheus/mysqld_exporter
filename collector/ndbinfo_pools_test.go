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
	"regexp"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/prometheus/client_golang/prometheus"
	dto "github.com/prometheus/client_model/go"
	"github.com/prometheus/common/promslog"
	"github.com/smartystreets/goconvey/convey"
)

var ndbinfoPoolsQueryRegexp = "^" + regexp.QuoteMeta(strings.Join(strings.Fields(ndbinfoPoolsQuery), " ")) + "$"

func TestScrapeNDBInfoPools(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("error opening a stub database connection: %s", err)
	}
	defer db.Close()
	inst := &instance{db: db}

	columns := []string{"node_id", "block_name", "block_instance", "pool_name", "used", "total"}
	rows := sqlmock.NewRows(columns).
		AddRow("2", "DBACC", "0", "ACC Operation Record", 889928, 914368).
		AddRow("2", "DBTUP", "0", "Data memory", 34832384, 0).
		AddRow("2", "DBTC", "0", "API Connect", 1247640, 1508712)
	mock.ExpectQuery(ndbinfoPoolsQueryRegexp).WillReturnRows(rows)

	ch := make(chan prometheus.Metric)
	go func() {
		if err = (ScrapeNDBInfoPools{}).Scrape(context.Background(), inst, ch, promslog.NewNopLogger()); err != nil {
			t.Errorf("error calling function on test: %s", err)
		}
		close(ch)
	}()

	expected := []MetricResult{
		{
			labels: labelMap{
				"node_id":        "2",
				"block_name":     "DBACC",
				"block_instance": "0",
				"pool_name":      "ACC Operation Record",
			},
			value:      889928,
			metricType: dto.MetricType_GAUGE,
		},
		{
			labels: labelMap{
				"node_id":        "2",
				"block_name":     "DBACC",
				"block_instance": "0",
				"pool_name":      "ACC Operation Record",
			},
			value:      914368,
			metricType: dto.MetricType_GAUGE,
		},
		{
			labels: labelMap{
				"node_id":        "2",
				"block_name":     "DBTUP",
				"block_instance": "0",
				"pool_name":      "Data memory",
			},
			value:      34832384,
			metricType: dto.MetricType_GAUGE,
		},
		{
			labels: labelMap{
				"node_id":        "2",
				"block_name":     "DBTUP",
				"block_instance": "0",
				"pool_name":      "Data memory",
			},
			value:      0,
			metricType: dto.MetricType_GAUGE,
		},
		{
			labels: labelMap{
				"node_id":        "2",
				"block_name":     "DBTC",
				"block_instance": "0",
				"pool_name":      "API Connect",
			},
			value:      1247640,
			metricType: dto.MetricType_GAUGE,
		},
		{
			labels: labelMap{
				"node_id":        "2",
				"block_name":     "DBTC",
				"block_instance": "0",
				"pool_name":      "API Connect",
			},
			value:      1508712,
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
