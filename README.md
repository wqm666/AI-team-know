<p align="center">
  <img src="https://img.shields.io/badge/Go-1.23+-00ADD8?style=for-the-badge&logo=go&logoColor=white" alt="Go">
  <img src="https://img.shields.io/badge/PostgreSQL-16+pgvector-4169E1?style=for-the-badge&logo=postgresql&logoColor=white" alt="PostgreSQL">
  <img src="https://img.shields.io/badge/MCP-Protocol-8A2BE2?style=for-the-badge" alt="MCP">
  <img src="https://img.shields.io/badge/License-MIT-green?style=for-the-badge" alt="License">
  <a href="https://github.com/wqm666/AI-team-know/stargazers"><img src="https://img.shields.io/github/stars/wqm666/AI-team-know?style=for-the-badge" alt="Stars"></a>
</p>

<h1 align="center">Team-Know</h1>

<h3 align="center">AI-Native Team Knowledge Base — Build Super Teams Together</h3>

<p align="center">
  <strong>When one person hits a pitfall, the entire team avoids it.<br/>When one person finds a great solution, the entire team benefits.</strong>
</p>

<p align="center">
  <a href="README_zh.md">中文文档</a> · <a href="https://github.com/wqm666/AI-team-know/issues">Report Bug</a> · <a href="https://github.com/wqm666/AI-team-know/issues">Request Feature</a>
</p>

---

## Let's Start with a Question

> AI coding tools are getting more powerful every day. Why hasn't your team achieved a breakthrough in productivity?

The answer may surprise you: **The bottleneck isn't whether AI can write good code — it's whether you can accurately convey complex tasks to AI.**

The shift from `Human → System` to `Human → AI → System` adds an extra node in information transfer. When tasks are complex and require deep domain knowledge, team conventions, and historical context, the entire system's capability ceiling is limited by human expression — which is unstable and inefficient.

**The root cause: expert knowledge hasn't been systematically captured, structured, and reused.**

That's exactly what Team-Know solves.

## What is Team-Know?

**Team-Know** is a self-hosted team knowledge base server that connects AI coding tools (Cursor, Claude Code, etc.) to shared team knowledge via the [Model Context Protocol (MCP)](https://modelcontextprotocol.io/).

It's not just another documentation system. It's the **team brain for the AI coding era** —

- **Before coding** — AI automatically pulls team standards and historical pitfalls
- **During coding** — AI queries domain knowledge and code patterns on demand
- **After coding** — AI automatically captures lessons learned and technical decisions

> When AI becomes the biggest "new hire" on your team, all implicit knowledge must become explicit assets.
> AI can only consume knowledge that has been externalized — what's in your head but not written down simply doesn't exist for AI.

## Real-World Scenario: From 30 Minutes to 1 Minute

```
Step 1: Developer A hits a pitfall and resolves it
   └── A spends 30 min debugging in Cursor, finally locates a tsconfig issue

Step 2: System auto-captures the experience
   └── After the session, system detects a "pitfall session" (multi-round debugging, error messages)
   └── Scheduled task triggers LLM to extract key learnings → saved to team knowledge base

Step 3: Two weeks later, Developer B benefits instantly
   └── B encounters the same issue
   └── AI auto-recalls the experience from knowledge base via know_search
   └── Not only shows the solution, but analyzes B's actual config for targeted fixes

Result: A spent 30 minutes, B spent just 1 minute
```

**This is the power of team knowledge sharing.**

## Key Highlights

<table>
<tr>
<td width="50%">

### Four-Layer Materials: Give AI Something to Copy

Instead of making AI "write" code from scratch, let it "copy + adapt." Four layers, each with a clear role:

- **Rules** — Non-negotiable team standards
- **Patterns** — Reusable code skeletons to copy from
- **Knowledge** — Pitfall experiences and technical decisions
- **Specs** — Historical tech specs for reference

</td>
<td width="50%">

### Three-Level Scoping with Auto-Inheritance

Knowledge isn't a flat list — it's organized in three levels:

- **Global** — Standards that apply everywhere
- **Domain** — Shared across projects in the same business domain
- **Repository** — Rules and knowledge specific to one project

When AI pulls materials, all three levels merge automatically, with repo-level taking highest priority.

</td>
</tr>
<tr>
<td width="50%">

### Triple Parallel Retrieval

Keyword matching, full-text search, and vector semantic search run simultaneously, with results intelligently merged and deduplicated. As knowledge grows, vector search discovers semantic connections that keywords miss — like "page blank screen" and "component render failure."

</td>
<td width="50%">

### Auto-Learning, Zero Manual Maintenance

AI automatically captures during coding:
- Coding conventions and preferences
- Technical decisions and trade-off reasoning
- Business patterns and standard implementations

No manual documentation needed — knowledge flows in naturally from daily development.

</td>
</tr>
</table>

## Data Flywheel: Gets Stronger Over Time

```
┌──────────────────────────────────────────────────┐
│                                                  │
│   More usage ──→ Richer data ──→ Smarter AI      │
│       ↑                             │            │
│       └─────────────────────────────┘            │
│                                                  │
│            The "Data Flywheel" Effect            │
│                                                  │
└──────────────────────────────────────────────────┘
```

Every feature delivery enriches the material system:

- Pitfalls encountered → Deposited as **domain knowledge**
- Great implementations → Refined into **code patterns**
- Gaps discovered in standards → Added to **development rules**

> Models get upgraded. Scaffolds get thrown away. But team knowledge only grows thicker.
> **90% copy, 10% write.** That's the real moat of AI coding.

## Build Your Super Team: The Three-Layer Knowledge System

Team-Know is the core layer of a three-tier knowledge architecture:

| Layer | Name | Content | Goal |
|-------|------|---------|------|
| 1 | **Personal Knowledge Base** | Business insights, learning notes, work experience | Build a digital twin that understands you |
| 2 | **Team Knowledge Base** (Team-Know) | Team standards, pitfall records, business conventions | New hires onboard instantly, become productive from day one |
| 3 | **AI Coding Tool Layer** | Code standards, scaffolds, API specs | Consume knowledge, produce stable output |

```
Personal Knowledge ──deposit──→ Team Knowledge ──inject──→ AI Tools
                                     ↑                       │
                                     └──── feedback loop ─────┘
```

> You're not investing in scaffolding — you're investing in knowledge assets.
> Team code patterns, domain knowledge, and development standards won't become obsolete with model upgrades.
> Code can be rewritten anytime, but the standards for judging code quality need to be maintained.

## AI-Powered Full Development Lifecycle

Team-Know covers the entire AI development lifecycle:

| Step | Traditional Flow | AI + Team-Know Flow |
|------|-----------------|---------------------|
| 1. Requirements | Read PRD manually | AI reads PRD + `know_search` recalls similar past requirements |
| 2. Tech Design | Write specs from memory | AI generates SPEC + references historical specs |
| 3. Find References | Browse code manually | `know_search(type="pattern")` recalls code scaffolds |
| 4. Write Code | Code from scratch | AI copies from scaffolds, searches `know_search` on errors |
| 5. Debug | Debug alone, ask colleagues | AI auto-recalls pitfall experiences |
| 6. Code Review | Manual CR | AI checks against rules automatically |
| 7. Capture Learnings | Experience stays in memory | `know_learn` + `know_analyze_session` auto-deposits |
| 8. New Hire Onboarding | Re-discover all pitfalls | AI auto-recalls all team experience, instant ramp-up |

---

## Four-Layer Material System

| Layer | Content | Loading Method | Analogy |
|-------|---------|---------------|---------|
| **Rules** | Coding standards, naming conventions, prohibitions | Static injection → AGENTS.md | Renovation manual: "what are the rules" |
| **Patterns** | Reusable code skeletons | Static injection → prompt references | Model apartment: "what code looks like" |
| **Knowledge** | Pitfall records, technical decisions, FAQs | Dynamic retrieval → MCP on-demand | Veteran's wisdom: "what pitfalls to avoid" |
| **Specs** | Historical tech specifications | On-demand retrieval | Blueprints: "how it was done before" |

### Material Inheritance and Merging

When AI pulls materials for a repository, three levels merge automatically:

```
Final Materials = Global + Domain + Repository

Merge Rules:
  rules:      Concatenate, repository-level has highest priority
  patterns:   Merge, repository-level overrides same-name templates
  knowledge:  Merge with dedup, return all
  specs:      Repository-level only, no inheritance
```

## Architecture

```
┌────────────────────────────────────────────────────┐
│          AI Clients (Cursor / Claude Code)          │
│                    ↕ MCP Protocol                   │
└─────────────────────┬──────────────────────────────┘
                      │
┌─────────────────────▼──────────────────────────────┐
│               Nginx (:9200)                        │
│    /web → Frontend   /api → Backend   /mcp → MCP   │
└──┬────────────────┬────────────────────────────────┘
   │                │
   ▼                ▼
Frontend (React)  Backend (Go)
                    │
              ┌─────┼──────┐
              ▼     ▼      ▼
           Keyword  FTS  Vector     ← Triple retrieval in parallel
              │     │      │
              └─────┼──────┘
                    ▼
           Orchestrator (merge, dedup, rank)
                    │
                    ▼
           PostgreSQL + pgvector
        (Global / Domain / Repo storage)
```

## MCP Tools

### Retrieval Tools (AI Pulls Knowledge)

| Tool | Purpose | Returns |
|------|---------|---------|
| `know_init` | Register a repo in the knowledge base | Registration status + four-layer knowledge overview |
| `know_update` | Incremental update based on git diff | Current four-layer knowledge + timestamp for diff |
| `know_pull` | Pull latest materials to local | Merged files (three-level knowledge merged) |
| `know_search` | Search domain knowledge | Knowledge items + relevance score + source level + action guidance |

### Contribution Tools (AI Shares Knowledge)

| Tool | Purpose | Returns |
|------|---------|---------|
| `know_upload` | Upload materials to server | Update confirmation + new timestamp |
| `know_learn` | Capture coding experience | Save confirmation + ID + auto status |
| `know_feedback` | Report useful knowledge | Feedback recorded (useful_count+1) |
| `know_analyze_session` | Extract knowledge from session | Analysis results + extracted knowledge items |

### Key Design Decisions

- **Layered progressive retrieval**: Repo-level first → Domain-level if insufficient → Global fallback, results tagged with source
- **Action guidance**: Each search result includes an action field with specific recommendations ("apply this fix" or "copy this code skeleton")
- **Knowledge lifecycle**: auto (AI-generated) → pending → approved (human-reviewed)
- **Three-tier dedup**: ID → name/title → content hash

## Quick Start

### Prerequisites

- Docker + Docker Compose
- Git

### 1. Clone

```bash
git clone https://github.com/wqm666/AI-team-know.git /opt/team-know
cd /opt/team-know
```

### 2. Configure

```bash
cp config.json.example config.json
```

Edit `config.json`:
- Vector search requires a HuggingFace API key (free: https://huggingface.co/settings/tokens)
- To skip vector search, set the vector retriever's `enabled` to `false`

### 3. Deploy

```bash
docker compose up -d --build
```

### 4. Access

| Service | URL |
|---------|-----|
| Web Dashboard | `http://YOUR_SERVER:9200/web` |
| MCP Endpoint | `http://YOUR_SERVER:9200/mcp` |
| Health Check | `http://YOUR_SERVER:9200/api/health` |

### 5. Update

```bash
bash deploy.sh
```

## Connect Your AI Tool

### Cursor

Add to `.cursor/mcp.json`:

```json
{
  "mcpServers": {
    "team-know": {
      "url": "http://YOUR_SERVER:9200/mcp"
    }
  }
}
```

### Claude Code

Add to `~/.claude/settings.json`:

```json
{
  "mcpServers": {
    "team-know": {
      "url": "http://YOUR_SERVER:9200/mcp"
    }
  }
}
```

Once connected, your AI assistant can:
- `know_pull` — Pull team standards before coding
- `know_search` — Query domain knowledge while coding
- `know_learn` — Auto-capture pitfall experiences after coding

## Local Development

### Backend

```bash
# File mode (no database needed)
go run ./cmd/server/
# Listens on :8080 by default
```

### Frontend

```bash
cd web
npm install
npm run dev
# Listens on :5173, proxies API to localhost:8080
```

### With PostgreSQL

```bash
# Start only PostgreSQL
docker compose up -d postgres

# Run backend with PG config
cp config.json.example config.json
# Edit config.json: set store.type to "postgres" and configure dsn
go run ./cmd/server/
```

## Retrieval Modes

Three retrievers run in parallel, with results merged by the Orchestrator:

| Retriever | Dependency | Capability | When to Use |
|-----------|-----------|------------|-------------|
| Keyword | None | Exact keyword matching | Always enabled, fallback |
| FTS | PostgreSQL | Full-text search with tokenization | Knowledge > 200 items |
| Vector | PostgreSQL + pgvector + Embedder | Semantic similarity | Knowledge > 500 items |

Configuration example (`config.json`):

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

> **Retrieval tech evolution**: In the current phase (knowledge < 1000 items), keyword search is primary, evolving toward RAG vector search (Embedding + LanceDB). The value of knowledge accumulation accelerates with scale — quantity leads to quality.

## Knowledge Data Lifecycle

| Phase | Description |
|-------|-------------|
| 1. Knowledge Creation | Three sources: `know_learn` during coding, `know_upload` by humans, `analyze_session` after sessions |
| 2. Validation & Dedup | UTF-8 encoding check → type validation → title similarity dedup |
| 3. Save to Store | `SaveLayers()` writes in merge/full mode, status marked as auto (pending review) |
| 4. Three-Level Storage | Stored in repository / domain / global tiers |
| 5. Knowledge Retrieval | AI calls `know_search` → Orchestrator dispatches three retrievers in parallel |
| 6. Return & Apply | Merger deduplicates and ranks, returns SearchHit array (score, source, action) |
| 7. Feedback Loop | AI calls `know_feedback` after resolving → useful_count+1 → improves future ranking |

## Project Structure

```
team-know/
├── cmd/server/main.go           # Entry point
├── internal/
│   ├── model/                   # Data models
│   ├── store/                   # Storage layer (FileStore / PgStore)
│   ├── retriever/               # Retrieval layer (Keyword / FTS / Vector + Orchestrator)
│   ├── service/                 # Business logic (material merging, formatting)
│   ├── mcp/                     # MCP integration (8 tools)
│   ├── api/                     # HTTP API (Web dashboard)
│   ├── config/                  # Configuration
│   └── logger/                  # Structured logging
├── web/                         # React frontend (standalone project)
├── docker-compose.yml           # One-command deployment
├── Dockerfile                   # Backend container
├── deploy.sh                    # Deployment script
├── Makefile                     # Dev shortcuts
└── config.json.example          # Configuration template
```

## Roadmap

- [x] Four-layer material system (Rules / Patterns / Knowledge / Specs)
- [x] Three-level scoping (Global / Domain / Repo) with auto-inheritance
- [x] Triple parallel retrieval (Keyword + FTS + Vector semantic)
- [x] 8 MCP tools covering full retrieval + contribution workflow
- [x] Auto-learning and experience capture
- [x] Web management dashboard
- [x] Docker one-command deployment
- [ ] Knowledge review workflow (auto → pending → approved)
- [ ] Vector retrieval migration to RAG (Embedding + LanceDB)
- [ ] Knowledge consumption analytics (recall rate, coverage, usefulness)
- [ ] AI Code Review (read diff + rules → generate CR feedback)
- [ ] Historical SPEC archival and recall
- [ ] Knowledge sharing between personal and team knowledge bases
- [ ] Browser extension for one-click knowledge capture

## Contributing

We welcome contributions of all kinds! Please see [CONTRIBUTING.md](CONTRIBUTING.md) for guidelines.

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'feat: add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## Related Projects

- [AI-personal-knows](https://github.com/wqm666/AI-personal-knows) — AI personal knowledge base, build your digital twin
- [mcp-go](https://github.com/mark3labs/mcp-go) — Go implementation of MCP protocol
- [pgvector](https://github.com/pgvector/pgvector) — Vector similarity search for PostgreSQL

## Star History

<p align="center">
  <a href="https://github.com/wqm666/AI-team-know/stargazers">
    <img src="https://starchart.cc/wqm666/AI-team-know.svg?variant=adaptive" alt="Star History Chart" width="600">
  </a>
</p>

## License

[MIT](LICENSE) — Use it, fork it, build on it.

---

<p align="center">
  <strong>The quality ceiling of AI coding depends on what you feed it, not how powerful the model is.</strong>
  <br />
  <sub>Team-Know — Make team knowledge the real moat of AI coding.</sub>
</p>
