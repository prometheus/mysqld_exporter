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

// Scrape `ndbinfo.transporters` and `ndbinfo.transporter_details`.

package collector

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/blang/semver/v4"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/mysqld_exporter/config"
)

const ndbinfoTransportersQueryRegular = `
	SELECT
		node_id,
		remote_node_id,
		status,
		IFNULL(remote_address, '-') AS remote_address,
		bytes_sent,
		bytes_received,
		connect_count,
		overloaded,
		overload_count,
		slowdown,
		slowdown_count
	FROM ndbinfo.transporters;
`

const ndbinfoTransportersQueryDetails = `
	SELECT
		node_id,
		block_instance,
		trp_id,
		remote_node_id,
		status,
		IFNULL(remote_address, '-') AS remote_address,
		bytes_sent,
		bytes_received,
		connect_count,
		overloaded,
		overload_count,
		slowdown,
		slowdown_count,
		encrypted,
		sendbuffer_used_bytes,
		sendbuffer_max_used_bytes,
		sendbuffer_alloc_bytes,
		sendbuffer_max_alloc_bytes,
		type
	FROM ndbinfo.transporter_details;
`

// Metric descriptors.
var (
	ndbinfoTransportersDescStatus = prometheus.NewDesc(
		prometheus.BuildFQName(namespace, ndbinfo, "transporters_status"),
		"Current status of connection. Values are; 0=CONNECTED 1=CONNECTING 2=DISCONNECTED 3=DISCONNECTING",
		[]string{"node_id", "remote_node_id", "remote_address", "trp_id", "block_instance", "type"}, nil,
	)
	ndbinfoTransportersDescBytesSent = prometheus.NewDesc(
		prometheus.BuildFQName(namespace, ndbinfo, "transporters_bytes_sent"),
		"Number of bytes sent using this connection.",
		[]string{"node_id", "remote_node_id", "remote_address", "trp_id", "block_instance", "type"}, nil,
	)
	ndbinfoTransportersDescBytesReceived = prometheus.NewDesc(
		prometheus.BuildFQName(namespace, ndbinfo, "transporters_bytes_received"),
		"Number of bytes received using this connection.",
		[]string{"node_id", "remote_node_id", "remote_address", "trp_id", "block_instance", "type"}, nil,
	)
	ndbinfoTransportersDescConnectCount = prometheus.NewDesc(
		prometheus.BuildFQName(namespace, ndbinfo, "transporters_connect_count"),
		"Number of times connection established on this transporter",
		[]string{"node_id", "remote_node_id", "remote_address", "trp_id", "block_instance", "type"}, nil,
	)
	ndbinfoTransportersDescOverloaded = prometheus.NewDesc(
		prometheus.BuildFQName(namespace, ndbinfo, "transporters_overloaded"),
		"1 if this transporter is currently overloaded, otherwise 0.",
		[]string{"node_id", "remote_node_id", "remote_address", "trp_id", "block_instance", "type"}, nil,
	)
	ndbinfoTransportersDescOverloadCount = prometheus.NewDesc(
		prometheus.BuildFQName(namespace, ndbinfo, "transporters_overload_count"),
		"Number of times this transporter has entered overload state since connecting",
		[]string{"node_id", "remote_node_id", "remote_address", "trp_id", "block_instance", "type"}, nil,
	)
	ndbinfoTransportersDescSlowdown = prometheus.NewDesc(
		prometheus.BuildFQName(namespace, ndbinfo, "transporters_slowdown"),
		"1 if this transporter is in slowdown state, otherwise 0.",
		[]string{"node_id", "remote_node_id", "remote_address", "trp_id", "block_instance", "type"}, nil,
	)
	ndbinfoTransportersDescSlowdownCount = prometheus.NewDesc(
		prometheus.BuildFQName(namespace, ndbinfo, "transporters_slowdown_count"),
		"Number of times this transporter has entered slowdown state since connecting",
		[]string{"node_id", "remote_node_id", "remote_address", "trp_id", "block_instance", "type"}, nil,
	)
	ndbinfoTransportersDescEncrypted = prometheus.NewDesc(
		prometheus.BuildFQName(namespace, ndbinfo, "transporters_encrypted"),
		"If this transporter is connected using TLS, this column is 1, otherwise it is 0.",
		[]string{"node_id", "remote_node_id", "remote_address", "trp_id", "block_instance", "type"}, nil,
	)
	ndbinfoTransportersDescSendbufferUsedBytes = prometheus.NewDesc(
		prometheus.BuildFQName(namespace, ndbinfo, "transporters_sendbuffer_used_bytes"),
		"The amount, in bytes, of signal data currently awaiting send by this transporter.",
		[]string{"node_id", "remote_node_id", "remote_address", "trp_id", "block_instance", "type"}, nil,
	)
	ndbinfoTransportersDescSendbufferUsedBytesMax = prometheus.NewDesc(
		prometheus.BuildFQName(namespace, ndbinfo, "transporters_sendbuffer_used_bytes_max"),
		"The maximum amount, in bytes, of signal data awaiting send at any one time by this transporter.",
		[]string{"node_id", "remote_node_id", "remote_address", "trp_id", "block_instance", "type"}, nil,
	)
	ndbinfoTransportersDescSendbufferAllocBytes = prometheus.NewDesc(
		prometheus.BuildFQName(namespace, ndbinfo, "transporters_sendbuffer_alloc_bytes"),
		"Amount of send buffer, in bytes, currently allocated for signal data storage for this transporter.",
		[]string{"node_id", "remote_node_id", "remote_address", "trp_id", "block_instance", "type"}, nil,
	)
	ndbinfoTransportersDescSendbufferAllocBytesMax = prometheus.NewDesc(
		prometheus.BuildFQName(namespace, ndbinfo, "transporters_sendbuffer_alloc_bytes_max"),
		"Maxmimum amount of send buffer, in bytes, allocated for signal data storage at any one time for this transporter.",
		[]string{"node_id", "remote_node_id", "remote_address", "trp_id", "block_instance", "type"}, nil,
	)
)

// ScrapeNDBInfoTransporters collects from `ndbinfo.transporters` and `ndbinfo.transporter_details`.
type ScrapeNDBInfoTransporters config.EmptyConfig

// Name of the Scraper. Should be unique.
func (ScrapeNDBInfoTransporters) Name() string {
	return ndbinfo + ".transporters"
}

// Help describes the role of the Scraper.
func (ScrapeNDBInfoTransporters) Help() string {
	return "Collect metrics from ndbinfo.transporters and ndbinfo.transporter_details"
}

// Version of MySQL from which scraper is available.
func (ScrapeNDBInfoTransporters) Version() float64 {
	return 5.6
}

func ndbinfoTransportersStatusToNumber(status string) float64 {
	switch status {
	case "CONNECTED":
		return 0
	case "CONNECTING":
		return 1
	case "DISCONNECTED":
		return 2
	case "DISCONNECTING":
		return 3
	default:
		return -1
	}
}

// Scrape collects data from database connection and sends it over channel as prometheus metric.
func (s ScrapeNDBInfoTransporters) Scrape(ctx context.Context, instance *instance, ch chan<- prometheus.Metric, logger *slog.Logger) error {
	if instance.version.GTE(semver.MustParse("8.0.0")) {
		return s.ScrapeDetails(ctx, instance, ch, logger)
	} else {
		return s.ScrapeDefault(ctx, instance, ch, logger)
	}
}

func (ScrapeNDBInfoTransporters) ScrapeDefault(ctx context.Context, instance *instance, ch chan<- prometheus.Metric, logger *slog.Logger) (err error) {
	db := instance.getDB()
	rows, err := db.QueryContext(ctx, ndbinfoTransportersQueryRegular)
	if err != nil {
		return fmt.Errorf("query NDB transporters: %w", err)
	}
	defer func() {
		err = errors.Join(err, rows.Close())
	}()

	var (
		nodeID, remoteNodeID, status, remoteAddress        string
		bytesSent, bytesReceived, connectCount             uint64
		overloaded, overloadCount, slowdown, slowdownCount uint64
	)
	for rows.Next() {
		if err := rows.Scan(
			&nodeID, &remoteNodeID, &status, &remoteAddress,
			&bytesSent, &bytesReceived, &connectCount,
			&overloaded, &overloadCount, &slowdown, &slowdownCount,
		); err != nil {
			return fmt.Errorf("scan NDB transporters: %w", err)
		}
		ch <- prometheus.MustNewConstMetric(
			ndbinfoTransportersDescStatus, prometheus.GaugeValue, ndbinfoTransportersStatusToNumber(status),
			nodeID, remoteNodeID, remoteAddress, "", "", "",
		)
		ch <- prometheus.MustNewConstMetric(
			ndbinfoTransportersDescBytesSent, prometheus.CounterValue, float64(bytesSent),
			nodeID, remoteNodeID, remoteAddress, "", "", "",
		)
		ch <- prometheus.MustNewConstMetric(
			ndbinfoTransportersDescBytesReceived, prometheus.CounterValue, float64(bytesReceived),
			nodeID, remoteNodeID, remoteAddress, "", "", "",
		)
		ch <- prometheus.MustNewConstMetric(
			ndbinfoTransportersDescConnectCount, prometheus.CounterValue, float64(connectCount),
			nodeID, remoteNodeID, remoteAddress, "", "", "",
		)
		ch <- prometheus.MustNewConstMetric(
			ndbinfoTransportersDescOverloaded, prometheus.GaugeValue, float64(overloaded),
			nodeID, remoteNodeID, remoteAddress, "", "", "",
		)
		ch <- prometheus.MustNewConstMetric(
			ndbinfoTransportersDescOverloadCount, prometheus.CounterValue, float64(overloadCount),
			nodeID, remoteNodeID, remoteAddress, "", "", "",
		)
		ch <- prometheus.MustNewConstMetric(
			ndbinfoTransportersDescSlowdown, prometheus.GaugeValue, float64(slowdown),
			nodeID, remoteNodeID, remoteAddress, "", "", "",
		)
		ch <- prometheus.MustNewConstMetric(
			ndbinfoTransportersDescSlowdownCount, prometheus.CounterValue, float64(slowdownCount),
			nodeID, remoteNodeID, remoteAddress, "", "", "",
		)
	}
	return rows.Err()
}

func (ScrapeNDBInfoTransporters) ScrapeDetails(ctx context.Context, instance *instance, ch chan<- prometheus.Metric, logger *slog.Logger) (err error) {
	db := instance.getDB()
	rows, err := db.QueryContext(ctx, ndbinfoTransportersQueryDetails)
	if err != nil {
		return fmt.Errorf("query NDB transporter details: %w", err)
	}
	defer func() {
		err = errors.Join(err, rows.Close())
	}()

	var (
		nodeID, blockInstance, trpID, remoteNodeID, status, remoteAddress string
		bytesSent, bytesReceived, connectCount                            uint64
		overloaded, overloadCount, slowdown, slowdownCount, encrypted     uint64
		sendbufferUsedBytes, sendbufferUsedBytesMax                       uint64
		sendbufferAllocBytes, sendbufferAllocBytesMax                     uint64
		trpType                                                           string
	)
	for rows.Next() {
		if err := rows.Scan(
			&nodeID, &blockInstance, &trpID, &remoteNodeID, &status, &remoteAddress,
			&bytesSent, &bytesReceived, &connectCount,
			&overloaded, &overloadCount, &slowdown, &slowdownCount, &encrypted,
			&sendbufferUsedBytes, &sendbufferUsedBytesMax,
			&sendbufferAllocBytes, &sendbufferAllocBytesMax,
			&trpType,
		); err != nil {
			return fmt.Errorf("scan NDB transporter details: %w", err)
		}
		ch <- prometheus.MustNewConstMetric(
			ndbinfoTransportersDescStatus, prometheus.GaugeValue, ndbinfoTransportersStatusToNumber(status),
			nodeID, remoteNodeID, remoteAddress, trpID, blockInstance, trpType,
		)
		ch <- prometheus.MustNewConstMetric(
			ndbinfoTransportersDescBytesSent, prometheus.CounterValue, float64(bytesSent),
			nodeID, remoteNodeID, remoteAddress, trpID, blockInstance, trpType,
		)
		ch <- prometheus.MustNewConstMetric(
			ndbinfoTransportersDescBytesReceived, prometheus.CounterValue, float64(bytesReceived),
			nodeID, remoteNodeID, remoteAddress, trpID, blockInstance, trpType,
		)
		ch <- prometheus.MustNewConstMetric(
			ndbinfoTransportersDescConnectCount, prometheus.CounterValue, float64(connectCount),
			nodeID, remoteNodeID, remoteAddress, trpID, blockInstance, trpType,
		)
		ch <- prometheus.MustNewConstMetric(
			ndbinfoTransportersDescOverloaded, prometheus.GaugeValue, float64(overloaded),
			nodeID, remoteNodeID, remoteAddress, trpID, blockInstance, trpType,
		)
		ch <- prometheus.MustNewConstMetric(
			ndbinfoTransportersDescOverloadCount, prometheus.CounterValue, float64(overloadCount),
			nodeID, remoteNodeID, remoteAddress, trpID, blockInstance, trpType,
		)
		ch <- prometheus.MustNewConstMetric(
			ndbinfoTransportersDescSlowdown, prometheus.GaugeValue, float64(slowdown),
			nodeID, remoteNodeID, remoteAddress, trpID, blockInstance, trpType,
		)
		ch <- prometheus.MustNewConstMetric(
			ndbinfoTransportersDescSlowdownCount, prometheus.CounterValue, float64(slowdownCount),
			nodeID, remoteNodeID, remoteAddress, trpID, blockInstance, trpType,
		)
		ch <- prometheus.MustNewConstMetric(
			ndbinfoTransportersDescEncrypted, prometheus.GaugeValue, float64(encrypted),
			nodeID, remoteNodeID, remoteAddress, trpID, blockInstance, trpType,
		)
		ch <- prometheus.MustNewConstMetric(
			ndbinfoTransportersDescSendbufferUsedBytes, prometheus.GaugeValue, float64(sendbufferUsedBytes),
			nodeID, remoteNodeID, remoteAddress, trpID, blockInstance, trpType,
		)
		ch <- prometheus.MustNewConstMetric(
			ndbinfoTransportersDescSendbufferUsedBytesMax, prometheus.GaugeValue, float64(sendbufferUsedBytesMax),
			nodeID, remoteNodeID, remoteAddress, trpID, blockInstance, trpType,
		)
		ch <- prometheus.MustNewConstMetric(
			ndbinfoTransportersDescSendbufferAllocBytes, prometheus.GaugeValue, float64(sendbufferAllocBytes),
			nodeID, remoteNodeID, remoteAddress, trpID, blockInstance, trpType,
		)
		ch <- prometheus.MustNewConstMetric(
			ndbinfoTransportersDescSendbufferAllocBytesMax, prometheus.GaugeValue, float64(sendbufferAllocBytesMax),
			nodeID, remoteNodeID, remoteAddress, trpID, blockInstance, trpType,
		)
	}
	return rows.Err()
}

// check interface
var _ Scraper = ScrapeNDBInfoTransporters{}
