# Team-Know

团队知识库系统 —— AI 驱动的知识沉淀、管理与召回平台。

让 AI 编码工具（Cursor / Claude Code 等）接入团队共享知识，实现"A 踩的坑，B 不再踩"。

## 架构

```
┌────────────────────────────────────┐
│  AI 工具（Cursor / Claude Code）    │
│          ↕ MCP 协议                │
└──────────────┬─────────────────────┘
               │
┌──────────────▼─────────────────────┐
│          Nginx (:9200)             │
│  /web → 前端  /api → 后端  /mcp → MCP │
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
| `know_init` | 首次接入仓库 | 手动 / skill: team-know-manage |
| `know_update` | 基于 git diff 增量更新 | 手动 / skill: team-know-manage |
| `know_upload` | 上传物料到服务端 | 手动 / skill: team-know-manage |
| `know_pull` | 拉取最新物料到本地 | 手动 / skill: team-know-manage |
| `know_search` | 检索领域知识 | **自动** / skill: team-know-search |
| `know_learn` | 自动沉淀编码经验 | **自动** / skill: team-know-learn |
| `know_feedback` | 标记知识有用 | 自动（搜索结果被采纳后） |
| `know_analyze_session` | 会话结束批量提取 | 手动 / skill: team-know-session |

## Skill 体系

Skill 是 Claude Code 的触发式指令，解决 MCP 工具"有但 AI 不主动调用"的问题。通过 skill 引导 AI 在正确时机调用正确的 MCP 工具。

| Skill | 功能 | 触发方式 | 对应 MCP 工具 |
|-------|------|---------|--------------|
| `team-know-search` | 搜索团队知识 | **主动**：写代码前/遇到报错/技术决策时自动触发 | `know_search` + `know_feedback` |
| `team-know-learn` | 保存编码经验 | **主动**：检测到踩坑/决策/约定时自动触发 | `know_learn` |
| `team-know-manage` | 管理知识库 | 手动："初始化知识库"/"拉取规范"/"上传知识" | `know_init` + `know_pull` + `know_upload` + `know_update` |
| `team-know-session` | 会话结束提取 | 手动："总结会话"/"提取知识" | `know_analyze_session` |

### 安装 Skill

将 `skills/` 目录下的 skill 复制到 Claude Code 的 skill 目录：

```bash
# 复制到用户级 skill 目录
cp -r skills/team-know-* ~/.claude/skills/
```

或在 Claude Code 中通过项目配置引用。

### 知识审核流程

系统采用**类 Git 主分支保护模型**，确保知识正确性：

```
AI 自动保存 (know_learn / know_analyze_session)
    ↓  status = "auto"（待审核）
知识库存储（不可搜索）
    ↓  人工在 Web 端审核（/web/review）
通过 → status = "approved" → 对团队搜索可见
拒绝 → status = "rejected" → 不可搜索
撤回 → status = "auto"     → 重新审核
```

只有 `approved` 状态的知识会被 `know_search` 返回，防止错误知识扩散。

## 快速部署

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
| Web 管理端 | `http://服务器IP:9200/web` |
| MCP 端点 | `http://服务器IP:9200/mcp` |
| API | `http://服务器IP:9200/api/health` |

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
      "url": "http://服务器IP:9200/mcp"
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
      "url": "http://服务器IP:9200/mcp"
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

## 检索模式

系统支持三种检索方式并行运行，通过 Orchestrator 合并结果：

| 检索器 | 依赖 | 能力 | 适用场景 |
|--------|------|------|---------|
| Keyword | 无 | 精确关键词匹配 | 始终启用，兜底 |
| FTS | PostgreSQL | 全文检索、分词模糊匹配 | 知识量 > 200 |
| Vector | PostgreSQL + pgvector + Embedder | 语义相似度 | 知识量 > 500 |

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
│   ├── api/                     # HTTP API（Web 管理端 + 审核接口）
│   └── config/                  # 配置结构
├── skills/                      # Claude Code Skill 体系
│   ├── team-know-search/        # 搜索知识（主动触发）
│   ├── team-know-learn/         # 保存经验（主动触发）
│   ├── team-know-manage/        # 管理知识库（init/pull/upload/update）
│   └── team-know-session/       # 会话结束提取知识
├── web/                         # React 前端（独立项目）
├── docker-compose.yml           # 一键部署
├── deploy.sh                    # 部署脚本
└── config.json.example          # 配置模板
```
