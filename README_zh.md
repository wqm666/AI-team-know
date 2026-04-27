<p align="center">
  <img src="https://img.shields.io/badge/Go-1.23+-00ADD8?style=for-the-badge&logo=go&logoColor=white" alt="Go">
  <img src="https://img.shields.io/badge/PostgreSQL-16+pgvector-4169E1?style=for-the-badge&logo=postgresql&logoColor=white" alt="PostgreSQL">
  <img src="https://img.shields.io/badge/MCP-StreamableHTTP-8A2BE2?style=for-the-badge" alt="MCP">
  <img src="https://img.shields.io/badge/License-MIT-green?style=for-the-badge" alt="License">
  <a href="https://github.com/wqm666/AI-team-know/stargazers"><img src="https://img.shields.io/github/stars/wqm666/AI-team-know?style=for-the-badge" alt="Stars"></a>
</p>

<h1 align="center">Team-Know</h1>

<h3 align="center">AI 原生团队知识库 —— 让每个团队都成为超级团队</h3>

<p align="center">
  <strong>一个人踩过的坑，全团队都能避开；一个人的好方案，全团队都能参考。</strong>
</p>

<p align="center">
  <a href="README.md">English</a> · <a href="https://github.com/wqm666/AI-team-know/issues">报告 Bug</a> · <a href="https://github.com/wqm666/AI-team-know/issues">功能建议</a>
</p>

---

## 先问一个问题

> AI Coding 工具越来越强了，为什么你的团队还没有实现"质变式提效"？

答案也许出乎意料：**瓶颈不在 AI 能不能写好代码，而在于你能不能把任务准确传达给 AI。**

从 `人 → 系统` 变成 `人 → AI → 系统`，信息传递多了一个节点。如果任务很复杂、需要大量背景知识和团队规范，整个系统的能力上限就取决于人类的表达输出能力 —— 这很不稳定，也很不高效。

**本质问题是：专家知识没有被体系化、结构化、自动化地沉淀与复用。**

这就是 Team-Know 要解决的问题。

## 什么是 Team-Know？

**Team-Know** 是一个自托管的团队知识库服务，通过 [MCP 协议](https://modelcontextprotocol.io/)将 AI 编码工具（Cursor、Claude Code 等）接入团队共享知识。

它不是一个普通的文档系统。它是 **AI 编码时代的团队大脑** ——

- 编码前，AI 自动拉取团队规范和历史坑点
- 编码中，AI 按需查询领域知识和代码模式
- 编码后，AI 自动沉淀踩坑经验和技术决策

> 当 AI 成为团队中最大的"新人"，所有隐性知识都必须变成显性资产。
> AI 只能消费被明确外化的知识 —— 你脑子里知道但没写下来的东西，对 AI 来说等于不存在。

## 真实场景：从 30 分钟到 1 分钟

```
第一步：同学 A 踩坑并解决
   └── A 在 Cursor 中调试了 30 分钟，终于定位到 tsconfig 配置问题

第二步：系统自动沉淀
   └── 会话结束后，系统识别到"踩坑会话"（多轮调试、报错信息）
   └── 定时任务自动触发 LLM 提取关键经验，沉淀到团队知识库

第三步：两周后，同学 B 直接受益
   └── B 遇到了同样的问题
   └── AI 通过 know_search 自动召回知识库中的经验
   └── 不仅展示了解决方案，还结合 B 的实际配置做了进一步分析

结果：A 花了 30 分钟，B 只用了 1 分钟
```

**这就是团队知识共享的价值。**

## 核心亮点

<table>
<tr>
<td width="50%">

### 四层物料，让 AI 有东西可抄

不是让 AI "写"代码，而是让 AI "抄+改"代码。四层物料各司其职：

- **开发规范** —— 团队的底线规则
- **代码模式** —— 可复制的代码骨架
- **领域知识** —— 踩坑经验和技术决策
- **任务规格** —— 历史技术方案参考

</td>
<td width="50%">

### 三级作用域，知识自动继承

知识不是扁平列表，而是按三级组织：

- **全局** —— 所有项目通用的规范
- **业务域** —— 同域项目共享的标准
- **仓库** —— 特定项目的规则和知识

AI 拉取时三层自动合并，仓库优先级最高。

</td>
</tr>
<tr>
<td width="50%">

### 三路并行检索

关键词匹配、全文搜索、向量语义检索同时运行，结果智能合并去重。当知识量增长，向量检索能发现关键词无法匹配的语义关联 —— 比如"页面白屏"和"组件渲染失败"。

</td>
<td width="50%">

### 自动学习，零手动维护

AI 在编码过程中自动捕获：
- 编码规范与偏好
- 技术决策与选型理由
- 业务模式与标准实现

不需要手动写文档，知识从日常研发中自动流入。

</td>
</tr>
</table>

## 数据飞轮：越用越强

```
┌──────────────────────────────────────────────────┐
│                                                  │
│   使用越多 ──→ 数据越丰富 ──→ AI 越精准          │
│      ↑                            │              │
│      └────────────────────────────┘              │
│                                                  │
│           这就是"数据飞轮"效应                     │
│                                                  │
└──────────────────────────────────────────────────┘
```

每次需求交付都在为物料体系补充新内容：

- 踩过的坑 → 沉淀为**领域知识**
- 好的实现 → 提炼为**代码模式**
- 发现的规范缺失 → 补充到**开发规范**

> 模型会换代，脚手架会扔掉，但团队知识只会越积越厚。
> **90% 抄，10% 写。** 这才是 AI 编码真正的护城河。

## 搭建超级团队：三层知识体系

Team-Know 是三层知识体系中的核心一环：

| 层级 | 名称 | 内容 | 目标 |
|------|------|------|------|
| 1 | **个人知识库** | 业务知识、学习笔记、工作经验 | 构建懂你的数字分身 |
| 2 | **团队知识库** (Team-Know) | 团队规范、踩坑经验、业务标准 | 新人来了直接对接，秒变老手 |
| 3 | **AI Coding 工具层** | 代码规范、样板间、接口规格 | 消费知识，稳定输出 |

```
个人知识 ──沉淀──→ 团队知识 ──注入──→ AI 工具
                      ↑                   │
                      └───── 反馈闭环 ─────┘
```

> 投资的不是脚手架，而是知识资产。
> 团队的代码模式、领域知识、开发规范不会因为模型升级而过时。
> 代码可以随时推翻重来，但你用来判断代码好不好的标准得有人维护。

## AI 全链路开发流程

Team-Know 覆盖 AI 开发的全生命周期：

| 步骤 | 传统流程 | AI + Team-Know 流程 |
|------|---------|-------------------|
| 1. 需求理解 | 人读 PRD | AI 读 PRD + `know_search` 召回历史相似需求 |
| 2. 技术方案 | 人写方案，靠回忆 | AI 生成 SPEC + 参考历史方案 |
| 3. 找参考代码 | 人翻代码 | `know_search(type="pattern")` 召回样板间 |
| 4. 写代码 | 人写代码 | AI 照着样板间抄，遇错先搜 `know_search` |
| 5. Debug | 人 debug，问同事 | AI 自动召回踩坑经验 |
| 6. Code Review | 人工 CR | AI 对照 rules 自动检查 |
| 7. 经验沉淀 | 经验留在人脑里 | `know_learn` + `know_analyze_session` 自动沉淀 |
| 8. 新人复用 | 新人重新踩坑 | AI 自动召回所有经验，新人秒上手 |

---

## 四层物料体系

| 层 | 内容 | 加载方式 | 比喻 |
|----|------|---------|------|
| **开发规范** (Rules) | 编码规范、命名约定、禁止事项 | 静态注入 → AGENTS.md | 装修手册："规矩是什么" |
| **代码模式** (Patterns) | 可复制的模板代码骨架 | 静态注入 → 提示词引用 | 样板间："代码长什么样" |
| **领域知识** (Knowledge) | 踩坑经验、技术决策、FAQ | 动态检索 → MCP 按需拉取 | 老师傅经验："有什么坑" |
| **任务规格** (Specs) | 历史技术方案 | 按需读取 | 施工图纸："之前怎么做的" |

### 物料的继承与合并

当 AI 为某个仓库拉取物料时，三级自动合并：

```
最终物料 = 全局物料 + 业务域物料 + 仓库物料

合并规则：
  rules（开发规范）：拼接，仓库级优先级最高
  patterns（代码模式）：合并，仓库级覆盖同名模板
  knowledge（领域知识）：合并去重，全部返回
  specs（任务规格）：只返回仓库级，不继承
```

## 架构

```
┌────────────────────────────────────────────────────┐
│            AI 客户端（Cursor / Claude Code）          │
│                    ↕ MCP 协议                       │
└─────────────────────┬──────────────────────────────┘
                      │
┌─────────────────────▼──────────────────────────────┐
│               Nginx (:9200)                        │
│    /web → 前端    /api → 后端    /mcp → MCP 端点    │
└──┬────────────────┬────────────────────────────────┘
   │                │
   ▼                ▼
前端 (React)      后端 (Go)
                    │
              ┌─────┼──────┐
              ▼     ▼      ▼
           Keyword  FTS  Vector     ← 三路检索并行
              │     │      │
              └─────┼──────┘
                    ▼
           Orchestrator（合并去重排序）
                    │
                    ▼
           PostgreSQL + pgvector
        （全局 / 域 / 仓库三级存储）
```

## MCP 工具

### 获取类工具（AI 主动拉取）

| 工具 | 用途 | 返回内容 |
|------|------|---------|
| `know_init` | 首次接入仓库 | 仓库是否已注册 + 四层知识概况 |
| `know_update` | 基于 git diff 增量更新 | 当前四层知识 + 时间戳（供增量 diff） |
| `know_pull` | 拉取最新物料到本地 | 合并后的规范文件（三级知识已合并） |
| `know_search` | 检索领域知识 | 知识条目 + 相关性分数 + 来源层级 + action 指引 |

### 写入类工具（AI 主动贡献）

| 工具 | 用途 | 返回内容 |
|------|------|---------|
| `know_upload` | 上传物料到服务端 | 更新确认 + 新时间戳 |
| `know_learn` | 沉淀编码经验 | 知识保存确认 + ID + auto 状态 |
| `know_feedback` | 反馈有用的知识 | 反馈记录确认（useful_count+1） |
| `know_analyze_session` | 会话结束时提取知识 | 分析结果 + 提取的知识条目列表 |

### 关键设计

- **分层递进检索**：先查仓库级 → 不足查域级 → 再查全局，结果带 source 标明来源
- **Action 指引**：每个搜索结果附带 action 字段，根据类型给出具体建议（如"应用此修复"或"复制代码骨架"）
- **知识生命周期**：auto（AI 自动生成）→ pending → approved（人工审核）
- **去重三级机制**：ID → 名称/标题 → 内容 hash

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

连接后，你的 AI 助手就能：
- `know_pull` —— 编码前自动拉取团队规范
- `know_search` —— 编码中按需检索领域知识
- `know_learn` —— 编码后自动沉淀踩坑经验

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

三种检索器并行运行，通过 Orchestrator 合并结果：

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

> **检索技术演进**：当前阶段（知识量 < 1000）使用关键词检索为主，向 RAG 向量检索（Embedding + LanceDB）迁移。知识沉淀的价值会随着规模增长而加速释放 —— 量变带来质变。

## 知识数据流转生命周期

| 阶段 | 内容 |
|------|------|
| 1. 知识产生 | 三个来源：AI 编码中 `know_learn`、人工 `know_upload`、会话结束 `analyze_session` |
| 2. 校验去重 | UTF-8 编码校验 → 类型校验 → 标题相似度去重 |
| 3. 保存入库 | `SaveLayers()` 以 merge/full 模式写入，状态标记为 auto（待审核） |
| 4. 三级存储 | 落入仓库级 / 域级 / 全局三层存储 |
| 5. 知识检索 | AI 调用 `know_search` → Orchestrator 并行调度三个检索器 |
| 6. 返回应用 | Merger 去重排序后返回（含 score、source、action 推荐） |
| 7. 反馈闭环 | AI 解决问题后调 `know_feedback` → useful_count+1 → 影响未来排序 |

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

## 路线图

- [x] 四层物料体系（Rules / Patterns / Knowledge / Specs）
- [x] 三级作用域（全局 / 域 / 仓库）与自动继承合并
- [x] 三路并行检索（关键词 + 全文 + 向量语义）
- [x] 8 个 MCP 工具完整覆盖获取 + 贡献
- [x] 自动学习与经验沉淀
- [x] Web 管理界面
- [x] Docker 一键部署
- [ ] 知识审核工作流（auto → pending → approved）
- [ ] 向量检索向 RAG（Embedding + LanceDB）迁移
- [ ] 知识消费数据看板（召回率、覆盖率、有用率）
- [ ] Code Review AI（读 diff + rules → 输出 CR 意见）
- [ ] 历史 SPEC 归档与召回
- [ ] 个人知识库与团队知识库互通共享
- [ ] 浏览器插件：一键捕获网页知识

## 参与贡献

欢迎各种形式的贡献！请查看 [CONTRIBUTING.md](CONTRIBUTING.md) 了解详情。

1. Fork 本仓库
2. 创建特性分支 (`git checkout -b feature/amazing-feature`)
3. 提交更改 (`git commit -m 'feat: add amazing feature'`)
4. 推送分支 (`git push origin feature/amazing-feature`)
5. 提交 Pull Request

## 相关项目

- [AI-personal-knows](https://github.com/wqm666/AI-personal-knows) —— AI 个人知识库，构建你的数字分身
- [mcp-go](https://github.com/mark3labs/mcp-go) —— MCP 协议 Go 实现
- [pgvector](https://github.com/pgvector/pgvector) —— PostgreSQL 向量相似度搜索

## Star History

<p align="center">
  <a href="https://github.com/wqm666/AI-team-know/stargazers">
    <img src="https://starchart.cc/wqm666/AI-team-know.svg?variant=adaptive" alt="Star History Chart" width="600">
  </a>
</p>

## 许可证

[MIT](LICENSE) —— 自由使用、Fork、二次开发。

---

<p align="center">
  <strong>AI 编码的质量上限取决于你喂给它什么，而非它本身有多强。</strong>
  <br />
  <sub>Team-Know —— 让团队知识成为 AI 编码真正的护城河。</sub>
</p>
