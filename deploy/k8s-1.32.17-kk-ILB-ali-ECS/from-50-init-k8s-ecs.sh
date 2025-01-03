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

echo '开始处理 10.0.0.11 <-'
sshpass -p 'Abc@123456' ssh root@10.0.0.11 "mkdir -p /home/soft/"
sshpass -p 'Abc@123456' scp /home/gg-admin/deploy/k8s-1.32.17-kk-ILB-ali-ECS/u-init-vim-ssh-root.sh root@10.0.0.11:/home/soft/

sshpass -p 'Abc@123456' scp docker-compose root@10.0.0.11:/usr/local/bin/docker-compose
sshpass -p 'Abc@123456' ssh root@10.0.0.11 "chmod +x /usr/local/bin/docker-compose"

sshpass -p 'Abc@123456' ssh root@10.0.0.11 "chmod +x /home/soft/u-init-vim-ssh-root.sh"
sshpass -p 'Abc@123456' ssh root@10.0.0.11 "sh /home/soft/u-init-vim-ssh-root.sh"

sshpass -p 'Abc@123456' ssh root@10.0.0.11 "mkdir -p /etc/docker"
sshpass -p 'Abc@123456' ssh root@10.0.0.11 "echo '{\"log-opts\": {\"max-size\": \"5m\",\"max-file\":\"3\"},\"insecure-registries\":[\"10.0.0.50:5443\"],\"exec-opts\": [\"native.cgroupdriver=systemd\"]}' > /etc/docker/daemon.json "

sshpass -p 'Abc@123456' ssh root@10.0.0.11 "mkdir -p /home/soft/kubekey"
sshpass -p 'Abc@123456' scp /home/soft/kubekey/kubekey-install-dir.zip root@10.0.0.11:/home/soft/kubekey/kubekey-install-dir.zip
sshpass -p 'Abc@123456' ssh root@10.0.0.11 "unzip -o /home/soft/kubekey/kubekey-install-dir.zip -d /home/soft/kubekey/"
sshpass -p 'Abc@123456' ssh root@10.0.0.11 "rm -f /home/soft/kubekey/kubekey-install-dir.zip"
sshpass -p 'Abc@123456' scp /home/soft/kubekey/kk root@10.0.0.11:/home/soft/kubekey/

sshpass -p 'Abc@123456' scp /home/gg-admin/deploy/k8s-1.32.17-kk-ILB-ali-ECS/kk/config-internalLoadbalancer.yaml root@10.0.0.11:/home/soft/kubekey/




echo '初始化安装软件ok 10.0.0.11 ->'