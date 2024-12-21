# 实操进度
- 目前mysql redis的data目录使用的是k8s管理，并没有映射到宿主机的磁盘，待完善
- k8s部署ok 2024-12-21
  - gg-admin 上传值/home目录下
  - cd /home/gg-admin
  - cp /home/gg-admin/deploy/k8s/deploy-gg-admin-2-k8s.sh /home/gg-admin && chmod +x /home/gg-admin/deploy/k8s/deploy-gg-admin-2-k8s.sh
  - cp /home/gg-admin/deploy/k8s/docker-start-init.sh /home/gg-admin && chmod +x /home/gg-admin/deploy/k8s/docker-start-init.sh
  - cp /home/gg-admin/deploy/k8s/push-images-2-ali-k8s.sh /home/gg-admin && chmod +x /home/gg-admin/deploy/k8s/push-images-2-ali-k8s.sh
  - /home/gg-admin/deploy/k8s/docker-start-init.sh
  - 下边的命令是操作中从上到下重复执行的
  - /home/gg-admin/deploy/k8s/deploy-gg-admin-2-k8s.sh
  - /home/gg-admin/deploy/k8s/push-images-2-ali-k8s.sh
  - docker rmi $(docker images | grep "none" | awk '{print $3}') # 清除 none image
  - kubectl rollout restart -n gg-admin deployment
-
### 前置条件
执行 deployali.sh，将各个服务的镜像部署到阿里云容器服务上

### 部署脚本
#### 账号密码
- 密码无法修改的原因暂时感觉是，镜像的问题，镜像打包是从之前使用的运行中的container save得到的，所以无法其保留了旧密码。
- 后期待实用新的镜像测试。
- mysql
- gg_admin/gg_admin gg_admin@159
- root/Root@159!951 Root@123456
- redis
- 80jpnH4.r5g
#### gg-admin pv使用到的目录
- mysql
```shell
mkdir -p /home/minikube/gg-admin/mysql/data
chmod 766 -R /home/minikube/gg-admin/mysql/data
mkdir -p /home/minikube/gg-admin/mysql/logs
chmod 766 -R /home/minikube/gg-admin/mysql/logs
mkdir -p /home/minikube/gg-admin/mysql/mysql-files
chmod 766 -R /home/minikube/gg-admin/mysql/mysql-files
mkdir -p /home/minikube/gg-admin/mysql/init
chmod 777 -R /home/minikube/gg-admin/mysql/init
```
- redis
```shell
mkdir -p /home/minikube/gg-admin/redis/data
cp -a ./redis.conf /home/minikube/gg-admin/redis/
chmod 766 -R /home/minikube/gg-admin/redis/
```

### 部署和测试笔记
- 日志查看
  - go的log file要进入容器内部查看
  - go的控制台，直接使用kubectl logs -f pod-name -n namespace,程序的报错信息可以看到