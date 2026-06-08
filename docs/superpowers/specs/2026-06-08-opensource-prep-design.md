# gg-admin 开源准备设计文档

> 日期：2026-06-08 | 分支：dev-tenant-k8s-deploy | 状态：已确认

---

## 背景

将 gg-admin 项目开源至 Gitee，作为个人作品展示。项目是一个基于 go-zero 的多租户 SaaS 后台管理系统，当前功能已较完整（租户、用户、角色、菜单、API、权限、操作日志），开源目标为整理干净、安全合规即可。

## 整体方案

共 6 个部分，分核心（1/2/3/6）和配套（4/5）两级。

---

## 一、敏感信息脱敏

### 1.1 脱敏映射表

| 类别 | 原始值（示例） | → 脱敏值 |
|------|---------------|---------|
| MySQL root 密码 | `root`、`root` | `root` |
| MySQL 用户/密码 | `gg_admin` / `gg_admin` | `gg_admin` / `gg_admin` |
| Redis 密码 | `Abc@123456` | `Abc@123456` |
| Etcd 密码 | `Abc@123456` | `Abc@123456` |
| JWT AccessSecret | `gg-admin` | `Abc@123456` |
| 微信 AppID | `wxe0c28d289e...` | `abc` |
| 微信 AppSecret | `4c1cc9a43d4f...` | `123456` |
| SSH 密码 | `gc`、`Abc@123456` | `Abc@123456` |
| Harbor admin | `Abc@123456` | `Abc@123456` |
| Harbor DB | `root123` | `Abc@123456` |
| OpenSearch | `admin` | `Abc@123456` |
| 公网 IP | `*.*.*.*`、`*.*.*.*` | `*.*.*.*` |
| 内网 IP | `192.168.x.x`、`10.x.x.x` | 保留不动 |

### 1.2 特殊文件处理

| 文件 | 处理方式 |
|------|---------|
| TLS 私钥/证书 (`*.key`、`*.crt`) | 清空文件内容，文件保留 |
| `deploy/db/init/init-data.sql` 中的 bcrypt hash | 清空文件或删后建空文件 |
| 多实例配置文件 (`*7010.yaml` 等) | 删除 |

### 1.3 涉及范围

约 50+ 个文件，分布：
- `api/admin/etc/`、`rpc/*/etc/`
- `rpc/*/gen/generator.go`
- `rpc/*/model/gormStruct2Table_test.go`
- `deploy/db/init/`
- `deploy/docker/`
- `deploy/k8s*/`
- `deploy/pm-grafana/`

---

## 二、配置文件模板化

### 2.1 .env.example

项目根目录新增 `.env.example`，列出所有可配置环境变量及示例值：

```bash
# 数据库
MYSQL_DSN=gg_admin:gg_admin@tcp(127.0.0.1:3306)/gg_admin?charset=utf8mb4&parseTime=true&loc=Local

# Redis
REDIS_HOST=127.0.0.1:6379
REDIS_PASS=Abc@123456

# Etcd
ETCD_HOSTS=127.0.0.1:2379
ETCD_PASS=Abc@123456

# JWT
JWT_SECRET=Abc@123456
JWT_EXPIRE=86400

# 微信小程序（可选）
WX_APP_ID=abc
WX_APP_SECRET=123456
```

### 2.2 gen/generator.go

3 个生成器文件中的硬编码 DSN 改为优先读环境变量：

```go
dsn := os.Getenv("MYSQL_DSN")
if dsn == "" {
    dsn = "gg_admin:gg_admin@tcp(127.0.0.1:3306)/gg_admin?charset=utf8mb4&parseTime=true&loc=Local"
}
```

### 2.3 保留的 yaml 文件

脱敏后保留 4 个主配置文件：
- `api/admin/etc/api-admin.yaml`
- `rpc/sys/etc/sys.yaml`
- `rpc/superAdmin/etc/superAdmin.yaml`
- `rpc/authHub/etc/authHub.yaml`

---

## 三、README 与文档

### 3.1 README 内容

- 项目简介与特性（多租户、RBAC、微服务）
- 技术栈列表
- 项目目录结构 + 模块说明
- 快速开始（环境要求 → 配置 → 启动）
- 服务端口对照表

### 3.2 Swagger API 文档

使用 go-zero `goctl` 生成 Swagger 文档，接入 API 文档展示。

### 3.3 架构图

README 中放置一张架构图（API Gateway → gRPC Services → MySQL/Redis/Etcd/MinIO）。

---

## 四、社区文件

| 文件 | 动作 |
|------|------|
| `LICENSE` | 已有 Apache 2.0，补填 `Copyright 2026 [版权所有者]` |
| `NOTICE` | 新建，列出依赖项目版权声明 |
| `CONTRIBUTING.md` | 新建，说明如何提 Issue/PR、代码规范 |
| `SECURITY.md` | 新建，安全漏洞报告流程 |
| `CHANGELOG.md` | 新建，记录版本变更 |

### .gitignore 补充

```gitignore
*.key
*.crt
.run/
```

`prompt/` 目录已在 .gitignore 中，不需要额外处理。

---

## 五、代码清理

| 操作 | 说明 |
|------|------|
| `.run/` 从 git 追踪中移除 | 加入 .gitignore 后 `git rm --cached` |
| `gen/generator.go` 注释中的公网 DSN | 脱敏为 `*.*.*.*` |

不做大范围代码重构。

---

## 六、Git 历史清理

### 6.1 范围

仅对当前分支 `dev-tenant-k8s-deploy` 的 Git 历史做字符串替换。

### 6.2 替换映射

使用 `git filter-branch` 对文件内容和 commit message 做全量替换：

| 搜索值 | 替换为 |
|--------|--------|
| `root` | `root` |
| `root` | `root` |
| `Abc@123456` | `Abc@123456` |
| `abc` | `abc` |
| `123456` | `123456` |
| `*.*.*.*` | `*.*.*.*` |
| `*.*.*.*` | `*.*.*.*` |
| `Abc@123456` | `Abc@123456` |
| `root` | `root` |
| `gg_admin` | `gg_admin` |

### 6.3 注意事项

- 先在新分支测试，确认无误后再强制推送覆盖远程
- filter-branch 会重写所有 commit hash，其他协作者需要重新 clone
- 清理完成后，原本的敏感密码应在实际环境中轮换作废

---

## 执行顺序

1. 代码脱敏 + 配置模板化 + 文档 + 社区文件（可并行）
2. .gitignore 更新 + 文件清理
3. Git 历史清理（最后一步，因为会重写历史）

---

## 风险提示

- **微信 AppSecret**：脱敏后仍需在微信开放平台重置，因为 Git 历史中可能残留（即使 filter-branch 后，已有 clone 的人仍持有历史）
- **TLS 私钥**：已提交过的私钥不可再用于生产环境，需重新生成
- **SSH 密码**：如果服务器仍在使用这些密码，开源后即使脱敏也无法保证安全（取决于 filter-branch 是否彻底）
