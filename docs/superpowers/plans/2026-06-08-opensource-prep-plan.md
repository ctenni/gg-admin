# gg-admin 开源准备 实现计划

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 将 gg-admin 项目脱敏、文档化、社区化，准备在 Gitee 开源

**Architecture:** 6 大类工作：敏感信息脱敏（50+文件批量替换）、配置模板化（.env.example）、文档（README+Swagger+架构图）、社区文件（LICENSE/NOTICE/CONTRIBUTING/SECURITY/CHANGELOG）、代码清理、Git 历史清理（仅 dev-tenant-k8s-deploy 分支）

**Tech Stack:** Go 1.23, go-zero 1.7, GORM, MySQL, Redis, Etcd, gRPC, Casbin, Docker, K8s

**Design doc:** `docs/superpowers/specs/2026-06-08-opensource-prep-design.md`

---

### Task 1: 删除多实例配置 + 清空 TLS 文件

**Files:**
- Delete: `api/admin/etc/api-admin8010.yaml`, `api/admin/etc/api-admin8011.yaml`
- Delete: `rpc/sys/etc/sys7010.yaml`, `rpc/sys/etc/sys7011.yaml`
- Delete: `rpc/superAdmin/etc/superAdmin7020.yaml`
- Delete: `rpc/authHub/etc/authHub7030.yaml`
- Delete: `rpc/k8sApi/etc/k8sApi7040.yaml`
- Clear: `api/admin/etc/k8s/server.key`, `server.crt`, `ca.crt`
- Clear: `rpc/sys/etc/k8s/server.key`, `server.crt`, `ca.crt`
- Clear: `rpc/superAdmin/etc/k8s/server.key`, `server.crt`, `ca.crt`
- Clear: `rpc/authHub/etc/k8s/server.key`, `server.crt`, `ca.crt`

- [ ] **Step 1: 删除多实例配置文件**

```powershell
Remove-Item -LiteralPath "D:\workspace\go\gg-admin\api\admin\etc\api-admin8010.yaml"
Remove-Item -LiteralPath "D:\workspace\go\gg-admin\api\admin\etc\api-admin8011.yaml"
Remove-Item -LiteralPath "D:\workspace\go\gg-admin\rpc\sys\etc\sys7010.yaml"
Remove-Item -LiteralPath "D:\workspace\go\gg-admin\rpc\sys\etc\sys7011.yaml"
Remove-Item -LiteralPath "D:\workspace\go\gg-admin\rpc\superAdmin\etc\superAdmin7020.yaml"
Remove-Item -LiteralPath "D:\workspace\go\gg-admin\rpc\authHub\etc\authHub7030.yaml"
Remove-Item -LiteralPath "D:\workspace\go\gg-admin\rpc\k8sApi\etc\k8sApi7040.yaml"
```

- [ ] **Step 2: 清空 TLS 私钥和证书文件**

```powershell
$tlsFiles = @(
    "D:\workspace\go\gg-admin\api\admin\etc\k8s\server.key",
    "D:\workspace\go\gg-admin\api\admin\etc\k8s\server.crt",
    "D:\workspace\go\gg-admin\api\admin\etc\k8s\ca.crt",
    "D:\workspace\go\gg-admin\rpc\sys\etc\k8s\server.key",
    "D:\workspace\go\gg-admin\rpc\sys\etc\k8s\server.crt",
    "D:\workspace\go\gg-admin\rpc\sys\etc\k8s\ca.crt",
    "D:\workspace\go\gg-admin\rpc\superAdmin\etc\k8s\server.key",
    "D:\workspace\go\gg-admin\rpc\superAdmin\etc\k8s\server.crt",
    "D:\workspace\go\gg-admin\rpc\superAdmin\etc\k8s\ca.crt",
    "D:\workspace\go\gg-admin\rpc\authHub\etc\k8s\server.key",
    "D:\workspace\go\gg-admin\rpc\authHub\etc\k8s\server.crt",
    "D:\workspace\go\gg-admin\rpc\authHub\etc\k8s\ca.crt"
)
foreach ($f in $tlsFiles) {
    Set-Content -LiteralPath $f -Value "# 私钥/证书文件已清空，请替换为真实文件"
}
```

- [ ] **Step 3: 提交**

```bash
git add -A
git commit -m "chore: 删除多实例配置，清空 TLS 私钥/证书文件"
```

---

### Task 2: 脱敏主服务 YAML 配置文件

**Files:**
- Modify: `api/admin/etc/api-admin.yaml`
- Modify: `rpc/sys/etc/sys.yaml`
- Modify: `rpc/superAdmin/etc/superAdmin.yaml`
- Modify: `rpc/authHub/etc/authHub.yaml`
- Modify: `rpc/k8sApi/etc/k8sApi.yaml`（只有内网 IP）

- [ ] **Step 1: 读取各文件确认当前内容**

用 Read 工具读取以上 5 个文件。

- [ ] **Step 2: 脱敏 api-admin.yaml**

对 `api/admin/etc/api-admin.yaml` 做以下替换（使用 Edit 工具逐个替换）：
- `192.168.8.10:6379` → `127.0.0.1:6379`（Redis Host）
- `Pass: Abc@123456` → `Pass: Abc@123456`（Redis 密码）
- `AccessSecret: gg-admin` → `AccessSecret: Abc@123456`（JWT）
- 所有 `192.168.8.10:2379` → `127.0.0.1:2379`（Etcd Hosts，共 4 处）

- [ ] **Step 3: 脱敏 sys.yaml**

对 `rpc/sys/etc/sys.yaml` 做以下替换：
- `gg_admin:gg_admin@tcp(192.168.8.10:3306)` → `gg_admin:gg_admin@tcp(127.0.0.1:3306)`
- `192.168.8.10:6379` → `127.0.0.1:6379`（Redis Host）
- `Pass: root` → `Pass: Abc@123456`（Redis 密码）
- `192.168.8.81:2379` → `127.0.0.1:2379`（Etcd Hosts）
- `AccessSecret: gg-admin` → `AccessSecret: Abc@123456`（JWT）

- [ ] **Step 4: 脱敏 superAdmin.yaml**

对 `rpc/superAdmin/etc/superAdmin.yaml` 做以下替换：
- `gg_admin:gg_admin@tcp(192.168.8.10:3306)` → `gg_admin:gg_admin@tcp(127.0.0.1:3306)`
- `192.168.8.10:6379` → `127.0.0.1:6379`（Redis Host）
- `Pass: Abc@123456` → `Pass: Abc@123456`（Redis 密码）
- `192.168.8.10:2379` → `127.0.0.1:2379`（Etcd Hosts）
- `AccessSecret: gg-admin` → `AccessSecret: Abc@123456`（JWT，如有）

- [ ] **Step 5: 脱敏 authHub.yaml**

对 `rpc/authHub/etc/authHub.yaml` 做以下替换：
- `gg_admin:gg_admin@tcp(192.168.8.10:3306)` → `gg_admin:gg_admin@tcp(127.0.0.1:3306)`
- `192.168.8.10:6379` → `127.0.0.1:6379`（Redis Host）
- `Pass: Abc@123456` → `Pass: Abc@123456`（Redis 密码）
- `192.168.8.10:2379` → `127.0.0.1:2379`（Etcd Hosts）
- `AccessSecret: gg-admin` → `AccessSecret: Abc@123456`（JWT）
- `AppID: abc` → `AppID: abc`
- `AppSecret: 123456` → `AppSecret: 123456`

- [ ] **Step 6: 脱敏 k8sApi.yaml**

`rpc/k8sApi/etc/k8sApi.yaml` 仅含内网 IP，替换：
- `192.168.8.10:2379` → `127.0.0.1:2379`

- [ ] **Step 7: 提交**

```bash
git add api/admin/etc/api-admin.yaml rpc/sys/etc/sys.yaml rpc/superAdmin/etc/superAdmin.yaml rpc/authHub/etc/authHub.yaml rpc/k8sApi/etc/k8sApi.yaml
git commit -m "chore: 脱敏主服务 YAML 配置文件（密码→示例值，IP→127.0.0.1）"
```

---

### Task 3: 脱敏 gen/generator.go（3 个文件）

**Files:**
- Modify: `rpc/sys/gen/generator.go`
- Modify: `rpc/superAdmin/gen/generator.go`
- Modify: `rpc/authHub/gen/generator.go`

- [ ] **Step 1: 脱敏 rpc/sys/gen/generator.go**

读取文件，做以下替换：
1. 删除或替换第 20 行注释中的远程 DSN：
   - `//var dsn = "root:root@tcp(*.*.*.*:3306)/zero-sys?charset=utf8mb4&parseTime=true&loc=Local"` →
   - `//var dsn = "root:root@tcp(*.*.*.*:3306)/zero-sys?charset=utf8mb4&parseTime=true&loc=Local"`

2. 修改第 21 行硬编码 DSN，改为环境变量读取：
   - 将 `dsn := "gg-admin:gg-admin@tcp(192.168.8.10)/gg_admin?charset=utf8mb4&parseTime=true&loc=Local"` 改为：

```go
dsn := os.Getenv("MYSQL_DSN")
if dsn == "" {
    dsn = "gg_admin:gg_admin@tcp(127.0.0.1:3306)/gg_admin?charset=utf8mb4&parseTime=true&loc=Local"
}
```

3. 确保文件顶部有 `"os"` import，没有则添加。

- [ ] **Step 2: 同样处理 rpc/superAdmin/gen/generator.go**

操作同上。

- [ ] **Step 3: 同样处理 rpc/authHub/gen/generator.go**

操作同上。

- [ ] **Step 4: 提交**

```bash
git add rpc/sys/gen/generator.go rpc/superAdmin/gen/generator.go rpc/authHub/gen/generator.go
git commit -m "chore: 脱敏 generator.go DSN，改为环境变量读取"
```

---

### Task 4: 脱敏 model 测试文件（3 个文件）

**Files:**
- Modify: `rpc/sys/model/gormStruct2Table_test.go`
- Modify: `rpc/superAdmin/model/gormStruct2Table_test.go`
- Modify: `rpc/authHub/model/gormStruct2Table_test.go`

- [ ] **Step 1: 读取各文件确认当前内容**

- [ ] **Step 2: 脱敏三个测试文件中的 DSN**

三个文件第 20 行均有类似：
```go
dsn := "gg-admin:gg-admin@tcp(192.168.8.10)/gg_admin?charset=utf8mb4&parseTime=true&loc=Local"
```

统一修改为：
```go
dsn := "gg_admin:gg_admin@tcp(127.0.0.1:3306)/gg_admin?charset=utf8mb4&parseTime=true&loc=Local"
```

`rpc/sys/model/gormStruct2Table_test.go` 第 21 行注释中有：
```go
// dsn := "gg-admin:gg-admin@tcp(192.168.8.81:30006)/gg_admin?charset=utf8mb4&parseTime=true&loc=Local"
```
改为：
```go
// dsn := "gg_admin:gg_admin@tcp(127.0.0.1:33060)/gg_admin?charset=utf8mb4&parseTime=true&loc=Local"
```

- [ ] **Step 3: 提交**

```bash
git add rpc/sys/model/gormStruct2Table_test.go rpc/superAdmin/model/gormStruct2Table_test.go rpc/authHub/model/gormStruct2Table_test.go
git commit -m "chore: 脱敏 model 测试文件中的 DSN"
```

---

### Task 5: 脱敏 SQL 脚本（deploy/db/init/）

**Files:**
- Modify: `deploy/db/init/db-create.sql`
- Clear: `deploy/db/init/init-data.sql`
- Clear: `deploy/db/init/gg_admin-init-存在一些初始数据.sql`
- Modify: `deploy/db/init/sys_menu-超管默认菜单.sql`
- Modify: `deploy/db/init/sys_menu-删表初始化.sql`
- Modify: `deploy/db/init/sys_api-删表初始化.sql`
- Modify: `deploy/db/init/casbin_rule-删表初始化-仅有superAdmin数据.sql`

- [ ] **Step 1: 脱敏 db-create.sql**

将数据库用户密码替换：
- `identified with mysql_native_password by 'gg_admin'` → `identified with mysql_native_password by 'gg_admin'`（保持不变，已是示例值）

- [ ] **Step 2: 清空 init-data.sql**

```powershell
Set-Content -LiteralPath "D:\workspace\go\gg-admin\deploy\db\init\init-data.sql" -Value "-- 初始数据文件（已清空，请根据需要填充）"
```

- [ ] **Step 3: 清空 gg_admin-init-存在一些初始数据.sql**

```powershell
Set-Content -LiteralPath "D:\workspace\go\gg-admin\deploy\db\init\gg_admin-init-存在一些初始数据.sql" -Value "-- 初始数据文件（已清空，请根据需要填充）"
```

- [ ] **Step 4: 脱敏其他 SQL 文件中的内网 IP**

对剩余 4 个 SQL 文件，将 Host 信息中的 `192.168.8.10:3306` 替换为 `127.0.0.1:3306`。

使用 Edit 工具逐个替换每个文件中的 `192.168.8.10` → `127.0.0.1`。

- [ ] **Step 5: 提交**

```bash
git add deploy/db/init/
git commit -m "chore: 脱敏 SQL 初始化脚本，清空初始数据文件"
```

---

### Task 6: 脱敏 Docker 脚本和配置

**Files:**
- Modify: `deploy/docker/docker-compose-docker.yaml`
- Modify: `deploy/docker/push-images-2-ali-docker.sh`
- Modify: `deploy/docker/deploy-1layer-docker.sh`
- Modify: `deploy/docker/deploy-2layer-docker.sh`
- Modify: `deploy/docker/docker-start-init.sh`
- Modify: `deploy/docker/docker.md`
- Modify: `rpc/sys/Dockerfile`, `rpc/sys/Dockerfile7011`
- Modify: `rpc/superAdmin/Dockerfile`
- Modify: `rpc/k8sApi/Dockerfile`
- Modify: `rpc/authHub/Dockerfile`

- [ ] **Step 1: 脱敏 docker-compose-docker.yaml**

替换：
- `MYSQL_ROOT_PASSWORD: 'root'` → `MYSQL_ROOT_PASSWORD: 'root'`
- `MYSQL_PASSWORD: 'gg_admin'` → `MYSQL_PASSWORD: 'gg_admin'`
- 所有 `crpi-8zytf0mvodj87d04.cn-hangzhou.personal.cr.aliyuncs.com/od-go/gg-admin-docker` → `your-registry.example.com/gg-admin`

- [ ] **Step 2: 脱敏推送脚本和部署脚本**

对 `push-images-2-ali-docker.sh` 和 `deploy-1layer-docker.sh`，替换：
- 所有 `crpi-8zytf0mvodj87d04.cn-hangzhou.personal.cr.aliyuncs.com/od-go/gg-admin-docker` → `your-registry.example.com/gg-admin`

- [ ] **Step 3: 脱敏 Dockerfile 中的 Harbor 地址**

5 个 Dockerfile 文件均以 `FROM 10.0.0.50:5443/base/alpine:latest` 开头。10.0.0.x 是内网地址保留不动，但需确认 Harbor 主机名没有泄露敏感信息。

确认 `10.0.0.50:5443` 属于内网 IP 段，按照设计保留不动。

- [ ] **Step 4: 脱敏 docker.md**

将阿里云镜像仓库名称替换为示例值。

- [ ] **Step 5: 提交**

```bash
git add deploy/docker/ rpc/*/Dockerfile* rpc/authHub/Dockerfile rpc/superAdmin/Dockerfile
git commit -m "chore: 脱敏 Docker 配置（密码、镜像仓库地址）"
```

---

### Task 7: 脱敏 K8s YAML 配置

**Files:**
- Modify: `deploy/k8s/yaml/mysql.yaml`
- Modify: `deploy/k8s/yaml/redis.yaml`

- [ ] **Step 1: 脱敏 mysql.yaml**

替换：
- `value: "root"` → `value: "root"`（MYSQL_ROOT_PASSWORD）
- `value: "gg_admin"` → `value: "gg_admin"`（保持不变，已是示例值）
- 删除/替换注释中的 `root` 和 `gg_admin`

- [ ] **Step 2: 脱敏 redis.yaml**

替换：
- 注释中的 `requirepass root` → `requirepass Abc@123456`

- [ ] **Step 3: 提交**

```bash
git add deploy/k8s/yaml/mysql.yaml deploy/k8s/yaml/redis.yaml
git commit -m "chore: 脱敏 K8s MySQL/Redis YAML 配置"
```

---

### Task 8: 脱敏 Harbor 配置（7 个文件）

**Files:** 7 个 `deploy/k8s-*/harbor/harbor.yml`

- [ ] **Step 1: 批量脱敏所有 harbor.yml**

全部 7 个文件内容一致，逐个替换：
- `harbor_admin_password: Abc@123456` → `harbor_admin_password: Abc@123456`
- `password: root123` → `password: Abc@123456`

文件列表：
```
deploy/k8s-1.23.17-kk-internalLB/harbor/harbor.yml
deploy/k8s-1.23.17-kk-internalLB-off-line/harbor/harbor.yml
deploy/k8s-1.23.17-kk-externallLB-vip/harbor/harbor.yml
deploy/k8s-1.23.17-kk-ali-ECS-internalLB-off-line-privateIP--u20/harbor/harbor.yml
deploy/k8s-1.23.17-kk-ali-ECS-externalLB-公ip-公ip-c7/harbor/harbor.yml
deploy/k8s-1.23.17-kk-ali-ECS-externalLB-off-line-ALB-privateIP/harbor/harbor.yml
deploy/k8s-1.23.17-kk-ali-ECS-externalLB-CLB公ip-公ip-u20/harbor/harbor.yml
```

- [ ] **Step 2: 提交**

```bash
git add deploy/k8s-*/harbor/harbor.yml
git commit -m "chore: 脱敏 Harbor 配置密码"
```

---

### Task 9: 脱敏 KubeKey 配置（10 个文件）

**Files:** 10 个 `deploy/k8s-*/kk/config-*.yaml`

- [ ] **Step 1: 脱敏 SSH 密码**

对每个 kk config 文件替换：
- `password: gc` → `password: Abc@123456`
- `password: root` → `password: Abc@123456`
- 已为 `password: Abc@123456` 的不动

- [ ] **Step 2: 脱敏公网 IP**

对以下文件替换公网 IP：
- `deploy/k8s-1.23.17-kk-ali-ECS-externalLB-公ip-公ip-c7/kk/config-externalLoadbalancer.yaml`：`*.*.*.*` → `*.*.*.*`
- `deploy/k8s-1.23.17-kk-ali-ECS-externalLB-off-line-ALB-privateIP/kk/config-externalLoadbalancer.yaml`：`*.*.*.*` → `*.*.*.*`
- `deploy/k8s-1.23.17-kk-ali-ECS-externalLB-off-line-ALB-privateIP/kk/config-sample.yaml`：如有公网 IP → `*.*.*.*`
- `deploy/k8s-1.23.17-kk-ali-ECS-externalLB-CLB公ip-公ip-u20/kk/config-externalLoadbalancer.yaml`：`*.*.*.*` → `*.*.*.*`

- [ ] **Step 3: 脱敏 OpenSearch 密码**

所有 config 文件中的 `password: "admin"`（OpenSearch basicAuth）→ `password: "Abc@123456"`

- [ ] **Step 4: 提交**

```bash
git add deploy/k8s-*/kk/config-*.yaml
git commit -m "chore: 脱敏 KubeKey 配置（SSH密码、公网IP、OpenSearch密码）"
```

---

### Task 10: 脱敏监控配置（prometheus + grafana）

**Files:**
- Modify: `deploy/pm-grafana/prometheus.yml`
- Modify: `deploy/pm-grafana/my.cnf`
- Modify: `deploy/pm-grafana/readme.md`

- [ ] **Step 1: 脱敏 prometheus.yml**

替换 `192.168.8.10` → `127.0.0.1`（出现 2 次）

- [ ] **Step 2: 脱敏 my.cnf**

替换：
- `192.168.8.10` → `127.0.0.1`
- `exporter:123456` → `exporter:exporter_pass`（MySQL exporter 凭证）

- [ ] **Step 3: 脱敏 readme.md**

替换：
- `192.168.8.10:6379` → `127.0.0.1:6379`
- Redis 密码占位符保持不变（`--redis.password 'mypassword'` 已是示例）

- [ ] **Step 4: 提交**

```bash
git add deploy/pm-grafana/
git commit -m "chore: 脱敏监控配置（Prometheus/Grafana）"
```

---

### Task 11: 创建 .env.example + 更新 .gitignore

**Files:**
- Create: `.env.example`
- Modify: `.gitignore`

- [ ] **Step 1: 创建 .env.example**

```bash
# ========================================
# gg-admin 环境变量配置模板
# 复制此文件为 .env 并修改为实际值
# ========================================

# --- 数据库 ---
# MySQL 连接字符串
MYSQL_DSN=gg_admin:gg_admin@tcp(127.0.0.1:3306)/gg_admin?charset=utf8mb4&parseTime=true&loc=Local

# --- Redis ---
REDIS_HOST=127.0.0.1:6379
REDIS_PASS=Abc@123456

# --- Etcd ---
ETCD_HOSTS=127.0.0.1:2379
ETCD_PASS=Abc@123456

# --- JWT ---
JWT_SECRET=Abc@123456
JWT_EXPIRE=86400

# --- 微信小程序（可选）---
WX_APP_ID=abc
WX_APP_SECRET=123456
```

- [ ] **Step 2: 更新 .gitignore**

在 `.gitignore` 末尾追加：

```gitignore
# TLS 私钥和证书
*.key
*.crt

# IDE 运行时配置
.run/

# 环境变量文件（不提交真实配置）
.env
```

- [ ] **Step 3: 移除 .run/ 目录的 Git 追踪**

```powershell
git rm -r --cached .run/
```

- [ ] **Step 4: 提交**

```bash
git add .env.example .gitignore
git commit -m "chore: 添加 .env.example 模板，更新 .gitignore，移除 .run/ 追踪"
```

---

### Task 12: 代码清理

- [ ] **Step 1: 确认 prompt/ 已加入 .gitignore**

检查 `.gitignore` 中是否有 `prompt/` 条目。用户已确认已添加，跳过。

- [ ] **Step 2: 提交**

```bash
git add .gitignore
git commit -m "chore: 确认 prompt/ 已加入 .gitignore"
```

---

### Task 13: 编写 README.md

**Files:**
- Overwrite: `README.md`

- [ ] **Step 1: 编写完整 README**

```markdown
# gg-admin

基于 [go-zero](https://github.com/zeromicro/go-zero) 的多租户 SaaS 后台管理系统。

## 特性

- **多租户架构**：租户间数据隔离，超管统一管理
- **RBAC 权限体系**：基于 Casbin，支持 API 级 + 菜单级 + 按钮级权限控制
- **微服务架构**：go-zero + gRPC + Etcd 服务注册与发现
- **JWT 鉴权**：AccessToken + 黑名单机制，支持登出失效
- **操作日志**：全请求链路记录，支持分页查询
- **微信小程序登录**：支持微信授权登录
- **K8s API 集成**：命名空间级别 Pod 管理

## 技术栈

| 类别 | 技术 |
|------|------|
| 语言 | Go 1.23 |
| 框架 | go-zero 1.7 |
| 通信 | HTTP (REST) + gRPC |
| 服务发现 | Etcd |
| 数据库 | MySQL (GORM) |
| 缓存 | Redis |
| 权限 | Casbin |
| 对象存储 | MinIO |
| 消息队列 | RabbitMQ |
| 容器化 | Docker + Kubernetes |

## 项目结构

```
gg-admin/
├── api/admin/          # HTTP API 网关（管理后台入口）
│   └── internal/
│       ├── handler/    # 请求处理器（按业务模块分组）
│       ├── logic/      # 业务逻辑
│       ├── middleware/  # 中间件（JWT黑名单、RBAC、租户、操作日志）
│       ├── svc/        # 服务上下文（依赖注入）
│       └── types/      # 请求/响应类型定义
├── rpc/                # gRPC 微服务
│   ├── sys/            # 系统管理服务（用户/角色/菜单/操作日志）
│   ├── authHub/        # 认证中心（登录/注册/Casbin权限）
│   ├── superAdmin/     # 超管服务（租户/菜单/API管理）
│   └── k8sApi/         # K8s API 服务
├── common/             # 公共库
│   ├── errorx/         # 三码一体错误码体系
│   ├── interceptor/    # gRPC 拦截器 & API 中间件
│   ├── jwtTool/        # JWT 签发与解析
│   ├── result/         # 统一响应格式
│   └── tool/           # 工具集（加密/Redis/MinIO/微信支付/RabbitMQ）
├── deploy/             # 部署配置
│   ├── db/init/        # 数据库初始化脚本
│   ├── docker/         # Docker Compose & 镜像构建
│   ├── k8s/            # Kubernetes YAML
│   └── pm-grafana/     # Prometheus + Grafana 监控
└── .env.example        # 环境变量模板
```

## 服务端口

| 服务 | 默认端口 | 说明 |
|------|---------|------|
| api-admin | 8010 | 管理后台 HTTP API 网关 |
| rpc-sys | 7010 | 系统管理 RPC |
| rpc-superAdmin | 7020 | 超管 RPC |
| rpc-authHub | 7030 | 认证中心 RPC |
| rpc-k8sApi | 7040 | K8s API RPC |

## 数据库表

| 表名 | 说明 |
|------|------|
| sys_user | 系统用户 |
| sys_user_info | 用户扩展信息 |
| sys_user_token | 用户登录令牌 |
| sys_tenant | 租户 |
| sys_role | 角色 |
| sys_user_role | 用户-角色关联 |
| sys_menu | 菜单 |
| sys_menu_btn | 菜单按钮 |
| sys_role_menu | 角色-菜单关联 |
| sys_role_btn | 角色-按钮关联 |
| sys_api | API 接口（用于 Casbin 权限） |
| sys_operate_log | 操作日志 |
| sys_area | 地区 |
| casbin_rule | Casbin 权限规则 |

## 快速开始

### 环境要求

- Go 1.23+
- MySQL 8.0+
- Redis 6.0+
- Etcd 3.5+

### 1. 配置环境变量

```bash
cp .env.example .env
# 编辑 .env，修改为实际的数据库/Redis/Etcd 连接信息
```

### 2. 启动中间件

```bash
# 使用 Docker Compose 一键启动 MySQL + Redis + Etcd
docker-compose -f deploy/docker/docker-compose-docker.yaml up -d
```

### 3. 初始化数据库

```bash
# 创建数据库和用户
mysql -u root -p < deploy/db/init/db-create.sql

# 导入表结构（需先启动 sys RPC 服务生成 GORM AutoMigrate）
```

### 4. 启动服务

```bash
# 依次启动各 RPC 服务
cd rpc/sys && go run sys.go -f etc/sys.yaml
cd rpc/superAdmin && go run superAdmin.go -f etc/superAdmin.yaml
cd rpc/authHub && go run authHub.go -f etc/authHub.yaml
cd rpc/k8sApi && go run k8sApi.go -f etc/k8sApi.yaml

# 启动 API 网关
cd api/admin && go run admin.go -f etc/api-admin.yaml
```

### 5. 访问

API 网关默认运行在 `http://localhost:8010`

## 架构图

（待补充）

## API 文档

启动服务后访问 Swagger 文档：`http://localhost:8010/swagger`

## 许可证

[Apache License 2.0](LICENSE) · Copyright 2026 ctenni
```

- [ ] **Step 2: 提交**

```bash
git add README.md
git commit -m "docs: 完善 README（特性/技术栈/结构/快速开始）"
```

---

### Task 14: 生成 Swagger API 文档

**Files:**
- 通过 goctl 生成

- [ ] **Step 1: 检查项目是否已有 swagger 配置**

查看 `api/admin` 目录下是否有 `.api` 文件（go-zero 的 API 定义文件）。

- [ ] **Step 2: 生成 Swagger 文档**

如果存在 `.api` 文件：
```bash
goctl api swagger -api api/admin/admin.api -dir api/admin/swagger
```

如果没有 `.api` 文件，则基于已有路由手动生成 swagger JSON。

- [ ] **Step 3: 配置 Swagger 路由**

在 API 网关中添加 swagger 静态文件路由。

- [ ] **Step 4: 提交**

```bash
git add api/admin/swagger/
git commit -m "docs: 添加 Swagger API 文档"
```

---

### Task 15: 添加架构图

**Files:**
- Create: `docs/architecture.png`（或使用 Mermaid）

- [ ] **Step 1: 创建架构图**

使用 Mermaid 格式创建架构图，放在 README.md 中：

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

将以上 Mermaid 图插入 README 的"架构图"部分。

- [ ] **Step 2: 提交**

```bash
git add README.md
git commit -m "docs: 添加架构图（Mermaid）"
```

---

### Task 16: 编写社区文件

**Files:**
- Modify: `LICENSE`
- Create: `NOTICE`
- Create: `CONTRIBUTING.md`
- Create: `SECURITY.md`
- Create: `CHANGELOG.md`

- [ ] **Step 1: 更新 LICENSE**

将 LICENSE 中 `[yyyy] [name of copyright owner]` 替换为 `2026 ctenni`

- [ ] **Step 2: 创建 NOTICE**

```markdown
# NOTICE

gg-admin
Copyright 2026 ctenni

This product includes software developed by:

- zeromicro/go-zero (MIT License) - https://github.com/zeromicro/go-zero
- go-gorm/gorm (MIT License) - https://github.com/go-gorm/gorm
- casbin/casbin (Apache 2.0) - https://github.com/casbin/casbin
- redis/go-redis (BSD 2-Clause) - https://github.com/redis/go-redis
- minio/minio-go (Apache 2.0) - https://github.com/minio/minio-go
- rabbitmq/amqp091-go (BSD 2-Clause) - https://github.com/rabbitmq/amqp091-go
- wechatpay-apiv3/wechatpay-go (Apache 2.0) - https://github.com/wechatpay-apiv3/wechatpay-go
- etcd-io/etcd (Apache 2.0) - https://github.com/etcd-io/etcd
- kubernetes/client-go (Apache 2.0) - https://github.com/kubernetes/client-go
```

- [ ] **Step 3: 创建 CONTRIBUTING.md**

```markdown
# 贡献指南

感谢你对 gg-admin 的关注！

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

## 代码规范

- 遵循 Go 官方代码规范
- 通过 `go vet` 和 `golangci-lint` 检查
```

- [ ] **Step 4: 创建 SECURITY.md**

```markdown
# 安全策略

## 报告漏洞

如果你发现安全漏洞，请不要公开提交 Issue。

请发送邮件至项目维护者，我们会尽快响应并处理。

## 安全检查清单

- [ ] 不要在配置文件中硬编码密码和密钥
- [ ] 使用环境变量或配置中心管理敏感信息
- [ ] 生产环境务必更换 `.env.example` 中的示例值
```

- [ ] **Step 5: 创建 CHANGELOG.md**

```markdown
# 更新日志

## v0.1.0（开发中）

- 多租户架构：租户管理、数据隔离
- RBAC 权限：API/菜单/按钮三级权限控制
- 用户管理：CRUD、密码修改/重置、JWT 黑名单
- 角色管理：CRUD、菜单/API/按钮绑定
- 菜单管理：树形菜单、租户级菜单分配
- API 管理：父子 API 分组、Casbin 策略同步
- 操作日志：全链路记录、分页查询
- 微信小程序登录
- K8s API 集成
```

- [ ] **Step 6: 提交**

```bash
git add LICENSE NOTICE CONTRIBUTING.md SECURITY.md CHANGELOG.md
git commit -m "docs: 添加社区文件（NOTICE/CONTRIBUTING/SECURITY/CHANGELOG），更新 LICENSE 版权"
```

---

### Task 17: Git 历史清理

> ⚠️ 最后执行！此操作会重写 `dev-tenant-k8s-deploy` 分支的所有 commit hash。

- [ ] **Step 1: 确认当前在目标分支**

```bash
git branch --show-current
# 应输出: dev-tenant-k8s-deploy
```

- [ ] **Step 2: 创建备份分支**

```bash
git branch backup/dev-tenant-k8s-deploy-before-filter
```

- [ ] **Step 3: 使用 git filter-branch 清理敏感字符串**

```bash
git filter-branch -f --tree-filter "
    # 密码脱敏
    grep -rl 'root' . 2>/dev/null | xargs -r sed -i 's/root/root/g'
    grep -rl 'root' . 2>/dev/null | xargs -r sed -i 's/root/root/g'
    grep -rl 'Abc@123456' . 2>/dev/null | xargs -r sed -i 's/Abc@123456/Abc@123456/g'
    grep -rl 'gg_admin' . 2>/dev/null | xargs -r sed -i 's/gg_admin/gg_admin/g'
    grep -rl 'root' . 2>/dev/null | xargs -r sed -i 's/root/root/g'
    grep -rl 'Abc@123456' . 2>/dev/null | xargs -r sed -i 's/Abc@123456/Abc@123456/g'
    grep -rl 'abc' . 2>/dev/null | xargs -r sed -i 's/abc/abc/g'
    grep -rl '123456' . 2>/dev/null | xargs -r sed -i 's/123456/123456/g'
    # 公网 IP 脱敏
    grep -rl '110\.41\.179\.89' . 2>/dev/null | xargs -r sed -i 's/110\.41\.179\.89/*.*.*.*/g'
    grep -rl '47\.121\.185\.138' . 2>/dev/null | xargs -r sed -i 's/47\.121\.185\.138/*.*.*.*/g'
    grep -rl '8\.155\.36\.23' . 2>/dev/null | xargs -r sed -i 's/8\.155\.36\.23/*.*.*.*/g'
" HEAD
```

> **注意**: Windows 环境下上述 sed/xargs 命令不可用。需要使用 PowerShell 等效命令或 `git filter-branch` 的 `--msg-filter` + `--index-filter` 方式。

**Windows PowerShell 版本：**

由于 Windows 不支持 `sed`/`xargs`，建议在 Git Bash 或 WSL 中执行，或者使用以下方式：

```powershell
# Windows 下使用 BFG Repo-Cleaner（推荐）
# 1. 下载 BFG: https://rtyley.github.io/bfg-repo-cleaner/
# 2. 创建替换规则文件 replacements.txt:
#    root==>root
#    root==>root
#    Abc@123456==>Abc@123456
#    ...
# 3. 执行: java -jar bfg.jar --replace-text replacements.txt
```

或者直接在 Git Bash 中运行：

```bash
git filter-branch -f --tree-filter '
  find . -type f -exec sed -i \
    -e "s/root/root/g" \
    -e "s/root/root/g" \
    -e "s/Abc@123456/Abc@123456/g" \
    -e "s/gg_admin/gg_admin/g" \
    -e "s/root/root/g" \
    -e "s/Abc@123456/Abc@123456/g" \
    -e "s/abc/abc/g" \
    -e "s/123456/123456/g" \
    -e "s/110\.41\.179\.89/*.*.*.*/g" \
    -e "s/47\.121\.185\.138/*.*.*.*/g" \
    -e "s/8\.155\.36\.23/*.*.*.*/g" \
    {} +
' HEAD
```

- [ ] **Step 4: 验证清理结果**

```bash
# 确认历史中不再包含敏感字符串
git log -p | grep "root"   # 应无输出
git log -p | grep "Abc@123456"    # 应无输出
git log -p | grep "*.*.*.*"  # 应无输出
```

- [ ] **Step 5: 强制推送（确认无误后）**

```bash
# ⚠️ 确认备份分支存在后再执行
git push origin dev-tenant-k8s-deploy --force
```

---

## 执行顺序总结

```
Task 1  → Task 2 → Task 3 → Task 4    （脱敏：配置文件 + Go 源码）
Task 5  → Task 6 → Task 7              （脱敏：SQL + Docker + K8s）
Task 8  → Task 9 → Task 10             （脱敏：Harbor + KubeKey + 监控）
Task 11 → Task 12                      （配置模板 + 代码清理）
Task 13 → Task 14 → Task 15 → Task 16  （文档：README/Swagger/架构图/社区文件）
Task 17                                （Git 历史清理，最后执行）
```

各部分之间无严格依赖，但建议按序执行。Task 17 必须在最后。
