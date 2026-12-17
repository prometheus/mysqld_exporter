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

func TestScrapeNDBInfoTCTimeTrackStats(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("error opening a stub database connection: %s", err)
	}
	defer db.Close()
	inst := &instance{db: db}

	columns := []string{
		"node_id",
		"upper_bound",
		"scans",
		"scan_errors",
		"scan_fragments",
		"scan_fragment_errors",
		"transactions",
		"transaction_errors",
		"read_key_ops",
		"write_key_ops",
		"index_key_ops",
		"key_op_errors",
	}

	rows := sqlmock.NewRows(columns).
		AddRow(2, 50, 5189, 0, 304720, 0, 123486, 11, 280, 479688, 65752, 53318).
		AddRow(2, 75, 5, 0, 1604, 0, 18856, 0, 0, 35328, 8648, 9556).
		AddRow(2, 112, 17, 0, 8921, 0, 15067, 0, 0, 57472, 13070, 12902).
		AddRow(2, 168, 51, 0, 46550, 0, 20571, 0, 2, 60132, 9312, 8394).
		AddRow(2, 252, 380, 0, 102888, 0, 23969, 1, 14, 37992, 2370, 1624).
		AddRow(2, 378, 667, 0, 96643, 0, 22743, 0, 38, 22396, 206, 258).
		AddRow(2, 567, 706, 0, 30469, 0, 20859, 2, 160, 7434, 102, 72).
		AddRow(2, 850, 817, 0, 5102, 0, 12671, 1, 84, 1948, 12, 4).
		AddRow(2, 1275, 1435, 0, 1051, 0, 3745, 4, 16, 172, 4, 8).
		AddRow(2, 1912, 1440, 0, 125, 0, 746, 6, 34, 62, 0, 12).
		AddRow(2, 2868, 3034, 0, 12, 0, 122, 3, 10, 0, 0, 6).
		AddRow(2, 4302, 4389, 0, 6, 0, 45, 0, 0, 0, 0, 0).
		AddRow(2, 6453, 6648, 0, 1, 0, 3, 0, 0, 0, 0, 0).
		AddRow(2, 9679, 6390, 0, 0, 0, 1, 0, 0, 0, 0, 0).
		AddRow(2, 14518, 1590, 0, 0, 0, 3, 0, 0, 2, 0, 0).
		AddRow(2, 21777, 697, 0, 0, 0, 3, 0, 0, 0, 0, 0).
		AddRow(2, 32665, 32, 0, 0, 0, 0, 0, 0, 0, 0, 0).
		AddRow(2, 48997, 7, 0, 0, 0, 0, 0, 0, 0, 0, 0).
		AddRow(2, 73495, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0).
		AddRow(2, 110242, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0).
		AddRow(2, 165363, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0).
		AddRow(2, 248044, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0).
		AddRow(2, 372066, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0).
		AddRow(2, 558099, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0).
		AddRow(2, 837148, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0).
		AddRow(2, 1255722, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0).
		AddRow(2, 1883583, 0, 0, 0, 0, 1, 0, 0, 0, 0, 0).
		AddRow(2, 2825374, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0).
		AddRow(2, 4238061, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0).
		AddRow(2, 6357091, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0).
		AddRow(2, 9535636, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0).
		AddRow(2, 14303454, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0)

	mock.ExpectQuery(sanitizeQuery(ndbinfoTCTimeTrackStatsQuery)).WillReturnRows(rows)

	ch := make(chan prometheus.Metric)
	go func() {
		if err = (ScrapeNDBInfoTCTimeTrackStats{}).Scrape(context.Background(), inst, ch, promslog.NewNopLogger()); err != nil {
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
			desc:  ndbinfoTCTimeTrackStatsDescScans,
			count: 33494,
			sum:   1.484799255e+08,
			counts: map[float64]uint64{
				50: 5189, 75: 5194, 112: 5211, 168: 5262, 252: 5642, 378: 6309, 567: 7015, 850: 7832,
				1275: 9267, 1912: 10707, 2868: 13741, 4302: 18130, 6453: 24778, 9679: 31168, 14518: 32758,
				21777: 33455, 32665: 33487, 48997: 33494, 73495: 33494, 110242: 33494, 165363: 33494,
				248044: 33494, 372066: 33494, 558099: 33494, 837148: 33494, 1255722: 33494,
				1883583: 33494, 2825374: 33494, 4238061: 33494, 6357091: 33494,
				9535636: 33494, 14303454: 33494,
			},
		},
		{
			desc:  ndbinfoTCTimeTrackStatsDescScanErrors,
			count: 0,
			sum:   0,
			counts: map[float64]uint64{
				50: 0, 75: 0, 112: 0, 168: 0, 252: 0, 378: 0, 567: 0, 850: 0,
				1275: 0, 1912: 0, 2868: 0, 4302: 0, 6453: 0, 9679: 0, 14518: 0,
				21777: 0, 32665: 0, 48997: 0, 73495: 0, 110242: 0, 165363: 0,
				248044: 0, 372066: 0, 558099: 0, 837148: 0, 1255722: 0,
				1883583: 0, 2825374: 0, 4238061: 0, 6357091: 0,
				9535636: 0, 14303454: 0,
			},
		},
		{
			desc:  ndbinfoTCTimeTrackStatsDescScanFragments,
			count: 598092,
			sum:   8.65012005e+07,
			counts: map[float64]uint64{
				50: 304720, 75: 306324, 112: 315245, 168: 361795, 252: 464683, 378: 561326, 567: 591795, 850: 596897,
				1275: 597948, 1912: 598073, 2868: 598085, 4302: 598091, 6453: 598092, 9679: 598092, 14518: 598092,
				21777: 598092, 32665: 598092, 48997: 598092, 73495: 598092, 110242: 598092, 165363: 598092,
				248044: 598092, 372066: 598092, 558099: 598092, 837148: 598092, 1255722: 598092,
				1883583: 598092, 2825374: 598092, 4238061: 598092, 6357091: 598092,
				9535636: 598092, 14303454: 598092,
			},
		},
		{
			desc:  ndbinfoTCTimeTrackStatsDescScanFragmentErrors,
			count: 0,
			sum:   0,
			counts: map[float64]uint64{
				50: 0, 75: 0, 112: 0, 168: 0, 252: 0, 378: 0, 567: 0, 850: 0,
				1275: 0, 1912: 0, 2868: 0, 4302: 0, 6453: 0, 9679: 0, 14518: 0,
				21777: 0, 32665: 0, 48997: 0, 73495: 0, 110242: 0, 165363: 0,
				248044: 0, 372066: 0, 558099: 0, 837148: 0, 1255722: 0,
				1883583: 0, 2825374: 0, 4238061: 0, 6357091: 0,
				9535636: 0, 14303454: 0,
			},
		},
		{
			desc:  ndbinfoTCTimeTrackStatsDescTransactions,
			count: 262891,
			sum:   4.6890478e+07,
			counts: map[float64]uint64{
				50: 123486, 75: 142342, 112: 157409, 168: 177980, 252: 201949, 378: 224692, 567: 245551, 850: 258222,
				1275: 261967, 1912: 262713, 2868: 262835, 4302: 262880, 6453: 262883, 9679: 262884, 14518: 262887,
				21777: 262890, 32665: 262890, 48997: 262890, 73495: 262890, 110242: 262890, 165363: 262890,
				248044: 262890, 372066: 262890, 558099: 262890, 837148: 262890, 1255722: 262890,
				1883583: 262891, 2825374: 262891, 4238061: 262891, 6357091: 262891,
				9535636: 262891, 14303454: 262891,
			},
		},
		{
			desc:  ndbinfoTCTimeTrackStatsDescTransactionErrors,
			count: 28,
			sum:   23119.5,
			counts: map[float64]uint64{
				50: 11, 75: 11, 112: 11, 168: 11, 252: 12, 378: 12, 567: 14, 850: 15,
				1275: 19, 1912: 25, 2868: 28, 4302: 28, 6453: 28, 9679: 28, 14518: 28,
				21777: 28, 32665: 28, 48997: 28, 73495: 28, 110242: 28, 165363: 28,
				248044: 28, 372066: 28, 558099: 28, 837148: 28, 1255722: 28,
				1883583: 28, 2825374: 28, 4238061: 28, 6357091: 28,
				9535636: 28, 14303454: 28,
			},
		},
		{
			desc:  ndbinfoTCTimeTrackStatsDescReadKeyOps,
			count: 638,
			sum:   252383,
			counts: map[float64]uint64{
				50: 280, 75: 280, 112: 280, 168: 282, 252: 296, 378: 334, 567: 494, 850: 578,
				1275: 594, 1912: 628, 2868: 638, 4302: 638, 6453: 638, 9679: 638, 14518: 638,
				21777: 638, 32665: 638, 48997: 638, 73495: 638, 110242: 638, 165363: 638,
				248044: 638, 372066: 638, 558099: 638, 837148: 638, 1255722: 638,
				1883583: 638, 2825374: 638, 4238061: 638, 6357091: 638,
				9535636: 638, 14303454: 638,
			},
		},
		{
			desc:  ndbinfoTCTimeTrackStatsDescWriteKeyOps,
			count: 702626,
			sum:   4.8223839e+07,
			counts: map[float64]uint64{
				50: 479688, 75: 515016, 112: 572488, 168: 632620, 252: 670612, 378: 693008, 567: 700442, 850: 702390,
				1275: 702562, 1912: 702624, 2868: 702624, 4302: 702624, 6453: 702624, 9679: 702624, 14518: 702626,
				21777: 702626, 32665: 702626, 48997: 702626, 73495: 702626, 110242: 702626, 165363: 702626,
				248044: 702626, 372066: 702626, 558099: 702626, 837148: 702626, 1255722: 702626,
				1883583: 702626, 2825374: 702626, 4238061: 702626, 6357091: 702626,
				9535636: 702626, 14303454: 702626,
			},
		},
		{
			desc:  ndbinfoTCTimeTrackStatsDescIndexKeyOps,
			count: 99476,
			sum:   5.333562e+06,
			counts: map[float64]uint64{
				50: 65752, 75: 74400, 112: 87470, 168: 96782, 252: 99152, 378: 99358, 567: 99460, 850: 99472,
				1275: 99476, 1912: 99476, 2868: 99476, 4302: 99476, 6453: 99476, 9679: 99476, 14518: 99476,
				21777: 99476, 32665: 99476, 48997: 99476, 73495: 99476, 110242: 99476, 165363: 99476,
				248044: 99476, 372066: 99476, 558099: 99476, 837148: 99476, 1255722: 99476,
				1883583: 99476, 2825374: 99476, 4238061: 99476, 6357091: 99476,
				9535636: 99476, 14303454: 99476,
			},
		},
		{
			desc:  ndbinfoTCTimeTrackStatsDescKeyOpErrors,
			count: 86154,
			sum:   4.812823e+06,
			counts: map[float64]uint64{
				50: 53318, 75: 62874, 112: 75776, 168: 84170, 252: 85794, 378: 86052, 567: 86124, 850: 86128,
				1275: 86136, 1912: 86148, 2868: 86154, 4302: 86154, 6453: 86154, 9679: 86154, 14518: 86154,
				21777: 86154, 32665: 86154, 48997: 86154, 73495: 86154, 110242: 86154, 165363: 86154,
				248044: 86154, 372066: 86154, 558099: 86154, 837148: 86154, 1255722: 86154,
				1883583: 86154, 2825374: 86154, 4238061: 86154, 6357091: 86154,
				9535636: 86154, 14303454: 86154,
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
