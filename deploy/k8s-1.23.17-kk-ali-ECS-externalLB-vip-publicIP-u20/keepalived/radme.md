### 文件位置
vim /etc/keepalived/keepalived.conf
systemctl restart keepalived
systemctl enable keepalived
systemctl status keepalived
### 配置型
2. interface eth0 #当前负载均衡器的网卡名称
2. unicast_src_ip #当前负载均衡器的 IP 地址。
3. unicast_peer #另一台负载均衡器的 IP 地址。
4. virtual_ipaddress # 用作浮动 IP 地址的虚拟 IP 地址