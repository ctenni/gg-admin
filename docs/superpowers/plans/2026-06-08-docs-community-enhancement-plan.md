# 文档与社区完善 实现计划

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 逐步完善 gg-admin 的 API 文档、贡献指南、部署文档和架构设计文档

**Architecture:** 4 个阶段按序执行：Swagger API 文档 → 贡献指南和 Issue 模板 → 部署文档 → 架构设计文档。每个阶段完成后验证质量再进入下一阶段。

**Tech Stack:** Go 1.23, go-zero 1.7, goctl, Markdown, Mermaid

**Design doc:** `docs/superpowers/specs/2026-06-08-docs-community-enhancement-design.md`

---

### Task 1: 生成 Swagger API 文档

**Files:**
- Create: `api/admin/swagger/swagger.json`
- Modify: `api/admin/internal/handler/routes.go`
- Modify: `README.md`

- [ ] **Step 1: 检查 goctl 版本和 .api 文件**

```bash
goctl --version
Get-ChildItem -LiteralPath "D:\workspace\go\gg-admin\api\admin\desc" -Filter "*.api" | Select-Object Name
```

- [ ] **Step 2: 生成 Swagger JSON**

```bash
cd D:\workspace\go\gg-admin\api\admin
goctl api swagger -api desc/admin.api -dir swagger
```

- [ ] **Step 3: 确认 swagger.json 已生成**

```bash
Test-Path -LiteralPath "D:\workspace\go\gg-admin\api\admin\swagger\swagger.json"
```

- [ ] **Step 4: 在 routes.go 中添加 Swagger 静态文件路由**

读取 `api/admin/internal/handler/routes.go`，在路由注册代码中添加：

```go
package handler

import (
    "net/http"

    "github.com/zeromicro/go-zero/rest"
)

func RegisterHandlers(server *rest.Server, serverCtx *svc.ServiceContext) {
    // Swagger 静态文件服务
    server.AddRoute(rest.Route{
        Method:  http.MethodGet,
        Path:    "/swagger",
        Handler: func(w http.ResponseWriter, r *http.Request) {
            http.ServeFile(w, r, "swagger/swagger.json")
        },
    })

    // 已有路由...
}
```

- [ ] **Step 5: 更新 README.md 中的 API 文档说明**

在 README.md 中更新 API 文档部分，确保访问路径正确。

- [ ] **Step 6: 提交**

```bash
git add api/admin/swagger/ api/admin/internal/handler/routes.go README.md
git commit -m "docs: 生成 Swagger API 文档并配置路由"
```

---

### Task 2: 完善 CONTRIBUTING.md

**Files:**
- Modify: `CONTRIBUTING.md`

- [ ] **Step 1: 读取当前 CONTRIBUTING.md**

```bash
Get-Content -LiteralPath "D:\workspace\go\gg-admin\CONTRIBUTING.md"
```

- [ ] **Step 2: 完善 CONTRIBUTING.md**

将 CONTRIBUTING.md 替换为以下内容：

```markdown
# 贡献指南

感谢你对 gg-admin 的关注！

## 开发环境搭建

### 环境要求

- Go 1.23+
- MySQL 8.0+
- Redis 6.0+
- Etcd 3.5+

### 本地开发

1. 复制环境变量模板：`cp .env.example .env`
2. 修改 `.env` 中的数据库/Redis/Etcd 连接信息
3. 启动中间件：`docker-compose -f deploy/docker/docker-compose-docker.yaml up -d`
4. 启动 RPC 服务：
   - `cd rpc/sys && go run sys.go -f etc/sys.yaml`
   - `cd rpc/superAdmin && go run superAdmin.go -f etc/superAdmin.yaml`
   - `cd rpc/authHub && go run authHub.go -f etc/authHub.yaml`
   - `cd rpc/k8sApi && go run k8sApi.go -f etc/k8sApi.yaml`
5. 启动 API 网关：`cd api/admin && go run admin.go -f etc/api-admin.yaml`

## 提交 Issue

- 使用 Bug Report 模板提交缺陷
- 使用 Feature Request 模板提交功能建议
- 在提交前搜索已有的 Issue，避免重复

## 提交 Pull Request

1. Fork 本仓库
2. 创建功能分支：`git checkout -b feature/your-feature`
3. 提交代码：`git commit -m "feat: 添加某功能"`
4. 推送分支：`git push origin feature/your-feature`
5. 创建 Pull Request 到 `dev` 分支

### Commit 规范

使用 [Conventional Commits](https://www.conventionalcommits.org/)：

- `feat:` 新功能
- `fix:` 修复 bug
- `docs:` 文档变更
- `chore:` 构建/工具/配置变更
- `refactor:` 重构
- `test:` 测试相关
- `style:` 代码格式调整

### 代码规范

- 遵循 Go 官方代码规范
- 通过 `go vet` 和 `golangci-lint` 检查
- 所有公开函数和类型必须有注释
- 错误处理使用项目统一的 `errorx` 错误码体系

### 文档规范

- 新增功能需同步更新相关文档
- 文档使用中文编写，关键文档提供英文版本
- 使用 Mermaid 图表辅助说明架构和流程

## 分支策略

- `master` — 稳定版本，从 dev 合并
- `dev` — 开发主分支
- `feature/*` — 功能分支
- `fix/*` — 修复分支
```

- [ ] **Step 3: 提交**

```bash
git add CONTRIBUTING.md
git commit -m "docs: 完善 CONTRIBUTING.md（开发环境搭建/代码规范/分支策略）"
```

---

### Task 3: 添加 Issue 和 PR 模板

**Files:**
- Create: `.github/ISSUE_TEMPLATE/bug_report.md`
- Create: `.github/ISSUE_TEMPLATE/feature_request.md`
- Create: `.github/PULL_REQUEST_TEMPLATE.md`

- [ ] **Step 1: 创建 .github 目录**

```bash
New-Item -ItemType Directory -Path "D:\workspace\go\gg-admin\.github\ISSUE_TEMPLATE" -Force
```

- [ ] **Step 2: 创建 Bug Report 模板**

写入 `.github/ISSUE_TEMPLATE/bug_report.md`：

```markdown
---
name: Bug 报告
about: 提交 Bug 帮助我们改进
title: "[BUG] "
labels: bug
assignees: ''
---

## 描述 Bug

清晰简洁地描述这个 Bug 是什么。

## 复现步骤

1. 访问 '...'
2. 点击 '....'
3. 滚动到 '....'
4. 看到错误

## 期望行为

清晰简洁地描述你期望发生的事情。

## 截图

如果适用，添加截图帮助解释问题。

## 环境信息

- 操作系统: [例如 Windows 10, Ubuntu 22.04]
- Go 版本: [例如 1.23]
- 部署方式: [Docker / 手动部署 / K8s]

## 附加信息

添加任何其他关于问题的上下文。
```

- [ ] **Step 3: 创建 Feature Request 模板**

写入 `.github/ISSUE_TEMPLATE/feature_request.md`：

```markdown
---
name: 功能建议
about: 为这个项目提出一个想法
title: "[FEATURE] "
labels: enhancement
assignees: ''
---

## 你的功能建议是否与某个问题相关？请描述

清晰简洁地描述问题是什么。例如：当 [...] 时，我总是感到困扰。

## 描述你想要的解决方案

清晰简洁地描述你希望发生的事情。

## 描述你考虑过的替代方案

清晰简洁地描述你考虑过的任何替代解决方案或功能。

## 附加信息

添加任何其他上下文或关于功能请求的截图。
```

- [ ] **Step 4: 创建 PR 模板**

写入 `.github/PULL_REQUEST_TEMPLATE.md`：

```markdown
## 描述

请包含变更的摘要以及解决的问题。也请包含相关的动机和上下文。

Fixes #(issue)

## 变更类型

- [ ] Bug 修复
- [ ] 新功能
- [ ] 文档更新
- [ ] 重构
- [ ] 其他（请说明）

## 测试

- [ ] 本地测试通过
- [ ] 相关测试已添加/更新

## 检查清单

- [ ] 我的代码遵循项目的代码风格
- [ ] 我已经自审查了自己的代码
- [ ] 我的变更不会产生新的警告
- [ ] 我已经添加了测试来证明我的修复有效或功能正常工作
- [ ] 新增功能已同步更新文档

## 截图（可选）
```

- [ ] **Step 5: 提交**

```bash
git add .github/
git commit -m "docs: 添加 Issue 和 PR 模板"
```

---

### Task 4: 编写 Docker 部署文档

**Files:**
- Create: `docs/deployment/docker-deploy.md`
- Create: `docs/deployment/docker-deploy.en.md`

- [ ] **Step 1: 创建 docs/deployment 目录**

```bash
New-Item -ItemType Directory -Path "D:\workspace\go\gg-admin\docs\deployment" -Force
```

- [ ] **Step 2: 编写 Docker 部署指南（中文）**

写入 `docs/deployment/docker-deploy.md`：

```markdown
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
```

- [ ] **Step 3: 编写 Docker 部署指南（英文）**

写入 `docs/deployment/docker-deploy.en.md`：

```markdown
# Docker Deployment Guide

## Prerequisites

- Docker 20.10+
- Docker Compose 2.0+

## Quick Start

### 1. Configure Environment Variables

```bash
cp .env.example .env
# Edit .env with your actual database/Redis/Etcd connection info
```

### 2. Start Middleware

Start MySQL + Redis + Etcd with Docker Compose:

```bash
docker-compose -f deploy/docker/docker-compose-docker.yaml up -d
```

### 3. Initialize Database

```bash
mysql -u root -p < deploy/db/init/db-create.sql
```

### 4. Start Services

Start RPC services in order:

```bash
cd rpc/sys && go run sys.go -f etc/sys.yaml
cd rpc/superAdmin && go run superAdmin.go -f etc/superAdmin.yaml
cd rpc/authHub && go run authHub.go -f etc/authHub.yaml
cd rpc/k8sApi && go run k8sApi.go -f etc/k8sApi.yaml
cd api/admin && go run admin.go -f etc/api-admin.yaml
```

### 5. Access

API gateway runs at `http://localhost:8010`
```

- [ ] **Step 4: 提交**

```bash
git add docs/deployment/
git commit -m "docs: 添加 Docker 部署指南（中英双语）"
```

---

### Task 5: 编写 K8s 部署文档

**Files:**
- Create: `docs/deployment/k8s-deploy.md`
- Create: `docs/deployment/k8s-deploy.en.md`

- [ ] **Step 1: 编写 K8s 部署指南（中文）**

写入 `docs/deployment/k8s-deploy.md`：

```markdown
# Kubernetes 部署指南

## 前置条件

- Kubernetes 1.20+
- kubectl 已配置

## 部署步骤

### 1. 创建命名空间

```bash
kubectl create namespace gg-admin
```

### 2. 部署 MySQL

```bash
kubectl apply -f deploy/k8s/yaml/mysql.yaml -n gg-admin
```

### 3. 部署 Redis

```bash
kubectl apply -f deploy/k8s/yaml/redis.yaml -n gg-admin
```

### 4. 部署 RPC 服务

```bash
# 部署系统管理服务
kubectl apply -f deploy/k8s/yaml/sys.yaml -n gg-admin

# 部署超管服务
kubectl apply -f deploy/k8s/yaml/superadmin.yaml -n gg-admin

# 部署认证中心
kubectl apply -f deploy/k8s/yaml/authhub.yaml -n gg-admin

# 部署 K8s API 服务
kubectl apply -f deploy/k8s/yaml/k8sapi.yaml -n gg-admin
```

### 5. 部署 API 网关

```bash
kubectl apply -f deploy/k8s/yaml/api-admin.yaml -n gg-admin
```

### 6. 验证部署

```bash
kubectl get pods -n gg-admin
kubectl get svc -n gg-admin
```

## 配置说明

所有服务的配置通过 ConfigMap 管理，敏感信息通过 Secret 注入。部署前需修改以下配置：

- `deploy/k8s/yaml/*.yaml` 中的镜像地址
- ConfigMap 中的数据库连接信息
- Secret 中的密码

## 扩缩容

```bash
# 扩缩 API 网关
kubectl scale deployment api-admin --replicas=3 -n gg-admin
```
```

- [ ] **Step 2: 编写 K8s 部署指南（英文）**

写入 `docs/deployment/k8s-deploy.en.md`：

```markdown
# Kubernetes Deployment Guide

## Prerequisites

- Kubernetes 1.20+
- kubectl configured

## Deployment Steps

### 1. Create Namespace

```bash
kubectl create namespace gg-admin
```

### 2. Deploy MySQL

```bash
kubectl apply -f deploy/k8s/yaml/mysql.yaml -n gg-admin
```

### 3. Deploy Redis

```bash
kubectl apply -f deploy/k8s/yaml/redis.yaml -n gg-admin
```

### 4. Deploy RPC Services

```bash
kubectl apply -f deploy/k8s/yaml/sys.yaml -n gg-admin
kubectl apply -f deploy/k8s/yaml/superadmin.yaml -n gg-admin
kubectl apply -f deploy/k8s/yaml/authhub.yaml -n gg-admin
kubectl apply -f deploy/k8s/yaml/k8sapi.yaml -n gg-admin
```

### 5. Deploy API Gateway

```bash
kubectl apply -f deploy/k8s/yaml/api-admin.yaml -n gg-admin
```

### 6. Verify Deployment

```bash
kubectl get pods -n gg-admin
kubectl get svc -n gg-admin
```
```

- [ ] **Step 3: 提交**

```bash
git add docs/deployment/
git commit -m "docs: 添加 K8s 部署指南（中英双语）"
```

---

### Task 6: 编写手动部署文档

**Files:**
- Create: `docs/deployment/manual-deploy.md`
- Create: `docs/deployment/manual-deploy.en.md`

- [ ] **Step 1: 编写手动部署指南（中文）**

写入 `docs/deployment/manual-deploy.md`：

```markdown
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
```

- [ ] **Step 2: 编写手动部署指南（英文）**

写入 `docs/deployment/manual-deploy.en.md`：

```markdown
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
```

- [ ] **Step 3: 提交**

```bash
git add docs/deployment/
git commit -m "docs: 添加手动部署指南（中英双语）"
```

---

### Task 7: 更新 README.md 部署指引

**Files:**
- Modify: `README.md`

- [ ] **Step 1: 读取当前 README.md 的快速开始部分**

```bash
Get-Content -LiteralPath "D:\workspace\go\gg-admin\README.md" -TotalCount 100
```

- [ ] **Step 2: 在快速开始部分添加部署文档链接**

在 README.md 的"快速开始"部分末尾添加：

```markdown
## 更多部署方式

- [Docker 部署](docs/deployment/docker-deploy.md)
- [Kubernetes 部署](docs/deployment/k8s-deploy.md)
- [手动部署](docs/deployment/manual-deploy.md)
```

- [ ] **Step 3: 提交**

```bash
git add README.md
git commit -m "docs: 在 README 中添加部署文档链接"
```

---

### Task 8: 编写系统架构概览文档

**Files:**
- Create: `docs/architecture/overview.md`
- Create: `docs/architecture/overview.en.md`

- [ ] **Step 1: 创建 docs/architecture 目录**

```bash
New-Item -ItemType Directory -Path "D:\workspace\go\gg-admin\docs\architecture" -Force
```

- [ ] **Step 2: 编写架构概览文档（中文）**

写入 `docs/architecture/overview.md`：

```markdown
# 系统架构概览

## 整体架构

gg-admin 采用微服务架构，分为三层：

```mermaid
graph TB
    subgraph "前端"
        Web[管理后台 Web]
        MP[微信小程序]
    end

    subgraph "API 网关层"
        Admin[api-admin :8010]
    end

    subgraph "RPC 服务层"
        Auth[ authHub :7030<br/>认证中心 ]
        Sys[ sys :7010<br/>系统管理 ]
        SA[ superAdmin :7020<br/>超管服务 ]
        K8s[ k8sApi :7040<br/>K8s API ]
    end

    subgraph "基础设施"
        Etcd[(Etcd<br/>服务发现)]
        MySQL[(MySQL<br/>主数据库)]
        Redis[(Redis<br/>缓存)]
        MinIO[(MinIO<br/>对象存储)]
        RabbitMQ[(RabbitMQ<br/>消息队列)]
    end

    Web --> Admin
    MP --> Auth
    Admin --> Auth
    Admin --> Sys
    Admin --> SA
    Admin --> K8s
    Auth --> Etcd
    Auth --> MySQL
    Auth --> Redis
    Sys --> MySQL
    Sys --> Redis
    SA --> MySQL
    SA --> Redis
    K8s --> Etcd
    Admin --> MinIO
```

## 模块划分

| 模块 | 服务 | 职责 |
|------|------|------|
| API 网关 | api-admin | HTTP 入口，路由分发，中间件（JWT/RBAC/租户/日志） |
| 认证中心 | rpc-authHub | 登录/注册，Casbin 权限校验，微信小程序登录 |
| 系统管理 | rpc-sys | 用户/角色/菜单/操作日志 CRUD |
| 超管服务 | rpc-superAdmin | 租户管理，超管级菜单/API 管理 |
| K8s API | rpc-k8sApi | Kubernetes 命名空间级别 Pod 管理 |

## 数据流

### 请求处理流程

```mermaid
sequenceDiagram
    participant Client as 客户端
    participant Gateway as API 网关
    participant Middleware as 中间件链
    participant Logic as 业务逻辑
    participant RPC as RPC 服务
    participant DB as 数据库

    Client->>Gateway: HTTP 请求
    Gateway->>Middleware: JWT 鉴权
    Middleware->>Middleware: RBAC 权限校验
    Middleware->>Middleware: 租户隔离
    Middleware->>Middleware: 操作日志
    Middleware->>Logic: 业务处理
    Logic->>RPC: gRPC 调用
    RPC->>DB: 数据操作
    DB-->>RPC: 返回数据
    RPC-->>Logic: 返回结果
    Logic-->>Middleware: 响应数据
    Middleware-->>Gateway: 统一响应格式
    Gateway-->>Client: HTTP 响应
```

## 服务发现

所有 RPC 服务通过 Etcd 注册与发现：

```mermaid
graph LR
    A[api-admin] -->|服务发现| B[(Etcd)]
    C[rpc-sys] -->|注册| B
    D[rpc-authHub] -->|注册| B
    E[rpc-superAdmin] -->|注册| B
    F[rpc-k8sApi] -->|注册| B
```

## 错误处理

使用三码一体错误码体系：

- **HTTP 状态码**：表示请求结果（200/400/401/403/500）
- **业务码**：表示具体错误类型（10001/10002...）
- **错误信息**：人类可读的错误描述

统一响应格式：

```json
{
    "code": 0,
    "msg": "success",
    "data": {}
}
```
```

- [ ] **Step 3: 编写架构概览文档（英文）**

写入 `docs/architecture/overview.en.md`：

```markdown
# System Architecture Overview

## Architecture

gg-admin uses a microservices architecture with three layers:

```mermaid
graph TB
    subgraph "Frontend"
        Web[Admin Web]
        MP[WeChat Mini Program]
    end

    subgraph "API Gateway"
        Admin[api-admin :8010]
    end

    subgraph "RPC Services"
        Auth[ authHub :7030 ]
        Sys[ sys :7010 ]
        SA[ superAdmin :7020 ]
        K8s[ k8sApi :7040 ]
    end

    subgraph "Infrastructure"
        Etcd[(Etcd)]
        MySQL[(MySQL)]
        Redis[(Redis)]
        MinIO[(MinIO)]
        RabbitMQ[(RabbitMQ)]
    end

    Web --> Admin
    MP --> Auth
    Admin --> Auth
    Admin --> Sys
    Admin --> SA
    Admin --> K8s
    Auth --> Etcd
    Auth --> MySQL
    Auth --> Redis
    Sys --> MySQL
    Sys --> Redis
    SA --> MySQL
    SA --> Redis
    K8s --> Etcd
    Admin --> MinIO
```

## Modules

| Module | Service | Responsibility |
|--------|---------|---------------|
| API Gateway | api-admin | HTTP entry, routing, middleware |
| Auth Center | rpc-authHub | Login, Casbin auth, WeChat login |
| System Mgmt | rpc-sys | User/Role/Menu CRUD |
| Super Admin | rpc-superAdmin | Tenant, super admin menu/API |
| K8s API | rpc-k8sApi | Kubernetes Pod management |
```

- [ ] **Step 4: 提交**

```bash
git add docs/architecture/
git commit -m "docs: 添加系统架构概览文档（中英双语）"
```

---

### Task 9: 编写数据库设计文档

**Files:**
- Create: `docs/architecture/database.md`
- Create: `docs/architecture/database.en.md`

- [ ] **Step 1: 编写数据库设计文档（中文）**

写入 `docs/architecture/database.md`：

```markdown
# 数据库设计

## 概述

gg-admin 使用 MySQL 作为主数据库，通过 GORM ORM 进行数据操作。所有表以 `sys_` 前缀命名。

## ER 图

```mermaid
erDiagram
    sys_tenant ||--o{ sys_user : "拥有"
    sys_tenant ||--o{ sys_role : "拥有"
    sys_tenant ||--o{ sys_menu : "拥有"
    sys_user ||--o{ sys_user_role : "关联"
    sys_role ||--o{ sys_user_role : "关联"
    sys_role ||--o{ sys_role_menu : "关联"
    sys_role ||--o{ sys_role_btn : "关联"
    sys_role ||--o{ sys_role_api : "关联"
    sys_menu ||--o{ sys_role_menu : "关联"
    sys_menu ||--o{ sys_menu_btn : "拥有"
    sys_menu_btn ||--o{ sys_role_btn : "关联"
    sys_api ||--o{ sys_role_api : "关联"

    sys_tenant {
        int id PK
        string name "租户名称"
        string code "租户编码（唯一）"
        int status "状态 1-启用 2-停用"
        datetime created_at
        datetime updated_at
    }

    sys_user {
        int id PK
        int tenant_id FK "租户 ID"
        string username "用户名"
        string password "密码（bcrypt）"
        string phone "手机号"
        int status "状态"
        datetime created_at
        datetime updated_at
    }

    sys_role {
        int id PK
        int tenant_id FK "租户 ID"
        string name "角色名称"
        string code "角色编码"
        int status "状态"
        datetime created_at
        datetime updated_at
    }

    sys_menu {
        int id PK
        int tenant_id FK "租户 ID"
        int parent_id "父菜单 ID"
        string name "菜单名称"
        string path "路由路径"
        string icon "图标"
        int sort "排序"
        datetime created_at
        datetime updated_at
    }

    sys_api {
        int id PK
        int parent_id "父 API ID"
        string name "API 名称"
        string path "API 路径"
        string method "请求方法"
        datetime created_at
        datetime updated_at
    }
```

## 核心表说明

### sys_tenant（租户表）

多租户架构的核心表。每个租户拥有独立的用户、角色、菜单数据。租户间通过 `tenant_id` 实现数据隔离。

### sys_user（用户表）

系统用户表。密码使用 bcrypt 加密存储。每个用户属于一个租户。

### sys_role（角色表）

角色表。角色与租户绑定，支持 API 级 + 菜单级 + 按钮级权限控制。

### sys_menu（菜单表）

树形菜单结构，通过 `parent_id` 实现父子关系。支持租户级菜单分配。

### sys_api（API 表）

API 接口表，用于 Casbin 权限策略。支持父子 API 分组。

## 关联表说明

| 表名 | 说明 | 关联关系 |
|------|------|---------|
| sys_user_role | 用户-角色关联 | 多对多 |
| sys_role_menu | 角色-菜单关联 | 多对多 |
| sys_role_btn | 角色-按钮关联 | 多对多 |
| sys_role_api | 角色-API 关联 | 多对多 |
| sys_menu_btn | 菜单-按钮关联 | 一对多 |
| casbin_rule | Casbin 权限规则 | 策略存储 |
```

- [ ] **Step 2: 编写数据库设计文档（英文）**

写入 `docs/architecture/database.en.md`：

```markdown
# Database Design

## Overview

gg-admin uses MySQL as the primary database with GORM ORM. All tables are prefixed with `sys_`.

## Core Tables

### sys_tenant

Core table for multi-tenant architecture. Each tenant has isolated users, roles, and menus.

### sys_user

System user table. Passwords are stored with bcrypt encryption.

### sys_role

Role table with API-level, menu-level, and button-level permission control.

### sys_menu

Tree-structured menu via `parent_id`. Supports tenant-level menu assignment.

### sys_api

API interface table for Casbin policy. Supports parent-child API grouping.

## Relationship Tables

| Table | Description | Relationship |
|-------|-------------|-------------|
| sys_user_role | User-Role | Many-to-Many |
| sys_role_menu | Role-Menu | Many-to-Many |
| sys_role_btn | Role-Button | Many-to-Many |
| sys_role_api | Role-API | Many-to-Many |
| sys_menu_btn | Menu-Button | One-to-Many |
| casbin_rule | Casbin policy | Policy storage |
```

- [ ] **Step 3: 提交**

```bash
git add docs/architecture/
git commit -m "docs: 添加数据库设计文档（中英双语）"
```

---

### Task 10: 编写 API 设计规范文档

**Files:**
- Create: `docs/architecture/api-design.md`
- Create: `docs/architecture/api-design.en.md`

- [ ] **Step 1: 编写 API 设计规范文档（中文）**

写入 `docs/architecture/api-design.md`：

```markdown
# API 设计规范

## 概述

gg-admin 的 API 遵循 RESTful 风格，统一使用 JSON 格式进行数据交换。

## 基础 URL

```
http://localhost:8010
```

## 认证

使用 JWT Bearer Token 进行认证：

```
Authorization: Bearer <access_token>
```

### 获取 Token

```
POST /authHub/login
Content-Type: application/json

{
    "username": "admin",
    "password": "password"
}
```

响应：

```json
{
    "code": 0,
    "msg": "success",
    "data": {
        "accessToken": "eyJhbGciOiJIUzI1NiIs...",
        "accessExpire": 86400
    }
}
```

## 统一响应格式

### 成功响应

```json
{
    "code": 0,
    "msg": "success",
    "data": {}
}
```

### 错误响应

```json
{
    "code": 10001,
    "msg": "用户名或密码错误",
    "data": null
}
```

### 分页响应

```json
{
    "code": 0,
    "msg": "success",
    "data": {
        "list": [],
        "total": 100,
        "page": 1,
        "pageSize": 10
    }
}
```

## 常见错误码

| 错误码 | 说明 |
|--------|------|
| 0 | 成功 |
| 10001 | 用户名或密码错误 |
| 10002 | 用户已被禁用 |
| 10003 | Token 已过期 |
| 10004 | Token 无效 |
| 10005 | 无权限访问 |
| 10006 | 租户不存在或已停用 |
| 20001 | 参数错误 |
| 50000 | 服务器内部错误 |

## API 端点示例

### 用户管理

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | /sys/user/list | 用户列表（分页） |
| POST | /sys/user | 创建用户 |
| PUT | /sys/user/:id | 更新用户 |
| DELETE | /sys/user/:id | 删除用户 |
| PUT | /sys/user/:id/reset-pwd | 重置密码 |

### 角色管理

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | /sys/role/list | 角色列表 |
| POST | /sys/role | 创建角色 |
| PUT | /sys/role/:id | 更新角色 |
| DELETE | /sys/role/:id | 删除角色 |
| POST | /sys/role/:id/menus | 分配菜单 |
| POST | /sys/role/:id/apis | 分配 API |

### 菜单管理

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | /sys/menu/tree | 菜单树 |
| POST | /sys/menu | 创建菜单 |
| PUT | /sys/menu/:id | 更新菜单 |
| DELETE | /sys/menu/:id | 删除菜单 |

## 请求规范

- 所有请求和响应使用 `application/json`
- 时间字段使用 ISO 8601 格式
- 分页参数：`page`（页码，从 1 开始）、`pageSize`（每页条数）
- 排序参数：`orderBy`（排序字段）、`orderType`（asc/desc）
```

- [ ] **Step 2: 编写 API 设计规范文档（英文）**

写入 `docs/architecture/api-design.en.md`：

```markdown
# API Design Specification

## Overview

gg-admin APIs follow RESTful conventions with JSON data exchange.

## Base URL

```
http://localhost:8010
```

## Authentication

JWT Bearer Token authentication:

```
Authorization: Bearer <access_token>
```

## Response Format

### Success

```json
{
    "code": 0,
    "msg": "success",
    "data": {}
}
```

### Error

```json
{
    "code": 10001,
    "msg": "Invalid username or password",
    "data": null
}
```

### Pagination

```json
{
    "code": 0,
    "msg": "success",
    "data": {
        "list": [],
        "total": 100,
        "page": 1,
        "pageSize": 10
    }
}
```

## Common Error Codes

| Code | Description |
|------|-------------|
| 0 | Success |
| 10001 | Invalid credentials |
| 10002 | User disabled |
| 10003 | Token expired |
| 10004 | Invalid token |
| 10005 | Permission denied |
| 50000 | Internal error |
```

- [ ] **Step 3: 提交**

```bash
git add docs/architecture/
git commit -m "docs: 添加 API 设计规范文档（中英双语）"
```

---

## 执行顺序总结

```
Task 1:  生成 Swagger API 文档
Task 2:  完善 CONTRIBUTING.md
Task 3:  添加 Issue 和 PR 模板
Task 4:  编写 Docker 部署文档（中英双语）
Task 5:  编写 K8s 部署文档（中英双语）
Task 6:  编写手动部署文档（中英双语）
Task 7:  更新 README.md 部署指引
Task 8:  编写系统架构概览文档（中英双语）
Task 9:  编写数据库设计文档（中英双语）
Task 10: 编写 API 设计规范文档（中英双语）
```

各阶段按顺序执行，前一阶段完成后再进入下一阶段。
