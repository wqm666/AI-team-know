.PHONY: build run test test-cover lint fmt clean docker-build docker-up docker-down dev-frontend help

# Variables
BINARY := team-know
GO := go
GOFLAGS := -ldflags="-s -w"

help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

build: ## Build the backend binary
	$(GO) build $(GOFLAGS) -o $(BINARY) ./cmd/server/

run: ## Run the backend in file mode (no database)
	$(GO) run ./cmd/server/

test: ## Run all Go tests
	$(GO) test ./... -v

test-cover: ## Run tests with coverage report
	$(GO) test ./... -coverprofile=coverage.out -covermode=atomic
	$(GO) tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report: coverage.html"

lint: ## Run Go vet
	$(GO) vet ./...

fmt: ## Format Go code
	gofmt -w .

clean: ## Remove build artifacts
	rm -f $(BINARY) coverage.out coverage.html

docker-build: ## Build Docker images
	docker compose build

docker-up: ## Start all services with Docker Compose
	docker compose up -d --build

docker-down: ## Stop all services
	docker compose down

docker-logs: ## Tail Docker Compose logs
	docker compose logs -f

dev-frontend: ## Start frontend dev server
	cd web && npm install && npm run dev

dev-pg: ## Start only PostgreSQL for local development
	docker compose up -d postgres
