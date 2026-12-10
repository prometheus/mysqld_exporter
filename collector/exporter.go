// Copyright 2018 The Prometheus Authors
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
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/go-sql-driver/mysql"
	"github.com/prometheus/client_golang/prometheus"

	"github.com/prometheus/mysqld_exporter/auth"
	"github.com/prometheus/mysqld_exporter/config"
)

// Metric name parts.
const (
	// Subsystem(s).
	exporter = "exporter"
)

// SQL queries and parameters.
const (
	// System variable params formatting.
	// See: https://github.com/go-sql-driver/mysql#system-variables
	sessionSettingsParam = `log_slow_filter=%27tmp_table_on_disk,filesort_on_disk%27`
	timeoutParam         = `lock_wait_timeout=%d`
)

// metric definition
var (
	mysqlUp = prometheus.NewDesc(
		prometheus.BuildFQName(namespace, "", "up"),
		"Whether the MySQL server is up.",
		nil,
		nil,
	)
	mysqlScrapeCollectorSuccess = prometheus.NewDesc(
		prometheus.BuildFQName(namespace, exporter, "collector_success"),
		"mysqld_exporter: Whether a collector succeeded.",
		[]string{"collector"},
		nil,
	)
	mysqlScrapeDurationSeconds = prometheus.NewDesc(
		prometheus.BuildFQName(namespace, exporter, "collector_duration_seconds"),
		"Collector time duration.",
		[]string{"collector"}, nil,
	)
)

// Verify if Exporter implements prometheus.Collector
var _ prometheus.Collector = (*Exporter)(nil)

// targetDownCollector reports mysql_up as 0 without connecting to a database.
type targetDownCollector struct{}

// NewTargetDownCollector returns a collector that reports mysql_up 0 without
// dialing the target. It lets the exporter expose target health when a
// configured DSN cannot be formed.
func NewTargetDownCollector() prometheus.Collector {
	return targetDownCollector{}
}

// Describe implements prometheus.Collector.
func (targetDownCollector) Describe(ch chan<- *prometheus.Desc) {
	ch <- mysqlUp
}

// Collect implements prometheus.Collector.
func (targetDownCollector) Collect(ch chan<- prometheus.Metric) {
	ch <- prometheus.MustNewConstMetric(mysqlUp, prometheus.GaugeValue, 0)
}

// Exporter collects MySQL metrics. It implements prometheus.Collector.
type Exporter struct {
	ctx      context.Context
	logger   *slog.Logger
	dsn      string
	provider auth.Provider
	scrapers []Scraper
	instance *instance

	enableLockWaitTimeout bool
	lockWaitTimeout       int
	slowLogFilter         bool
	queryTimeout          time.Duration
	maxOpenConns          int
	maxIdleConns          int
	connMaxLifetime       time.Duration
}

type ExporterOpt func(*Exporter)

// SetAuthProvider selects authentication independently of the target DSN.
// A nil provider uses the MySQL driver's native authentication.
func SetAuthProvider(provider auth.Provider) ExporterOpt {
	return func(e *Exporter) {
		e.provider = provider
	}
}

func EnableLockWaitTimeout(b bool) ExporterOpt {
	return func(e *Exporter) {
		e.enableLockWaitTimeout = b
	}
}

// SetLockWaitTimeout sets the lock_wait_timeout session variable in seconds.
func SetLockWaitTimeout(timeout int) ExporterOpt {
	return func(e *Exporter) {
		e.lockWaitTimeout = timeout
	}
}

func SetSlowLogFilter(b bool) ExporterOpt {
	return func(e *Exporter) {
		e.slowLogFilter = b
	}
}

// SetQueryTimeout sets a per-scraper query timeout. Zero disables the timeout
// and falls back to the parent (request) context.
func SetQueryTimeout(timeout time.Duration) ExporterOpt {
	return func(e *Exporter) {
		e.queryTimeout = timeout
	}
}

// SetMaxOpenConns sets the maximum number of open connections to the
// database used for each scrape.
func SetMaxOpenConns(n int) ExporterOpt {
	return func(e *Exporter) {
		e.maxOpenConns = n
	}
}

// SetMaxIdleConns sets the maximum number of idle connections retained during
// each scrape. Zero disables idle connections.
func SetMaxIdleConns(n int) ExporterOpt {
	return func(e *Exporter) {
		e.maxIdleConns = n
	}
}

// SetConnMaxLifetime sets how long a connection may be reused during each scrape.
// Zero disables the lifetime limit.
func SetConnMaxLifetime(lifetime time.Duration) ExporterOpt {
	return func(e *Exporter) {
		e.connMaxLifetime = lifetime
	}
}

// withQueryTimeoutContext derives a context bounded by the configured query timeout.
// When the timeout is disabled (0), it returns the parent context and a no-op
// cancel so callers can unconditionally `defer cancel()`.
func (e *Exporter) withQueryTimeoutContext(ctx context.Context) (context.Context, context.CancelFunc) {
	if e.queryTimeout > 0 {
		return context.WithTimeout(ctx, e.queryTimeout)
	}
	return ctx, func() {}
}

// New returns a new MySQL exporter for the provided DSN.
func New(ctx context.Context, dsn string, scrapers []Scraper, logger *slog.Logger, opts ...ExporterOpt) *Exporter {
	e := &Exporter{
		ctx:             ctx,
		logger:          logger,
		scrapers:        scrapers,
		maxOpenConns:    config.DefaultExporterMaxOpenConns,
		maxIdleConns:    config.DefaultExporterMaxIdleConns,
		connMaxLifetime: config.DefaultExporterConnMaxLifetime,
	}

	for _, opt := range opts {
		opt(e)
	}

	// Setup extra params for the DSN
	dsnParams := []string{}

	// Only set lock_wait_timeout if it is enabled
	if e.enableLockWaitTimeout {
		dsnParams = append(dsnParams, fmt.Sprintf(timeoutParam, e.lockWaitTimeout))
	}

	if e.slowLogFilter {
		dsnParams = append(dsnParams, sessionSettingsParam)
	}

	if strings.Contains(dsn, "?") {
		dsn = dsn + "&"
	} else {
		dsn = dsn + "?"
	}
	dsn += strings.Join(dsnParams, "&")

	e.dsn = dsn

	return e
}

// Describe implements prometheus.Collector.
func (e *Exporter) Describe(ch chan<- *prometheus.Desc) {
	ch <- mysqlUp
	ch <- mysqlScrapeDurationSeconds
	ch <- mysqlScrapeCollectorSuccess
}

// Collect implements prometheus.Collector.
func (e *Exporter) Collect(ch chan<- prometheus.Metric) {
	up := e.scrape(e.ctx, ch)
	ch <- prometheus.MustNewConstMetric(mysqlUp, prometheus.GaugeValue, up)
}

// scrape collects metrics from the target, returns an up metric value.
func (e *Exporter) scrape(ctx context.Context, ch chan<- prometheus.Metric) float64 {
	var err error
	scrapeTime := time.Now()
	versionCtx, versionCancel := e.withQueryTimeoutContext(ctx)
	instance, err := newInstance(versionCtx, e.dsn, e.maxOpenConns, e.maxIdleConns, e.connMaxLifetime, e.provider)
	versionCancel()
	if err != nil {
		e.logger.Error("Error opening connection to database", "err", err)
		return 0.0
	}
	defer instance.Close()
	e.instance = instance

	pingCtx, pingCancel := e.withQueryTimeoutContext(ctx)
	defer pingCancel()
	if err := instance.Ping(pingCtx); err != nil {
		e.logger.Error("Error pinging mysqld", "err", err)
		return 0.0
	}

	ch <- prometheus.MustNewConstMetric(mysqlScrapeDurationSeconds, prometheus.GaugeValue, time.Since(scrapeTime).Seconds(), "connection")

	version := instance.versionMajorMinor

	var wg sync.WaitGroup
	defer wg.Wait()
	for _, scraper := range e.scrapers {
		if version < scraper.Version() {
			continue
		}

		wg.Go(func() {
			label := "collect." + scraper.Name()
			scrapeTime := time.Now()
			collectorSuccess := 1.0
			scrapeCtx, cancel := e.withQueryTimeoutContext(ctx)
			defer cancel()
			if err := scraper.Scrape(scrapeCtx, instance, ch, e.logger.With("scraper", scraper.Name())); err != nil {
				e.logger.Error("Error from scraper", "scraper", scraper.Name(), "target", e.getTargetFromDsn(), "err", err)
				collectorSuccess = 0.0
			}
			ch <- prometheus.MustNewConstMetric(mysqlScrapeCollectorSuccess, prometheus.GaugeValue, collectorSuccess, label)
			ch <- prometheus.MustNewConstMetric(mysqlScrapeDurationSeconds, prometheus.GaugeValue, time.Since(scrapeTime).Seconds(), label)
		})
	}
	return 1.0
}

func (e *Exporter) getTargetFromDsn() string {
	// Get target from DSN.
	dsnConfig, err := mysql.ParseDSN(e.dsn)
	if err != nil {
		e.logger.Error("Error parsing DSN", "err", err)
		return ""
	}
	return dsnConfig.Addr
}
