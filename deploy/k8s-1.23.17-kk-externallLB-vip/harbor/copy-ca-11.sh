#!/bin/bash
TARGET_IPS=(11 12 13 14 15 16,26)
DOCKER_DAEMO_JSON='{
  "log-opts": {
    "max-size": "5m",
    "max-file":"3"
  },
  "insecure-registries":["10.0.0.50:5443"],
  "exec-opts": ["native.cgroupdriver=systemd"]
}'

for i in ${TARGET_IPS[@]}; do
    IP="10.0.0.$i"

    ssh-copy-id $IP

    echo "开始复制 ca 到 $IP"
    ssh root@$IP 'mkdir -p /etc/docker/certs.d/10.0.0.50:5443'
    scp 10.0.0.50-harbor-ca.zip root@$IP:/etc/docker/certs.d/10.0.0.50:5443
    sleep 0.25
    echo "开始解压 ca 到 $i"
    ssh root@$IP 'unzip -o /etc/docker/certs.d/10.0.0.50:5443/10.0.0.50-harbor-ca.zip -d /etc/docker/certs.d/10.0.0.50:5443/'
    ssh root@$IP "echo '$DOCKER_DAEMO_JSON' > /etc/docker/daemon.json"
    echo "重启 $IP docker"
    ssh root@$IP "systemctl restart docker"
    echo "查看 $IP docker 状态"
    ssh root@$IP "systemctl status docker |grep Active:"
    echo "登录 $IP docker"
    ssh root@$IP "docker login -u admin -p HarborAbc@123456 10.0.0.50:5443"
done
