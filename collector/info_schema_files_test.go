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

func TestScrapeInfoSchemaFiles(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("error opening a stub database connection: %s", err)
	}
	defer db.Close()
	inst := &instance{db: db}

	columns := []string{
		"FILE_ID", "FILE_NAME", "FILE_TYPE", "TABLESPACE_NAME", "LOGFILE_GROUP_NAME", "ENGINE",
		"FREE_EXTENTS", "TOTAL_EXTENTS", "EXTENT_SIZE", "INITIAL_SIZE", "MAXIMUM_SIZE", "AUTOEXTEND_SIZE",
		"VERSION", "ROW_FORMAT", "DATA_FREE", "STATUS", "EXTRA",
	}

	rows := sqlmock.NewRows(columns).
		AddRow(
			"4294967294", "./mysql.ibd", "TABLESPACE", "mysql", "", "InnoDB",
			uint64(3), uint64(26), uint64(1048576), uint64(0), nil, uint64(1048576),
			nil, nil, uint64(5242880), "NORMAL", nil,
		).
		AddRow(
			"14", "./undo_1.log", "UNDO LOG", "lg_1", "lg_1", "ndbcluster",
			uint64(0), uint64(33554432), uint64(4), uint64(134217728), uint64(134217728), uint64(0),
			uint64(1), nil, uint64(0), "", "UNDO_BUFFER_SIZE=8388608",
		).
		AddRow(
			"0", "data_2.dat", "DATAFILE", "ts_1", "lg_1", "ndbcluster",
			uint64(31), uint64(32), uint64(4194304), uint64(134217728), uint64(134217728), nil,
			uint64(1), "FIXED", nil, "NORMAL", "CLUSTER_NODE=2;UNDO_BUFFER_SIZE=4194304",
		)

	mock.ExpectQuery(sanitizeQuery(infoSchemaFilesQuery)).WillReturnRows(rows)

	ch := make(chan prometheus.Metric)
	go func() {
		scraper := ScrapeFiles{}
		if err = scraper.Scrape(context.Background(), inst, ch, promslog.NewNopLogger()); err != nil {
			t.Errorf("error calling function on test: %s", err)
		}
		close(ch)
	}()

	expected := []MetricResult{
		// Row 1: InnoDB ./mysql.ibd
		{labels: labelMap{"file_id": "4294967294", "file_name": "./mysql.ibd", "file_type": "TABLESPACE", "tablespace": "mysql", "logfile_group": "", "engine": "InnoDB", "node_id": ""}, value: 3, metricType: dto.MetricType_GAUGE},
		{labels: labelMap{"file_id": "4294967294", "file_name": "./mysql.ibd", "file_type": "TABLESPACE", "tablespace": "mysql", "logfile_group": "", "engine": "InnoDB", "node_id": ""}, value: 26, metricType: dto.MetricType_GAUGE},
		{labels: labelMap{"file_id": "4294967294", "file_name": "./mysql.ibd", "file_type": "TABLESPACE", "tablespace": "mysql", "logfile_group": "", "engine": "InnoDB", "node_id": ""}, value: 1048576, metricType: dto.MetricType_GAUGE},
		{labels: labelMap{"file_id": "4294967294", "file_name": "./mysql.ibd", "file_type": "TABLESPACE", "tablespace": "mysql", "logfile_group": "", "engine": "InnoDB", "node_id": ""}, value: 0, metricType: dto.MetricType_GAUGE},
		{labels: labelMap{"file_id": "4294967294", "file_name": "./mysql.ibd", "file_type": "TABLESPACE", "tablespace": "mysql", "logfile_group": "", "engine": "InnoDB", "node_id": ""}, value: 1048576, metricType: dto.MetricType_GAUGE},
		{labels: labelMap{"file_id": "4294967294", "file_name": "./mysql.ibd", "file_type": "TABLESPACE", "tablespace": "mysql", "logfile_group": "", "engine": "InnoDB", "node_id": ""}, value: 5242880, metricType: dto.MetricType_GAUGE},
		{labels: labelMap{"file_id": "4294967294", "file_name": "./mysql.ibd", "file_type": "TABLESPACE", "tablespace": "mysql", "logfile_group": "", "engine": "InnoDB", "node_id": ""}, value: 1, metricType: dto.MetricType_GAUGE},

		// Row 2: ndbcluster ./undo_1.log
		{labels: labelMap{"file_id": "14", "file_name": "./undo_1.log", "file_type": "UNDO LOG", "tablespace": "lg_1", "logfile_group": "lg_1", "engine": "ndbcluster", "node_id": ""}, value: 8388608, metricType: dto.MetricType_GAUGE},
		{labels: labelMap{"file_id": "14", "file_name": "./undo_1.log", "file_type": "UNDO LOG", "tablespace": "lg_1", "logfile_group": "lg_1", "engine": "ndbcluster", "node_id": ""}, value: 0, metricType: dto.MetricType_GAUGE},
		{labels: labelMap{"file_id": "14", "file_name": "./undo_1.log", "file_type": "UNDO LOG", "tablespace": "lg_1", "logfile_group": "lg_1", "engine": "ndbcluster", "node_id": ""}, value: 33554432, metricType: dto.MetricType_GAUGE},
		{labels: labelMap{"file_id": "14", "file_name": "./undo_1.log", "file_type": "UNDO LOG", "tablespace": "lg_1", "logfile_group": "lg_1", "engine": "ndbcluster", "node_id": ""}, value: 4, metricType: dto.MetricType_GAUGE},
		{labels: labelMap{"file_id": "14", "file_name": "./undo_1.log", "file_type": "UNDO LOG", "tablespace": "lg_1", "logfile_group": "lg_1", "engine": "ndbcluster", "node_id": ""}, value: 134217728, metricType: dto.MetricType_GAUGE},
		{labels: labelMap{"file_id": "14", "file_name": "./undo_1.log", "file_type": "UNDO LOG", "tablespace": "lg_1", "logfile_group": "lg_1", "engine": "ndbcluster", "node_id": ""}, value: 134217728, metricType: dto.MetricType_GAUGE},
		{labels: labelMap{"file_id": "14", "file_name": "./undo_1.log", "file_type": "UNDO LOG", "tablespace": "lg_1", "logfile_group": "lg_1", "engine": "ndbcluster", "node_id": ""}, value: 0, metricType: dto.MetricType_GAUGE},
		{labels: labelMap{"file_id": "14", "file_name": "./undo_1.log", "file_type": "UNDO LOG", "tablespace": "lg_1", "logfile_group": "lg_1", "engine": "ndbcluster", "node_id": ""}, value: 1, metricType: dto.MetricType_GAUGE},
		{labels: labelMap{"file_id": "14", "file_name": "./undo_1.log", "file_type": "UNDO LOG", "tablespace": "lg_1", "logfile_group": "lg_1", "engine": "ndbcluster", "node_id": ""}, value: 0, metricType: dto.MetricType_GAUGE},

		// Row 3: ndbcluster data_2.dat
		{labels: labelMap{"file_id": "0", "file_name": "data_2.dat", "file_type": "DATAFILE", "tablespace": "ts_1", "logfile_group": "lg_1", "engine": "ndbcluster", "node_id": "2"}, value: 4194304, metricType: dto.MetricType_GAUGE},
		{labels: labelMap{"file_id": "0", "file_name": "data_2.dat", "file_type": "DATAFILE", "tablespace": "ts_1", "logfile_group": "lg_1", "engine": "ndbcluster", "node_id": "2"}, value: 31, metricType: dto.MetricType_GAUGE},
		{labels: labelMap{"file_id": "0", "file_name": "data_2.dat", "file_type": "DATAFILE", "tablespace": "ts_1", "logfile_group": "lg_1", "engine": "ndbcluster", "node_id": "2"}, value: 32, metricType: dto.MetricType_GAUGE},
		{labels: labelMap{"file_id": "0", "file_name": "data_2.dat", "file_type": "DATAFILE", "tablespace": "ts_1", "logfile_group": "lg_1", "engine": "ndbcluster", "node_id": "2"}, value: 4194304, metricType: dto.MetricType_GAUGE},
		{labels: labelMap{"file_id": "0", "file_name": "data_2.dat", "file_type": "DATAFILE", "tablespace": "ts_1", "logfile_group": "lg_1", "engine": "ndbcluster", "node_id": "2"}, value: 134217728, metricType: dto.MetricType_GAUGE},
		{labels: labelMap{"file_id": "0", "file_name": "data_2.dat", "file_type": "DATAFILE", "tablespace": "ts_1", "logfile_group": "lg_1", "engine": "ndbcluster", "node_id": "2"}, value: 134217728, metricType: dto.MetricType_GAUGE},
		{labels: labelMap{"file_id": "0", "file_name": "data_2.dat", "file_type": "DATAFILE", "tablespace": "ts_1", "logfile_group": "lg_1", "engine": "ndbcluster", "node_id": "2"}, value: 1, metricType: dto.MetricType_GAUGE},
		{labels: labelMap{"file_id": "0", "file_name": "data_2.dat", "file_type": "DATAFILE", "tablespace": "ts_1", "logfile_group": "lg_1", "engine": "ndbcluster", "node_id": "2"}, value: 1, metricType: dto.MetricType_GAUGE},
		{labels: labelMap{"file_id": "0", "file_name": "data_2.dat", "file_type": "DATAFILE", "tablespace": "ts_1", "logfile_group": "lg_1", "engine": "ndbcluster", "node_id": "2"}, value: 1, metricType: dto.MetricType_GAUGE},
	}

	convey.Convey("Metrics comparison", t, func() {
		for _, expect := range expected {
			got := readMetric(<-ch)
			convey.So(got, convey.ShouldResemble, expect)
		}
	})

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("there were unfulfilled exceptions: %s", err)
	}
}
