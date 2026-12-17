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
	"github.com/blang/semver/v4"
	"github.com/prometheus/client_golang/prometheus"
	dto "github.com/prometheus/client_model/go"
	"github.com/prometheus/common/promslog"
	"github.com/smartystreets/goconvey/convey"
)

func TestScrapeNDBInfoTransportersDefault(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("error opening a stub database connection: %s", err)
	}
	defer db.Close()
	inst := &instance{
		db:      db,
		version: semver.MustParse("5.7.0"),
	}

	columns := []string{
		"node_id",
		"remote_node_id",
		"status",
		"remote_address",
		"bytes_sent",
		"bytes_received",
		"connect_count",
		"overloaded",
		"overload_count",
		"slowdown",
		"slowdown_count",
	}
	rows := sqlmock.NewRows(columns).
		AddRow("2", "1", "CONNECTED", "172.31.0.11", 138372, 36456, 1, 0, 0, 0, 0).
		AddRow("2", "5", "CONNECTING", "-", 0, 0, 0, 0, 0, 0, 0)
	mock.ExpectQuery(sanitizeQuery(ndbinfoTransportersQueryRegular)).WillReturnRows(rows)

	ch := make(chan prometheus.Metric)
	go func() {
		if err = (ScrapeNDBInfoTransporters{}).Scrape(context.Background(), inst, ch, promslog.NewNopLogger()); err != nil {
			t.Errorf("error calling function on test: %s", err)
		}
		close(ch)
	}()

	expected := []MetricResult{
		// Row 1
		{labels: labelMap{"node_id": "2", "remote_node_id": "1", "remote_address": "172.31.0.11", "trp_id": "", "block_instance": "", "type": ""}, value: 0, metricType: dto.MetricType_GAUGE},
		{labels: labelMap{"node_id": "2", "remote_node_id": "1", "remote_address": "172.31.0.11", "trp_id": "", "block_instance": "", "type": ""}, value: 138372, metricType: dto.MetricType_COUNTER},
		{labels: labelMap{"node_id": "2", "remote_node_id": "1", "remote_address": "172.31.0.11", "trp_id": "", "block_instance": "", "type": ""}, value: 36456, metricType: dto.MetricType_COUNTER},
		{labels: labelMap{"node_id": "2", "remote_node_id": "1", "remote_address": "172.31.0.11", "trp_id": "", "block_instance": "", "type": ""}, value: 1, metricType: dto.MetricType_COUNTER},
		{labels: labelMap{"node_id": "2", "remote_node_id": "1", "remote_address": "172.31.0.11", "trp_id": "", "block_instance": "", "type": ""}, value: 0, metricType: dto.MetricType_GAUGE},
		{labels: labelMap{"node_id": "2", "remote_node_id": "1", "remote_address": "172.31.0.11", "trp_id": "", "block_instance": "", "type": ""}, value: 0, metricType: dto.MetricType_COUNTER},
		{labels: labelMap{"node_id": "2", "remote_node_id": "1", "remote_address": "172.31.0.11", "trp_id": "", "block_instance": "", "type": ""}, value: 0, metricType: dto.MetricType_GAUGE},
		{labels: labelMap{"node_id": "2", "remote_node_id": "1", "remote_address": "172.31.0.11", "trp_id": "", "block_instance": "", "type": ""}, value: 0, metricType: dto.MetricType_COUNTER},
		// Row 2
		{labels: labelMap{"node_id": "2", "remote_node_id": "5", "remote_address": "-", "trp_id": "", "block_instance": "", "type": ""}, value: 1, metricType: dto.MetricType_GAUGE},
		{labels: labelMap{"node_id": "2", "remote_node_id": "5", "remote_address": "-", "trp_id": "", "block_instance": "", "type": ""}, value: 0, metricType: dto.MetricType_COUNTER},
		{labels: labelMap{"node_id": "2", "remote_node_id": "5", "remote_address": "-", "trp_id": "", "block_instance": "", "type": ""}, value: 0, metricType: dto.MetricType_COUNTER},
		{labels: labelMap{"node_id": "2", "remote_node_id": "5", "remote_address": "-", "trp_id": "", "block_instance": "", "type": ""}, value: 0, metricType: dto.MetricType_COUNTER},
		{labels: labelMap{"node_id": "2", "remote_node_id": "5", "remote_address": "-", "trp_id": "", "block_instance": "", "type": ""}, value: 0, metricType: dto.MetricType_GAUGE},
		{labels: labelMap{"node_id": "2", "remote_node_id": "5", "remote_address": "-", "trp_id": "", "block_instance": "", "type": ""}, value: 0, metricType: dto.MetricType_COUNTER},
		{labels: labelMap{"node_id": "2", "remote_node_id": "5", "remote_address": "-", "trp_id": "", "block_instance": "", "type": ""}, value: 0, metricType: dto.MetricType_GAUGE},
		{labels: labelMap{"node_id": "2", "remote_node_id": "5", "remote_address": "-", "trp_id": "", "block_instance": "", "type": ""}, value: 0, metricType: dto.MetricType_COUNTER},
	}
	convey.Convey("Metrics comparison", t, func() {
		for _, expect := range expected {
			got := readMetric(<-ch)
			convey.So(expect, convey.ShouldResemble, got)
		}
	})

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("there were unfulfilled exceptions: %s", err)
	}
}

func TestScrapeNDBInfoTransportersDetails(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("error opening a stub database connection: %s", err)
	}
	defer db.Close()
	inst := &instance{
		db:      db,
		version: semver.MustParse("8.0.0"),
	}

	columns := []string{
		"node_id",
		"block_instance",
		"trp_id",
		"remote_node_id",
		"status",
		"remote_address",
		"bytes_sent",
		"bytes_received",
		"connect_count",
		"overloaded",
		"overload_count",
		"slowdown",
		"slowdown_count",
		"encrypted",
		"sendbuffer_used_bytes",
		"sendbuffer_max_used_bytes",
		"sendbuffer_alloc_bytes",
		"sendbuffer_max_alloc_bytes",
		"type",
	}
	rows := sqlmock.NewRows(columns).
		AddRow("2", "0", "1", "1", "CONNECTED", "172.31.0.11", 138372, 36456, 1, 0, 0, 0, 0, 0, 0, 520, 0, 32768, "TCP").
		AddRow("2", "0", "4", "5", "CONNECTING", "-", 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, "TCP")
	mock.ExpectQuery(sanitizeQuery(ndbinfoTransportersQueryDetails)).WillReturnRows(rows)

	ch := make(chan prometheus.Metric)
	go func() {
		if err = (ScrapeNDBInfoTransporters{}).Scrape(context.Background(), inst, ch, promslog.NewNopLogger()); err != nil {
			t.Errorf("error calling function on test: %s", err)
		}
		close(ch)
	}()

	expected := []MetricResult{
		// Row 1
		{labels: labelMap{"node_id": "2", "remote_node_id": "1", "remote_address": "172.31.0.11", "trp_id": "1", "block_instance": "0", "type": "TCP"}, value: 0, metricType: dto.MetricType_GAUGE},
		{labels: labelMap{"node_id": "2", "remote_node_id": "1", "remote_address": "172.31.0.11", "trp_id": "1", "block_instance": "0", "type": "TCP"}, value: 138372, metricType: dto.MetricType_COUNTER},
		{labels: labelMap{"node_id": "2", "remote_node_id": "1", "remote_address": "172.31.0.11", "trp_id": "1", "block_instance": "0", "type": "TCP"}, value: 36456, metricType: dto.MetricType_COUNTER},
		{labels: labelMap{"node_id": "2", "remote_node_id": "1", "remote_address": "172.31.0.11", "trp_id": "1", "block_instance": "0", "type": "TCP"}, value: 1, metricType: dto.MetricType_COUNTER},
		{labels: labelMap{"node_id": "2", "remote_node_id": "1", "remote_address": "172.31.0.11", "trp_id": "1", "block_instance": "0", "type": "TCP"}, value: 0, metricType: dto.MetricType_GAUGE},
		{labels: labelMap{"node_id": "2", "remote_node_id": "1", "remote_address": "172.31.0.11", "trp_id": "1", "block_instance": "0", "type": "TCP"}, value: 0, metricType: dto.MetricType_COUNTER},
		{labels: labelMap{"node_id": "2", "remote_node_id": "1", "remote_address": "172.31.0.11", "trp_id": "1", "block_instance": "0", "type": "TCP"}, value: 0, metricType: dto.MetricType_GAUGE},
		{labels: labelMap{"node_id": "2", "remote_node_id": "1", "remote_address": "172.31.0.11", "trp_id": "1", "block_instance": "0", "type": "TCP"}, value: 0, metricType: dto.MetricType_COUNTER},
		{labels: labelMap{"node_id": "2", "remote_node_id": "1", "remote_address": "172.31.0.11", "trp_id": "1", "block_instance": "0", "type": "TCP"}, value: 0, metricType: dto.MetricType_GAUGE},
		{labels: labelMap{"node_id": "2", "remote_node_id": "1", "remote_address": "172.31.0.11", "trp_id": "1", "block_instance": "0", "type": "TCP"}, value: 0, metricType: dto.MetricType_GAUGE},
		{labels: labelMap{"node_id": "2", "remote_node_id": "1", "remote_address": "172.31.0.11", "trp_id": "1", "block_instance": "0", "type": "TCP"}, value: 520, metricType: dto.MetricType_GAUGE},
		{labels: labelMap{"node_id": "2", "remote_node_id": "1", "remote_address": "172.31.0.11", "trp_id": "1", "block_instance": "0", "type": "TCP"}, value: 0, metricType: dto.MetricType_GAUGE},
		{labels: labelMap{"node_id": "2", "remote_node_id": "1", "remote_address": "172.31.0.11", "trp_id": "1", "block_instance": "0", "type": "TCP"}, value: 32768, metricType: dto.MetricType_GAUGE},
		// Row 2
		{labels: labelMap{"node_id": "2", "remote_node_id": "5", "remote_address": "-", "trp_id": "4", "block_instance": "0", "type": "TCP"}, value: 1, metricType: dto.MetricType_GAUGE},
		{labels: labelMap{"node_id": "2", "remote_node_id": "5", "remote_address": "-", "trp_id": "4", "block_instance": "0", "type": "TCP"}, value: 0, metricType: dto.MetricType_COUNTER},
		{labels: labelMap{"node_id": "2", "remote_node_id": "5", "remote_address": "-", "trp_id": "4", "block_instance": "0", "type": "TCP"}, value: 0, metricType: dto.MetricType_COUNTER},
		{labels: labelMap{"node_id": "2", "remote_node_id": "5", "remote_address": "-", "trp_id": "4", "block_instance": "0", "type": "TCP"}, value: 0, metricType: dto.MetricType_COUNTER},
		{labels: labelMap{"node_id": "2", "remote_node_id": "5", "remote_address": "-", "trp_id": "4", "block_instance": "0", "type": "TCP"}, value: 0, metricType: dto.MetricType_GAUGE},
		{labels: labelMap{"node_id": "2", "remote_node_id": "5", "remote_address": "-", "trp_id": "4", "block_instance": "0", "type": "TCP"}, value: 0, metricType: dto.MetricType_COUNTER},
		{labels: labelMap{"node_id": "2", "remote_node_id": "5", "remote_address": "-", "trp_id": "4", "block_instance": "0", "type": "TCP"}, value: 0, metricType: dto.MetricType_GAUGE},
		{labels: labelMap{"node_id": "2", "remote_node_id": "5", "remote_address": "-", "trp_id": "4", "block_instance": "0", "type": "TCP"}, value: 0, metricType: dto.MetricType_COUNTER},
		{labels: labelMap{"node_id": "2", "remote_node_id": "5", "remote_address": "-", "trp_id": "4", "block_instance": "0", "type": "TCP"}, value: 0, metricType: dto.MetricType_GAUGE},
		{labels: labelMap{"node_id": "2", "remote_node_id": "5", "remote_address": "-", "trp_id": "4", "block_instance": "0", "type": "TCP"}, value: 0, metricType: dto.MetricType_GAUGE},
		{labels: labelMap{"node_id": "2", "remote_node_id": "5", "remote_address": "-", "trp_id": "4", "block_instance": "0", "type": "TCP"}, value: 0, metricType: dto.MetricType_GAUGE},
		{labels: labelMap{"node_id": "2", "remote_node_id": "5", "remote_address": "-", "trp_id": "4", "block_instance": "0", "type": "TCP"}, value: 0, metricType: dto.MetricType_GAUGE},
		{labels: labelMap{"node_id": "2", "remote_node_id": "5", "remote_address": "-", "trp_id": "4", "block_instance": "0", "type": "TCP"}, value: 0, metricType: dto.MetricType_GAUGE},
	}
	convey.Convey("Metrics comparison", t, func() {
		for _, expect := range expected {
			got := readMetric(<-ch)
			convey.So(expect, convey.ShouldResemble, got)
		}
	})

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("there were unfulfilled exceptions: %s", err)
	}
}
