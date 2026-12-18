---
title: Database Permissions
sort_rank: 3
---
# Database Permissions

The exporter connects to MySQL as a regular user. Create a dedicated account with the privileges listed below. Set a connection limit on the account so that scrapes cannot overload the server under heavy load.

## Choose the account host

The default `--mysqld.address=localhost:3306` uses TCP. Because `localhost` may resolve to either `127.0.0.1` or `::1`, use an explicit address when you create a host-specific account.

For a local IPv4 connection:

```sql
CREATE USER 'exporter'@'127.0.0.1' IDENTIFIED BY 'XXXXXXXX' WITH MAX_USER_CONNECTIONS 3;
GRANT PROCESS, REPLICATION CLIENT, SELECT ON *.* TO 'exporter'@'127.0.0.1';
```

Run the exporter with `--mysqld.address=127.0.0.1:3306`. For remote or containerized deployments, replace `127.0.0.1` with the client host or address that the MySQL server sees.

For a Unix socket connection, for example `--mysqld.address=unix:///run/mysqld/mysqld.sock` or a `socket=` entry in the configuration file, use a `localhost` account:

```sql
CREATE USER 'exporter'@'localhost' IDENTIFIED BY 'XXXXXXXX' WITH MAX_USER_CONNECTIONS 3;
GRANT PROCESS, REPLICATION CLIENT, SELECT ON *.* TO 'exporter'@'localhost';
```

## MariaDB

On MariaDB 10.5.9 and later, also grant `SLAVE MONITOR` (an alias for `REPLICA MONITOR`) when you use the `slave_status` collector, which is enabled by default. `REPLICATION CLIENT` alone does not permit [`SHOW REPLICA STATUS`](https://mariadb.com/docs/server/reference/sql-statements/administrative-sql-statements/show/show-replica-status) on these versions.

```sql
GRANT SLAVE MONITOR ON *.* TO 'exporter'@'127.0.0.1';
```

Use the same account host as in the grants above (`localhost` for a Unix socket connection).

## Connection limits

`MAX_USER_CONNECTIONS` is not supported on all MySQL and MariaDB versions. For example, MariaDB 10.1 [does not support it](https://mariadb.com/kb/en/library/create-user/#resource-limit-options).

Keep `--exporter.max_open_connections` within the account's `MAX_USER_CONNECTIONS` value. The connection pool is per scrape request, so in [multi-target mode](multi-target.md) the total number of connections grows with the number of concurrent targets.
