#!/bin/bash
set -e

# ============================================
# Team-Know Deployment Script
# Usage: bash deploy.sh [--repo-url <url>] [--dir <path>] [--branch <branch>]
# ============================================

REPO_URL="${TEAM_KNOW_REPO_URL:-https://github.com/wqm666/AI-team-know.git}"
DEPLOY_DIR="${TEAM_KNOW_DEPLOY_DIR:-/opt/team-know}"
BRANCH="${TEAM_KNOW_BRANCH:-main}"

while [[ $# -gt 0 ]]; do
    case $1 in
        --repo-url) REPO_URL="$2"; shift 2 ;;
        --dir) DEPLOY_DIR="$2"; shift 2 ;;
        --branch) BRANCH="$2"; shift 2 ;;
        -h|--help)
            echo "Usage: bash deploy.sh [OPTIONS]"
            echo ""
            echo "Options:"
            echo "  --repo-url <url>   Git repository URL (default: \$TEAM_KNOW_REPO_URL)"
            echo "  --dir <path>       Deploy directory (default: /opt/team-know)"
            echo "  --branch <branch>  Git branch (default: main)"
            echo ""
            echo "Environment variables:"
            echo "  TEAM_KNOW_REPO_URL    Override default repo URL"
            echo "  TEAM_KNOW_DEPLOY_DIR  Override default deploy directory"
            echo "  TEAM_KNOW_BRANCH      Override default branch"
            exit 0
            ;;
        *) echo "Unknown option: $1"; exit 1 ;;
    esac
done

echo "=========================================="
echo "  Team-Know Deployment"
echo "=========================================="
echo "  Repo:   $REPO_URL"
echo "  Dir:    $DEPLOY_DIR"
echo "  Branch: $BRANCH"
echo "=========================================="

# 1. Clone or pull latest code
if [ -d "$DEPLOY_DIR/.git" ]; then
    echo "[1/4] Pulling latest code..."
    cd "$DEPLOY_DIR"
    git fetch origin "$BRANCH"
    git reset --hard "origin/$BRANCH"
else
    echo "[1/4] Cloning repository..."
    git clone -b "$BRANCH" "$REPO_URL" "$DEPLOY_DIR"
    cd "$DEPLOY_DIR"
fi

# 2. Ensure config.json exists
if [ ! -f "$DEPLOY_DIR/config.json" ]; then
    echo "[2/4] Creating config.json from example..."
    cp "$DEPLOY_DIR/config.json.example" "$DEPLOY_DIR/config.json"
    echo ""
    echo "  Please edit $DEPLOY_DIR/config.json"
    echo "  - For vector search: add your HuggingFace API key"
    echo "    Get one free at: https://huggingface.co/settings/tokens"
    echo "  - Or disable vector search by setting vector retriever enabled=false"
    echo ""
    echo "  After editing, run this script again."
    exit 0
fi

# 3. Build and start services
echo "[3/4] Building and starting services..."
cd "$DEPLOY_DIR"
docker compose down --remove-orphans 2>/dev/null || true
docker compose build --no-cache
docker compose up -d

# 4. Wait and verify
echo "[4/4] Waiting for services to start..."
sleep 10

HOST_IP=$(hostname -I 2>/dev/null | awk '{print $1}' || echo "localhost")

if curl -sf http://localhost:9200/api/health | grep -q '"ok"'; then
    echo ""
    echo "=========================================="
    echo "  Deployment successful!"
    echo ""
    echo "  Web UI:   http://${HOST_IP}:9200/web"
    echo "  MCP:      http://${HOST_IP}:9200/mcp"
    echo "  API:      http://${HOST_IP}:9200/api/"
    echo "=========================================="
else
    echo ""
    echo "  Services may still be starting."
    echo "  Check logs with: docker compose logs -f"
fi
