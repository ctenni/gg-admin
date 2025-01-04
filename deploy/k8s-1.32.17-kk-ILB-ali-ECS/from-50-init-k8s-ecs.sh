#!/bin/bash
echo '请将gg-admin项目上传到 /home/gg-admin 目录中'

set -e
DIRECTORY="/home/gg-admin"
if [ ! -d "$DIRECTORY" ]; then
    echo "$DIRECTORY 目录不存在！"
    exit 1
fi
# 继续执行脚本的其余部分
echo "$DIRECTORY 目录存在！"

echo '开始对处理 10.0.0.11 复制安装需要的文件 <-'

sshpass -p 'Abc@123456' ssh root@10.0.0.11 "mkdir -p /home/soft/kubekey"
sshpass -p 'Abc@123456' scp /home/soft/kubekey/kubekey-install-dir.zip root@10.0.0.11:/home/soft/kubekey/kubekey-install-dir.zip
sshpass -p 'Abc@123456' ssh root@10.0.0.11 "unzip -o /home/soft/kubekey/kubekey-install-dir.zip -d /home/soft/kubekey/"
sshpass -p 'Abc@123456' ssh root@10.0.0.11 "rm -f /home/soft/kubekey/kubekey-install-dir.zip"
sshpass -p 'Abc@123456' scp /home/soft/kubekey/kk root@10.0.0.11:/home/soft/kubekey/

sshpass -p 'Abc@123456' scp /home/gg-admin/deploy/k8s-1.32.17-kk-ILB-ali-ECS/kk/config-internalLoadbalancer.yaml root@10.0.0.11:/home/soft/kubekey/

echo '10.0.0.11 复制安装需要的文件ok'
echo ''


# 定义IP地址范围
START_IP=11
END_IP=16

# 定义常量
PASSWORD='Abc@123456'
SCP_FILE_DOCKER_COMPOSE='/home/soft/docker-compose'  # 确保路径正确
SCP_FILE_DOCKER_COMPOS_TO='/usr/local/bin/docker-compose'  # 确保路径正确
INIT_SCRIPT='/home/soft/u-init-vim-ssh-root.sh'

# 定义要写入 /etc/docker/daemon.json 的内容
DAEMON_JSON='{
  "log-opts": {
    "max-size": "5m",
    "max-file":"3"
  },
  "insecure-registries":["10.0.0.50:5443"],
  "exec-opts": ["native.cgroupdriver=systemd"]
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
docker-compose "$@"
'
DOCKER_DKSPV='
#!/bin/bash
docker-compose "$@"
'

echo '开始批量处理...'

for i in $(seq $START_IP $END_IP); do
    IP="10.0.0.$i"

    echo "开始处理 $IP <-"

    sshpass -p $PASSWORD ssh root@$IP "mkdir -p /home/soft/"
    sshpass -p $PASSWORD scp /home/gg-admin/deploy/k8s-1.32.17-kk-ILB-ali-ECS/u-init-vim-ssh-root.sh root@$IP:/home/soft/

    # SCP copy docker-compose to remote server
    sshpass -p $PASSWORD scp $SCP_FILE_DOCKER_COMPOSE root@$IP:$SCP_FILE_DOCKER_COMPOS_TO && \

    # Change permissions for docker-compose
    sshpass -p $PASSWORD ssh root@"$IP" "chmod +x $SCP_FILE_DOCKER_COMPOS_TO" && \

    # Create /etc/docker directory if not exists and write daemon.json
    sshpass -p $PASSWORD ssh root@"$IP" "mkdir -p /etc/docker && echo '$DAEMON_JSON' > /etc/docker/daemon.json" && \

    # Change permissions for init script and execute it
    sshpass -p $PASSWORD ssh root@"$IP" "chmod +x $INIT_SCRIPT" && \
    sshpass -p $PASSWORD ssh root@"$IP" "sh $INIT_SCRIPT"
    
    echo 'docker-compose 命令简化写入'
    sshpass -p $PASSWORD ssh root@$IP " echo '$DOCKER_DKC' > /usr/local/bin/dkc"
    sshpass -p $PASSWORD ssh root@$IP " echo '$DOCKER_DKB' > /usr/local/bin/dkb"
    sshpass -p $PASSWORD ssh root@$IP " echo '$DOCKER_DKS' > /usr/local/bin/dks"
    sshpass -p $PASSWORD ssh root@$IP " echo '$DOCKER_DKL' > /usr/local/bin/dkl"
    sshpass -p $PASSWORD ssh root@$IP " echo '$DOCKER_DKSPV' > /usr/local/bin/dkpv"
    sshpass -p $PASSWORD ssh root@$IP " chmod +x /usr/local/bin/dkc"
    sshpass -p $PASSWORD ssh root@$IP " chmod +x /usr/local/bin/dkb"
    sshpass -p $PASSWORD ssh root@$IP " chmod +x /usr/local/bin/dks"
    sshpass -p $PASSWORD ssh root@$IP " chmod +x /usr/local/bin/dkl"
    sshpass -p $PASSWORD ssh root@$IP " chmod +x /usr/local/bin/dkpv"


    echo "初始化安装软件ok $IP ->"
done

echo '所有服务器处理完毕。'