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

// Scrape `ndbinfo.ndb$pools`.

package collector

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/mysqld_exporter/config"
)

const ndbinfoPoolsQuery = `
	SELECT
		p.node_id,
		b.block_name,
		p.block_instance,
		p.pool_name,
		p.used * p.entry_size AS used,
		p.total * p.entry_size AS total
	FROM ndbinfo.ndb$pools p
	LEFT JOIN ndbinfo.blocks b ON p.block_number = b.block_number;
`

// Metric descriptors.
var (
	ndbinfoPoolsDescUsed = prometheus.NewDesc(
		prometheus.BuildFQName(namespace, ndbinfo, "pools_used"),
		"Number of bytes currently used for this pool.",
		[]string{"node_id", "block_name", "block_instance", "pool_name"}, nil,
	)
	ndbinfoPoolsDescTotal = prometheus.NewDesc(
		prometheus.BuildFQName(namespace, ndbinfo, "pools_total"),
		"Total number of bytes available for this pool.",
		[]string{"node_id", "block_name", "block_instance", "pool_name"}, nil,
	)
)

// ScrapeNDBInfoPools collects from `ndbinfo.ndb$pools`.
type ScrapeNDBInfoPools config.EmptyConfig

// Name of the Scraper. Should be unique.
func (ScrapeNDBInfoPools) Name() string {
	return ndbinfo + ".pools"
}

// Help describes the role of the Scraper.
func (ScrapeNDBInfoPools) Help() string {
	return "Collect metrics from ndbinfo.ndb$pools"
}

// Version of MySQL from which scraper is available.
func (ScrapeNDBInfoPools) Version() float64 {
	return 5.6
}

// Scrape collects data from database connection and sends it over channel as prometheus metric.
func (ScrapeNDBInfoPools) Scrape(ctx context.Context, instance *instance, ch chan<- prometheus.Metric, logger *slog.Logger) (err error) {
	db := instance.getDB()
	rows, err := db.QueryContext(ctx, ndbinfoPoolsQuery)
	if err != nil {
		return fmt.Errorf("query NDB pools: %w", err)
	}
	defer func() {
		err = errors.Join(err, rows.Close())
	}()

	var (
		nodeID, blockName, blockInstance, poolName string
		used, total                                uint64
	)
	for rows.Next() {
		if err := rows.Scan(
			&nodeID, &blockName, &blockInstance, &poolName,
			&used, &total,
		); err != nil {
			return fmt.Errorf("scan NDB pools: %w", err)
		}
		ch <- prometheus.MustNewConstMetric(
			ndbinfoPoolsDescUsed, prometheus.GaugeValue, float64(used),
			nodeID, blockName, blockInstance, poolName,
		)
		ch <- prometheus.MustNewConstMetric(
			ndbinfoPoolsDescTotal, prometheus.GaugeValue, float64(total),
			nodeID, blockName, blockInstance, poolName,
		)
	}
	return rows.Err()
}

// check interface
var _ Scraper = ScrapeNDBInfoPools{}
