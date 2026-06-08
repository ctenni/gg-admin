# Manual Deployment Guide

## Requirements

- Go 1.23+
- MySQL 8.0+
- Redis 6.0+
- Etcd 3.5+

## 1. Install Middleware

### MySQL 8.0+

```bash
# Ubuntu/Debian
sudo apt install mysql-server-8.0
sudo systemctl start mysql

# Create database and user
mysql -u root -p < deploy/db/init/db-create.sql
```

### Redis 6.0+

```bash
# Ubuntu/Debian
sudo apt install redis-server
sudo systemctl start redis
```

### Etcd 3.5+

```bash
wget https://github.com/etcd-io/etcd/releases/download/v3.5.0/etcd-v3.5.0-linux-amd64.tar.gz
tar xzf etcd-v3.5.0-linux-amd64.tar.gz
sudo mv etcd-v3.5.0-linux-amd64/etcd* /usr/local/bin/
etcd --data-dir /var/lib/etcd
```

## 2. Configure Environment

```bash
cp .env.example .env
# Edit .env with your actual connection info
```

## 3. Start Services

```bash
cd rpc/sys && go run sys.go -f etc/sys.yaml &
cd rpc/superAdmin && go run superAdmin.go -f etc/superAdmin.yaml &
cd rpc/authHub && go run authHub.go -f etc/authHub.yaml &
cd rpc/k8sApi && go run k8sApi.go -f etc/k8sApi.yaml &
cd api/admin && go run admin.go -f etc/api-admin.yaml &
```

## 4. Verify

```bash
curl http://localhost:8010/ping
```
