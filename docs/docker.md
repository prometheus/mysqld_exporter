---
title: Docker Images
nav_title: Docker
sort_rank: 7
---
# Docker Images

Official images are published to:

* Docker Hub: [`prom/mysqld-exporter`](https://hub.docker.com/r/prom/mysqld-exporter/)
* Quay.io: [`quay.io/prometheus/mysqld-exporter`](https://quay.io/repository/prometheus/mysqld-exporter)

## Run the exporter

Mount a `.my.cnf` file with the credentials at `/.my.cnf` in the container, and put the exporter on the same network as MySQL:

```bash
docker network create my-mysql-network
docker pull prom/mysqld-exporter

docker run -d \
  -p 9104:9104 \
  -v /home/user/user_my.cnf:/.my.cnf \
  --network my-mysql-network \
  prom/mysqld-exporter
```

Set the host in the mounted file, or pass `--mysqld.address`, to point the exporter at the MySQL container:

```bash
docker run -d \
  -p 9104:9104 \
  -v /home/user/user_my.cnf:/.my.cnf \
  --network my-mysql-network \
  prom/mysqld-exporter \
  --mysqld.address=my-mysql:3306
```

Create the MySQL user with the host the server sees for the container. See [Database Permissions](database-permissions.md).

## Password from the environment

Instead of putting the password in the file, pass `MYSQLD_EXPORTER_PASSWORD`:

```bash
docker run -d \
  -p 9104:9104 \
  -e MYSQLD_EXPORTER_PASSWORD \
  --network my-mysql-network \
  prom/mysqld-exporter \
  --mysqld.address=my-mysql:3306 \
  --mysqld.username=exporter
```
