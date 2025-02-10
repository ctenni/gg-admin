> 使用阿里云的ECS服务器
> 使用CLB作为集群外部的负载均衡 47.121.185.138
> 公网直接登录11 centos 7.6 x64
> 在线安装ok
> 使用0.50 harbor仓库安装ok
> http://47.121.185.138:30880
> (浏览器需要点3-6次，页面的安全提示《接受风险并继续》) https://47.121.185.138:6443/api/v1/namespaces/kube-system/pods/kube-apiserver-master1
> http://47.121.185.138:30880
> http://47.121.185.138:30880
### ecs服务器初始化
1. 创建ECS服务器 node[11,2] Abc@123456
2. 50服务器上边执行部署
   1. ssh-keygen
   2. 删除11-16服务器本地秘钥配置
      1. ssh-keygen -f "/root/.ssh/known_hosts" -R 10.0.0.11
   3. 公钥，发送到11-16服务器
      1. ssh-copy-id 10.0.0.11
   4. 上传脚本文件并执行 [from-50-init-k8s-ecs-freePwd.sh](from-50-init-k8s-ecs-freePwd.sh) 进行6个服务器的初始化和软件安装
3. 设置11-16服务器的harbor配置
   1. [copy-ca-11.sh](harbor%2Fcopy-ca-11.sh)
4. 进入11服务器/home/soft/kubekey/
   1. 设置 export KKZONE=cn
   2. 修改kk配置文件中的clb的ip为你的clb的新ip
   3. 执行 ./kk create cluster -f config-externalLoadbalancer.yaml
   4. 上边的命令应该会安装成功docker，这个时候进入50服务器，执行//home/soft/harbor/copy-ca-11.sh,添加11-16的harbor认证并重启他们的docker
   4. 查看部署情况命令
      1. kubectl logs -n kubesphere-system $(kubectl get pod -n kubesphere-system -l 'app in (ks-install, ks-installer)' -o jsonpath='{.items[0].metadata.name}') -f
      2. kubectl get pod -wA
      3. systemctl status kubelet
      4. journalctl -xeu kubelet
      5. tree /etc/kubernetes
      6. tree /etc/cni/net.d
5. kubectl create ns gg-admin
6. 安装nfs客户端pod(50和11-16服务器的nfs服务端、客户端安装ok。请参考语雀安装笔记)
   1. 查看nfs目录中的readme进行安装
7. 安装etcd helm install -n gg-admin gg-admin-etcd etcd/
8. 安装mysql helm install -n gg-admin gg-admin-mysql mysql/
9. 安装redis 
   1. cp -a redis/values-sentinel.yaml redis/values.yaml
   2. helm install -n gg-admin gg-admin-redis redis/
10. 部署 gg-admin 项目，执行[deploy-gg-admin-k8s.sh](deploy-gg-admin-k8s.sh)
    1. 可重复执行。后期版本迭代，记得修改yaml中的kubernetes.io/change-cause:，然后apply
11. 配置k8s网关和ingress路由，请查看[readme.md](ingress%2Freadme.md)
12. 配置阿里CLB监听11-13的端口(仅监听这3个服务器)
    1. 6443 TCP:6443
    2. gg-admin-kubesphere HTTP:30880
    3. gg-admin-api TCP:31352 (使用http不能连接成功,待后期尝试解决。)
    4. gg-admin-redis TCP:30379
    5. gg-admin-etcd TCP:31927
    6. gg-admin-mysql TCP:30306
13. 连接mysql，初始化数据库
14. 重启gg-admin，[deploy-gg-admin-k8s.sh](deploy-gg-admin-k8s.sh)。因为casbin服务需要重新从数据库中加载规则
15. 获取验证码、login 
16. k8sApi获取信息需要添加k8s角色
    1. kubectl create clusterrolebinding default-view --clusterrole=view --serviceaccount=gg-admin:default
    2. 请求接口/k8sApi/ns/GetPodsByNs可返回数据

### 将本地镜像打包导入到云harbor
```dockerfile

docker push 10.0.0.50:5443/gg-admin/gg-admin-k8s:api-admin-1.0
docker push 10.0.0.50:5443/gg-admin/gg-admin-k8s:api-admin8011-1.0
docker push 10.0.0.50:5443/gg-admin/gg-admin-k8s:rpc-auth-hub-1.0
docker push 10.0.0.50:5443/gg-admin/gg-admin-k8s:rpc-super-admin-1.0
docker push 10.0.0.50:5443/gg-admin/gg-admin-k8s:rpc-sys-1.0
docker push 10.0.0.50:5443/gg-admin/gg-admin-k8s:rpc-sys7011-1.0


docker save -o gg-admin-1.0.tar bd82d144e778 8a49f8ffc82d 89a327417f69 e7dffc4e0875 d8faf1e49701 c7d5b0eb2e6d
#云端可能需要修改tag
docker tag bd82d144e778 10.0.0.50:5443/gg-admin/gg-admin-k8s:rpc-sys7011-1.0    
docker tag 8a49f8ffc82d 10.0.0.50:5443/gg-admin/gg-admin-k8s:rpc-sys-1.0        
docker tag 89a327417f69 10.0.0.50:5443/gg-admin/gg-admin-k8s:rpc-super-admin-1.0
docker tag e7dffc4e0875 10.0.0.50:5443/gg-admin/gg-admin-k8s:rpc-auth-hub-1.0   
docker tag d8faf1e49701 10.0.0.50:5443/gg-admin/gg-admin-k8s:api-admin8011-1.0  
docker tag c7d5b0eb2e6d 10.0.0.50:5443/gg-admin/gg-admin-k8s:api-admin-1.0      

docker push 10.0.0.50:5443/gg-admin/gg-admin-k8s:rpc-sys7011-1.0    
docker push 10.0.0.50:5443/gg-admin/gg-admin-k8s:rpc-sys-1.0        
docker push 10.0.0.50:5443/gg-admin/gg-admin-k8s:rpc-super-admin-1.0
docker push 10.0.0.50:5443/gg-admin/gg-admin-k8s:rpc-auth-hub-1.0   
docker push 10.0.0.50:5443/gg-admin/gg-admin-k8s:api-admin8011-1.0  
docker push 10.0.0.50:5443/gg-admin/gg-admin-k8s:api-admin-1.0      


```