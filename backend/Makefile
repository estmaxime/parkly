.PHONY: help build test lint docker-up migrate-up

help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST)

build: ## Build binary
	go build -o bin/$APP_NAME ./cmd/$APP_NAME/main.go

test: ## Run tests
	go test -v -race -coverprofile=coverage.out ./...

lint: ## Run linter
	golangci-lint run

vuln: ## Run vulnerability check
	govulncheck ./cmd/$APP_NAME/main.go

docker-up: ## Start docker compose
	docker-compose up -d

migrate-up: ## Run migrations
	migrate -path migrations -database "$$DB_URL" up
