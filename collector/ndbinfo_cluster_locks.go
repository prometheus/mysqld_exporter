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

// Scrape `ndbinfo.cluster_locks`.

package collector

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/mysqld_exporter/config"
)

const ndbinfoClusterLocksQuery = `
	SELECT
		node_id,
		IFNULL(tableid, '') AS tableid,
		mode,
		state,
		op,
		IFNULL(MAX(duration_millis), 0) AS max_duration_millis,
		COUNT(*) AS count
	FROM ndbinfo.cluster_locks
	GROUP BY node_id, tableid, mode, state, op;
`

// Metric descriptors.
var (
	ndbinfoClusterLocksDescMaxDurationMs = prometheus.NewDesc(
		prometheus.BuildFQName(namespace, ndbinfo, "cluster_locks_max_duration_ms"),
		"Maximum milliseconds spent waiting or holding transaction lock.",
		[]string{"node_id", "tableid", "mode", "state", "op"}, nil,
	)
	ndbinfoClusterLocksDescCount = prometheus.NewDesc(
		prometheus.BuildFQName(namespace, ndbinfo, "cluster_locks_count"),
		"Number of current transaction locks.",
		[]string{"node_id", "tableid", "mode", "state", "op"}, nil,
	)
)

// ScrapeNDBInfoClusterLocks collects from `ndbinfo.cluster_locks`.
type ScrapeNDBInfoClusterLocks config.EmptyConfig

// Name of the Scraper. Should be unique.
func (ScrapeNDBInfoClusterLocks) Name() string {
	return ndbinfo + ".cluster_locks"
}

// Help describes the role of the Scraper.
func (ScrapeNDBInfoClusterLocks) Help() string {
	return "Collect metrics from ndbinfo.cluster_locks"
}

// Version of MySQL from which scraper is available.
func (ScrapeNDBInfoClusterLocks) Version() float64 {
	return 5.6
}

// Scrape collects data from database connection and sends it over channel as prometheus metric.
func (ScrapeNDBInfoClusterLocks) Scrape(ctx context.Context, instance *instance, ch chan<- prometheus.Metric, logger *slog.Logger) (err error) {
	db := instance.getDB()
	rows, err := db.QueryContext(ctx, ndbinfoClusterLocksQuery)
	if err != nil {
		return fmt.Errorf("query NDB cluster locks: %w", err)
	}
	defer func() {
		err = errors.Join(err, rows.Close())
	}()

	var (
		nodeID, tableID, mode, state, op string
		maxDurationMillis, count         uint64
	)
	for rows.Next() {
		if err := rows.Scan(
			&nodeID, &tableID, &mode, &state, &op,
			&maxDurationMillis, &count,
		); err != nil {
			return fmt.Errorf("scan NDB cluster locks: %w", err)
		}
		ch <- prometheus.MustNewConstMetric(
			ndbinfoClusterLocksDescMaxDurationMs, prometheus.GaugeValue, float64(maxDurationMillis),
			nodeID, tableID, mode, state, op,
		)
		ch <- prometheus.MustNewConstMetric(
			ndbinfoClusterLocksDescCount, prometheus.GaugeValue, float64(count),
			nodeID, tableID, mode, state, op,
		)
	}
	return rows.Err()
}

// check interface
var _ Scraper = ScrapeNDBInfoClusterLocks{}
