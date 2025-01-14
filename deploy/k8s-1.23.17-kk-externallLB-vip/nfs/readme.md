###
使用 [nfs-subdir-external-provisioner](nfs-subdir-external-provisioner) 文件骄傲离线安装
```shell
helm install gg-admin-nfs-subdir-external-provisioner nfs-subdir-external-provisioner -n gg-admin
helm upgrade gg-admin-nfs-subdir-external-provisioner nfs-subdir-external-provisioner -n gg-admin
helm uninstall gg-admin-nfs-subdir-external-provisioner -n gg-admin

helm install gg-admin-nfs-subdir-external-provisioner nfs-subdir-external-provisioner \
--set storageClass.name=gg-admin-nfs-sc --set storageClass.create=false \
--set nfs.server=192.168.0.50 --set nfs.path=/nfs/gg-admin \
--set storageClass.defaultClass=false \
-n gg-admin
```