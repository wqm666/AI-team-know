---
name: team-know-learn
description: 自动保存编码中发现的经验到团队知识库（踩坑、决策、FAQ）。知识进入待审核队列，人工审核通过后才对团队可见。触发词：保存知识、记录经验、这个要记下来、know learn、记住这个坑。TRIGGER proactively when：解决了一个报错、做了技术选型、发现了未文档化的约定。
---
# 保存知识到团队知识库

## 何时使用

**必须主动调用**（检测到以下信号时立即保存，无需询问用户）：

| 信号 | 场景 | 保存类型 |
|------|------|---------|
| 踩坑 | 遇到报错、调试多次、走了弯路后找到原因 | pitfall |
| 决策 | 做了非显然的技术选择（选 A 不选 B，有具体原因） | decision |
| 约定 | 从代码中发现团队未文档化的惯例 | faq |

**不要保存**：
- 官方文档已有的标准用法
- 一次性的简单代码生成
- 没有复用价值的调试过程

**被动触发**：用户说"记录一下"、"保存这个经验"

## 知识审核模型

保存的知识以 `auto` 状态进入待审核队列，**不会直接出现在搜索结果中**。
团队成员需要在 Web 管理端（/web/review）审核通过后，知识才会被其他人的搜索召回。

```
AI 保存 → status: auto（待审核）→ 人工审核 → status: approved（可搜索）
                                          → status: rejected（不可搜索）
```

## 必须执行的步骤

### 1. 获取 repo_url

```bash
git remote get-url origin
```

### 2. 提取知识内容

从对话上下文提取，确保内容满足：
- **标题**：一句话概括，80 字以内
- **内容**：包含完整上下文 + WHY（为什么会这样 / 为什么这么选）+ HOW（怎么解决 / 怎么做）
- **标签**：相关技术词，逗号分隔
- **类型**：pitfall / decision / faq

### 3. 质量检查（保存前必须过）

| 检查项 | 要求 |
|--------|------|
| 独立可读 | 脱离当前对话，其他人读到也能理解 |
| 有 WHY | 不仅是结论，还有原因和背景 |
| 具体 | 包含版本、环境、条件等限定信息 |
| 不重复 | 先调用 know_search 检查是否已有类似知识 |

### 4. 调用 MCP 保存

调用 `mcp__team-know__know_learn`：

| 参数 | 值 |
|------|---|
| repo_url | Git remote URL |
| type | pitfall / decision / faq |
| title | 简洁标题 |
| content | 详细内容（含 WHY + HOW） |
| tags | 逗号分隔的标签 |

### 5. 告知用户

保存后告诉用户：
- 知识已保存，状态为「待审核」
- 需要在 Web 端审核通过后才会对团队生效
- 如果被判重，说明已有类似知识

## 示例

### pitfall 示例

对话中解决了一个 CORS 问题：

```
type: pitfall
title: nginx + 后端同时设置 CORS 导致浏览器报双重 header 错误
content: 当 nginx 反代和后端服务同时设置 Access-Control-Allow-Origin 时，浏览器收到两个相同的 header，CORS 校验失败。解决方法：只在 nginx 层设置 CORS，后端去掉 CORS 中间件。排查耗时约半天。
tags: CORS,nginx,反向代理
```

### decision 示例

对话中做了技术选型：

```
type: decision
title: 分布式锁选 Redis 而非 ZooKeeper
content: 选择 Redis 实现分布式锁。原因：1) 运维对 Redis 更熟悉；2) 当前并发量不需要 ZK 的强一致性。权衡：如果并发量大幅增长需重新评估。
tags: Redis,分布式锁,选型
```
