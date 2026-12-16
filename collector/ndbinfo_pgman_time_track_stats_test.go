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

func TestScrapeNDBInfoPGMANTimeTrackStats(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("error opening a stub database connection: %s", err)
	}
	defer db.Close()
	inst := &instance{db: db}

	columns := []string{"node_id", "upper_bound", "page_reads", "page_writes", "log_waits", "get_page"}
	rows := sqlmock.NewRows(columns).
		AddRow("2", 0, 0, 0, 0, 4).
		AddRow("2", 16, 0, 0, 0, 0).
		AddRow("2", 32, 0, 0, 0, 0).
		AddRow("2", 64, 0, 0, 0, 0).
		AddRow("2", 128, 0, 0, 0, 0).
		AddRow("2", 256, 0, 20, 0, 0).
		AddRow("2", 512, 0, 9, 0, 0).
		AddRow("2", 1024, 0, 2, 0, 0).
		AddRow("2", 2048, 0, 1, 0, 0).
		AddRow("2", 4096, 0, 8, 0, 0).
		AddRow("2", 8192, 0, 0, 0, 5).
		AddRow("2", 16384, 1, 0, 20, 8).
		AddRow("2", 32768, 0, 0, 13, 1).
		AddRow("2", 65536, 0, 0, 0, 0).
		AddRow("2", 131072, 0, 0, 0, 0).
		AddRow("2", 262144, 0, 0, 0, 0).
		AddRow("2", 524288, 0, 0, 0, 0).
		AddRow("2", 1048576, 1, 0, 0, 1).
		AddRow("2", 2097152, 0, 0, 0, 0).
		AddRow("2", 4294967295, 0, 0, 0, 0)

	mock.ExpectQuery(sanitizeQuery(ndbinfoPGMANTimeTrackStatsQuery)).WillReturnRows(rows)

	ch := make(chan prometheus.Metric)
	go func() {
		if err = (ScrapeNDBInfoPGMANTimeTrackStats{}).Scrape(context.Background(), inst, ch, promslog.NewNopLogger()); err != nil {
			t.Errorf("error calling function on test: %s", err)
		}
		close(ch)
	}()

	expectations := []struct {
		desc   *prometheus.Desc
		count  uint64
		sum    float64
		counts map[float64]uint64
	}{
		{
			desc:  ndbinfoPGMANTimeTrackStatsDescPageReads,
			count: 2,
			sum:   798720,
			counts: map[float64]uint64{
				0: 0, 16: 0, 32: 0, 64: 0, 128: 0, 256: 0, 512: 0, 1024: 0, 2048: 0, 4096: 0, 8192: 0,
				16384: 1, 32768: 1, 65536: 1, 131072: 1, 262144: 1, 524288: 1, 1048576: 2, 2097152: 2,
			},
		},
		{
			desc:  ndbinfoPGMANTimeTrackStatsDescPageWrites,
			count: 40,
			sum:   34944,
			counts: map[float64]uint64{
				0: 0, 16: 0, 32: 0, 64: 0, 128: 0, 256: 20, 512: 29, 1024: 31, 2048: 32, 4096: 40, 8192: 40,
				16384: 40, 32768: 40, 65536: 40, 131072: 40, 262144: 40, 524288: 40, 1048576: 40, 2097152: 40,
			},
		},
		{
			desc:  ndbinfoPGMANTimeTrackStatsDescLogWaits,
			count: 33,
			sum:   565248,
			counts: map[float64]uint64{
				0: 0, 16: 0, 32: 0, 64: 0, 128: 0, 256: 0, 512: 0, 1024: 0, 2048: 0, 4096: 0, 8192: 0,
				16384: 20, 32768: 33, 65536: 33, 131072: 33, 262144: 33, 524288: 33, 1048576: 33, 2097152: 33,
			},
		},
		{
			desc:  ndbinfoPGMANTimeTrackStatsDescGetPageCalls,
			count: 19,
			sum:   940032,
			counts: map[float64]uint64{
				0: 4, 16: 4, 32: 4, 64: 4, 128: 4, 256: 4, 512: 4, 1024: 4, 2048: 4, 4096: 4, 8192: 9,
				16384: 17, 32768: 18, 65536: 18, 131072: 18, 262144: 18, 524288: 18, 1048576: 19, 2097152: 19,
			},
		},
	}

	convey.Convey("Histogram comparison", t, func() {
		for _, expect := range expectations {
			expectHistogram := prometheus.MustNewConstHistogram(expect.desc, expect.count, expect.sum, expect.counts, "2")
			expectPb := &dto.Metric{}
			expectHistogram.Write(expectPb)

			gotPb := &dto.Metric{}
			gotHistogram := <-ch
			gotHistogram.Write(gotPb)

			convey.So(expectPb.Histogram, convey.ShouldResemble, gotPb.Histogram)
		}
	})

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("there were unfulfilled exceptions: %s", err)
	}
}
