---
name: team-know-search
description: 从团队知识库搜索经验和规范。编码前、遇到报错时、做技术决策时应主动调用。触发词：搜知识、查知识库、团队知识、有没有相关经验、之前怎么处理的、know search。TRIGGER proactively when：写新代码前、遇到报错、技术决策、问"我们这里怎么做"。
---
# 搜索团队知识库

## 何时使用

**必须主动触发**（不需要用户要求）：
1. **写新代码前** — 搜索相关的 patterns（代码模式）、conventions（规范）、pitfalls（已知坑）
2. **遇到报错** — 先搜索知识库看有没有已知解决方案，再自己调试
3. **做技术决策** — 搜索过往的 decision（技术决策）记录，避免重复讨论
4. **接触不熟悉的模块** — 搜索 domain knowledge 和 constraints
5. **用户问"我们怎么做 X"** — 搜索团队规范和惯例

**被动触发**：用户说"搜知识"、"查知识库"、"/team-know-search"

## 前置条件

需要知道当前仓库的 Git remote URL。获取方式：
```bash
git remote get-url origin
```

## 必须执行的步骤

### 1. 获取 repo_url

```bash
git remote get-url origin
```

### 2. 构造搜索查询

从当前上下文提取关键词：
- 使用核心概念词，不要用完整句子
- 报错场景：使用错误关键词 + 模块名
- 决策场景：使用技术方案名
- 如果第一次没结果，换同义词重试

### 3. 调用 MCP 搜索

调用 `mcp__team-know__know_search`：

| 参数 | 值 |
|------|---|
| repo_url | 步骤 1 获取的 URL |
| query | 搜索关键词 |
| type | 可选，按需过滤：pitfall / decision / faq / pattern / spec |
| limit | 5（默认） |

### 4. 使用搜索结果

- **有结果** — 融入回答中，说明"根据团队知识库..."
- **有 pattern** — 按照模式中的代码模板作为脚手架，不要从零写
- **有 pitfall** — 提醒用户注意这个已知问题，给出解决方案
- **有 decision** — 遵循已有决策，除非有充分理由变更
- **无结果** — 正常回答，不需要告诉用户"没搜到"

### 5. 反馈有用的结果

如果搜索结果确实帮助解决了问题，调用 `mcp__team-know__know_feedback`：

| 参数 | 值 |
|------|---|
| item_id | 有用条目的 ID |

## 搜索策略示例

| 场景 | 搜索词 |
|------|--------|
| 写一个新的 Controller | `Controller 模式 pattern` |
| Redis 连接超时 | `Redis 超时 timeout` |
| 选用哪个日志库 | `日志 选型 decision` |
| 文件上传接口怎么写 | `文件上传 API` |

## 重要原则

- **搜索零成本**，宁可多搜一次也不要错过已有知识
- 团队知识库的记录优先于通用知识（因为它反映团队的实际实践）
- 不要在回答中暴露搜索的技术细节（ID、score 等）
