---
title: mysqld_exporter Documentation
nav_title: Overview
sort_rank: 1
---
# mysqld_exporter Documentation

`mysqld_exporter` is a [Prometheus](https://prometheus.io/) exporter for MySQL and MariaDB server metrics. It connects to a database server as a regular user, runs a set of queries on each scrape, and exposes the results as Prometheus metrics over HTTP.

It is an official Prometheus project.

## Supported versions

* MySQL 5.6 and later.
* MariaDB 10.3 and later.

Not all collectors are available on every version. The [collector table](configuration.md#collectors) lists the MySQL version each collector needs.

## Where to start

1. [Getting Started](getting-started.md): install the exporter, run it, and add it to Prometheus.
2. [Database Permissions](database-permissions.md): create the MySQL user the exporter connects as.
3. [Configuration](configuration.md): flags, collectors, the `.my.cnf` file, and environment variables.
4. [Multi-target Mode](multi-target.md): scrape many MySQL servers with one exporter.
5. [TLS and Authentication](tls.md): secure the exporter's HTTP endpoint and the connection to MySQL.
6. [Docker Images](docker.md): run the exporter in a container.
7. [Collector Notes](collectors.md): details on selected collectors.

## Dashboards and alerts

A set of sample rules, alerts, and dashboards is available in the [mysqld-mixin](https://github.com/prometheus/mysqld_exporter/tree/main/mysqld-mixin) directory of the repository.
