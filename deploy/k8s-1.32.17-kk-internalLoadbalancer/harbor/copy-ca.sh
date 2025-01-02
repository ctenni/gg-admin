#!/bin/bash
sshpass -p 'root' ssh root@10.0.0.11 'mkdir -p /etc/docker/certs.d/10.0.0.50:5443'
sleep 1
sshpass -p 'root' ssh root@10.0.0.12 'mkdir -p /etc/docker/certs.d/10.0.0.50:5443'
sleep 0.25
sshpass -p 'root' ssh root@10.0.0.13 'mkdir -p /etc/docker/certs.d/10.0.0.50:5443'
sleep 0.25
sshpass -p 'root' ssh root@10.0.0.16 'mkdir -p /etc/docker/certs.d/10.0.0.50:5443'
sleep 0.25
sshpass -p 'root' ssh root@10.0.0.17 'mkdir -p /etc/docker/certs.d/10.0.0.50:5443'
sleep 0.25
sshpass -p 'root' ssh root@10.0.0.18 'mkdir -p /etc/docker/certs.d/10.0.0.50:5443'
sleep 0.25
sshpass -p 'root' ssh root@10.0.0.21 'mkdir -p /etc/docker/certs.d/10.0.0.50:5443'
sleep 0.25
sshpass -p 'root' ssh root@10.0.0.22 'mkdir -p /etc/docker/certs.d/10.0.0.50:5443'
sleep 0.25
sshpass -p 'root' ssh root@10.0.0.23 'mkdir -p /etc/docker/certs.d/10.0.0.50:5443'
sleep 0.25

sshpass -p 'root' scp 10.0.0.50-harbor-ca.zip root@10.0.0.11:/etc/docker/certs.d/10.0.0.50:5443
sleep 0.25
sshpass -p 'root' scp 10.0.0.50-harbor-ca.zip root@10.0.0.12:/etc/docker/certs.d/10.0.0.50:5443
sleep 0.25
sshpass -p 'root' scp 10.0.0.50-harbor-ca.zip root@10.0.0.13:/etc/docker/certs.d/10.0.0.50:5443
sleep 0.25
sshpass -p 'root' scp 10.0.0.50-harbor-ca.zip root@10.0.0.16:/etc/docker/certs.d/10.0.0.50:5443
sleep 0.25
sshpass -p 'root' scp 10.0.0.50-harbor-ca.zip root@10.0.0.17:/etc/docker/certs.d/10.0.0.50:5443
sleep 0.25
sshpass -p 'root' scp 10.0.0.50-harbor-ca.zip root@10.0.0.18:/etc/docker/certs.d/10.0.0.50:5443
sleep 0.25
sshpass -p 'root' scp 10.0.0.50-harbor-ca.zip root@10.0.0.21:/etc/docker/certs.d/10.0.0.50:5443
sleep 0.25
sshpass -p 'root' scp 10.0.0.50-harbor-ca.zip root@10.0.0.22:/etc/docker/certs.d/10.0.0.50:5443
sleep 0.25
sshpass -p 'root' scp 10.0.0.50-harbor-ca.zip root@10.0.0.23:/etc/docker/certs.d/10.0.0.50:5443
sleep 0.25

sshpass -p 'root' ssh root@10.0.0.11 'yes A | unzip /etc/docker/certs.d/10.0.0.50:5443/10.0.0.50-harbor-ca.zip -d /etc/docker/certs.d/10.0.0.50:5443/'
sleep 0.25
sshpass -p 'root' ssh root@10.0.0.12 'yes A | unzip /etc/docker/certs.d/10.0.0.50:5443/10.0.0.50-harbor-ca.zip -d /etc/docker/certs.d/10.0.0.50:5443/'
sleep 0.25
sshpass -p 'root' ssh root@10.0.0.13 'yes A | unzip /etc/docker/certs.d/10.0.0.50:5443/10.0.0.50-harbor-ca.zip -d /etc/docker/certs.d/10.0.0.50:5443/'
sleep 0.25
sshpass -p 'root' ssh root@10.0.0.16 'unzip -o /etc/docker/certs.d/10.0.0.50:5443/10.0.0.50-harbor-ca.zip -d /etc/docker/certs.d/10.0.0.50:5443/'
sleep 0.25
sshpass -p 'root' ssh root@10.0.0.17 'unzip -o /etc/docker/certs.d/10.0.0.50:5443/10.0.0.50-harbor-ca.zip -d /etc/docker/certs.d/10.0.0.50:5443/'
sleep 0.25
sshpass -p 'root' ssh root@10.0.0.18 'unzip -o /etc/docker/certs.d/10.0.0.50:5443/10.0.0.50-harbor-ca.zip -d /etc/docker/certs.d/10.0.0.50:5443/'
sleep 0.25
sshpass -p 'root' ssh root@10.0.0.21 'unzip -o /etc/docker/certs.d/10.0.0.50:5443/10.0.0.50-harbor-ca.zip -d /etc/docker/certs.d/10.0.0.50:5443/'
sleep 0.25
sshpass -p 'root' ssh root@10.0.0.22 'unzip -o /etc/docker/certs.d/10.0.0.50:5443/10.0.0.50-harbor-ca.zip -d /etc/docker/certs.d/10.0.0.50:5443/'
sleep 0.25
sshpass -p 'root' ssh root@10.0.0.23 'unzip -o /etc/docker/certs.d/10.0.0.50:5443/10.0.0.50-harbor-ca.zip -d /etc/docker/certs.d/10.0.0.50:5443/'
sleep 0.25

sshpass -p 'root' ssh root@10.0.0.11 "sed -i 's/192.168.0.50/10.0.0.50/g' /etc/docker/daemon.json"
sleep 0.25
sshpass -p 'root' ssh root@10.0.0.12 "sed -i 's/192.168.0.50/10.0.0.50/g' /etc/docker/daemon.json"
sleep 0.25
sshpass -p 'root' ssh root@10.0.0.13 "sed -i 's/192.168.0.50/10.0.0.50/g' /etc/docker/daemon.json"
sleep 0.25
sshpass -p 'root' ssh root@10.0.0.16 "sed -i 's/192.168.0.50/10.0.0.50/g' /etc/docker/daemon.json"
sleep 0.25
sshpass -p 'root' ssh root@10.0.0.17 "sed -i 's/192.168.0.50/10.0.0.50/g' /etc/docker/daemon.json"
sleep 0.25
sshpass -p 'root' ssh root@10.0.0.18 "sed -i 's/192.168.0.50/10.0.0.50/g' /etc/docker/daemon.json"
sleep 0.25
sshpass -p 'root' ssh root@10.0.0.21 "sed -i 's/192.168.0.50/10.0.0.50/g' /etc/docker/daemon.json"
sleep 0.25
sshpass -p 'root' ssh root@10.0.0.22 "sed -i 's/192.168.0.50/10.0.0.50/g' /etc/docker/daemon.json"
sleep 0.25
sshpass -p 'root' ssh root@10.0.0.23 "sed -i 's/192.168.0.50/10.0.0.50/g' /etc/docker/daemon.json"
sleep 0.25

echo "10.0.0.11 daemon修改结果："
sshpass -p 'root' ssh root@10.0.0.11 "cat /etc/docker/daemon.json |grep insecure-registries"
sleep 0.25
echo "10.0.0.12 daemon修改结果："
sshpass -p 'root' ssh root@10.0.0.12 "cat /etc/docker/daemon.json |grep insecure-registries"
sleep 0.25
echo "10.0.0.13 daemon修改结果："
sshpass -p 'root' ssh root@10.0.0.13 "cat /etc/docker/daemon.json |grep insecure-registries"
sleep 0.25
echo "10.0.0.16 daemon修改结果："
sshpass -p 'root' ssh root@10.0.0.16 "cat /etc/docker/daemon.json |grep insecure-registries"
sleep 0.25
echo "10.0.0.17 daemon修改结果："
sshpass -p 'root' ssh root@10.0.0.17 "cat /etc/docker/daemon.json |grep insecure-registries"
sleep 0.25
echo "10.0.0.18 daemon修改结果："
sshpass -p 'root' ssh root@10.0.0.18 "cat /etc/docker/daemon.json |grep insecure-registries"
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


echo "开始重启 11 docker"
sshpass -p 'root' ssh root@10.0.0.11 "systemctl restart docker"
echo "重启结束，docker 状态"
sshpass -p 'root' ssh root@10.0.0.11 "systemctl status docker |grep Active:"
sleep 0.25

echo "开始重启 12 docker"
sshpass -p 'root' ssh root@10.0.0.12 "systemctl restart docker"
echo "重启结束，docker 状态"
sshpass -p 'root' ssh root@10.0.0.12 "systemctl status docker |grep Active:"
sleep 0.25

echo "开始重启 13 docker"
sshpass -p 'root' ssh root@10.0.0.13 "systemctl restart docker"
echo "重启结束，docker 状态"
sshpass -p 'root' ssh root@10.0.0.13 "systemctl status docker |grep Active:"
sleep 0.25

echo "开始重启 16 docker"
sshpass -p 'root' ssh root@10.0.0.16 "systemctl restart docker"
echo "重启结束，docker 状态"
sshpass -p 'root' ssh root@10.0.0.16 "systemctl status docker |grep Active:"
sleep 0.25

echo "开始重启 17 docker"
sshpass -p 'root' ssh root@10.0.0.17 "systemctl restart docker"
echo "重启结束，docker 状态"
sshpass -p 'root' ssh root@10.0.0.17 "systemctl status docker |grep Active:"
sleep 0.25

echo "开始重启 18 docker"
sshpass -p 'root' ssh root@10.0.0.18 "systemctl restart docker"
echo "重启结束，docker 状态"
sshpass -p 'root' ssh root@10.0.0.18 "systemctl status docker |grep Active:"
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

echo "登录 11 docker"
sshpass -p 'root' ssh root@10.0.0.11 "docker login -u admin -p HarborAbc@123456 10.0.0.50:5443"
sleep 1
echo "登录 12 docker"
sshpass -p 'root' ssh root@10.0.0.12 "docker login -u admin -p HarborAbc@123456 10.0.0.50:5443"
sleep 1
echo "登录 13 docker"
sshpass -p 'root' ssh root@10.0.0.13 "docker login -u admin -p HarborAbc@123456 10.0.0.50:5443"
sleep 1
echo "登录 16 docker"
sshpass -p 'root' ssh root@10.0.0.16 "docker login -u admin -p HarborAbc@123456 10.0.0.50:5443"
sleep 1
echo "登录 17 docker"
sshpass -p 'root' ssh root@10.0.0.17 "docker login -u admin -p HarborAbc@123456 10.0.0.50:5443"
sleep 1
echo "登录 18 docker"
sshpass -p 'root' ssh root@10.0.0.18 "docker login -u admin -p HarborAbc@123456 10.0.0.50:5443"
sleep 1
echo "登录 21 docker"
sshpass -p 'root' ssh root@10.0.0.21 "docker login -u admin -p HarborAbc@123456 10.0.0.50:5443"
sleep 1
echo "登录 22 docker"
sshpass -p 'root' ssh root@10.0.0.22 "docker login -u admin -p HarborAbc@123456 10.0.0.50:5443"
sleep 1
echo "登录 23 docker"
sshpass -p 'root' ssh root@10.0.0.23 "docker login -u admin -p HarborAbc@123456 10.0.0.50:5443"
sleep 1