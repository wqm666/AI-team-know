# Contributing to Team-Know

[中文版](#中文)

Thank you for your interest in contributing to Team-Know! This document provides guidelines for contributing to the project.

## How to Contribute

### Reporting Bugs

- Use [GitHub Issues](https://github.com/wqm666/AI-team-know/issues) to report bugs
- Include steps to reproduce, expected behavior, and actual behavior
- Include your Go version, OS, and Docker version if relevant

### Suggesting Features

- Open a [GitHub Issue](https://github.com/wqm666/AI-team-know/issues) with the `enhancement` label
- Describe the use case and why it would be valuable

### Pull Requests

1. Fork the repository
2. Create a feature branch: `git checkout -b feature/my-feature`
3. Make your changes
4. Run tests: `make test`
5. Run linter: `make lint`
6. Commit with a clear message
7. Push and open a Pull Request

### Development Setup

```bash
# Clone your fork
git clone https://github.com/YOUR_USERNAME/team-know.git
cd team-know

# Backend
go run ./cmd/server/

# Frontend
cd web
npm install
npm run dev
```

### Code Style

- **Go**: Follow standard Go conventions. Run `gofmt` before committing.
- **TypeScript/React**: Follow the existing code style. ESLint is configured.
- **Commits**: Use clear, descriptive commit messages.

### Project Structure

- `cmd/` — Application entry points
- `internal/` — Core business logic (not importable by external packages)
- `web/` — React frontend (standalone project)

### Testing

```bash
# Run Go tests
make test

# Run with coverage
make test-cover
```

### Documentation

- Update README.md (English) and README_zh.md (Chinese) for user-facing changes
- Keep code comments minimal — only explain non-obvious "why"

## Code of Conduct

Be respectful, constructive, and welcoming. We follow the [Contributor Covenant](https://www.contributor-covenant.org/).

---

<a id="中文"></a>
# 贡献指南

感谢你有兴趣为 Team-Know 做贡献！以下是参与本项目的指南。

## 如何贡献

### 报告 Bug

- 使用 [GitHub Issues](https://github.com/wqm666/AI-team-know/issues) 报告 Bug
- 请包含复现步骤、期望行为和实际行为
- 如果相关，请附上 Go 版本、操作系统和 Docker 版本

### 功能建议

- 在 [GitHub Issues](https://github.com/wqm666/AI-team-know/issues) 中创建带 `enhancement` 标签的 Issue
- 描述使用场景及其价值

### Pull Request

1. Fork 本仓库
2. 创建功能分支：`git checkout -b feature/my-feature`
3. 进行修改
4. 运行测试：`make test`
5. 运行代码检查：`make lint`
6. 编写清晰的 commit 信息
7. Push 并创建 Pull Request

### 开发环境搭建

```bash
# 克隆你的 fork
git clone https://github.com/YOUR_USERNAME/team-know.git
cd team-know

# 后端
go run ./cmd/server/

# 前端
cd web
npm install
npm run dev
```

### 代码风格

- **Go**：遵循标准 Go 规范，提交前运行 `gofmt`
- **TypeScript/React**：遵循已有代码风格，已配置 ESLint
- **提交信息**：使用清晰、描述性的提交信息

### 测试

```bash
# 运行 Go 测试
make test

# 运行带覆盖率的测试
make test-cover
```

### 文档

- 用户可见的改动需同时更新 README.md（英文）和 README_zh.md（中文）
- 代码注释保持精简 —— 只解释不明显的「为什么」

## 行为准则

请保持尊重、建设性和包容。我们遵循 [Contributor Covenant](https://www.contributor-covenant.org/)。
