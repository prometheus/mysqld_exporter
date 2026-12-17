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

// Scrape `ndbinfo.counters`.

package collector

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/mysqld_exporter/config"
)

const ndbinfoCountersQuery = `
	SELECT
		node_id,
		block_name,
		block_instance,
		counter_name,
		val
	FROM ndbinfo.counters;
`

// Metric descriptors.
var (
	ndbinfoCountersDesc = prometheus.NewDesc(
		prometheus.BuildFQName(namespace, ndbinfo, "counters"),
		"Running totals of events such as reads and writes for specific kernel blocks and data nodes.",
		[]string{"node_id", "block_name", "block_instance", "counter_name"}, nil,
	)
)

// ScrapeNDBInfoCounters collects from `ndbinfo.counters`.
type ScrapeNDBInfoCounters config.EmptyConfig

// Name of the Scraper. Should be unique.
func (ScrapeNDBInfoCounters) Name() string {
	return ndbinfo + ".counters"
}

// Help describes the role of the Scraper.
func (ScrapeNDBInfoCounters) Help() string {
	return "Collect metrics from ndbinfo.counters"
}

// Version of MySQL from which scraper is available.
func (ScrapeNDBInfoCounters) Version() float64 {
	return 5.6
}

// Scrape collects data from database connection and sends it over channel as prometheus metric.
func (ScrapeNDBInfoCounters) Scrape(ctx context.Context, instance *instance, ch chan<- prometheus.Metric, logger *slog.Logger) (err error) {
	db := instance.getDB()
	rows, err := db.QueryContext(ctx, ndbinfoCountersQuery)
	if err != nil {
		return fmt.Errorf("query NDB counters: %w", err)
	}
	defer func() {
		err = errors.Join(err, rows.Close())
	}()

	var (
		nodeID, blockName, blockInstance, counterName string
		val                                           uint64
	)
	for rows.Next() {
		if err := rows.Scan(
			&nodeID, &blockName, &blockInstance, &counterName,
			&val,
		); err != nil {
			return fmt.Errorf("scan NDB counters: %w", err)
		}
		ch <- prometheus.MustNewConstMetric(
			ndbinfoCountersDesc, prometheus.CounterValue, float64(val),
			nodeID, blockName, blockInstance, counterName,
		)
	}
	return rows.Err()
}

// check interface
var _ Scraper = ScrapeNDBInfoCounters{}
