###
使用 [nfs-subdir-external-provisioner](nfs-subdir-external-provisioner) 文件离线安装
cd ./nfs 
执行以下命令
```shell
helm install gg-admin-nfs-subdir-external-provisioner nfs-subdir-external-provisioner \
--set storageClass.name=gg-admin-nfs-sc \
--set nfs.server=10.0.0.50 --set nfs.path=/nfs/gg-admin \
--set storageClass.defaultClass=false \
-n gg-admin
```
### 记得关闭nfs服务器(10.0.0.50)的防火墙
### 记得关闭nfs服务器(10.0.0.50)的防火墙
### 记得关闭nfs服务器(10.0.0.50)的防火墙