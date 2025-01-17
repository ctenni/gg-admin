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
      1. ssh-keygen -f "/root/.ssh/known_hosts" -R "10.0.0.11"
   3. 公钥，发送到11-16服务器
      1. ssh-copy-id 10.0.0.11
   4. 上传脚本文件并执行 [from-50-init-k8s-ecs-freePwd.sh](from-50-init-k8s-ecs-freePwd.sh) 进行6个服务器的初始化和软件安装
2. 设置11-16服务器的harbor配置
   1. [copy-ca-11.sh](harbor%2Fcopy-ca-11.sh)
3. 进入11服务器/home/soft/kubekey/
   3. 设置 export KKZONE=cn
   4. 执行 kk create cluster -f config-externalLoadbalancer.yaml
   5. 查看部署情况命令
      1. kubectl logs -n kubesphere-system $(kubectl get pod -n kubesphere-system -l 'app in (ks-install, ks-installer)' -o jsonpath='{.items[0].metadata.name}') -f
      2. kubectl get pod -wA
      3. systemctl status kubelet
      4. journalctl -xeu kubelet
      5. tree /etc/kubernetes
      6. tree /etc/cni/net.d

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