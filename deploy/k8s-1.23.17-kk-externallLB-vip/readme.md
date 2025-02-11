> 本地安装 vipLB模式
1. 在线安装
2. u20.4
2. externalLB,haproxy,keepalived组成vip，0.19 0.20 vip(0.21),参考
3. 镜像仓库使用公网
4. ok
5. 启动注意事项
   1. redis
      1. 使用[values-sentinel.yaml](redis%2Fvalues-sentinel.yaml)启动。
      2. 启动之后，svc中有2个gg-admin-redis-master服务和gg-admin-redis
      3. gg-admin-redis-master包含的容器组里边是哨兵选举出来的主节点。你可以看到其包含的容器组是gg-admin-redis服务中的其中1个
      4. gg-admin-redis中的所有容器组里边包含redis容器、sentinel容器。其实gg-admin-redis是真正的redsi集群—+哨兵模式。gg-admin-redis-master只是1个上层的服务暴露svc
      5. 使用redis的哨兵模式注意下helm的values.yaml文件的1503行，解释如下：
         1. type: ClusterIP #  grpc服务需要使用gg-admin-redis-master.gg-admin.svc.cluster.local:6379 访问redis 
         2. type: NodePort # grpc服务需要使用gg-admin-redis-master.gg-admin.svc.cluster.local:30379访问redis
   2. ingress启用
      1. kubesphere web页面-应用负载-应用路由-创建-路由规则
      2. /admin-api/authHub/* 匹配不到/admin-api/authHub/user/captcha，如下图
      3. ![ingress-路由规则-错误.png](md-img%2Fingress-%C2%B7%D3%C9%B9%E6%D4%F2-%B4%ED%CE%F3.png)
      4. 去掉*号 /admin-api/authHub/ 可以匹配到 /admin-api/authHub/user/captcha
      5. ![ingress-路由规则.png](md-img%2Fingress-%C2%B7%D3%C9%B9%E6%D4%F2.png)
      6. kubesphere web页面-集群设置-网关设置-集群网关-NodePort(访问模式)(worker-processes:4)-确定
      7. kubesphere web页面-集群设置-网关设置-项目网关
   3. k8sApi获取信息需要添加k8s角色
      1. kubectl create clusterrolebinding default-view --clusterrole=view --serviceaccount=gg-admin:default