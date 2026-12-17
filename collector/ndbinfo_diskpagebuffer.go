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

// Scrape `ndbinfo.diskpagebuffer`.

package collector

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/mysqld_exporter/config"
)

const ndbinfoDiskPageBufferQuery = `
	SELECT
		node_id,
		block_instance,
		pages_written,
		pages_written_lcp,
		pages_read,
		log_waits,
		page_requests_direct_return,
		page_requests_wait_queue,
		page_requests_wait_io
	FROM ndbinfo.diskpagebuffer;
`

// Metric descriptors.
var (
	ndbinfoDiskPageBufferDescPagesWritten = prometheus.NewDesc(
		prometheus.BuildFQName(namespace, ndbinfo, "diskpagebuffer_pages_written"),
		"Number of pages written to disk.",
		[]string{"node_id", "block_instance"}, nil,
	)
	ndbinfoDiskPageBufferDescPagesWrittenLCP = prometheus.NewDesc(
		prometheus.BuildFQName(namespace, ndbinfo, "diskpagebuffer_pages_written_lcp"),
		"Number of pages written by local checkpoints.",
		[]string{"node_id", "block_instance"}, nil,
	)
	ndbinfoDiskPageBufferDescPagesRead = prometheus.NewDesc(
		prometheus.BuildFQName(namespace, ndbinfo, "diskpagebuffer_pages_read"),
		"Number of pages read from disk.",
		[]string{"node_id", "block_instance"}, nil,
	)
	ndbinfoDiskPageBufferDescLogWaits = prometheus.NewDesc(
		prometheus.BuildFQName(namespace, ndbinfo, "diskpagebuffer_log_waits"),
		"Number of page writes waiting for log to be written to disk.",
		[]string{"node_id", "block_instance"}, nil,
	)
	ndbinfoDiskPageBufferDescPageRequestDirectReturn = prometheus.NewDesc(
		prometheus.BuildFQName(namespace, ndbinfo, "diskpagebuffer_page_requests_direct_return"),
		"Number of requests for pages that were available in buffer.",
		[]string{"node_id", "block_instance"}, nil,
	)
	ndbinfoDiskPageBufferDescPageRequestWaitQueue = prometheus.NewDesc(
		prometheus.BuildFQName(namespace, ndbinfo, "diskpagebuffer_page_requests_wait_queue"),
		"Number of requests that had to wait for pages to become available in buffer.",
		[]string{"node_id", "block_instance"}, nil,
	)
	ndbinfoDiskPageBufferDescPageRequestWaitIO = prometheus.NewDesc(
		prometheus.BuildFQName(namespace, ndbinfo, "diskpagebuffer_page_requests_wait_io"),
		"Number of requests that had to be read from pages on disk (pages were unavailable in buffer).",
		[]string{"node_id", "block_instance"}, nil,
	)
)

// ScrapeNDBInfoDiskPageBuffer collects from `ndbinfo.diskpagebuffer`.
type ScrapeNDBInfoDiskPageBuffer config.EmptyConfig

// Name of the Scraper. Should be unique.
func (ScrapeNDBInfoDiskPageBuffer) Name() string {
	return ndbinfo + ".diskpagebuffer"
}

// Help describes the role of the Scraper.
func (ScrapeNDBInfoDiskPageBuffer) Help() string {
	return "Collect metrics from ndbinfo.diskpagebuffer"
}

// Version of MySQL from which scraper is available.
func (ScrapeNDBInfoDiskPageBuffer) Version() float64 {
	return 5.6
}

// Scrape collects data from database connection and sends it over channel as prometheus metric.
func (ScrapeNDBInfoDiskPageBuffer) Scrape(ctx context.Context, instance *instance, ch chan<- prometheus.Metric, logger *slog.Logger) (err error) {
	db := instance.getDB()
	rows, err := db.QueryContext(ctx, ndbinfoDiskPageBufferQuery)
	if err != nil {
		return fmt.Errorf("query NDB disk page buffers: %w", err)
	}
	defer func() {
		err = errors.Join(err, rows.Close())
	}()

	var (
		nodeID, blockInstance                                               string
		pagesWritten, pagesWrittenLCP, pagesRead, logWaits                  uint64
		pageRequestsDirectReturn, pageRequestsWaitQueue, pageRequestsWaitIO uint64
	)
	for rows.Next() {
		if err := rows.Scan(
			&nodeID, &blockInstance,
			&pagesWritten, &pagesWrittenLCP, &pagesRead, &logWaits,
			&pageRequestsDirectReturn, &pageRequestsWaitQueue, &pageRequestsWaitIO,
		); err != nil {
			return fmt.Errorf("scan NDB disk page buffers: %w", err)
		}
		ch <- prometheus.MustNewConstMetric(ndbinfoDiskPageBufferDescPagesWritten, prometheus.CounterValue, float64(pagesWritten),
			nodeID, blockInstance,
		)
		ch <- prometheus.MustNewConstMetric(ndbinfoDiskPageBufferDescPagesWrittenLCP, prometheus.CounterValue, float64(pagesWrittenLCP),
			nodeID, blockInstance,
		)
		ch <- prometheus.MustNewConstMetric(ndbinfoDiskPageBufferDescPagesRead, prometheus.CounterValue, float64(pagesRead),
			nodeID, blockInstance,
		)
		ch <- prometheus.MustNewConstMetric(ndbinfoDiskPageBufferDescLogWaits, prometheus.CounterValue, float64(logWaits),
			nodeID, blockInstance,
		)
		ch <- prometheus.MustNewConstMetric(ndbinfoDiskPageBufferDescPageRequestDirectReturn, prometheus.CounterValue, float64(pageRequestsDirectReturn),
			nodeID, blockInstance,
		)
		ch <- prometheus.MustNewConstMetric(ndbinfoDiskPageBufferDescPageRequestWaitQueue, prometheus.CounterValue, float64(pageRequestsWaitQueue),
			nodeID, blockInstance,
		)
		ch <- prometheus.MustNewConstMetric(ndbinfoDiskPageBufferDescPageRequestWaitIO, prometheus.CounterValue, float64(pageRequestsWaitIO),
			nodeID, blockInstance,
		)
	}
	return rows.Err()
}

// check interface
var _ Scraper = ScrapeNDBInfoDiskPageBuffer{}
