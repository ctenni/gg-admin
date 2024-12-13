#!/bin/bash

# 1层构建

#安装必要软件
# apt install -y curl docker.io docker-compose
echo '将文件复制到 /home/gg-admin 目录下执行'
echo '将文件复制到 /home/gg-admin 目录下执行'
echo '将文件复制到 /home/gg-admin 目录下执行'
echo '将文件复制到 /home/gg-admin 目录下执行'
echo '将文件复制到 /home/gg-admin 目录下执行'

#创建项目网络
docker network create gg-admin-network

#停止容器
docker stop gg-admin-api-admin
docker stop gg-admin-rpc-auth-hub
docker stop gg-admin-rpc-super-admin
docker stop gg-admin-rpc-sys
docker stop gg-admin-rpc-sys7011

#删除容器
docker rm gg-admin-api-admin
docker rm gg-admin-rpc-auth-hub
docker rm gg-admin-rpc-super-admin
docker rm gg-admin-rpc-sys
docker rm gg-admin-rpc-sys7011

#删除镜像
docker rmi gg-admin-api-admin:1.0
docker rmi gg-admin-rpc-auth-hub:1.0
docker rmi gg-admin-rpc-super-admin:1.0
docker rmi gg-admin-rpc-sys:1.0
docker rmi gg-admin-rpc-sys7011:1.0


docker rmi gg-admin-docker:api-admin-1.0
docker rmi gg-admin-docker:rpc-auth-hub-1.0
docker rmi gg-admin-docker:rpc-super-admin-1.0
docker rmi gg-admin-docker:rpc-sys-1.0
docker rmi gg-admin-docker:rpc-sys7011-1.0

# docker stop gg-admin-mysql && docker rm gg-admin-mysql
# docker stop gg-admin-redis && docker rm gg-admin-redis
# docker stop gg-admin-etcd1 && docker rm gg-admin-etcd1

#删除none镜像
docker rmi $(docker images | grep "none" | awk '{print $3}')

#编译执行文件
go build -C api/admin --ldflags="-s -w" -o admin admin.go
go build -C rpc/authHub --ldflags="-s -w" -o authHub authHub.go
go build -C rpc/superAdmin --ldflags="-s -w" -o superAdmin superAdmin.go
go build -C rpc/sys --ldflags="-s -w" -o sys sys.go

#构建服务
docker build -t crpi-8zytf0mvodj87d04.cn-hangzhou.personal.cr.aliyuncs.com/od-go/gg-admin-docker:api-admin-1.0 -f api/admin/Dockerfile .
docker build -t crpi-8zytf0mvodj87d04.cn-hangzhou.personal.cr.aliyuncs.com/od-go/gg-admin-docker:rpc-auth-hub-1.0 -f rpc/authHub/Dockerfile .
docker build -t crpi-8zytf0mvodj87d04.cn-hangzhou.personal.cr.aliyuncs.com/od-go/gg-admin-docker:rpc-super-admin-1.0 -f rpc/superAdmin/Dockerfile .
docker build -t crpi-8zytf0mvodj87d04.cn-hangzhou.personal.cr.aliyuncs.com/od-go/gg-admin-docker:rpc-sys-1.0 -f rpc/sys/Dockerfile .
docker build -t crpi-8zytf0mvodj87d04.cn-hangzhou.personal.cr.aliyuncs.com/od-go/gg-admin-docker:rpc-sys7011-1.0 -f rpc/sys/Dockerfile7011 .

#设置容器使用到的目录的权限
chmod +x deploy/docker/docker-start-init.sh
chmod +x deploy/docker/push-ali-for-docker.sh
sh deploy/docker/docker-start-init.sh
sh deploy/docker/push-ali-for-docker.sh
docker-compose -f deploy/docker/docker-compose-docker.yaml up -d

#启动服务
#docker run -itd \
#--net=host \
#-p 8010:8010 \
#--volume=/app/logs/admin-api8010/:/home/gg-admin/logs/admin-api8010/ \
#--name=gg-admin-api-admin \
#gg-admin-api-admin:1.0
#
#
#docker run -itd \
#--net=host \
#-p 7010:7010 \
#--volume=/app/logs/sys7010/:/home/gg-admin/logs/sys7010/ \
#--name=gg-admin-rpc-sys  \
#gg-admin-rpc-sys:1.0
#
#docker run -itd \
#--net=host \
#-p 7020:7020 \
#--volume=/app/logs/superAdmin7020/:/home/gg-admin/logs/superAdmin7020/ \
#--name=gg-admin-rpc-super-admin \
# gg-admin-rpc-super-admin:1.0
#
#docker run -itd \
#--net=host \
#-p 7030:7030 \
#--volume=/app/logs/authHub7030/:/home/gg-admin/logs/authHub7030/ \
#--name=gg-admin-rpc-auth-hub \
# gg-admin-rpc-auth-hub:1.0
