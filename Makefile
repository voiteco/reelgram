.PHONY: help run build test lint clean docker-up docker-down

# Variables
BINARY_NAME=reelgram
MAIN_PATH=cmd/server/main.go
COVERAGE_FILE=coverage.out

help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

run: ## Run the application locally
	go run $(MAIN_PATH)

build: ## Build the binary
	go build -ldflags "-X main.Version=$$(git describe --tags --always --dirty) -X main.BuildTime=$$(date -u +%Y%m%d-%H%M%S)" -o $(BINARY_NAME) $(MAIN_PATH)

test: ## Run tests with race detector
	go test -race -coverprofile=$(COVERAGE_FILE) ./...

test-coverage: test ## Run tests and show coverage
	go tool cover -html=$(COVERAGE_FILE)

lint: ## Run linter
	golangci-lint run

fmt: ## Format code
	go fmt ./...
	gofumpt -w .

vet: ## Run go vet
	go vet ./...

clean: ## Clean build artifacts
	rm -f $(BINARY_NAME) $(COVERAGE_FILE)

docker-up: ## Start Redis container
	docker-compose up -d

docker-down: ## Stop Redis container
	docker-compose down

docker-logs: ## Show Redis logs
	docker-compose logs -f redis

deps: ## Download dependencies
	go mod download
	go mod tidy

vuln-check: ## Check for vulnerabilities
	govulncheck ./...

install-tools: ## Install development tools
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	go install mvdan.cc/gofumpt@latest
	go install golang.org/x/vuln/cmd/govulncheck@latest

dev: docker-up ## Start development environment
	@echo "Starting Redis..."
	@sleep 2
	@echo "Redis is ready. Starting server..."
	go run $(MAIN_PATH)

.DEFAULT_GOAL := help
