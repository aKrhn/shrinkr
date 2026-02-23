.PHONY: help build run test lint docker-up docker-down

help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | \
		awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

build: ## Build the binary
	go build -o bin/api ./cmd/api

run: ## Run the API locally
	go run ./cmd/api

test: ## Run unit tests
	go test -v -race -count=1 ./internal/...

test-coverage: ## Generate coverage report
	go test -v -race -coverprofile=coverage.out ./internal/...
	go tool cover -html=coverage.out -o coverage.html

lint: ## Run linter
	golangci-lint run ./...

docker-up: ## Start all services
	docker compose up -d --build

docker-down: ## Stop all services
	docker compose down -v
