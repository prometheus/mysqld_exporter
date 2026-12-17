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

// Scrape `ndbinfo.pgman_time_track_stats`.

package collector

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/mysqld_exporter/config"
)

const ndbinfoPGMANTimeTrackStatsQuery = `
	SELECT
		node_id,
		upper_bound,
		SUM(page_reads) AS page_reads,
		SUM(page_writes) AS page_writes,
		SUM(log_waits) AS log_waits,
		SUM(get_page) AS get_page
	FROM ndbinfo.pgman_time_track_stats
	GROUP BY node_id, upper_bound;
`

// Values from the upper_bound column of the ndbinfo.pgman_time_track_stats table.
var ndbinfoPGMANTimeTrackStatsHistogramUpperBounds = []float64{0, 16, 32, 64, 128, 256, 512, 1024, 2048, 4096, 8192, 16384, 32768, 65536, 131072, 262144, 524288, 1048576, 2097152, 4294967295}

// Metric descriptors.
var (
	ndbinfoPGMANTimeTrackStatsDescPageReads = prometheus.NewDesc(
		prometheus.BuildFQName(namespace, ndbinfo, "pgman_time_track_stats_page_reads"),
		"Total number of page reads by latency as ms.",
		[]string{"node_id"}, nil,
	)
	ndbinfoPGMANTimeTrackStatsDescPageWrites = prometheus.NewDesc(
		prometheus.BuildFQName(namespace, ndbinfo, "pgman_time_track_stats_page_writes"),
		"Total number of page writes by latency as ms.",
		[]string{"node_id"}, nil,
	)
	ndbinfoPGMANTimeTrackStatsDescLogWaits = prometheus.NewDesc(
		prometheus.BuildFQName(namespace, ndbinfo, "pgman_time_track_stats_log_waits"),
		"Total number of undo log waits by latency as ms.",
		[]string{"node_id"}, nil,
	)
	ndbinfoPGMANTimeTrackStatsDescGetPageCalls = prometheus.NewDesc(
		prometheus.BuildFQName(namespace, ndbinfo, "pgman_time_track_stats_get_page_calls"),
		"Total number of get_page() calls by latency as ms.",
		[]string{"node_id"}, nil,
	)
)

// ScrapeNDBInfoPGMANTimeTrackStats collects from `ndbinfo.pgman_time_track_stats`.
type ScrapeNDBInfoPGMANTimeTrackStats config.EmptyConfig

// Name of the Scraper. Should be unique.
func (ScrapeNDBInfoPGMANTimeTrackStats) Name() string {
	return ndbinfo + ".pgman_time_track_stats"
}

// Help describes the role of the Scraper.
func (ScrapeNDBInfoPGMANTimeTrackStats) Help() string {
	return "Collect metrics from ndbinfo.pgman_time_track_stats"
}

// Version of MySQL from which scraper is available.
func (ScrapeNDBInfoPGMANTimeTrackStats) Version() float64 {
	return 8.0
}

// Scrape collects data from database connection and sends it over channel as prometheus metric.
func (ScrapeNDBInfoPGMANTimeTrackStats) Scrape(ctx context.Context, instance *instance, ch chan<- prometheus.Metric, logger *slog.Logger) (err error) {
	newHistogramBuckets := func() *HistogramBuckets {
		return NewHistogramBuckets(ndbinfoPGMANTimeTrackStatsHistogramUpperBounds)
	}

	db := instance.getDB()
	rows, err := db.QueryContext(ctx, ndbinfoPGMANTimeTrackStatsQuery)
	if err != nil {
		return fmt.Errorf("query NDB pgman time track stats: %w", err)
	}
	defer func() {
		err = errors.Join(err, rows.Close())
	}()

	var (
		nodeID                                   string
		upperBound                               float64
		pageReads, pageWrites, logWaits, getPage uint64
	)
	// Histogram buckets by nodeID
	pageReadsBuckets := map[string]*HistogramBuckets{}
	pageWritesBuckets := map[string]*HistogramBuckets{}
	logWaitsBuckets := map[string]*HistogramBuckets{}
	getPageBuckets := map[string]*HistogramBuckets{}

	for rows.Next() {
		if err := rows.Scan(
			&nodeID, &upperBound,
			&pageReads, &pageWrites, &logWaits, &getPage,
		); err != nil {
			return fmt.Errorf("scan NDB pgman time track stats: %w", err)
		}
		if pageReadsBuckets[nodeID] == nil {
			pageReadsBuckets[nodeID] = newHistogramBuckets()
		}
		pageReadsBuckets[nodeID].Set(upperBound, pageReads)

		if pageWritesBuckets[nodeID] == nil {
			pageWritesBuckets[nodeID] = newHistogramBuckets()
		}
		pageWritesBuckets[nodeID].Set(upperBound, pageWrites)

		if logWaitsBuckets[nodeID] == nil {
			logWaitsBuckets[nodeID] = newHistogramBuckets()
		}
		logWaitsBuckets[nodeID].Set(upperBound, logWaits)

		if getPageBuckets[nodeID] == nil {
			getPageBuckets[nodeID] = newHistogramBuckets()
		}
		getPageBuckets[nodeID].Set(upperBound, getPage)
	}

	for nodeID, buckets := range pageReadsBuckets {
		ch <- buckets.Metric(ndbinfoPGMANTimeTrackStatsDescPageReads, nodeID)
	}
	for nodeID, buckets := range pageWritesBuckets {
		ch <- buckets.Metric(ndbinfoPGMANTimeTrackStatsDescPageWrites, nodeID)
	}
	for nodeID, buckets := range logWaitsBuckets {
		ch <- buckets.Metric(ndbinfoPGMANTimeTrackStatsDescLogWaits, nodeID)
	}
	for nodeID, buckets := range getPageBuckets {
		ch <- buckets.Metric(ndbinfoPGMANTimeTrackStatsDescGetPageCalls, nodeID)
	}

	return rows.Err()
}

// check interface
var _ Scraper = ScrapeNDBInfoPGMANTimeTrackStats{}
