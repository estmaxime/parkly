.PHONY: all-web all-cli test build-web build-cli
.PHONY: vendor run-web run-cli check-quality lint fmt tidy
.PHONY: clean docker-up docker-down generate_mocks help

APP ?= parkly
ENV_FILE ?= .env
COMPOSE_FILE ?= docker-compose.yaml
CONFIG_PATH ?= ./configs/config.yaml
WEB=$(APP)-web
MIGRATIONS_PATH=./db/migrations
DB_URL ?= "postgres://$(DB_USER):$(DB_PASSWORD)@$(DB_HOST):$(DB_PORT)/$(DB_NAME)?sslmode=disable"
CLI=$(APP)-cli
WEB_APP_EXECUTABLE="./out/$(WEB)"
CLI_APP_EXECUTABLE="./out/$(CLI)"
ALL_PACKAGES=$(shell go list ./... | grep -v /vendor)
SHELL := /bin/bash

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
	migrate -path $(MIGRATIONS_PATH) -database "$$DB_URL" up

migrate-down: ## Rollback migrations
	migrate -path $(MIGRATIONS_PATH) -database "$$DB_URL" down

lint: ##Append || true below if blocking local developement. Update and use specific lint tool and options
	golangci-lint run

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