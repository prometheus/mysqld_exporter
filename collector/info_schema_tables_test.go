// Copyright 2026 The Prometheus Authors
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
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/common/promslog"
)

func TestScrapeTableSchemaRowError(t *testing.T) {
	tableColumns := []string{
		"TABLE_SCHEMA", "TABLE_NAME", "TABLE_TYPE", "ENGINE", "VERSION", "ROW_FORMAT",
		"TABLE_ROWS", "DATA_LENGTH", "INDEX_LENGTH", "DATA_FREE", "CREATE_OPTIONS",
	}

	t.Run("database list", func(t *testing.T) {
		db, mock, err := sqlmock.New()
		if err != nil {
			t.Fatalf("error opening a stub database connection: %s", err)
		}
		defer db.Close()
		inst := &instance{db: db}

		rows := sqlmock.NewRows([]string{"SCHEMA_NAME"}).
			AddRow("db1").
			RowError(0, errors.New("connection lost"))
		mock.ExpectQuery(sanitizeQuery(dbListQuery)).WillReturnRows(rows)

		ch := make(chan prometheus.Metric, 10)
		err = (ScrapeTableSchema{Databases: "*"}).Scrape(context.Background(), inst, ch, promslog.NewNopLogger())
		if err == nil {
			t.Fatal("expected the row iteration error to be returned")
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("there were unfulfilled exceptions: %s", err)
		}
	})

	t.Run("tables", func(t *testing.T) {
		db, mock, err := sqlmock.New()
		if err != nil {
			t.Fatalf("error opening a stub database connection: %s", err)
		}
		defer db.Close()
		inst := &instance{db: db}

		rows := sqlmock.NewRows(tableColumns).
			AddRow("db1", "t1", "BASE TABLE", "InnoDB", 10, "Dynamic", 1, 16384, 0, 0, "").
			AddRow("db1", "t2", "BASE TABLE", "InnoDB", 10, "Dynamic", 1, 16384, 0, 0, "").
			RowError(1, errors.New("connection lost"))
		mock.ExpectQuery(sanitizeQuery(tableSchemaQuery)).WithArgs("db1").WillReturnRows(rows)

		ch := make(chan prometheus.Metric, 10)
		err = (ScrapeTableSchema{Databases: "db1"}).Scrape(context.Background(), inst, ch, promslog.NewNopLogger())
		if err == nil {
			t.Fatal("expected the row iteration error to be returned")
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("there were unfulfilled exceptions: %s", err)
		}
	})
}
