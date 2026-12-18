---
title: Multi-target Mode
sort_rank: 5
---
# Multi-target Mode

The exporter supports the [multi-target exporter pattern](https://prometheus.io/docs/guides/multi-target-exporter/). One exporter instance can scrape many MySQL servers.

## The probe endpoint

Send an HTTP request to `/probe` and set `target` to the address of the MySQL server to scrape:

```
http://localhost:9104/probe?target=server1:3306
```

`target` is required. It can be `host:port` or a Unix socket such as `unix:///run/mysqld/mysqld.sock`.

## Credentials

To keep user names and passwords out of the URL, define several sections in the file given by `--config.my-cnf`. Select a section with the `auth_module` parameter. The default is `client`.

```ini
[client]
user = foo
password = foo123
[client.servers]
user = bar
password = ${PASSWORD_FROM_ENV}
[client.servers2]
user = baz
password = MY_$$ECRET
```

Reference environment variables with `${NAME}`. To use a literal dollar sign, write `$$`. In the example, the password for `client.servers2` is `MY_$ECRET`.

An unknown section returns HTTP 400.

## Prometheus configuration

```yaml
- job_name: mysql # To get metrics about the mysql exporter's targets
  metrics_path: /probe
  params:
    # Not required. Will match value to child in config file. Default value is `client`.
    auth_module: [client.servers]
  static_configs:
    - targets:
      # All mysql hostnames or unix sockets to monitor.
      - server1:3306
      - server2:3306
      - unix:///run/mysqld/mysqld.sock
  relabel_configs:
    - source_labels: [__address__]
      target_label: __param_target
    - source_labels: [__param_target]
      target_label: instance
    - target_label: __address__
      # The mysqld_exporter host:port
      replacement: localhost:9104
```

## Connections

Each scrape request uses its own connection pool. Keep `--exporter.max_open_connections` within the `MAX_USER_CONNECTIONS` limit of the MySQL user, and account for concurrent targets. See [Database Permissions](database-permissions.md#connection-limits).
