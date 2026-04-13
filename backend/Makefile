.PHONY: all-web all-cli test test-unit test-race deps verify build-web build-cli
.PHONY: vendor run-web run-cli check-quality lint fmt tidy
.PHONY: clean docker-up docker-down generate_mocks help
.PHONY: swagger swagger-check swagger-download swagger-markdown swagger-docx

POSTGRES_USER ?= parkkly
POSTGRES_PASSWORD ?=
POSTGRES_DB ?= parkly
POSTGRES_HOST ?= localhost

APP ?= parkly
ENV_FILE ?= .env
COMPOSE_FILE ?= docker-compose.yaml
CONFIG_PATH ?= ./configs/config.yaml
WEB=$(APP)-web
MIGRATIONS_PATH=./db/migrations
DB_URL ?= postgres://$(POSTGRES_USER):$(POSTGRES_PASSWORD)@$(POSTGRES_HOST):5432/$(POSTGRES_DB)?sslmode=disable
CLI=$(APP)-cli
WEB_APP_EXECUTABLE="./out/$(WEB)"
CLI_APP_EXECUTABLE="./out/$(CLI)"
ALL_PACKAGES=$(shell go list ./... | grep -v /vendor)
SHELL := /bin/bash
SWAGGER_GEN=go run github.com/swaggo/swag/v2/cmd/swag@v2.0.0-rc5
GOLANGCI_LINT=go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.11.4
OPENAPI_URL ?= http://localhost:8080/api/openapi.json
DOCS_EXPORT_DIR ?= ./docs/export
DOWNLOADED_OPENAPI_FILE ?= $(DOCS_EXPORT_DIR)/openapi.json
DOCS_MARKDOWN_FILE ?= $(DOCS_EXPORT_DIR)/api.md
DOCS_WORD_FILE ?= $(DOCS_EXPORT_DIR)/api.docx
WIDDERSHINS ?= npx -y widdershins@4.0.1

# Optional if you need DB and migration commands
# DB_HOST=$(shell cat config/application.yml | grep -m 1 -i HOST | cut -d ":" -f2)
# DB_NAME=$(shell cat config/application.yml | grep -w -i NAME  | cut -d ":" -f2)
# DB_USER=$(shell cat config/application.yml | grep -i USERNAME | cut -d ":" -f2)

GREEN  := $(shell tput -Txterm setaf 2)
YELLOW := $(shell tput -Txterm setaf 3)
WHITE  := $(shell tput -Txterm setaf 7)
CYAN   := $(shell tput -Txterm setaf 6)
RESET  := $(shell tput -Txterm sgr0)

check-quality: ## runs code quality checks
	make lint
	make fmt
	make vet

migrate-up: ## Run migrations
	migrate -path $(MIGRATIONS_PATH) -database $(DB_URL) up

migrate-down: ## Rollback migrations
	migrate -path $(MIGRATIONS_PATH) -database $(DB_URL) down

lint: ##Append || true below if blocking local developement. Update and use specific lint tool and options
	$(GOLANGCI_LINT) run

vet: ## go vet
	go vet ./...

fmt: ## runs go formatter
	go fmt ./...

tidy: ## runs tidy to fix go.mod dependencies
	go mod tidy

test: ## runs tests and create generates coverage report
	make tidy
	make vendor
	go test -v -timeout 10m ./... -coverprofile=coverage.out -json > report.json

test-unit: ## runs unit tests for internal packages only (no DB/Redis required)
	go test -timeout 5m ./internal/... -coverprofile=coverage-unit.out

test-race: ## runs unit tests with the race detector enabled
	go test -race -timeout 5m ./internal/...

deps: ## download and tidy module dependencies
	go mod download
	go mod tidy

verify: ## full pre-merge check: tidy, vet, lint, unit tests, race detector
	$(MAKE) deps
	$(MAKE) vet
	$(MAKE) lint
	$(MAKE) test-unit
	$(MAKE) test-race

coverage: ## displays test coverage report in html mode
	make test
	go tool cover -html=coverage.out

docker-up: ## Start Docker containers
	docker-compose -f $(COMPOSE_FILE) up -d

docker-down: ## Stop Docker containers
	docker-compose -f $(COMPOSE_FILE) down

build-web: ## build web server
	mkdir -p out/
	go build -o $(WEB_APP_EXECUTABLE) ./cmd/$(WEB)/main.go

build-cli: # builds cli application
	mkdir -p out/
	go build -o $(CLI_APP_EXECUTABLE) ./cmd/$(CLI)/main.go


run-web: ## builds web server and runs it
	make build-web
	chmod +x $(WEB_APP_EXECUTABLE)
	$(WEB_APP_EXECUTABLE) -config=$(CONFIG_PATH)

run-cli: ## builds cli application and runs it
	make build-cli
	chmod +x $(CLI_APP_EXECUTABLE)
	$(CLI_APP_EXECUTABLE) -config=$(CONFIG_PATH)

clean: ## cleans binary and other generated files
	go clean
	rm -rf out/
	rm -f coverage*.out
	rm report.json

vendor: ## all packages required to support builds and tests in the /vendor directory
	go mod vendor

wire: ## for wiring dependencies (update if using some other DI tool)
	wire ./...

swagger: ## generate OpenAPI artifacts into docs/swagger
	$(SWAGGER_GEN) init \
		--v3.1 \
		--generalInfo ./internal/transport/http-server/routes.go \
		--dir ./ \
		--parseInternal \
		--output ./docs/swagger \
		--outputTypes go,json

swagger-check: ## verify OpenAPI artifacts are up to date
	$(MAKE) swagger
	@git diff --quiet -- docs/swagger || (echo "OpenAPI artifacts are stale. Run 'make swagger'."; git --no-pager diff -- docs/swagger; exit 1)

swagger-download: ## download OpenAPI JSON from running backend into docs/export
	@mkdir -p $(DOCS_EXPORT_DIR)
	curl -sS $(OPENAPI_URL) -o $(DOWNLOADED_OPENAPI_FILE)
	@echo "Saved OpenAPI spec to $(DOWNLOADED_OPENAPI_FILE)"

swagger-markdown: ## build endpoint-only Markdown docs from downloaded OpenAPI spec
	$(MAKE) swagger-download
	$(WIDDERSHINS) --summary --omitHeader --omitBody -c $(DOWNLOADED_OPENAPI_FILE) -o $(DOCS_MARKDOWN_FILE)
	awk 'BEGIN{schemas=0} /^# Schemas/{schemas=1} !schemas && $$0 !~ /^<!-- Generator: Widdershins/ && $$0 !~ /Scroll down for code samples/{print}' $(DOCS_MARKDOWN_FILE) > $(DOCS_MARKDOWN_FILE).tmp
	mv $(DOCS_MARKDOWN_FILE).tmp $(DOCS_MARKDOWN_FILE)
	@echo "Saved Markdown documentation to $(DOCS_MARKDOWN_FILE)"

swagger-docx: ## build endpoint-only Word docs from downloaded OpenAPI spec into docs/export
	@command -v pandoc >/dev/null 2>&1 || (echo "pandoc is required. Install with: brew install pandoc"; exit 1)
	$(MAKE) swagger-markdown
	pandoc $(DOCS_MARKDOWN_FILE) -o $(DOCS_WORD_FILE) --toc --toc-depth=2
	@echo "Saved Word documentation to $(DOCS_WORD_FILE)"

# [Optional] mock generation via go generate
generate_mocks:
	go generate -x `go list ./... | grep - v wire`

all-web: ## runs setup, quality checks and builds for web server application
	make check-quality
	make test
	make run-web

all-cli: ## runs setup, quality checks and builds for CLI application
	make check-quality
	make test
	make run-cli

help:
	@echo ''
	@echo 'Usage:'
	@echo '  ${YELLOW}make${RESET} ${GREEN}<target>${RESET}'
	@echo ''
	@echo 'Targets:'
	@awk 'BEGIN {FS = ":.*?## "} { \
		if (/^[a-zA-Z_-]+:.*?##.*$$/) {printf "    ${YELLOW}%-20s${GREEN}%s${RESET}\n", $$1, $$2} \
		else if (/^## .*$$/) {printf "  ${CYAN}%s${RESET}\n", substr($$1,4)} \
		}' $(MAKEFILE_LIST)
