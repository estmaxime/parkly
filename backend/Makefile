GO ?= /usr/local/go/bin/go
APP_NAME ?= backend
ENV_FILE ?= .env
COMPOSE_FILE ?= ../docker-compose.yaml

.PHONY: help build test lint run docker-up docker-down migrate-up

help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST)

build: ## Build binary
	$(GO) build -o bin/$(APP_NAME) ./cmd/$(APP_NAME)/main.go

test: ## Run tests
	$(GO) test -v -race -coverprofile=coverage.out ./...

lint: ## Run linter
	golangci-lint run

run: ## Run backend using vars from .env
	@set -a; [ -f "$(ENV_FILE)" ] && . "$(ENV_FILE)"; set +a; $(GO) run ./cmd/backend

docker-up: ## Start PostgreSQL from root docker-compose
	docker compose -f $(COMPOSE_FILE) up -d db

docker-down: ## Stop root docker-compose services
	docker compose -f $(COMPOSE_FILE) down

migrate-up: ## Run migrations
	migrate -path migrations -database "$$DB_URL" up
