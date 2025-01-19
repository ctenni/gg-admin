#!/bin/bash

# wget http://192.168.0.9:8000/u-init-vim-ssh-root.sh
# chmod +x /home/soft/u-init-vim-ssh-root.sh

#源
sudo cp -a /etc/apt/sources.list /etc/apt/sources.list.bak

sudo sed -i "s@http://.*archive.ubuntu.com@https://mirrors.aliyun.com/@g" /etc/apt/sources.list
sudo sed -i "s@http://.*security.ubuntu.com@https://mirrors.aliyun.com/@g" /etc/apt/sources.list


#安装软件
apt update
apt install -y vim ssh lrzsz dstat bwm-ng net-tools tree curl openssl socat conntrack ebtables ipset ipvsadm  nfs-common docker.io

echo "改变ll命令的日期输出格式， 请执行下边的命令"
echo "echo \"alias ll='ls -l --time-style=+\\\"%Y-%m-%d %H:%M:%S\\\"'\" >> /etc/profile"
echo "source /etc/profile"