### 使用docker 部署 主机 redis mysql 监控
### 注意
```text
prometheus 使用docker-compose 部署,其中配置
extenal_links来连接各个exporter容器
```
### 参考
https://blog.csdn.net/qq_39093474/article/details/135890643
- 阿里官方
  [prometheus 监控文档 可观测监控 Prometheus 版操作指南接入数据](https://help.aliyun.com/zh/prometheus/user-guide/access-data)
### pc 监控输出容器
```dockerfile
docker run -itd --name node-exporter \
--restart=always -p 9100:9100 \
-v /proc:/host/proc:ro \
-v /sys:/host/sys:ro \
-v /:/rootfs:ro prom/node-exporter

# 加入pm网络
docker network connect pm-net node-exporter
```
### mysql 输出容器
- 创建prometheus监控sql用户并授权
```sql
CREATE USER 'exporter'@'localhost' IDENTIFIED BY '123456' WITH MAX_USER_CONNECTIONS 2;
GRANT PROCESS, REPLICATION CLIENT, SELECT ON *.* TO 'exporter'@'localhost';
```
- 测试中使用的是 [docker-compose-mysql-exporter.yml](docker-compose-mysql-exporter.yml) 配置文件[my.cnf](my.cnf)部署的
- 下边的命令是作者的，还没测试。
```dockerfile
docker run -itd --name mysqld-exporter \
--restart=always -p 9104:9104 \
-e DATA_SOURCE_NAME="exporter:123456@(:3306)/"  \
prom/mysqld-exporter
# 加入pm网络
docker network connect pm-net mysqld-exporter
```
### redis 输出容器
```dockerfile
#不带密码
docker run -itd --name redis-exporter -p 9121:9121 oliver006/redis_exporter --redis.addr redis://192.168.8.10:6379

# 绑定集群中一个redis实例就可以了
# 带密码
docker run -itd --name redis-exporter -p 9121:9121 oliver006/redis_exporter --redis.addr redis://192.168.8.10:6379 --redis.password 'mypassword'
# 加入pm网络
docker network connect pm-net redis-exporter
```

### 监控模板id
- 登录官网https://grafana.com 搜索。结果为dashboard的数据打开，页面右侧有《dashboard ID copied》
- grpc-go 14765
- 主机 监控模板id 8919
- 容器 监控模板id 179
- redis 监控模板id 763
- mysql 监控模板id 7362

### gg-admin相关服务监控
服务开启prometheus 数据端口，将服务容器加入到 pm-net 网络中
```dockerfile
docker network connect pm-net gg-admin-rpc-auth-hub
```