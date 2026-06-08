# 手动部署指南

## 环境要求

- Go 1.23+
- MySQL 8.0+
- Redis 6.0+
- Etcd 3.5+

## 1. 安装中间件

### MySQL 8.0+

```bash
# Ubuntu/Debian
sudo apt install mysql-server-8.0
sudo systemctl start mysql

# 创建数据库和用户
mysql -u root -p < deploy/db/init/db-create.sql
```

### Redis 6.0+

```bash
# Ubuntu/Debian
sudo apt install redis-server
sudo systemctl start redis

# 配置密码
sudo sed -i 's/# requirepass foobared/requirepass Abc@123456/' /etc/redis/redis.conf
sudo systemctl restart redis
```

### Etcd 3.5+

```bash
# 下载 Etcd
wget https://github.com/etcd-io/etcd/releases/download/v3.5.0/etcd-v3.5.0-linux-amd64.tar.gz
tar xzf etcd-v3.5.0-linux-amd64.tar.gz
sudo mv etcd-v3.5.0-linux-amd64/etcd* /usr/local/bin/

# 启动 Etcd
etcd --data-dir /var/lib/etcd
```

## 2. 配置环境变量

```bash
cp .env.example .env
# 编辑 .env，修改为实际的数据库/Redis/Etcd 连接信息
```

## 3. 启动服务

```bash
# 启动系统管理服务
cd rpc/sys && go run sys.go -f etc/sys.yaml &

# 启动超管服务
cd rpc/superAdmin && go run superAdmin.go -f etc/superAdmin.yaml &

# 启动认证中心
cd rpc/authHub && go run authHub.go -f etc/authHub.yaml &

# 启动 K8s API 服务
cd rpc/k8sApi && go run k8sApi.go -f etc/k8sApi.yaml &

# 启动 API 网关
cd api/admin && go run admin.go -f etc/api-admin.yaml &
```

## 4. 验证

```bash
curl http://localhost:8010/ping
```

## 5. 使用 systemd 管理服务

创建 systemd 服务文件 `/etc/systemd/system/gg-admin-api.service`：

```ini
[Unit]
Description=gg-admin API Gateway
After=network.target

[Service]
Type=simple
User=gg-admin
WorkingDirectory=/opt/gg-admin/api/admin
ExecStart=/usr/local/go/bin/go run admin.go -f etc/api-admin.yaml
Restart=always

[Install]
WantedBy=multi-user.target
```

```bash
sudo systemctl daemon-reload
sudo systemctl enable gg-admin-api
sudo systemctl start gg-admin-api
```
