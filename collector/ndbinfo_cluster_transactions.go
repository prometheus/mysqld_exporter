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

// Scrape `ndbinfo.cluster_transactions`.

package collector

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/mysqld_exporter/config"
)

const ndbinfoClusterTransactionsQuery = `
	SELECT
		node_id,
		IFNULL(state, '') AS state,
		IFNULL(MAX(inactive_seconds), 0) AS max_inactive_seconds,
		COUNT(DISTINCT transid) AS count
	FROM ndbinfo.cluster_transactions
	GROUP BY node_id, state;
`

// Metric descriptors.
var (
	ndbinfoClusterTransactionsDescMaxInactivity = prometheus.NewDesc(
		prometheus.BuildFQName(namespace, ndbinfo, "cluster_transactions_max_inactive_seconds"),
		"Longest inactive transaction time by node id and transaction state, in seconds.",
		[]string{"node_id", "state"}, nil,
	)
	ndbinfoClusterTransactionsDescCount = prometheus.NewDesc(
		prometheus.BuildFQName(namespace, ndbinfo, "cluster_transactions_count"),
		"Number of active NDB transactions by node id and transaction state.",
		[]string{"node_id", "state"}, nil,
	)
)

// ScrapeNDBInfoClusterTransactions collects from `ndbinfo.cluster_transactions`.
type ScrapeNDBInfoClusterTransactions config.EmptyConfig

// Name of the Scraper. Should be unique.
func (ScrapeNDBInfoClusterTransactions) Name() string {
	return ndbinfo + ".cluster_transactions"
}

// Help describes the role of the Scraper.
func (ScrapeNDBInfoClusterTransactions) Help() string {
	return "Collect metrics from ndbinfo.cluster_transactions"
}

// Version of MySQL from which scraper is available.
func (ScrapeNDBInfoClusterTransactions) Version() float64 {
	return 5.6
}

// Scrape collects data from database connection and sends it over channel as prometheus metric.
func (ScrapeNDBInfoClusterTransactions) Scrape(ctx context.Context, instance *instance, ch chan<- prometheus.Metric, logger *slog.Logger) (err error) {
	db := instance.getDB()
	rows, err := db.QueryContext(ctx, ndbinfoClusterTransactionsQuery)
	if err != nil {
		return fmt.Errorf("query NDB cluster transactions: %w", err)
	}
	defer func() {
		err = errors.Join(err, rows.Close())
	}()

	var (
		nodeID, state             string
		maxInactiveSeconds, count uint64
	)
	for rows.Next() {
		if err := rows.Scan(
			&nodeID, &state,
			&maxInactiveSeconds, &count,
		); err != nil {
			return fmt.Errorf("scan NDB cluster transactions: %w", err)
		}
		ch <- prometheus.MustNewConstMetric(
			ndbinfoClusterTransactionsDescMaxInactivity, prometheus.GaugeValue, float64(maxInactiveSeconds),
			nodeID, state,
		)
		ch <- prometheus.MustNewConstMetric(
			ndbinfoClusterTransactionsDescCount, prometheus.GaugeValue, float64(count),
			nodeID, state,
		)
	}
	return rows.Err()
}

// check interface
var _ Scraper = ScrapeNDBInfoClusterTransactions{}
