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
