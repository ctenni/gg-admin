#!/bin/bash

##停止容器
#docker stop gg-admin-api-admin
#docker stop gg-admin-rpc-authHub
#docker stop gg-admin-rpc-superAdmin
#docker stop gg-admin-rpc-sys
#
##删除容器
#docker rm gg-admin-api-admin
#docker rm gg-admin-rpc-authHub
#docker rm gg-admin-rpc-superAdmin
#docker rm gg-admin-rpc-sys

# 停止容器
for container in gg-admin-api-admin gg-admin-rpc-authHub gg-admin-rpc-superAdmin gg-admin-rpc-sys; do
    if docker ps -a --format '{{.Names}}' | grep -q "^$container$"; then
        docker stop $container
        docker rm $container
    fi
done

# 删除镜像
for image in gg-admin-api-admin:1.0 gg-admin-rpc-authHub:1.0 gg-admin-rpc-superAdmin:1.0 gg-admin-rpc-sys:1.0; do
    if docker images --format '{{.Repository}}:{{.Tag}}' | grep -q "^$image$"; then
        docker rmi $image
    fi
done

#删除镜像
docker rmi gg-admin-api-admin:1.0
docker rmi gg-admin-rpc-authHub:1.0
docker rmi gg-admin-rpc-superAdmin:1.0
docker rmi gg-admin-rpc-sys:1.0

#删除none镜像
#docker rmi $(docker images | grep "none" | awk '{print $3}')

#构建服务
docker build -t gg-admin-api-admin:1.0 -f api/admin/Dockerfile .
docker build -t gg-admin-rpc-authHub:1.0 -f rpc/authHub/Dockerfile .
docker build -t gg-admin-rpc-superAdmin:1.0 -f rpc/superAdmin/Dockerfile .
docker build -t gg-admin-rpc-sys:1.0 -f rpc/sys/Dockerfile .

#启动服务
#docker run -itd --net=host --name=gg-admin-api-admin gg-admin-api-admin:1.0
#docker run -itd --net=host --name=gg-admin-rpc-authHub gg-admin-rpc-authHub:1.0
#docker run -itd --net=host --name=gg-admin-rpc-superAdmin gg-admin-rpc-superAdmin:1.0
#docker run -itd --net=host --name=gg-admin-rpc-sys gg-admin-rpc-sys:1.0