#!/bin/bash

# 1层构建

#安装必要软件
# apt install -y curl docker.io docker-compose

#删除none镜像

#编译执行文件
cd /home/gg-admin/api/admin && go mod tidy
go build -C /home/gg-admin/api/admin --ldflags="-s -w" -o admin admin.go
cd /home/gg-admin/rpc/authHub && go mod tidy
go build -C /home/gg-admin/rpc/authHub --ldflags="-s -w" -o authHub authHub.go
cd /home/gg-admin/rpc/superAdmin && go mod tidy
go build -C /home/gg-admin/rpc/superAdmin --ldflags="-s -w" -o superAdmin superAdmin.go
cd /home/gg-admin/rpc/sys && go mod tidy
go build -C /home/gg-admin/rpc/sys --ldflags="-s -w" -o sys sys.go
cd /home/gg-admin/rpc/k8sApi && go mod tidy
go build -C /home/gg-admin/rpc/k8sApi --ldflags="-s -w" -o k8sApi k8sApi.go


#构建服务
cd /home/gg-admin
docker build -t 10.0.0.50:5443/gg-admin/gg-admin-k8s:api-admin-1.0 -f api/admin/Dockerfile .
docker build -t 10.0.0.50:5443/gg-admin/gg-admin-k8s:api-admin8011-1.0 -f api/admin/Dockerfile8011 .
docker build -t 10.0.0.50:5443/gg-admin/gg-admin-k8s:rpc-auth-hub-1.0 -f rpc/authHub/Dockerfile .
docker build -t 10.0.0.50:5443/gg-admin/gg-admin-k8s:rpc-super-admin-1.0 -f rpc/superAdmin/Dockerfile .
docker build -t 10.0.0.50:5443/gg-admin/gg-admin-k8s:rpc-sys-1.0 -f rpc/sys/Dockerfile .
docker build -t 10.0.0.50:5443/gg-admin/gg-admin-k8s:rpc-sys7011-1.0 -f rpc/sys/Dockerfile7011 .
docker build -t 10.0.0.50:5443/gg-admin/gg-admin-k8s:rpc-k8s-api-1.0 -f rpc/k8sApi/Dockerfile .

docker rmi $(docker images | grep "none" | awk '{print $3}')

#推送镜像
docker push 10.0.0.50:5443/gg-admin/gg-admin-k8s:api-admin-1.0
docker push 10.0.0.50:5443/gg-admin/gg-admin-k8s:api-admin8011-1.0
docker push 10.0.0.50:5443/gg-admin/gg-admin-k8s:rpc-auth-hub-1.0
docker push 10.0.0.50:5443/gg-admin/gg-admin-k8s:rpc-super-admin-1.0
docker push 10.0.0.50:5443/gg-admin/gg-admin-k8s:rpc-sys-1.0
docker push 10.0.0.50:5443/gg-admin/gg-admin-k8s:rpc-sys7011-1.0
docker push 10.0.0.50:5443/gg-admin/gg-admin-k8s:rpc-k8s-api-1.0

#设置容器使用到的目录的权限
kubectl create -f /home/gg-admin/deploy/k8s-1.23.17-kk-externallLB-vip/yaml

#重启gg-admin 微服务各个deploy
kubectl rollout restart deployment -n gg-admin api-admin
kubectl rollout restart deployment -n gg-admin api-admin8011
kubectl rollout restart deployment -n gg-admin rpc-sys
kubectl rollout restart deployment -n gg-admin rpc-auth-hub
kubectl rollout restart deployment -n gg-admin rpc-super-admin
kubectl rollout restart deployment -n gg-admin rpc-k8s-api

