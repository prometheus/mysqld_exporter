---
title: TLS and Authentication
nav_title: TLS and Authentication
sort_rank: 6
---
# TLS and Authentication

This page covers two separate connections: Prometheus to the exporter, and the exporter to MySQL.

## Securing the exporter endpoint

The exporter supports TLS and basic authentication through the Prometheus exporter toolkit. Pass a web configuration file with `--web.config.file`:

```bash
./mysqld_exporter --web.config.file=web-config.yml
```

The file format is described in the [exporter-toolkit documentation](https://github.com/prometheus/exporter-toolkit/blob/master/docs/web-configuration.md).

## TLS to MySQL

If the MySQL server supports TLS, you may need to give the exporter a CA certificate to verify the server's certificate chain. You may also need a client certificate and key. Set these in the file given by `--config.my-cnf`.

To use a custom CA certificate:

```
ssl-ca=/path/to/ca/file
```

To use a client certificate and key:

```
ssl-key=/path/to/ssl/client/key
ssl-cert=/path/to/ssl/client/cert
```

Set `ssl-key` and `ssl-cert` together. `ssl-ca` is optional. The client key pair is kept when you use `--tls.insecure-skip-verify` or `tls=skip-verify`. An invalid or incomplete key pair returns an error.

To restrict the TLS versions used between the exporter and MySQL:

```
tls-min-version=TLSv1.2
tls-max-version=TLSv1.3
```

### Server name verification

The server certificate may not include the host name or address the exporter uses to connect. For example, the certificate may list only DNS names while the exporter connects by IP address. Set `tls-server-name` to the name to verify. It works like `server_name` in the Prometheus scrape configuration.

```
tls-server-name=mysql.example
```

### Skipping verification

`--tls.insecure-skip-verify` ignores certificate and server verification errors. Use it only for testing.
