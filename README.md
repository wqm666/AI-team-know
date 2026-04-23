<p align="center">
  <h1 align="center">Team-Know</h1>
  <p align="center">
    AI-driven team knowledge base for coding assistants
    <br />
    <a href="README_zh.md">中文文档</a> · <a href="https://github.com/wqm666/AI-team-know/issues">Report Bug</a> · <a href="https://github.com/wqm666/AI-team-know/issues">Request Feature</a>
  </p>
</p>

<p align="center">
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-blue.svg" alt="License" /></a>
  <a href="https://golang.org/"><img src="https://img.shields.io/badge/Go-1.23+-00ADD8.svg" alt="Go Version" /></a>
  <a href="https://github.com/wqm666/AI-team-know/actions"><img src="https://github.com/wqm666/AI-team-know/actions/workflows/ci.yml/badge.svg" alt="CI" /></a>
</p>

---

**Team-Know** is a self-hosted knowledge base server that connects AI coding tools (Cursor, Claude Code, etc.) to shared team knowledge via the [Model Context Protocol (MCP)](https://modelcontextprotocol.io/).

**Core idea:** When developer A hits a pitfall, developer B never hits it again — because the AI already knows the answer.

## Features

- **MCP-native** — works with any MCP-compatible AI tool (Cursor, Claude Code, Windsurf, etc.)
- **Four-layer material system** — rules, patterns, knowledge, specs
- **Triple retrieval** — keyword, full-text search, and vector semantic search running in parallel
- **Auto-learning** — AI automatically captures pitfalls, decisions, and FAQs during coding
- **Three-level scoping** — global, domain, and per-repo knowledge with inheritance
- **Self-hosted** — your knowledge stays on your infrastructure
- **One-command deploy** — Docker Compose, ready in minutes

## Architecture

```
┌────────────────────────────────────┐
│  AI Tool (Cursor / Claude Code)    │
│          ↕ MCP Protocol            │
└──────────────┬─────────────────────┘
               │
┌──────────────▼─────────────────────┐
│          Nginx (:9200)             │
│  /web → Frontend  /api → Backend   │
│  /mcp → MCP Endpoint              │
└──┬──────────┬──────────────────────┘
   │          │
   ▼          ▼
Frontend     Backend (Go)
(React)       │
         ┌────┼────┐
         ▼    ▼    ▼
      Keyword FTS  Vector    ← Three retrievers in parallel
         │    │    │
         └────┼────┘
              ▼
     PostgreSQL + pgvector
```

## Four-Layer Material System

| Layer | Content | Loading | Purpose |
|-------|---------|---------|---------|
| Rules | Coding standards, naming conventions | Static injection | Baseline the AI must follow |
| Patterns | Reusable code scaffolds | Static injection | AI copies from templates, not from scratch |
| Knowledge | Pitfalls, decisions, FAQs | Dynamic retrieval | AI queries on demand while coding |
| Specs | Historical tech specs | On-demand | Understand past decisions before modifying |

## MCP Tools

| Tool | Purpose | Trigger |
|------|---------|---------|
| `know_init` | Register a repo in the knowledge base | Manual: "initialize my knowledge base" |
| `know_update` | Incremental update based on git diff | Manual: "update team knowledge" |
| `know_upload` | Upload materials to server | AI calls after generating |
| `know_pull` | Pull latest materials to local | Manual: "pull team rules" |
| `know_search` | Search domain knowledge | AI calls automatically while coding |
| `know_learn` | Capture coding experience | AI calls when detecting pitfalls/decisions |
| `know_feedback` | Report useful knowledge | AI calls after applying a solution |
| `know_analyze_session` | Extract knowledge from session | AI calls at end of session |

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

## Contributing

We welcome contributions! Please see [CONTRIBUTING.md](CONTRIBUTING.md) for guidelines.

## License

This project is licensed under the MIT License — see the [LICENSE](LICENSE) file for details.

## Acknowledgments

- [MCP (Model Context Protocol)](https://modelcontextprotocol.io/) by Anthropic
- [mcp-go](https://github.com/mark3labs/mcp-go) — Go MCP SDK
- [pgvector](https://github.com/pgvector/pgvector) — Vector similarity search for PostgreSQL
