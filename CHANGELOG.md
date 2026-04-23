# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [0.1.0] - 2025-04-23

### Added

- Initial open-source release
- Four-layer material system: rules, patterns, knowledge, specs
- 8 MCP tools: know_init, know_update, know_upload, know_pull, know_search, know_learn, know_feedback, know_analyze_session
- Triple retrieval: keyword matching, full-text search (PostgreSQL), vector semantic search (pgvector)
- Three-level scoping: global, domain, per-repo with inheritance
- Web management dashboard (React + Ant Design)
- File-based storage for quick start (no database needed)
- PostgreSQL + pgvector storage for production
- HuggingFace and OpenAI-compatible embedding support
- Docker Compose one-command deployment
- Nginx reverse proxy with rate limiting
