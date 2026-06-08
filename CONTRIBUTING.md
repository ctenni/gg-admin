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
