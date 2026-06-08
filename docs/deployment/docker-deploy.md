# Docker 部署指南

## 前置条件

- Docker 20.10+
- Docker Compose 2.0+

## 快速启动

### 1. 配置环境变量

```bash
cp .env.example .env
# 编辑 .env，修改为实际的数据库/Redis/Etcd 连接信息
```

### 2. 启动中间件

使用 Docker Compose 一键启动 MySQL + Redis + Etcd：

```bash
docker-compose -f deploy/docker/docker-compose-docker.yaml up -d
```

### 3. 初始化数据库

```bash
# 创建数据库和用户
mysql -u root -p < deploy/db/init/db-create.sql
```

### 4. 启动服务

依次启动各 RPC 服务：

```bash
# 启动系统管理服务
cd rpc/sys && go run sys.go -f etc/sys.yaml

# 启动超管服务
cd rpc/superAdmin && go run superAdmin.go -f etc/superAdmin.yaml

# 启动认证中心
cd rpc/authHub && go run authHub.go -f etc/authHub.yaml

# 启动 K8s API 服务
cd rpc/k8sApi && go run k8sApi.go -f etc/k8sApi.yaml

# 启动 API 网关
cd api/admin && go run admin.go -f etc/api-admin.yaml
```

### 5. 访问

API 网关默认运行在 `http://localhost:8010`

## 构建镜像

```bash
# 构建 API 网关镜像
docker build -t gg-admin-api:latest -f api/admin/Dockerfile .

# 构建 RPC 服务镜像
docker build -t gg-admin-sys:latest -f rpc/sys/Dockerfile .
docker build -t gg-admin-superadmin:latest -f rpc/superAdmin/Dockerfile .
docker build -t gg-admin-authhub:latest -f rpc/authHub/Dockerfile .
docker build -t gg-admin-k8sapi:latest -f rpc/k8sApi/Dockerfile .
```

## 使用 Docker Compose 完整部署

```yaml
# docker-compose.yml 示例
version: '3.8'

services:
  mysql:
    image: mysql:8.0
    environment:
      MYSQL_ROOT_PASSWORD: root
      MYSQL_DATABASE: gg_admin
      MYSQL_USER: gg_admin
      MYSQL_PASSWORD: gg_admin
    ports:
      - "3306:3306"

  redis:
    image: redis:6.0
    command: redis-server --requirepass Abc@123456
    ports:
      - "6379:6379"

  etcd:
    image: bitnami/etcd:3.5
    environment:
      ALLOW_NONE_AUTHENTICATION: "yes"
    ports:
      - "2379:2379"
```

## 常见问题

### 端口冲突

如果默认端口被占用，修改 `.env` 中的端口配置，并同步更新各服务的 yaml 配置文件。

### 数据库连接失败

确认 MySQL 容器已启动，且连接信息（主机、端口、用户名、密码）与 `.env` 配置一致。
