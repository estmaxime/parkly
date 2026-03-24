APP_NAME ?= web
ENV_FILE ?= .env
COMPOSE_FILE ?= docker-compose.yaml
CONFIG_PATH ?= ./configs/config.yaml

.PHONY: help build test lint run docker-up docker-down migrate-up deps verify

help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST)

build: ## Build binary
	go build -o ./bin/$(APP_NAME) ./cmd/$(APP_NAME)/main.go

run: build
	./bin/$(APP_NAME) -config $(CONFIG_PATH)

verify:
	go mod verify

test-coverage: ## Run tests with coverage
	go test -cover ./...

test: ## Run tests
	go test -v ./...

fmt: ## Format code
	gofmt -s -w .

lint: ## Run linter
	golangci-lint run

docker-up: ## Start Docker containers
	docker-compose -f $(COMPOSE_FILE) up -d

docker-down: ## Stop Docker containers
	docker-compose -f $(COMPOSE_FILE) down

deps:
	go mod download
	go mod tidy

migrate-up: ## Run migrations
	migrate -path migrations -database "$$DB_URL" up
