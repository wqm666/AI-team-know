<p align="center">
  <h1 align="center">Team-Know</h1>
  <p align="center">
    AI 驱动的团队知识库 —— 让 AI 编码工具共享团队经验
    <br />
    <a href="README.md">English</a> · <a href="https://github.com/wqm666/AI-team-know/issues">报告 Bug</a> · <a href="https://github.com/wqm666/AI-team-know/issues">功能建议</a>
  </p>
</p>

<p align="center">
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-blue.svg" alt="License" /></a>
  <a href="https://golang.org/"><img src="https://img.shields.io/badge/Go-1.23+-00ADD8.svg" alt="Go Version" /></a>
  <a href="https://github.com/wqm666/AI-team-know/actions"><img src="https://github.com/wqm666/AI-team-know/actions/workflows/ci.yml/badge.svg" alt="CI" /></a>
</p>

---

**Team-Know** 是一个自托管的知识库服务，通过 [MCP 协议](https://modelcontextprotocol.io/) 将 AI 编码工具（Cursor、Claude Code 等）接入团队共享知识。

**核心理念：** A 踩过的坑，B 不再踩 —— 因为 AI 已经知道答案了。

## 特性

- **MCP 原生** —— 兼容所有支持 MCP 的 AI 工具（Cursor、Claude Code、Windsurf 等）
- **四层物料体系** —— 规范、模式、知识、规格
- **三路检索** —— 关键词匹配、全文检索、向量语义检索并行运行
- **自动学习** —— AI 在编码过程中自动捕获踩坑经验、技术决策和常见问题
- **三级作用域** —— 全局、业务域、仓库级知识，支持继承
- **自托管** —— 数据留在自己的服务器上
- **一键部署** —— Docker Compose，几分钟就绪

## 架构

```
┌────────────────────────────────────┐
│  AI 工具（Cursor / Claude Code）    │
│          ↕ MCP 协议                │
└──────────────┬─────────────────────┘
               │
┌──────────────▼─────────────────────┐
│          Nginx (:9200)             │
│  /web → 前端  /api → 后端          │
│  /mcp → MCP 端点                   │
└──┬──────────┬──────────────────────┘
   │          │
   ▼          ▼
前端 (React)  后端 (Go)
              │
         ┌────┼────┐
         ▼    ▼    ▼
      Keyword FTS  Vector    ← 三种检索并行
         │    │    │
         └────┼────┘
              ▼
     PostgreSQL + pgvector
```

## 四层物料体系

| 层 | 内容 | 加载方式 | 说明 |
|----|------|---------|------|
| 开发规范 (rules) | 编码规范、命名约定、禁止事项 | 静态注入 | AI 必须遵守的底线 |
| 代码模式 (patterns) | 可复制的模板代码 | 静态注入 | AI 照着抄，不从零写 |
| 领域知识 (knowledge) | 踩坑经验、技术决策、FAQ | 动态检索 | AI 编码时按需查询 |
| 任务规格 (specs) | 历史技术方案 | 按需读取 | 修改模块前了解历史决策 |

## MCP 工具

| 工具 | 用途 | 触发方式 |
|------|------|---------|
| `know_init` | 首次接入仓库 | 手动："帮我初始化知识库" |
| `know_update` | 基于 git diff 增量更新 | 手动："帮我更新团队知识" |
| `know_upload` | 上传物料到服务端 | AI 生成后自动调用 |
| `know_pull` | 拉取最新物料到本地 | 手动："拉取团队规范" |
| `know_search` | 检索领域知识 | AI 编码时自动调用 |
| `know_learn` | 自动沉淀编码经验 | AI 检测到踩坑/决策时自动调用 |
| `know_feedback` | 反馈有用的知识 | AI 应用方案后自动调用 |
| `know_analyze_session` | 会话结束时提取知识 | AI 在会话结束时调用 |

## 快速开始

### 前置条件

- Docker + Docker Compose
- Git

### 1. 克隆代码

```bash
git clone https://github.com/wqm666/AI-team-know.git /opt/team-know
cd /opt/team-know
```

### 2. 创建配置

```bash
cp config.json.example config.json
```

编辑 `config.json`：
- 向量检索需要 HuggingFace API Key（免费申请：https://huggingface.co/settings/tokens）
- 不需要向量检索则把 vector retriever 的 `enabled` 改为 `false`

### 3. 启动

```bash
docker compose up -d --build
```

### 4. 访问

| 服务 | 地址 |
|------|------|
| Web 管理端 | `http://你的服务器IP:9200/web` |
| MCP 端点 | `http://你的服务器IP:9200/mcp` |
| 健康检查 | `http://你的服务器IP:9200/api/health` |

### 5. 后续更新

```bash
bash deploy.sh
```

## AI 工具接入

### Cursor

在 `.cursor/mcp.json` 中添加：

```json
{
  "mcpServers": {
    "team-know": {
      "url": "http://你的服务器IP:9200/mcp"
    }
  }
}
```

### Claude Code

在 `~/.claude/settings.json` 中添加：

```json
{
  "mcpServers": {
    "team-know": {
      "url": "http://你的服务器IP:9200/mcp"
    }
  }
}
```

## 本地开发

### 后端

```bash
# 文件模式（无需数据库）
go run ./cmd/server/
# 默认监听 :8080
```

### 前端

```bash
cd web
npm install
npm run dev
# 默认监听 :5173，API 代理到 localhost:8080
```

### 使用 PostgreSQL

```bash
# 仅启动 PostgreSQL
docker compose up -d postgres

# 使用 PG 配置运行后端
cp config.json.example config.json
# 编辑 config.json：将 store.type 设为 "postgres" 并配置 dsn
go run ./cmd/server/
```

## 检索模式

系统支持三种检索方式并行运行，通过 Orchestrator 合并结果：

| 检索器 | 依赖 | 能力 | 适用场景 |
|--------|------|------|---------|
| Keyword | 无 | 精确关键词匹配 | 始终启用，兜底 |
| FTS | PostgreSQL | 全文检索、分词模糊匹配 | 知识量 > 200 条 |
| Vector | PostgreSQL + pgvector + Embedder | 语义相似度 | 知识量 > 500 条 |

配置示例（`config.json`）：

```json
{
  "retrievers": [
    { "type": "keyword", "enabled": true },
    { "type": "fts", "enabled": true },
    {
      "type": "vector", "enabled": true,
      "embedder": { "type": "huggingface", "model": "BAAI/bge-m3", "api_key": "..." }
    }
  ]
}
```

## 项目结构

```
team-know/
├── cmd/server/main.go           # 启动入口
├── internal/
│   ├── model/                   # 数据模型
│   ├── store/                   # 存储层（FileStore / PgStore）
│   ├── retriever/               # 检索层（Keyword / FTS / Vector + Orchestrator）
│   ├── service/                 # 业务逻辑（物料合并、格式化输出）
│   ├── mcp/                     # MCP 接入层（8 个工具）
│   ├── api/                     # HTTP API（Web 管理端）
│   ├── config/                  # 配置结构
│   └── logger/                  # 结构化日志
├── web/                         # React 前端（独立项目）
├── docker-compose.yml           # 一键部署
├── Dockerfile                   # 后端容器
├── deploy.sh                    # 部署脚本
├── Makefile                     # 开发快捷命令
└── config.json.example          # 配置模板
```

## 参与贡献

欢迎贡献代码！请查看 [CONTRIBUTING.md](CONTRIBUTING.md) 了解详情。

## 许可证

本项目使用 MIT 许可证 —— 详见 [LICENSE](LICENSE) 文件。

## 致谢

- [MCP (Model Context Protocol)](https://modelcontextprotocol.io/) by Anthropic
- [mcp-go](https://github.com/mark3labs/mcp-go) — Go MCP SDK
- [pgvector](https://github.com/pgvector/pgvector) — PostgreSQL 向量相似度搜索
