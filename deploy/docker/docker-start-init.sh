#!/bin/bash
mkdir -p /home/docker/gg-admin/mysql/data/
chmod -R 755 /home/docker/gg-admin/mysql/data/

mkdir -p /home/docker/gg-admin/etcd/etcd-data
chmod -R 777 /home/docker/gg-admin/etcd/etcd-data

mkdir -p  /home/docker/gg-admin/redis/data
chmod 755 /home/docker/gg-admin/redis/data

docker network create gg-admin-network