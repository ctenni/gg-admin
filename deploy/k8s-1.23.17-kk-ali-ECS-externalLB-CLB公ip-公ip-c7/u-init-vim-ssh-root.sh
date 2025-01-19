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
yum install -y vim ssh lrzsz dstat bwm-ng net-tools tree curl openssl unzip socat conntrack ebtables ipset ipvsadm nfs-utils
sudo setenforce 0
getenforce
echo ''
echo 'SELINUX是否关闭↓↓↓'
echo ''
cat /etc/selinux/config |grep SELINUX=disabled
echo ''
echo 'SELINUX是否关闭↑↑↑'
echo ''

echo "改变ll命令的日期输出格式， 请执行下边的命令"
echo "echo \"alias ll='ls -l --time-style=+\\\"%Y-%m-%d %H:%M:%S\\\"'\" >> /etc/profile"
echo "source /etc/profile"