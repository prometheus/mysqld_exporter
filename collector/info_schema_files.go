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

// Scrape `information_schema.files`.

package collector

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"strings"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/mysqld_exporter/config"
)

const infoSchemaFilesQuery = `
	SELECT
		FILE_ID,
		IFNULL(FILE_NAME, '') AS FILE_NAME,
		FILE_TYPE,
		IFNULL(TABLESPACE_NAME, '') AS TABLESPACE_NAME,
		IFNULL(LOGFILE_GROUP_NAME, '') AS LOGFILE_GROUP_NAME,
		ENGINE,
		FREE_EXTENTS,
		TOTAL_EXTENTS,
		EXTENT_SIZE,
		INITIAL_SIZE,
		MAXIMUM_SIZE,
		AUTOEXTEND_SIZE,
		VERSION,
		ROW_FORMAT,
		DATA_FREE,
		STATUS,
		EXTRA
	FROM INFORMATION_SCHEMA.FILES;
`

// Metric descriptors.
var (
	infoSchemaFilesExtentsFreeDesc = prometheus.NewDesc(
		prometheus.BuildFQName(namespace, informationSchema, "files_extents_free"),
		"The number of fully free extents in the current data file.",
		[]string{"file_id", "file_name", "file_type", "tablespace", "logfile_group", "engine", "node_id"}, nil,
	)
	infoSchemaFilesExtentsTotalDesc = prometheus.NewDesc(
		prometheus.BuildFQName(namespace, informationSchema, "files_extents_total"),
		"The number of full extents used in the current data file.",
		[]string{"file_id", "file_name", "file_type", "tablespace", "logfile_group", "engine", "node_id"}, nil,
	)
	infoSchemaFilesExtentSizeDesc = prometheus.NewDesc(
		prometheus.BuildFQName(namespace, informationSchema, "files_extent_size"),
		"The size of an extent for the file in bytes.",
		[]string{"file_id", "file_name", "file_type", "tablespace", "logfile_group", "engine", "node_id"}, nil,
	)
	infoSchemaFilesInitialSizeDesc = prometheus.NewDesc(
		prometheus.BuildFQName(namespace, informationSchema, "files_initial_size"),
		"The initial size of the file in bytes.",
		[]string{"file_id", "file_name", "file_type", "tablespace", "logfile_group", "engine", "node_id"}, nil,
	)
	infoSchemaFilesMaximumSizeDesc = prometheus.NewDesc(
		prometheus.BuildFQName(namespace, informationSchema, "files_maximum_size"),
		"The maximum number of bytes permitted in the file.",
		[]string{"file_id", "file_name", "file_type", "tablespace", "logfile_group", "engine", "node_id"}, nil,
	)
	infoSchemaFilesAutoextendSizeDesc = prometheus.NewDesc(
		prometheus.BuildFQName(namespace, informationSchema, "files_autoextend_size"),
		"The auto-extend size of the tablespace.",
		[]string{"file_id", "file_name", "file_type", "tablespace", "logfile_group", "engine", "node_id"}, nil,
	)
	infoSchemaFilesVersionDesc = prometheus.NewDesc(
		prometheus.BuildFQName(namespace, informationSchema, "files_version"),
		"The version number of the file.",
		[]string{"file_id", "file_name", "file_type", "tablespace", "logfile_group", "engine", "node_id"}, nil,
	)
	infoSchemaFilesRowFormatDesc = prometheus.NewDesc(
		prometheus.BuildFQName(namespace, informationSchema, "files_row_format"),
		"Physical row storage format used within the tablespace file. Values are; 1=FIXED 2=DYNAMIC",
		[]string{"file_id", "file_name", "file_type", "tablespace", "logfile_group", "engine", "node_id"}, nil,
	)
	infoSchemaFilesDataFreeDesc = prometheus.NewDesc(
		prometheus.BuildFQName(namespace, informationSchema, "files_data_free"),
		"The total amount of free space (in bytes) for the entire tablespace.",
		[]string{"file_id", "file_name", "file_type", "tablespace", "logfile_group", "engine", "node_id"}, nil,
	)
	infoSchemaFilesStatusDesc = prometheus.NewDesc(
		prometheus.BuildFQName(namespace, informationSchema, "files_status"),
		"Operational state of the tablespace file. Values are; 1=NORMAL 2=IMPORTING",
		[]string{"file_id", "file_name", "file_type", "tablespace", "logfile_group", "engine", "node_id"}, nil,
	)
	infoSchemaFilesUndoBufferSizeDesc = prometheus.NewDesc(
		prometheus.BuildFQName(namespace, informationSchema, "files_undo_buffer_size"),
		"The size of undo buffer for the log file group in bytes.",
		[]string{"file_id", "file_name", "file_type", "tablespace", "logfile_group", "engine", "node_id"}, nil,
	)
)

// ScrapeFiles collects from `information_schema.files`.
type ScrapeFiles config.EmptyConfig

// Name of the Scraper. Should be unique.
func (ScrapeFiles) Name() string {
	return informationSchema + ".files"
}

// Help describes the role of the Scraper.
func (ScrapeFiles) Help() string {
	return "Collect metrics from information_schema.files for InnoDB and NDB cluster data files"
}

// Version of MySQL from which scraper is available.
func (ScrapeFiles) Version() float64 {
	return 5.1
}

func infoSchemaFilesRowFormatToNumber(rowFormat string) float64 {
	// For NDB cluster, ROW_FORMAT is not NULL and can be FIXED or DYNAMIC
	switch rowFormat {
	case "FIXED":
		return 1
	case "DYNAMIC":
		return 2
	default:
		return -1
	}
}

func infoSchemaFilesStatusToNumber(status string) float64 {
	// For InnoDB, STATUS is not NULL and can be NORMAL or IMPORTING
	switch status {
	case "NORMAL":
		return 1
	case "IMPORTING":
		return 2
	default:
		return -1
	}
}

// Scrape collects data from database connection and sends it over channel as prometheus metric.
func (ScrapeFiles) Scrape(ctx context.Context, instance *instance, ch chan<- prometheus.Metric, logger *slog.Logger) (err error) {
	db := instance.getDB()
	rows, err := db.QueryContext(ctx, infoSchemaFilesQuery)
	if err != nil {
		return fmt.Errorf("query files: %w", err)
	}
	defer func() {
		err = errors.Join(err, rows.Close())
	}()

	var (
		fileID, fileName, fileType                         string
		tablespaceName, logfileGroupName, engine           string
		freeExtents, totalExtents, extentSize, initialSize *uint64
		maximumSize, autoextendSize, version               *uint64
		rowFormat                                          *string
		dataFree                                           *uint64
		status, extra                                      *string
	)
	for rows.Next() {
		var nodeID string
		if err := rows.Scan(&fileID,
			&fileName, &fileType, &tablespaceName, &logfileGroupName, &engine,
			&freeExtents, &totalExtents, &extentSize, &initialSize,
			&maximumSize, &autoextendSize, &version,
			&rowFormat,
			&dataFree,
			&status, &extra,
		); err != nil {
			return fmt.Errorf("scan files: %w", err)
		}
		// First we parse the "extra" column to see if we can find the nodeID inside it.
		if extra != nil {
			extra := strings.TrimSpace(*extra)
			if extra != "" {
				var undoBufferSize int64 = -1
				for entry := range strings.SplitSeq(extra, ";") {
					kv := strings.SplitN(entry, "=", 2)
					if len(kv) != 2 {
						logger.Warn("Failed to parse extra entry in information_schema.files", "entry", entry, "file_id", fileID, "file_name", fileName)
						continue
					}
					key, valueStr := kv[0], kv[1]
					switch key {
					case "CLUSTER_NODE":
						_, err := strconv.ParseInt(valueStr, 10, 64)
						if err != nil {
							logger.Warn("Failed to parse CLUSTER_NODE in information_schema.files", "err", err, "value", valueStr, "file_id", fileID, "file_name", fileName)
						} else {
							nodeID = valueStr
						}
					case "UNDO_BUFFER_SIZE":
						value, err := strconv.ParseInt(valueStr, 10, 64)
						if err != nil {
							logger.Warn("Failed to parse UNDO_BUFFER_SIZE in information_schema.files", "err", err, "value", valueStr, "file_id", fileID, "file_name", fileName)
						} else {
							undoBufferSize = value
						}
					default:
						logger.Warn("Unknown extra entry in information_schema.files", "key", key, "file_id", fileID, "file_name", fileName)
					}
				}
				if undoBufferSize != -1 {
					ch <- prometheus.MustNewConstMetric(
						infoSchemaFilesUndoBufferSizeDesc, prometheus.GaugeValue, float64(undoBufferSize),
						fileID, fileName, fileType, tablespaceName, logfileGroupName, engine, nodeID,
					)
				}
			}
		}
		if freeExtents != nil {
			ch <- prometheus.MustNewConstMetric(
				infoSchemaFilesExtentsFreeDesc, prometheus.GaugeValue, float64(*freeExtents),
				fileID, fileName, fileType, tablespaceName, logfileGroupName, engine, nodeID,
			)
		}
		if totalExtents != nil {
			ch <- prometheus.MustNewConstMetric(
				infoSchemaFilesExtentsTotalDesc, prometheus.GaugeValue, float64(*totalExtents),
				fileID, fileName, fileType, tablespaceName, logfileGroupName, engine, nodeID,
			)
		}
		if extentSize != nil {
			ch <- prometheus.MustNewConstMetric(
				infoSchemaFilesExtentSizeDesc, prometheus.GaugeValue, float64(*extentSize),
				fileID, fileName, fileType, tablespaceName, logfileGroupName, engine, nodeID,
			)
		}
		if initialSize != nil {
			ch <- prometheus.MustNewConstMetric(
				infoSchemaFilesInitialSizeDesc, prometheus.GaugeValue, float64(*initialSize),
				fileID, fileName, fileType, tablespaceName, logfileGroupName, engine, nodeID,
			)
		}
		if maximumSize != nil {
			ch <- prometheus.MustNewConstMetric(
				infoSchemaFilesMaximumSizeDesc, prometheus.GaugeValue, float64(*maximumSize),
				fileID, fileName, fileType, tablespaceName, logfileGroupName, engine, nodeID,
			)
		}
		if autoextendSize != nil {
			ch <- prometheus.MustNewConstMetric(
				infoSchemaFilesAutoextendSizeDesc, prometheus.GaugeValue, float64(*autoextendSize),
				fileID, fileName, fileType, tablespaceName, logfileGroupName, engine, nodeID,
			)
		}
		if version != nil {
			ch <- prometheus.MustNewConstMetric(
				infoSchemaFilesVersionDesc, prometheus.GaugeValue, float64(*version),
				fileID, fileName, fileType, tablespaceName, logfileGroupName, engine, nodeID,
			)
		}
		if rowFormat != nil {
			trimmed := strings.TrimSpace(*rowFormat)
			if trimmed != "" {
				ch <- prometheus.MustNewConstMetric(
					infoSchemaFilesRowFormatDesc, prometheus.GaugeValue, infoSchemaFilesRowFormatToNumber(trimmed),
					fileID, fileName, fileType, tablespaceName, logfileGroupName, engine, nodeID,
				)
			}
		}
		if dataFree != nil {
			ch <- prometheus.MustNewConstMetric(
				infoSchemaFilesDataFreeDesc, prometheus.GaugeValue, float64(*dataFree),
				fileID, fileName, fileType, tablespaceName, logfileGroupName, engine, nodeID,
			)
		}
		if status != nil {
			trimmed := strings.TrimSpace(*status)
			if trimmed != "" {
				ch <- prometheus.MustNewConstMetric(
					infoSchemaFilesStatusDesc, prometheus.GaugeValue, infoSchemaFilesStatusToNumber(trimmed),
					fileID, fileName, fileType, tablespaceName, logfileGroupName, engine, nodeID,
				)
			}
		}
	}
	return rows.Err()
}

// check interface
var _ Scraper = ScrapeFiles{}
