---
title: Collector Notes
nav_title: Collectors
sort_rank: 8
---
# Collector Notes

This page has details for collectors that need more explanation than the [collector table](configuration.md#collectors).

## heartbeat

With `--collect.heartbeat` enabled, the exporter reads replication delay measured by a heartbeat mechanism. [pt-heartbeat](https://www.percona.com/doc/percona-toolkit/2.2/pt-heartbeat.html) is the reference heartbeat implementation supported. Use `--collect.heartbeat.database`, `--collect.heartbeat.table`, and `--collect.heartbeat.utc` to match your heartbeat setup.

## InnoDB transactions

Enable `--collect.info_schema.innodb_trx` to collect from `information_schema.innodb_trx`. The collector supports MySQL 5.6 and later, Percona Server for MySQL 5.6 and later, and MariaDB 10.3 and later. It needs the `PROCESS` privilege, which is part of the [required grants](database-permissions.md). The `5.5` in the collector table reflects when `INNODB_TRX` became available in MySQL 5.5. The minimum MySQL version the exporter supports is 5.6.

See the [MySQL](https://dev.mysql.com/doc/refman/8.4/en/information-schema-innodb-trx-table.html) and [MariaDB](https://mariadb.com/docs/server/reference/system-tables/information-schema/information-schema-tables/information-schema-innodb-tables/information-schema-innodb_trx-table) table documentation.

| Metric | Type | Description |
|--------|------|-------------|
| `mysql_info_schema_innodb_trx_transactions` | Gauge | Number of active transactions in each state. |
| `mysql_info_schema_innodb_trx_oldest_transaction_age_seconds` | Gauge | Age in seconds of the oldest active transaction in each state. |

Both metrics have a `state` label with the values the database reports: `RUNNING`, `LOCK WAIT`, `ROLLING BACK`, or `COMMITTING`. Only states present in the table are emitted. An empty table produces no transaction metrics. The collector includes transactions of all ages. Choose alert thresholds in PromQL, for example:

```promql
max by (instance) (mysql_info_schema_innodb_trx_oldest_transaction_age_seconds) > 300
```

## Schema size

Enable `--collect.info_schema.schema_size` to collect the size of each schema (database) from `information_schema.tables`. The collector supports MySQL 5.6 and later, Percona Server for MySQL 5.6 and later, and MariaDB 10.3 and later. See the [MySQL](https://dev.mysql.com/doc/refman/8.4/en/information-schema-tables-table.html) and [MariaDB](https://mariadb.com/docs/server/reference/system-tables/information-schema/information-schema-tables/information-schema-tables-table) table documentation.

Unlike `--collect.info_schema.tables`, which exposes series for every table, this collector exposes one series per schema. Its cardinality does not grow with the number of tables. It needs no privileges beyond the [required grants](database-permissions.md). Schemas without tables, or whose tables the exporter user cannot see, are not reported.

| Metric | Type | Description |
|--------|------|-------------|
| `mysql_info_schema_schema_size_bytes` | Gauge | Sum of data and index lengths of the tables in each schema. |

The metric has a `schema` label. As with `--collect.info_schema.tables`, the `mysql`, `performance_schema`, `information_schema`, and `sys` schemas are not reported. On MySQL 8.0 and later, table sizes in `information_schema.tables` are cached according to [`information_schema_stats_expiry`](https://dev.mysql.com/doc/refman/8.4/en/server-system-variables.html#sysvar_information_schema_stats_expiry), 24 hours by default. The metric can lag behind the actual size.
