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

// Scrape `ndbinfo.tc_time_track_stats`.

package collector

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/mysqld_exporter/config"
)

const ndbinfoTCTimeTrackStatsQuery = `
	SELECT
		node_id,
		upper_bound,
		SUM(scans) AS scans,
		SUM(scan_errors) AS scan_errors,
		SUM(scan_fragments) AS scan_fragments,
		SUM(scan_fragment_errors) AS scan_fragment_errors,
		SUM(transactions) AS transactions,
		SUM(transaction_errors) AS transaction_errors,
		SUM(read_key_ops) AS read_key_ops,
		SUM(write_key_ops) AS write_key_ops,
		SUM(index_key_ops) AS index_key_ops,
		SUM(key_op_errors) AS key_op_errors
	FROM ndbinfo.tc_time_track_stats
	GROUP BY node_id, upper_bound;
`

// Values from the upper_bound column of the ndbinfo.tc_time_track_stats table.
var ndbinfoTCTimeTrackStatsHistogramUpperBounds = []float64{50, 75, 112, 168, 252, 378, 567, 850, 1275, 1912, 2868, 4302, 6453, 9679, 14518, 21777, 32665, 48997, 73495, 110242, 165363, 248044, 372066, 558099, 837148, 1255722, 1883583, 2825374, 4238061, 6357091, 9535636, 14303454}

// Metric descriptors.
var (
	ndbinfoTCTimeTrackStatsDescScans = prometheus.NewDesc(
		prometheus.BuildFQName(namespace, ndbinfo, "tc_time_track_stats_scans"),
		"Total number of successful scans on all DBTC block instances by latency as μs.",
		[]string{"node_id"}, nil,
	)
	ndbinfoTCTimeTrackStatsDescScanErrors = prometheus.NewDesc(
		prometheus.BuildFQName(namespace, ndbinfo, "tc_time_track_stats_scan_errors"),
		"Total number of failed scans on all DBTC block instances by latency as μs.",
		[]string{"node_id"}, nil,
	)
	ndbinfoTCTimeTrackStatsDescScanFragments = prometheus.NewDesc(
		prometheus.BuildFQName(namespace, ndbinfo, "tc_time_track_stats_scan_fragments"),
		"Total number of successful fragment scans on all DBTC block instances by latency as μs.",
		[]string{"node_id"}, nil,
	)
	ndbinfoTCTimeTrackStatsDescScanFragmentErrors = prometheus.NewDesc(
		prometheus.BuildFQName(namespace, ndbinfo, "tc_time_track_stats_scan_fragment_errors"),
		"Total number of failed fragment scans on all DBTC block instances by latency as μs.",
		[]string{"node_id"}, nil,
	)
	ndbinfoTCTimeTrackStatsDescTransactions = prometheus.NewDesc(
		prometheus.BuildFQName(namespace, ndbinfo, "tc_time_track_stats_transactions"),
		"Total number of successful transactions on all DBTC block instances by latency as μs. Stateless transactions are not included.",
		[]string{"node_id"}, nil,
	)
	ndbinfoTCTimeTrackStatsDescTransactionErrors = prometheus.NewDesc(
		prometheus.BuildFQName(namespace, ndbinfo, "tc_time_track_stats_transaction_errors"),
		"Total number of failed transactions on all DBTC block instances by latency as μs.",
		[]string{"node_id"}, nil,
	)
	ndbinfoTCTimeTrackStatsDescReadKeyOps = prometheus.NewDesc(
		prometheus.BuildFQName(namespace, ndbinfo, "tc_time_track_stats_read_key_ops"),
		"Total number of successful primary key reads on all DBTC block instances by latency as μs.",
		[]string{"node_id"}, nil,
	)
	ndbinfoTCTimeTrackStatsDescWriteKeyOps = prometheus.NewDesc(
		prometheus.BuildFQName(namespace, ndbinfo, "tc_time_track_stats_write_key_ops"),
		"Total number of successful primary key writes on all DBTC block instances by latency as μs.",
		[]string{"node_id"}, nil,
	)
	ndbinfoTCTimeTrackStatsDescIndexKeyOps = prometheus.NewDesc(
		prometheus.BuildFQName(namespace, ndbinfo, "tc_time_track_stats_index_key_ops"),
		"Total number of successful unique index key operations on all DBTC block instances by latency as μs.",
		[]string{"node_id"}, nil,
	)
	ndbinfoTCTimeTrackStatsDescKeyOpErrors = prometheus.NewDesc(
		prometheus.BuildFQName(namespace, ndbinfo, "tc_time_track_stats_key_op_errors"),
		"Total number of unsuccessful key read or write operations on all DBTC block instances by latency as μs.",
		[]string{"node_id"}, nil,
	)
)

// ScrapeNDBInfoTCTimeTrackStats collects from `ndbinfo.tc_time_track_stats`.
type ScrapeNDBInfoTCTimeTrackStats config.EmptyConfig

// Name of the Scraper. Should be unique.
func (ScrapeNDBInfoTCTimeTrackStats) Name() string {
	return ndbinfo + ".tc_time_track_stats"
}

// Help describes the role of the Scraper.
func (ScrapeNDBInfoTCTimeTrackStats) Help() string {
	return "Collect metrics from ndbinfo.tc_time_track_stats"
}

// Version of MySQL from which scraper is available.
func (ScrapeNDBInfoTCTimeTrackStats) Version() float64 {
	return 5.6
}

// Scrape collects data from database connection and sends it over channel as prometheus metric.
func (ScrapeNDBInfoTCTimeTrackStats) Scrape(ctx context.Context, instance *instance, ch chan<- prometheus.Metric, logger *slog.Logger) (err error) {
	newHistogramBuckets := func() *HistogramBuckets {
		return NewHistogramBuckets(ndbinfoTCTimeTrackStatsHistogramUpperBounds).KeepLastBound()
	}

	db := instance.getDB()
	rows, err := db.QueryContext(ctx, ndbinfoTCTimeTrackStatsQuery)
	if err != nil {
		return fmt.Errorf("query NDB tc time track stats: %w", err)
	}
	defer func() {
		err = errors.Join(err, rows.Close())
	}()

	var (
		nodeID                                                   string
		upperBound                                               float64
		scans, scanErrors, scanFragments, scanFragmentErrors     uint64
		transactions, transactionErrors, readKeyOps, writeKeyOps uint64
		indexKeyOps, keyOpErrors                                 uint64
	)
	// Histogram buckets by nodeID
	scansBuckets := map[string]*HistogramBuckets{}
	scanErrorsBuckets := map[string]*HistogramBuckets{}
	scanFragmentsBuckets := map[string]*HistogramBuckets{}
	scanFragmentErrorsBuckets := map[string]*HistogramBuckets{}
	transactionsBuckets := map[string]*HistogramBuckets{}
	transactionErrorsBuckets := map[string]*HistogramBuckets{}
	readKeyOpsBuckets := map[string]*HistogramBuckets{}
	writeKeyOpsBuckets := map[string]*HistogramBuckets{}
	indexKeyOpsBuckets := map[string]*HistogramBuckets{}
	keyOpErrorsBuckets := map[string]*HistogramBuckets{}

	for rows.Next() {
		if err := rows.Scan(
			&nodeID,
			&upperBound,
			&scans, &scanErrors, &scanFragments, &scanFragmentErrors,
			&transactions, &transactionErrors, &readKeyOps, &writeKeyOps,
			&indexKeyOps, &keyOpErrors,
		); err != nil {
			return fmt.Errorf("scan NDB tc time track stats: %w", err)
		}
		if scansBuckets[nodeID] == nil {
			scansBuckets[nodeID] = newHistogramBuckets()
		}
		scansBuckets[nodeID].Set(upperBound, scans)

		if scanErrorsBuckets[nodeID] == nil {
			scanErrorsBuckets[nodeID] = newHistogramBuckets()
		}
		scanErrorsBuckets[nodeID].Set(upperBound, scanErrors)

		if scanFragmentsBuckets[nodeID] == nil {
			scanFragmentsBuckets[nodeID] = newHistogramBuckets()
		}
		scanFragmentsBuckets[nodeID].Set(upperBound, scanFragments)

		if scanFragmentErrorsBuckets[nodeID] == nil {
			scanFragmentErrorsBuckets[nodeID] = newHistogramBuckets()
		}
		scanFragmentErrorsBuckets[nodeID].Set(upperBound, scanFragmentErrors)

		if transactionsBuckets[nodeID] == nil {
			transactionsBuckets[nodeID] = newHistogramBuckets()
		}
		transactionsBuckets[nodeID].Set(upperBound, transactions)

		if transactionErrorsBuckets[nodeID] == nil {
			transactionErrorsBuckets[nodeID] = newHistogramBuckets()
		}
		transactionErrorsBuckets[nodeID].Set(upperBound, transactionErrors)

		if readKeyOpsBuckets[nodeID] == nil {
			readKeyOpsBuckets[nodeID] = newHistogramBuckets()
		}
		readKeyOpsBuckets[nodeID].Set(upperBound, readKeyOps)

		if writeKeyOpsBuckets[nodeID] == nil {
			writeKeyOpsBuckets[nodeID] = newHistogramBuckets()
		}
		writeKeyOpsBuckets[nodeID].Set(upperBound, writeKeyOps)

		if indexKeyOpsBuckets[nodeID] == nil {
			indexKeyOpsBuckets[nodeID] = newHistogramBuckets()
		}
		indexKeyOpsBuckets[nodeID].Set(upperBound, indexKeyOps)

		if keyOpErrorsBuckets[nodeID] == nil {
			keyOpErrorsBuckets[nodeID] = newHistogramBuckets()
		}
		keyOpErrorsBuckets[nodeID].Set(upperBound, keyOpErrors)
	}

	for nodeID, buckets := range scansBuckets {
		ch <- buckets.Metric(ndbinfoTCTimeTrackStatsDescScans, nodeID)
	}
	for nodeID, buckets := range scanErrorsBuckets {
		ch <- buckets.Metric(ndbinfoTCTimeTrackStatsDescScanErrors, nodeID)
	}
	for nodeID, buckets := range scanFragmentsBuckets {
		ch <- buckets.Metric(ndbinfoTCTimeTrackStatsDescScanFragments, nodeID)
	}
	for nodeID, buckets := range scanFragmentErrorsBuckets {
		ch <- buckets.Metric(ndbinfoTCTimeTrackStatsDescScanFragmentErrors, nodeID)
	}
	for nodeID, buckets := range transactionsBuckets {
		ch <- buckets.Metric(ndbinfoTCTimeTrackStatsDescTransactions, nodeID)
	}
	for nodeID, buckets := range transactionErrorsBuckets {
		ch <- buckets.Metric(ndbinfoTCTimeTrackStatsDescTransactionErrors, nodeID)
	}
	for nodeID, buckets := range readKeyOpsBuckets {
		ch <- buckets.Metric(ndbinfoTCTimeTrackStatsDescReadKeyOps, nodeID)
	}
	for nodeID, buckets := range writeKeyOpsBuckets {
		ch <- buckets.Metric(ndbinfoTCTimeTrackStatsDescWriteKeyOps, nodeID)
	}
	for nodeID, buckets := range indexKeyOpsBuckets {
		ch <- buckets.Metric(ndbinfoTCTimeTrackStatsDescIndexKeyOps, nodeID)
	}
	for nodeID, buckets := range keyOpErrorsBuckets {
		ch <- buckets.Metric(ndbinfoTCTimeTrackStatsDescKeyOpErrors, nodeID)
	}

	return rows.Err()
}

// check interface
var _ Scraper = ScrapeNDBInfoTCTimeTrackStats{}
