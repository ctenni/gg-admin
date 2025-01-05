#!/bin/bash
sshpass -p 'root' ssh root@10.0.0.21 'mkdir -p /etc/docker/certs.d/10.0.0.50:5443'
sleep 0.25
sshpass -p 'root' ssh root@10.0.0.22 'mkdir -p /etc/docker/certs.d/10.0.0.50:5443'
sleep 0.25
sshpass -p 'root' ssh root@10.0.0.23 'mkdir -p /etc/docker/certs.d/10.0.0.50:5443'
sleep 0.25
sshpass -p 'root' ssh root@10.0.0.24 'mkdir -p /etc/docker/certs.d/10.0.0.50:5443'
sleep 0.25
sshpass -p 'root' ssh root@10.0.0.25 'mkdir -p /etc/docker/certs.d/10.0.0.50:5443'
sleep 0.25


sshpass -p 'root' scp 10.0.0.50-harbor-ca.zip root@10.0.0.21:/etc/docker/certs.d/10.0.0.50:5443
sleep 0.25
sshpass -p 'root' scp 10.0.0.50-harbor-ca.zip root@10.0.0.22:/etc/docker/certs.d/10.0.0.50:5443
sleep 0.25
sshpass -p 'root' scp 10.0.0.50-harbor-ca.zip root@10.0.0.23:/etc/docker/certs.d/10.0.0.50:5443
sleep 0.25
sshpass -p 'root' scp 10.0.0.50-harbor-ca.zip root@10.0.0.24:/etc/docker/certs.d/10.0.0.50:5443
sleep 0.25
sshpass -p 'root' scp 10.0.0.50-harbor-ca.zip root@10.0.0.25:/etc/docker/certs.d/10.0.0.50:5443
sleep 0.25


sshpass -p 'root' ssh root@10.0.0.21 'unzip -o /etc/docker/certs.d/10.0.0.50:5443/10.0.0.50-harbor-ca.zip -d /etc/docker/certs.d/10.0.0.50:5443/'
sleep 0.25
sshpass -p 'root' ssh root@10.0.0.22 'unzip -o /etc/docker/certs.d/10.0.0.50:5443/10.0.0.50-harbor-ca.zip -d /etc/docker/certs.d/10.0.0.50:5443/'
sleep 0.25
sshpass -p 'root' ssh root@10.0.0.23 'unzip -o /etc/docker/certs.d/10.0.0.50:5443/10.0.0.50-harbor-ca.zip -d /etc/docker/certs.d/10.0.0.50:5443/'
sleep 0.25
sshpass -p 'root' ssh root@10.0.0.24 'unzip -o /etc/docker/certs.d/10.0.0.50:5443/10.0.0.50-harbor-ca.zip -d /etc/docker/certs.d/10.0.0.50:5443/'
sleep 0.25
sshpass -p 'root' ssh root@10.0.0.25 'unzip -o /etc/docker/certs.d/10.0.0.50:5443/10.0.0.50-harbor-ca.zip -d /etc/docker/certs.d/10.0.0.50:5443/'
sleep 0.25


sshpass -p 'root' ssh root@10.0.0.21 "sed -i 's/192.168.0.50/10.0.0.50/g' /etc/docker/daemon.json"
sleep 0.25
sshpass -p 'root' ssh root@10.0.0.22 "sed -i 's/192.168.0.50/10.0.0.50/g' /etc/docker/daemon.json"
sleep 0.25
sshpass -p 'root' ssh root@10.0.0.23 "sed -i 's/192.168.0.50/10.0.0.50/g' /etc/docker/daemon.json"
sleep 0.25
sshpass -p 'root' ssh root@10.0.0.24 "sed -i 's/192.168.0.50/10.0.0.50/g' /etc/docker/daemon.json"
sleep 0.25
sshpass -p 'root' ssh root@10.0.0.25 "sed -i 's/192.168.0.50/10.0.0.50/g' /etc/docker/daemon.json"
sleep 0.25


echo "10.0.0.21 daemon修改结果："
sshpass -p 'root' ssh root@10.0.0.21 "cat /etc/docker/daemon.json |grep insecure-registries"
sleep 0.25
echo "10.0.0.22 daemon修改结果："
sshpass -p 'root' ssh root@10.0.0.22 "cat /etc/docker/daemon.json |grep insecure-registries"
sleep 0.25
echo "10.0.0.23 daemon修改结果："
sshpass -p 'root' ssh root@10.0.0.23 "cat /etc/docker/daemon.json |grep insecure-registries"
sleep 0.25
echo "10.0.0.24 daemon修改结果："
sshpass -p 'root' ssh root@10.0.0.24 "cat /etc/docker/daemon.json |grep insecure-registries"
sleep 0.25
echo "10.0.0.25 daemon修改结果："
sshpass -p 'root' ssh root@10.0.0.25 "cat /etc/docker/daemon.json |grep insecure-registries"
sleep 0.25



echo "开始重启 21 docker"
sshpass -p 'root' ssh root@10.0.0.21 "systemctl restart docker"
echo "重启结束，docker 状态"
sshpass -p 'root' ssh root@10.0.0.21 "systemctl status docker |grep Active:"
sleep 0.25

echo "开始重启 22 docker"
sshpass -p 'root' ssh root@10.0.0.22 "systemctl restart docker"
echo "重启结束，docker 状态"
sshpass -p 'root' ssh root@10.0.0.22 "systemctl status docker |grep Active:"
sleep 0.25

echo "开始重启 23 docker"
sshpass -p 'root' ssh root@10.0.0.23 "systemctl restart docker"
echo "重启结束，docker 状态"
sshpass -p 'root' ssh root@10.0.0.23 "systemctl status docker |grep Active:"

echo "开始重启 17 docker"
sshpass -p 'root' ssh root@10.0.0.24 "systemctl restart docker"
echo "重启结束，docker 状态"
sshpass -p 'root' ssh root@10.0.0.24 "systemctl status docker |grep Active:"
sleep 0.25

echo "开始重启 18 docker"
sshpass -p 'root' ssh root@10.0.0.25 "systemctl restart docker"
echo "重启结束，docker 状态"
sshpass -p 'root' ssh root@10.0.0.25 "systemctl status docker |grep Active:"
sleep 0.25



echo "登录 21 docker"
sshpass -p 'root' ssh root@10.0.0.21 "docker login -u admin -p HarborAbc@123456 10.0.0.50:5443"
sleep 1
echo "登录 22 docker"
sshpass -p 'root' ssh root@10.0.0.22 "docker login -u admin -p HarborAbc@123456 10.0.0.50:5443"
sleep 1
echo "登录 23 docker"
sshpass -p 'root' ssh root@10.0.0.23 "docker login -u admin -p HarborAbc@123456 10.0.0.50:5443"
sleep 1
echo "登录 17 docker"
sshpass -p 'root' ssh root@10.0.0.24 "docker login -u admin -p HarborAbc@123456 10.0.0.50:5443"
sleep 1
echo "登录 18 docker"
sshpass -p 'root' ssh root@10.0.0.25 "docker login -u admin -p HarborAbc@123456 10.0.0.50:5443"
sleep 1