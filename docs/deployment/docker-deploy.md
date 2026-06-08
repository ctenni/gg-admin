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

### 4. 使用 Docker Compose 启动完整服务

```bash
# 使用 Docker Compose 一键启动所有服务（MySQL + Redis + Etcd + RPC + API）
docker-compose -f deploy/docker/docker-compose-docker.yaml up -d
```

> **注意**：`docker-compose-docker.yaml` 包含了完整的服务编排。如果只需要中间件（MySQL/Redis/Etcd），请使用精简版配置。

### 5. 构建并运行自定义镜像

如果需要构建自定义镜像：

```bash
# 构建所有服务镜像
docker-compose -f deploy/docker/docker-compose-docker.yaml build

# 启动服务
docker-compose -f deploy/docker/docker-compose-docker.yaml up -d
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
