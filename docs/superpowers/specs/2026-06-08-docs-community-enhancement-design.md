# gg-admin 文档与社区完善设计文档

> 日期：2026-06-08 | 分支：master | 状态：已确认

---

## 背景

gg-admin 已开源至 Gitee，作为个人作品展示。当前项目已有基础 README、LICENSE、社区文件（NOTICE/CONTRIBUTING/SECURITY/CHANGELOG），但 API 文档、贡献模板、部署指南、架构设计文档尚不完善。目标是在现有基础上逐步完善，达到"基础可用"水平。

## 整体方案

共 4 个阶段，按优先级逐步推进：

1. **API 文档（Swagger）** — 生成并配置 Swagger API 文档
2. **贡献指南和 Issue 模板** — 完善社区贡献文档
3. **部署文档** — 补充详细部署指南
4. **架构设计文档** — 编写系统架构设计文档

每个阶段完成后进行验证，确保质量。

---

## 一、API 文档（Swagger）

### 1.1 目标

生成并配置 Swagger API 文档，方便开发者调试和集成。

### 1.2 具体内容

- 使用 `goctl api swagger` 从 `.api` 文件生成 Swagger JSON 文档
- 在 API 网关中添加 Swagger 路由（`/swagger`）
- 在 README 中更新 API 文档访问说明

### 1.3 技术方案

- 使用 go-zero 内置的 `goctl api swagger` 命令
- 将生成的 swagger.json 放在 `api/admin/swagger/` 目录
- 通过 go-zero 的静态文件服务提供访问

### 1.4 涉及文件

| 文件 | 操作 |
|------|------|
| `api/admin/desc/*.api` | 作为 Swagger 生成源 |
| `api/admin/swagger/` | 新建目录，存放生成的 swagger.json |
| `api/admin/internal/handler/routes.go` | 添加 Swagger 静态文件路由 |
| `README.md` | 更新 API 文档访问说明 |

---

## 二、贡献指南和 Issue 模板

### 2.1 目标

完善社区贡献文档，降低贡献门槛。

### 2.2 具体内容

- **完善 CONTRIBUTING.md** — 补充开发环境搭建、代码规范、PR 流程等详细说明
- **添加 Issue 模板** — 在 `.github/ISSUE_TEMPLATE/` 目录下创建：
  - `bug_report.md` — Bug 报告模板
  - `feature_request.md` — 功能建议模板
- **添加 PR 模板** — 在 `.github/PULL_REQUEST_TEMPLATE.md` 创建 PR 模板

### 2.3 技术方案

- 使用 Gitee 标准模板格式
- 模板包含：描述、复现步骤、期望行为、截图等字段

### 2.4 涉及文件

| 文件 | 操作 |
|------|------|
| `CONTRIBUTING.md` | 完善内容 |
| `.github/ISSUE_TEMPLATE/bug_report.md` | 新建 |
| `.github/ISSUE_TEMPLATE/feature_request.md` | 新建 |
| `.github/PULL_REQUEST_TEMPLATE.md` | 新建 |

---

## 三、部署文档

### 3.1 目标

补充详细的部署指南，方便用户快速部署项目。

### 3.2 具体内容

- **创建 `docs/deployment/` 目录**，包含：
  - `docker-deploy.md` — Docker 部署指南（含 docker-compose 配置说明）
  - `k8s-deploy.md` — Kubernetes 部署指南（含 YAML 配置说明）
  - `manual-deploy.md` — 手动部署指南（含 MySQL/Redis/Etcd 配置说明）
- **更新 README.md** — 在快速开始部分增加更详细的部署指引链接

### 3.3 技术方案

- 使用 Markdown 格式，与现有文档风格一致
- 中英双语版本（先写中文，再翻译英文）
- 包含架构图（Mermaid）辅助理解

### 3.4 涉及文件

| 文件 | 操作 |
|------|------|
| `docs/deployment/docker-deploy.md` | 新建 |
| `docs/deployment/k8s-deploy.md` | 新建 |
| `docs/deployment/manual-deploy.md` | 新建 |
| `docs/deployment/docker-deploy.en.md` | 新建（英文版） |
| `docs/deployment/k8s-deploy.en.md` | 新建（英文版） |
| `docs/deployment/manual-deploy.en.md` | 新建（英文版） |
| `README.md` | 更新快速开始部分 |

---

## 四、架构设计文档

### 4.1 目标

编写系统架构设计文档，帮助开发者理解项目整体设计。

### 4.2 具体内容

- **创建 `docs/architecture/` 目录**，包含：
  - `overview.md` — 系统架构概览（整体架构图、模块划分、数据流）
  - `database.md` — 数据库设计（ER 图、表结构说明）
  - `api-design.md` — API 设计规范（RESTful 风格、请求/响应格式）
- **使用 Mermaid 图表** 辅助说明：
  - 系统架构图（基于已有内容完善）
  - 数据库 ER 图
  - 请求流程图

### 4.3 技术方案

- 使用 Markdown + Mermaid 格式
- 中英双语版本
- 与现有 README 中的架构图保持一致风格

### 4.4 涉及文件

| 文件 | 操作 |
|------|------|
| `docs/architecture/overview.md` | 新建 |
| `docs/architecture/database.md` | 新建 |
| `docs/architecture/api-design.md` | 新建 |
| `docs/architecture/overview.en.md` | 新建（英文版） |
| `docs/architecture/database.en.md` | 新建（英文版） |
| `docs/architecture/api-design.en.md` | 新建（英文版） |

---

## 执行顺序

```
第一阶段: API 文档（Swagger）
    ↓
第二阶段: 贡献指南和 Issue 模板
    ↓
第三阶段: 部署文档
    ↓
第四阶段: 架构设计文档
```

各阶段按顺序执行，前一阶段完成后再进入下一阶段。

---

## 风险提示

- **Swagger 生成**：goctl 版本兼容性可能影响 Swagger 生成，需确认 go-zero 版本
- **文档维护**：文档需要随代码更新，建议在 CONTRIBUTING.md 中说明文档更新规范
- **中英双语**：英文翻译需确保专业术语准确，避免歧义
