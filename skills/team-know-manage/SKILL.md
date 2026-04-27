---
name: team-know-manage
description: 管理团队知识库：初始化仓库、拉取规范到本地、上传物料、增量更新。触发词：初始化知识库、拉取知识、拉取规范、上传知识、更新知识、know init、know pull、know upload、know update。
---
# 管理团队知识库

## 何时使用

用户明确要求以下操作时调用：
- "帮我初始化知识库" → 执行 init 流程
- "拉取团队规范" / "同步知识" → 执行 pull 流程
- "上传知识" / "把这些规范上传" → 执行 upload 流程
- "更新知识" / "增量更新" → 执行 update 流程

## 前置条件

所有操作都需要 repo_url：
```bash
git remote get-url origin
```

---

## 操作 1：初始化仓库 (init)

### 场景
首次将一个代码仓库接入团队知识库。

### 步骤

1. 获取 repo_url
2. 调用 `mcp__team-know__know_init`：

| 参数 | 值 |
|------|---|
| repo_url | Git remote URL |
| repo_name | 仓库名（可选，自动从 URL 提取） |
| domain | 业务域（可选，如 payment、user-center） |

3. 如果是新仓库（status=new），按返回的 message 提示执行后续步骤：
   - 调用 `know_pull` 生成本地配置文件
   - 分析代码结构，生成四层物料
   - 调用 `know_upload` 上传

---

## 操作 2：拉取规范到本地 (pull)

### 场景
将服务端的团队规范同步到本地 `.ai/` 目录，让 AI 工具能读取。

### 步骤

1. 获取 repo_url
2. 调用 `mcp__team-know__know_pull`：

| 参数 | 值 |
|------|---|
| repo_url | Git remote URL |
| output_formats | claude,cursor（默认） |

3. 将返回的文件内容写入本地：
   - `.ai/rules.md` — 开发规范
   - `CLAUDE.md` — Claude Code 专用规范
   - `.cursorrules` — Cursor 专用规范

---

## 操作 3：上传物料 (upload)

### 场景
将 AI 分析生成的物料上传到服务端，供团队共享。

### 步骤

1. 获取 repo_url
2. 准备四层物料（JSON 格式）：

```json
{
  "rules": { "content": "# 开发规范\n..." },
  "patterns": { "items": [
    { "name": "Controller模式", "description": "...", "files": {"example.go": "..."} }
  ]},
  "knowledge": { "items": [
    { "type": "pitfall", "title": "...", "content": "...", "tags": ["..."] }
  ]},
  "specs": { "items": [
    { "title": "API规范", "content": "..." }
  ]}
}
```

3. 调用 `mcp__team-know__know_upload`：

| 参数 | 值 |
|------|---|
| repo_url | Git remote URL |
| update_mode | `merge`（增量）或 `full`（全量覆盖） |
| layers | 上面的 JSON 对象 |

**重要**：patterns 的 `files` 字段必须包含真实代码文件内容，不能为空。
先用 `read_file` 读取项目中的代表性文件，再放入 files。

---

## 操作 4：增量更新 (update)

### 场景
仓库有新的 commit 后，基于变更增量更新知识。

### 步骤

1. 获取 repo_url
2. 调用 `mcp__team-know__know_update`：

| 参数 | 值 |
|------|---|
| repo_url | Git remote URL |

3. 返回值中包含 `last_updated_at` 时间戳
4. 执行 git diff 查看变更：

```bash
git log --since="<last_updated_at>" --oneline
git diff HEAD~N
```

5. 分析变更内容，生成增量物料
6. 调用 `know_upload`（update_mode=merge）上传增量部分
