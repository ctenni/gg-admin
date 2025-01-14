#!/bin/bash

# wget http://192.168.0.9:8000/u-init-vim-ssh-root.sh
# chmod +x /home/soft/u-init-vim-ssh-root.sh

#源
#sudo cp -a /etc/apt/sources.list /etc/apt/sources.list.bak
#
#sudo sed -i "s@http://.*archive.ubuntu.com@https://mirrors.aliyun.com/@g" /etc/apt/sources.list
#sudo sed -i "s@http://.*security.ubuntu.com@https://mirrors.aliyun.com/@g" /etc/apt/sources.list


#安装软件
yum update -y
yum install -y vim ssh lrzsz dstat bwm-ng net-tools tree curl openssl unzip socat conntrack ebtables ipset ipvsadm  nfs-common docker.io
sudo setenforce 0
getenforce
echo ''
echo 'SELINUX是否关闭↓↓↓'
echo ''
cat /etc/selinux/config |grep SELINUX=disabled
echo ''
echo 'SELINUX是否关闭↑↑↑'
echo ''

#curl -SL https://github.com/docker/compose/releases/download/v2.32.0/docker-compose-linux-x86_64 -o /usr/local/bin/docker-compose
#chmod +x /usr/local/bin/docker-compose
#ssh配置
#sed -i 's/#PermitRootLogin prohibit-password/PermitRootLogin yes/g' /etc/ssh/sshd_config
#systemctl restart ssh