GO ?= /usr/local/go/bin/go
APP_NAME ?= backend
ENV_FILE ?= .env
COMPOSE_FILE ?= ../docker-compose.yaml

.PHONY: help build test lint run docker-up docker-down migrate-up

help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST)

build: ## Build binary

test: ## Run tests

lint: ## Run linter
	golangci-lint run



migrate-up: ## Run migrations
	migrate -path migrations -database "$$DB_URL" up
