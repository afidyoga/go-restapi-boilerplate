# ────────────────────────────────────────────────────────────────────────────
# Makefile — go-restapi-boilerplate
# Usage: make <target>
# ────────────────────────────────────────────────────────────────────────────

BINARY      := server
CMD         := ./cmd/api
DOCKER_IMG  := go-restapi-boilerplate
VERSION     := $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS     := -ldflags="-w -s -X main.version=$(VERSION)"
GOTEST      := go test -race -count=1

.PHONY: help build run dev clean \
        test test-unit test-integration test-cover \
        docker-build docker-up docker-down \
        migrate-up migrate-down migrate-create \
        swagger lint fmt vet tidy

# ── Default target ─────────────────────────────────────────────────────────
help: ## Show this help message
	@grep -E '^[a-zA-Z_-]+:.*?##' $(MAKEFILE_LIST) | \
	  awk 'BEGIN{FS=":.*?## "}{printf "\033[36m%-22s\033[0m %s\n", $$1, $$2}'

# ── Build ──────────────────────────────────────────────────────────────────
build: ## Compile the binary
	@echo "→ Building $(BINARY) $(VERSION)..."
	go build $(LDFLAGS) -o bin/$(BINARY) $(CMD)

run: build ## Build and run locally
	./bin/$(BINARY)

dev: ## Hot-reload with air (go install github.com/air-verse/air@latest)
	air -c .air.toml

clean: ## Remove build artifacts
	rm -rf bin/ coverage.out coverage.html

# ── Testing ────────────────────────────────────────────────────────────────
test: ## Run all tests
	$(GOTEST) ./...

test-unit: ## Run unit tests only
	$(GOTEST) ./tests/unit/...

test-integration: ## Run integration tests only
	$(GOTEST) ./tests/integration/...

test-cover: ## Run tests with coverage report
	$(GOTEST) -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "→ Coverage report: coverage.html"
	go tool cover -func=coverage.out | tail -1

# ── Docker ─────────────────────────────────────────────────────────────────
docker-build: ## Build Docker image
	docker build -t $(DOCKER_IMG):$(VERSION) -t $(DOCKER_IMG):latest .

docker-up: ## Start full stack via docker-compose
	docker-compose up -d --build

docker-down: ## Stop and remove containers
	docker-compose down -v

docker-logs: ## Tail app container logs
	docker-compose logs -f app

# ── Database Migrations ────────────────────────────────────────────────────
migrate-up: ## Apply all pending migrations
	migrate -path migrations -database "$(shell grep POSTGRES migrations/.env 2>/dev/null || echo postgres://postgres:postgres@localhost:5432/go_api_db?sslmode=disable)" up

migrate-down: ## Roll back last migration
	migrate -path migrations -database "postgres://postgres:postgres@localhost:5432/go_api_db?sslmode=disable" down 1

migrate-create: ## Create new migration: make migrate-create NAME=create_orders_table
	migrate create -ext sql -dir migrations -seq $(NAME)

# ── Code Quality ───────────────────────────────────────────────────────────
swagger: ## Regenerate Swagger docs (requires swag CLI)
	swag init -g cmd/api/main.go -o docs --parseDependency

lint: ## Run golangci-lint
	golangci-lint run ./...

fmt: ## Format all Go source files
	gofmt -w -s .
	goimports -w .

vet: ## Run go vet
	go vet ./...

tidy: ## Tidy go modules
	go mod tidy

mock: ## Regenerate all mocks (requires mockgen)
	go generate ./...

# ── CI target (used in GitHub Actions) ────────────────────────────────────
ci: tidy vet lint test-cover ## Full CI pipeline
