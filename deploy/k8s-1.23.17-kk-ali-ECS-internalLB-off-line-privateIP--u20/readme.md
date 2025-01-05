> 使用阿里云的ECS服务器  
> 操作系统20.40
```shell
root@node11:~# cat /etc/os-release 
NAME="Ubuntu"
VERSION="20.04.6 LTS (Focal Fossa)"
ID=ubuntu
ID_LIKE=debian
PRETTY_NAME="Ubuntu 20.04.6 LTS"
VERSION_ID="20.04"
HOME_URL="https://www.ubuntu.com/"
SUPPORT_URL="https://help.ubuntu.com/"
BUG_REPORT_URL="https://bugs.launchpad.net/ubuntu/"
PRIVACY_POLICY_URL="https://www.ubuntu.com/legal/terms-and-policies/privacy-policy"
VERSION_CODENAME=focal
UBUNTU_CODENAME=focal
```
> 私有ip 11-16(无公网ip)   
> 使用harbor 离线registry  
> 使用kk的内部负载模式

### 《注意》在50上边执行kk创建集群，会出现local-pv相关的pod创建失败
1. 解决
2. 使用50执行[from-50-init-k8s-ecs-freePwd.sh](from-50-init-k8s-ecs-freePwd.sh)，脚本之后，在10上边创建ssh公钥。然后ssh-copy-id 12-16 
3. 然后再10上边执行kk创建cluster。执行中使用kubectl get pod -wA，查看pod创建情况 
4. 关注calico 和 openebs-localpv-provisioner pod的创建情况。如果出现error说明创建失败