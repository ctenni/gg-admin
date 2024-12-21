#!/bin/bash

# 1层构建

#安装必要软件
# apt install -y curl docker.io docker-compose

#删除none镜像
docker rmi $(docker images | grep "none" | awk '{print $3}')

#编译执行文件
go build -C api/admin --ldflags="-s -w" -o admin admin.go
go build -C rpc/authHub --ldflags="-s -w" -o authHub authHub.go
go build -C rpc/superAdmin --ldflags="-s -w" -o superAdmin superAdmin.go
go build -C rpc/sys --ldflags="-s -w" -o sys sys.go

#构建服务
docker build -t crpi-8zytf0mvodj87d04.cn-hangzhou.personal.cr.aliyuncs.com/od-go/gg-admin-k8s:api-admin-1.0 -f api/admin/Dockerfile .
docker build -t crpi-8zytf0mvodj87d04.cn-hangzhou.personal.cr.aliyuncs.com/od-go/gg-admin-k8s:rpc-auth-hub-1.0 -f rpc/authHub/Dockerfile .
docker build -t crpi-8zytf0mvodj87d04.cn-hangzhou.personal.cr.aliyuncs.com/od-go/gg-admin-k8s:rpc-super-admin-1.0 -f rpc/superAdmin/Dockerfile .
docker build -t crpi-8zytf0mvodj87d04.cn-hangzhou.personal.cr.aliyuncs.com/od-go/gg-admin-k8s:rpc-sys-1.0 -f rpc/sys/Dockerfile .
docker build -t crpi-8zytf0mvodj87d04.cn-hangzhou.personal.cr.aliyuncs.com/od-go/gg-admin-k8s:rpc-sys7011-1.0 -f rpc/sys/Dockerfile7011 .

#设置容器使用到的目录的权限
chmod +x deploy/k8s/docker-start-init.sh
sh deploy/k8s/docker-start-init.sh
kubectl create -f deploy/k8s/yaml

