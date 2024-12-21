#!/bin/bash
echo '本脚本前置脚本，要执行 deploy-1layer-docker.sh，来构建本地镜像，再tag,然后push到阿里云镜像'
echo '本脚本前置脚本，要执行 deploy-1layer-docker.sh，来构建本地镜像，再tag,然后push到阿里云镜像'
echo '本脚本前置脚本，要执行 deploy-1layer-docker.sh，来构建本地镜像，再tag,然后push到阿里云镜像'
# 构建镜像推到阿里云

#安装必要软件
# apt install -y curl docker.io docker-compose

#创建项目网络

# docker stop gg-admin-mysql && docker rm gg-admin-mysql
# docker stop gg-admin-redis && docker rm gg-admin-redis
# docker stop gg-admin-etcd1 && docker rm gg-admin-etcd1

#删除none镜像
#docker rmi $(docker images | grep "none" | awk '{print $3}')

#编译执行文件
#go build -C api/admin --ldflags="-s -w" -o admin admin.go
#go build -C rpc/authHub --ldflags="-s -w" -o authHub authHub.go
#go build -C rpc/superAdmin --ldflags="-s -w" -o superAdmin superAdmin.go
#go build -C rpc/sys --ldflags="-s -w" -o sys sys.go

#构建服务
#docker build -t crpi-8zytf0mvodj87d04.cn-hangzhou.personal.cr.aliyuncs.com/od-go/gg-admin-docker:api-admin-1.0 -f api/admin/Dockerfile .
#docker build -t crpi-8zytf0mvodj87d04.cn-hangzhou.personal.cr.aliyuncs.com/od-go/gg-admin-docker:rpc-auth-hub-1.0 -f rpc/authHub/Dockerfile .
#docker build -t crpi-8zytf0mvodj87d04.cn-hangzhou.personal.cr.aliyuncs.com/od-go/gg-admin-docker:rpc-super-admin-1.0 -f rpc/superAdmin/Dockerfile .
#docker build -t crpi-8zytf0mvodj87d04.cn-hangzhou.personal.cr.aliyuncs.com/od-go/gg-admin-docker:rpc-sys-1.0 -f rpc/sys/Dockerfile .
#docker build -t crpi-8zytf0mvodj87d04.cn-hangzhou.personal.cr.aliyuncs.com/od-go/gg-admin-docker:rpc-sys7011-1.0 -f rpc/sys/Dockerfile7011 .

# 将本地的镜像tag一下
docker tag gg-admin-docker:api-admin-1.0 crpi-8zytf0mvodj87d04.cn-hangzhou.personal.cr.aliyuncs.com/od-go/gg-admin-docker:api-admin-1.0
docker tag gg-admin-docker:rpc-auth-hub-1.0 crpi-8zytf0mvodj87d04.cn-hangzhou.personal.cr.aliyuncs.com/od-go/gg-admin-docker:rpc-auth-hub-1.0
docker tag gg-admin-docker:rpc-super-admin-1.0 crpi-8zytf0mvodj87d04.cn-hangzhou.personal.cr.aliyuncs.com/od-go/gg-admin-docker:rpc-super-admin-1.0
docker tag gg-admin-docker:rpc-sys-1.0 crpi-8zytf0mvodj87d04.cn-hangzhou.personal.cr.aliyuncs.com/od-go/gg-admin-docker:rpc-sys-1.0
docker tag gg-admin-docker:rpc-sys7011-1.0 crpi-8zytf0mvodj87d04.cn-hangzhou.personal.cr.aliyuncs.com/od-go/gg-admin-docker:rpc-sys7011-1.0

#推送镜像
docker push crpi-8zytf0mvodj87d04.cn-hangzhou.personal.cr.aliyuncs.com/od-go/gg-admin-docker:api-admin-1.0
docker push crpi-8zytf0mvodj87d04.cn-hangzhou.personal.cr.aliyuncs.com/od-go/gg-admin-docker:rpc-auth-hub-1.0
docker push crpi-8zytf0mvodj87d04.cn-hangzhou.personal.cr.aliyuncs.com/od-go/gg-admin-docker:rpc-super-admin-1.0
docker push crpi-8zytf0mvodj87d04.cn-hangzhou.personal.cr.aliyuncs.com/od-go/gg-admin-docker:rpc-sys-1.0
docker push crpi-8zytf0mvodj87d04.cn-hangzhou.personal.cr.aliyuncs.com/od-go/gg-admin-docker:rpc-sys7011-1.0

#设置容器使用到的目录的权限
#chmod +x deploy/docker-start-init.sh
#sh deploy/docker-start-init.sh
#docker-compose -f deploy/docker-compose-ali.yaml up -d