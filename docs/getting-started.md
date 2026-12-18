---
title: Getting Started
sort_rank: 2
---
# Getting Started

## Install

The exporter is a single binary. It is distributed as release tarballs on the [GitHub releases page](https://github.com/prometheus/mysqld_exporter/releases) and as container images (see [Docker Images](docker.md)).

To build from source, run the following in a checkout of the repository:

```bash
make build
```

## Create a MySQL user

The exporter needs a MySQL account with a few read-only privileges. See [Database Permissions](database-permissions.md) for the exact statements.

## Provide credentials

The exporter reads credentials from a `.my.cnf` style file. By default it looks for `.my.cnf` in the current directory. Use `--config.my-cnf` to choose another path.

```ini
[client]
user = exporter
password = XXXXXXXX
```

Instead of writing the password in the file, you can set the `MYSQLD_EXPORTER_PASSWORD` environment variable. See [Configuration](configuration.md#configuration-file) for details.

## Run the exporter

```bash
./mysqld_exporter --config.my-cnf=/path/to/.my.cnf --mysqld.address=127.0.0.1:3306
```

The exporter listens on port `9104` by default. Check that it works:

```bash
curl http://localhost:9104/metrics
```

Use `--web.listen-address` to change the listen address and `--web.telemetry-path` to change the metrics path.

## Configure Prometheus

Add a scrape job to your Prometheus configuration:

```yaml
scrape_configs:
  - job_name: mysql
    static_configs:
      - targets: ['localhost:9104']
```

To scrape several MySQL servers with one exporter, see [Multi-target Mode](multi-target.md).

## Next steps

* Enable more collectors: [Configuration](configuration.md#collectors).
* Secure the endpoint: [TLS and Authentication](tls.md).
