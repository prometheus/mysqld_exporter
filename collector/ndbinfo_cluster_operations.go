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

// Scrape `ndbinfo.cluster_operations`.

package collector

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/mysqld_exporter/config"
)

const ndbinfoClusterOperationsQuery = `
	SELECT
		node_id,
		operation_type,
		IFNULL(state, '') AS state,
		IFNULL(tableid, '') AS tableid,
		COUNT(*) AS count
	FROM ndbinfo.cluster_operations
	GROUP BY node_id, operation_type, state, tableid;
`

// Metric descriptors.
var (
	ndbinfoClusterOperationsDescCount = prometheus.NewDesc(
		prometheus.BuildFQName(namespace, ndbinfo, "cluster_operations_count"),
		"Number of current transaction operations.",
		[]string{"node_id", "operation_type", "state", "tableid"}, nil,
	)
)

// ScrapeNDBInfoClusterOperations collects from `ndbinfo.cluster_operations`.
type ScrapeNDBInfoClusterOperations config.EmptyConfig

// Name of the Scraper. Should be unique.
func (ScrapeNDBInfoClusterOperations) Name() string {
	return ndbinfo + ".cluster_operations"
}

// Help describes the role of the Scraper.
func (ScrapeNDBInfoClusterOperations) Help() string {
	return "Collect metrics from ndbinfo.cluster_operations"
}

// Version of MySQL from which scraper is available.
func (ScrapeNDBInfoClusterOperations) Version() float64 {
	return 5.6
}

// Scrape collects data from database connection and sends it over channel as prometheus metric.
func (ScrapeNDBInfoClusterOperations) Scrape(ctx context.Context, instance *instance, ch chan<- prometheus.Metric, logger *slog.Logger) (err error) {
	db := instance.getDB()
	rows, err := db.QueryContext(ctx, ndbinfoClusterOperationsQuery)
	if err != nil {
		return fmt.Errorf("query NDB cluster operations: %w", err)
	}
	defer func() {
		err = errors.Join(err, rows.Close())
	}()

	var (
		nodeID, operationType, state, tableID string
		count                                 uint64
	)
	for rows.Next() {
		if err := rows.Scan(
			&nodeID, &operationType, &state, &tableID,
			&count,
		); err != nil {
			return fmt.Errorf("scan NDB cluster operations: %w", err)
		}
		ch <- prometheus.MustNewConstMetric(
			ndbinfoClusterOperationsDescCount, prometheus.GaugeValue, float64(count),
			nodeID, operationType, state, tableID,
		)
	}
	return rows.Err()
}

// check interface
var _ Scraper = ScrapeNDBInfoClusterOperations{}
