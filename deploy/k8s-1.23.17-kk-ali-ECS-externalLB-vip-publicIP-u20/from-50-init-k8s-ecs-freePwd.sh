#!/bin/bash
sleep 2

set -e
DIRECTORY="/home/gg-admin"
if [ ! -d "$DIRECTORY" ]; then
    echo "$DIRECTORY 目录不存在！"
    echo '请将gg-admin项目上传到 /home/gg-admin 目录中'
    exit 1
fi

SSH_ID_RSA="/root/.ssh/id_rsa.pub"
SSH_ID_RSA_PUB="/root/.ssh/id_rsa.pub"
if [ ! -f $SSH_ID_RSA  ] || [ ! -f $SSH_ID_RSA_PUB ]; then
  echo "请先执行 ssh-keygen 生成公钥"
  exit 1
fi

# 定义IP地址范围
START_IP=(11 12 13 14 15 16 18 19)
#END_IP=19
echo "开始批量处理... $START_IP ---> $END_IP"

# 当前脚本使用到的配置文件的目录
CURRENT_DEPLOY_FILE_DIR="/home/gg-admin/deploy/k8s-1.23.17-kk-ali-ECS-externallLB-vip-publicIP-u20"
INIT_SCRIPT="u-init-vim-ssh-root.sh"
SCP_TO_FILE="/home/soft"
# 定义常量
SCP_FILE_DOCKER_COMPOSE='/home/soft/docker-compose'  # 确保路径正确
SCP_FILE_DOCKER_COMPOS_TO='/usr/local/bin/docker-compose'  # 确保路径正确

# 定义要写入 /etc/docker/daemon.json 的内容
DAEMON_JSON='{
  "log-opts": {
    "max-size": "5m",
    "max-file":"3"
  },
  "insecure-registries":["10.0.0.50:5443"]
}'
# docker-compse 命令简化
DOCKER_DKC='
#!/bin/bash
docker-compose "$@"
'
DOCKER_DKB='
#!/bin/bash
docker exec -it "$@" bash
'
DOCKER_DKS='
#!/bin/bash
docker-compose "$@"
'
DOCKER_DKL='
#!/bin/bash
docker logs -f "$@"
'
DOCKER_DKSPV='
#!/bin/bash
docker system prune --volumes "$@"
'

#for i in $(seq $START_IP $END_IP); do
for i in  "${START_IP[@]}"; do
    IP="10.0.0.$i"

    echo "开始处理 $IP 复制公钥<-"
    echo "清除10.0.0.11 known_hosts"
    ssh-keygen -f "/root/.ssh/known_hosts" -R $IP
    echo "复制公钥到：$IP"
    ssh-copy-id $IP
done

#for i in $(seq $START_IP $END_IP); do
for i in  "${START_IP[@]}"; do
    IP="10.0.0.$i"

    echo "开始处理 $IP 安装软件<-"

    ssh root@$IP "mkdir -p /home/soft/"
    scp $CURRENT_DEPLOY_FILE_DIR/$INIT_SCRIPT root@$IP:$SCP_TO_FILE
    ssh root@$IP "chmod +x $SCP_TO_FILE/$INIT_SCRIPT"
    ssh root@$IP "sh $SCP_TO_FILE/$INIT_SCRIPT"

    # SCP copy docker-compose to remote server
    scp $SCP_FILE_DOCKER_COMPOSE root@$IP:$SCP_FILE_DOCKER_COMPOS_TO

    # Change permissions for docker-compose
    ssh root@$IP "chmod +x $SCP_FILE_DOCKER_COMPOS_TO"

    # Create /etc/docker directory if not exists and write daemon.json
    ssh root@$IP "mkdir -p /etc/docker && echo '$DAEMON_JSON' > /etc/docker/daemon.json"

    echo 'docker-compose 命令简化写入'
    ssh root@$IP " echo '$DOCKER_DKC' > /usr/local/bin/dkc"
    ssh root@$IP " echo '$DOCKER_DKB' > /usr/local/bin/dkb"
    ssh root@$IP " echo '$DOCKER_DKS' > /usr/local/bin/dks"
    ssh root@$IP " echo '$DOCKER_DKL' > /usr/local/bin/dkl"
    ssh root@$IP " echo '$DOCKER_DKSPV' > /usr/local/bin/dkpv"
    ssh root@$IP " chmod +x /usr/local/bin/dkc"
    ssh root@$IP " chmod +x /usr/local/bin/dkb"
    ssh root@$IP " chmod +x /usr/local/bin/dks"
    ssh root@$IP " chmod +x /usr/local/bin/dkl"
    ssh root@$IP " chmod +x /usr/local/bin/dkpv"


    echo "初始化安装软件ok $IP ->"
done
echo '所有服务器，初始化、软甲安装完毕。'

echo '备份->复制->重启 haproxy keepalived 服务器 -->'
#当前时间戳
FORMATTED_DATE=$(date +"%Y%m%d%H%M%S")
VIP_IP=(18 19)
for i in "${VIP_IP[@]}"; do
    IP="10.0.0.$i"

    ssh root@$IP "cp -a /etc/haproxy/haproxy.cfg /etc/haproxy/haproxy.cfg.$FORMATTED_DATE"
    ssh root@$IP "cp -a  /etc/keepalived/keepalived.conf /etc/keepalived/keepalived.conf.$FORMATTED_DATE"
    scp $CURRENT_DEPLOY_FILE_DIR/haproxy/haproxy.cfg root@$IP:/etc/haproxy/haproxy.cfg
    scp $CURRENT_DEPLOY_FILE_DIR/keepalived/keepalived-$i.conf root@$IP:/etc/keepalived/keepalived.conf
    ssh root@$IP "systemctl restart haproxy"
    ssh root@$IP "systemctl status haproxy | grep Active -B 2 -A 2"
    ssh root@$IP "systemctl restart keepalived"
    ssh root@$IP "systemctl status keepalived | grep Active -B 2 -A 2"
done
echo '备份->复制->重启 haproxy keepalived 服务器 ok <--'

echo '开始对处理 10.0.0.11 复制安装需要的文件 <-'
ssh root@10.0.0.11 "mkdir -p /home/soft/kubekey"
scp /home/soft/kubekey/kubekey-install-dir.zip root@10.0.0.11:/home/soft/kubekey/kubekey-install-dir.zip
ssh root@10.0.0.11 "unzip -o /home/soft/kubekey/kubekey-install-dir.zip -d /home/soft/kubekey/"
ssh root@10.0.0.11 "rm -f /home/soft/kubekey/kubekey-install-dir.zip"
scp /home/soft/kubekey/kk root@10.0.0.11:/home/soft/kubekey/

scp $CURRENT_DEPLOY_FILE_DIR/kk/config-externalLoadbalancer-vip.yaml root@10.0.0.11:/home/soft/kubekey/

echo '10.0.0.11 复制安装需要的文件ok'
#echo '安装kk 请使用 export KKZONE=cn'
echo "kubectl logs -n kubesphere-system $(kubectl get pod -n kubesphere-system -l 'app in (ks-install, ks-installer)' -o jsonpath='{.items[0].metadata.name}') -f "
echo "kubectl get pod -wA"
