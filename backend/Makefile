GO ?= /usr/local/go/bin/go
APP_NAME ?= backend
ENV_FILE ?= .env
COMPOSE_FILE ?= ../docker-compose.yaml

.PHONY: help build test lint run docker-up docker-down migrate-up deps

help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST)

build: ## Build binary
	go build -o ./cmd/$(APP_NAME)/main.go .

test-coverage: ## Run tests with coverage
	go test -cover ./...

test: ## Run tests
	go test -v ./...

lint: ## Run linter
	golangci-lint run

docker-up: ## Start Docker containers
	docker-compose -f $(COMPOSE_FILE) up -d

docker-down: ## Stop Docker containers
	docker-compose -f $(COMPOSE_FILE) down

deps:
	go mod download

migrate-up: ## Run migrations
	migrate -path migrations -database "$$DB_URL" up
