### 参考
1.  https://kubesphere.io/zh/docs/v3.3/installing-on-linux/high-availability-configurations/set-up-ha-cluster-using-keepalived-haproxy/
### 安装
1. 安装
   1. apt install keepalived haproxy psmisc -y / yum install keepalived haproxy psmisc -y
   2. systemctl restart haproxy
   3. systemctl enable haproxy
   4. systemctl restart keepalived
   5. systemctl enable keepalived
2. 验证高可用 ip a可以看到《secondary网卡》
   1. 可看到如下网卡信息
   2. inet 10.0.0.21/24 scope global secondary ens33
   3. valid_lft forever preferred_lft forever
3. 转移vip
   1. 当前节点执行，systemctl stop haproxy
   2. 当前节点的《secondary网卡》已经消失
   3. 在另外一台haproxy服务的节点上可看到《secondary网卡》