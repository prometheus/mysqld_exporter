---
title: Configuring the Exporter
nav_title: Configuration
sort_rank: 4
---
# Configuring the Exporter

The exporter is configured with command-line flags, one environment variable, and a `.my.cnf` style file for MySQL credentials. Run `mysqld_exporter --help` to see every flag supported by your version.

## Flag format

Flags use a double dash. Every boolean flag has a `--no-` form. For example:

```
--collect.auto_increment.columns
--no-collect.auto_increment.columns
```

## General flags

| Flag | Description | Default |
|------|-------------|---------|
| `--mysqld.address` | Host and port to connect to, as `host:port`, or `unix:///path/to/socket`. Values in the configuration file take precedence, see [Configuration precedence](#configuration-precedence). | `localhost:3306` |
| `--mysqld.username` | User name to connect with. | none |
| `--config.my-cnf` | Path to the `.my.cnf` file to read MySQL credentials from. | `.my.cnf` |
| `--web.listen-address` | Address to listen on for the web interface and metrics. Repeatable. | `:9104` |
| `--web.telemetry-path` | Path under which to expose metrics. | `/metrics` |
| `--web.config.file` | Path to a web configuration file for TLS and basic authentication. See [TLS and Authentication](tls.md). | none |
| `--tls.insecure-skip-verify` | Ignore certificate and server verification errors on the MySQL connection. | `false` |
| `--timeout-offset` | Offset, in seconds, to subtract from the scrape timeout that Prometheus sends. | `0.25` |
| `--log.level` | Only log messages with the given severity or above. | `info` |
| `--log.format` | Output format of log messages: `logfmt` or `json`. | `logfmt` |
| `--version` | Print the version information. | |

The exporter also accepts the standard `--web.systemd-socket` flag on Linux.

## Connection flags

| Flag | Description | Default |
|------|-------------|---------|
| `--exporter.lock_wait_timeout` | Set `lock_wait_timeout`, in seconds, on the connection to avoid long metadata locking. | `2` |
| `--exporter.enable_lock_wait_timeout` | Set the `lock_wait_timeout` connection parameter. Set to `false` for older MySQL versions that do not support it. | `true` |
| `--exporter.log_slow_filter` | Add a `log_slow_filter` to avoid slow query logging of scrapes. Not supported by Oracle MySQL. | `false` |
| `--exporter.query_timeout` | Per-scraper query timeout, in seconds. `0` disables the timeout. | `0` |
| `--exporter.max_open_connections` | Maximum number of open connections to the database per scrape. Must be 1 or more. The pool is per scrape request, so in multi-target mode the total number of connections grows with the number of concurrent targets. Keep the value within the user's `MAX_USER_CONNECTIONS` grant. | `2` |
| `--exporter.max_idle_connections` | Maximum number of idle connections kept during a scrape, capped by `--exporter.max_open_connections`. Must be 0 or more. `0` disables idle connections. | `1` |
| `--exporter.conn_max_lifetime` | Maximum time a connection may be reused during a scrape, as a duration such as `60s` or `5m`. `0` disables the limit. | `0s` |

## Environment variables

| Name | Description |
|------|-------------|
| `MYSQLD_EXPORTER_PASSWORD` | Password used for the `[client]` section. A `password` set in the configuration file takes precedence. |

## Configuration file

The exporter reads MySQL credentials from the file given by `--config.my-cnf`. The file uses the `.my.cnf` format with one section per credential set. The `[client]` section is used for single-target scrapes. Other sections can be selected in [multi-target mode](multi-target.md).

```ini
[client]
user = exporter
password = XXXXXXXX
```

Values can reference environment variables with `${NAME}`. To use a literal dollar sign in a password, write `$$`. For example, `MY_$$ECRET` is read as `MY_$ECRET`.

The file is read at startup. To load changes without restarting, send a request to the `/-/reload` endpoint:

```bash
curl http://localhost:9104/-/reload
```

### Configuration precedence

For the `[client]` section, non-empty `host`, `port`, and `user` values in the file take precedence over `--mysqld.address` and `--mysqld.username`. The flags only fill in missing or empty fields. The host and the port are resolved independently.

For example, with `port=3306` and no `host` in `[client]`, passing `--mysqld.address=10.0.0.0:10000` connects to `10.0.0.0:3306`.

To use the address from the command line, use a configuration file that has credentials but no `host`, `port`, or `socket` settings.

To keep an existing configuration file unchanged, scrape `/probe?target=10.0.0.0:10000&auth_module=client` instead. The explicit `target` overrides the configured `host`, `port`, and `socket`, and keeps the credentials and TLS settings of the selected section. See [Multi-target Mode](multi-target.md).

## Collectors

Metrics are grouped into collectors. Enable or disable each one with `--collect.<name>` and `--no-collect.<name>`. The "MySQL version" column is the lowest MySQL version that provides the data source. Some collectors read tables that exist only on certain servers or settings, for example `userstat=1` for the `userstats`, `clientstats`, `tablestats`, and `schemastats` collectors.

| Flag | Enabled by default | MySQL version | Description |
|------|--------------------|---------------|-------------|
| `--collect.global_status` | yes | 5.1 | Collect from SHOW GLOBAL STATUS. |
| `--collect.global_variables` | yes | 5.1 | Collect from SHOW GLOBAL VARIABLES. |
| `--collect.slave_status` | yes | 5.1 | Collect from SHOW SLAVE STATUS. |
| `--collect.info_schema.processlist` | no | 5.1 | Collect thread state counts from information_schema.processlist. |
| `--collect.mysql.user` | no | 5.5 | Collect data from mysql.user table. |
| `--collect.info_schema.tables` | no | 5.1 | Collect metrics from information_schema.tables. |
| `--collect.info_schema.schema_size` | no | 5.6 | Collect the size of each schema from information_schema.tables. |
| `--collect.info_schema.innodb_tablespaces` | no | 5.7 | Collect metrics from information_schema.innodb_sys_tablespaces. |
| `--collect.info_schema.innodb_metrics` | no | 5.6 | Collect metrics from information_schema.innodb_metrics. |
| `--collect.info_schema.innodb_trx` | no | 5.5 | Collect active InnoDB transaction counts and oldest transaction age by state. |
| `--collect.auto_increment.columns` | no | 5.1 | Collect auto_increment columns and max values from information_schema. |
| `--collect.binlog_size` | no | 5.1 | Collect the current size of all registered binlog files. |
| `--collect.perf_schema.tableiowaits` | no | 5.6 | Collect metrics from performance_schema.table_io_waits_summary_by_table. |
| `--collect.perf_schema.indexiowaits` | no | 5.6 | Collect metrics from performance_schema.table_io_waits_summary_by_index_usage. |
| `--collect.perf_schema.tablelocks` | no | 5.6 | Collect metrics from performance_schema.table_lock_waits_summary_by_table. |
| `--collect.perf_schema.eventsstatements` | no | 5.6 | Collect metrics from performance_schema.events_statements_summary_by_digest. |
| `--collect.perf_schema.eventsstatementssum` | no | 5.7 | Collect metrics from performance_schema.events_statements_summary_by_digest summed. |
| `--collect.perf_schema.eventswaits` | no | 5.5 | Collect metrics from performance_schema.events_waits_summary_global_by_event_name. |
| `--collect.perf_schema.file_events` | no | 5.6 | Collect metrics from performance_schema.file_summary_by_event_name. |
| `--collect.perf_schema.file_instances` | no | 5.5 | Collect metrics from performance_schema.file_summary_by_instance. |
| `--collect.perf_schema.memory_events` | no | 5.7 | Collect metrics from performance_schema.memory_summary_global_by_event_name. |
| `--collect.perf_schema.replication_group_members` | no | 5.7 | Collect metrics from performance_schema.replication_group_members. |
| `--collect.perf_schema.replication_group_member_stats` | no | 5.7 | Collect metrics from performance_schema.replication_group_member_stats. |
| `--collect.perf_schema.replication_applier_status_by_worker` | no | 5.7 | Collect metrics from performance_schema.replication_applier_status_by_worker. |
| `--collect.sys.user_summary` | no | 5.7 | Collect metrics from sys.x$user_summary. |
| `--collect.info_schema.userstats` | no | 5.1 | If running with userstat=1, set to true to collect user statistics. |
| `--collect.info_schema.clientstats` | no | 5.5 | If running with userstat=1, set to true to collect client statistics. |
| `--collect.info_schema.tablestats` | no | 5.1 | If running with userstat=1, set to true to collect table statistics. |
| `--collect.info_schema.schemastats` | no | 5.1 | If running with userstat=1, set to true to collect schema statistics. |
| `--collect.info_schema.innodb_cmp` | yes | 5.5 | Collect InnoDB compressed tables metrics from information_schema.innodb_cmp. |
| `--collect.info_schema.innodb_cmpmem` | yes | 5.5 | Collect InnoDB buffer pool compression metrics from information_schema.innodb_cmpmem. |
| `--collect.info_schema.query_response_time` | yes | 5.5 | Collect query response time distribution if query_response_time_stats is ON. |
| `--collect.engine_tokudb_status` | no | 5.6 | Collect from SHOW ENGINE TOKUDB STATUS. |
| `--collect.engine_innodb_status` | no | 5.1 | Collect from SHOW ENGINE INNODB STATUS. |
| `--collect.heartbeat` | no | 5.1 | Collect from heartbeat (see [Collector Notes](collectors.md#heartbeat)). |
| `--collect.slave_hosts` | no | 5.1 | Collect from SHOW SLAVE HOSTS. |
| `--collect.info_schema.replica_host` | no | 5.6 | Collect metrics from information_schema.replica_host_status. |
| `--collect.info_schema.rocksdb_perf_context` | no | 5.6 | Collect RocksDB metrics from information_schema.ROCKSDB_PERF_CONTEXT. |

### Collector options

These flags tune individual collectors.

| Flag | Description | Default |
|------|-------------|---------|
| `--collect.heartbeat.database` | Database to read heartbeat data from. | `heartbeat` |
| `--collect.heartbeat.table` | Table to read heartbeat data from. | `heartbeat` |
| `--collect.heartbeat.utc` | Use UTC for timestamps of the current server (`pt-heartbeat` is called with `--utc`). | `false` |
| `--collect.info_schema.processlist.min_time` | Minimum time, in seconds, a thread must be in each state to be counted. | `0` |
| `--collect.info_schema.processlist.processes_by_user` | Collect the number of processes by user. | `true` |
| `--collect.info_schema.processlist.processes_by_host` | Collect the number of processes by host. | `true` |
| `--collect.info_schema.tables.databases` | Databases to collect table statistics for, or `*` for all. | `*` |
| `--collect.perf_schema.eventsstatements.limit` | Limit the number of events statements digests, ordered by response time. | `250` |
| `--collect.perf_schema.eventsstatements.timelimit` | Limit how old the `last_seen` of an events statements digest can be, in seconds. | `86400` |
| `--collect.perf_schema.eventsstatements.digest_text_limit` | Maximum length of the normalized statement text. | `120` |
| `--collect.perf_schema.eventsstatements.exclude_schemas` | Additional schema to exclude. `mysql`, `performance_schema`, and `information_schema` are always excluded. Repeatable. | none |
| `--collect.perf_schema.file_instances.filter` | Regular expression filter on `file_name` for `performance_schema.file_summary_by_instance`. | `.*` |
| `--collect.perf_schema.file_instances.remove_prefix` | Path prefix to remove in `performance_schema.file_summary_by_instance`. | `/var/lib/mysql/` |
| `--collect.perf_schema.memory_events.remove_prefix` | Instrument prefix to remove in `performance_schema.memory_summary_global_by_event_name`. | `memory/` |
| `--collect.mysql.user.privileges` | Collect user privileges from `mysql.user`. | `false` |

## Filtering collectors per scrape

By default the exporter returns the metrics of all enabled collectors. This is the recommended way to avoid errors when you compare metrics of different families.

For advanced use, a scrape can pass a list of collectors with the `collect[]` URL parameter. It can be used more than once. In the Prometheus [scrape configuration](https://prometheus.io/docs/prometheus/latest/configuration/configuration/#scrape_config), use:

```yaml
params:
  collect[]:
    - foo
    - bar
```

This is useful when different Prometheus servers should collect different metrics from the same target.
