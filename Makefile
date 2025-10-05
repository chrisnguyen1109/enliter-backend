.PHONY: help
help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  \033[36m%-20s\033[0m %s\n", $$1, $$2}' $(MAKEFILE_LIST)

# ==================================================================================== #
# VARIABLES
# ==================================================================================== #

# Module
MODULE = $(shell go list -m)

# Application
PROJECT_NAME = Enliter Backend
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
BUILD_TIME = $(shell date -u '+%Y-%m-%d_%H:%M:%S')
GIT_COMMIT = $(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")
BUILD_INFO = "$(MODULE)/internal/buildinfo"

# Go
GO = go
GOFLAGS = -v
LDFLAGS = -ldflags "-X $(BUILD_INFO).Version=$(VERSION) -X $(BUILD_INFO).BuildTime=$(BUILD_TIME) -X $(BUILD_INFO).GitCommit=$(GIT_COMMIT)"
GOFILES = $(shell find . -type f -name '*.go' -not -path "./vendor/*")

# Service directories
CMD_API = ./cmd/api
CMD_WORKER = ./cmd/worker
CMD_SCHEDULER = ./cmd/scheduler

# Paths
BUILD_DIR = ./bin
COVERAGE_DIR = ./coverage

# Environment
ENV ?= development
TZ = UTC

# Docker
DOCKER_IMAGE = $(PROJECT_NAME)
DOCKER_TAG = $(VERSION)

# Tools
GOLANGCI_LINT = golangci-lint
AIR = air
OVERMIND = overmind
GOSEC = gosec
GOVULNCHECK = govulncheck
ATLAS = atlas
GODOTENV = godotenv

# ==================================================================================== #
# DEVELOPMENT - MULTIPLE SERVICES
# ==================================================================================== #

.PHONY: dev
dev: ## Run all services with live-reload (using overmind)
	@echo "Starting all services with live-reload..."
	TZ=$(TZ) $(OVERMIND) start -f tools/Procfile.dev

.PHONY: dev-api
dev-api: ## Run only api service with live-reload
	@echo "Starting api service with live-reload..."
	TZ=$(TZ) $(AIR) -c tools/air/m.air-api.toml

.PHONY: dev-worker
dev-worker: ## Run only worker service with live-reload
	@echo "Starting worker service with live-reload..."
	TZ=$(TZ) $(AIR) -c .air-worker.toml

.PHONY: dev-scheduler
dev-scheduler: ## Run only scheduler service with live-reload
	@echo "Starting scheduler service with live-reload..."
	TZ=$(TZ) $(AIR) -c .air-scheduler.toml

.PHONY: run-api
run-api: ## Run api without live-reload
	@echo "Running api service..."
	TZ=$(TZ) $(GO) run $(CMD_API)/main.go

.PHONY: run-worker
run-worker: ## Run worker without live-reload
	@echo "Running worker service..."
	TZ=$(TZ) $(GO) run $(CMD_WORKER)/main.go

.PHONY: run-scheduler
run-scheduler: ## Run scheduler without live-reload
	@echo "Running scheduler service..."
	TZ=$(TZ) $(GO) run $(CMD_SCHEDULER)/main.go

# ==================================================================================== #
# BUILD - MULTIPLE SERVICES
# ==================================================================================== #

.PHONY: build
build: build-api build-worker build-scheduler ## Build all services

.PHONY: build-api
build-api: ## Build api service
	@echo "Building api service..."
	@mkdir -p $(BUILD_DIR)
	$(GO) build $(GOFLAGS) $(LDFLAGS) -o $(BUILD_DIR)/api $(CMD_API)/main.go

.PHONY: build-worker
build-worker: ## Build worker service
	@echo "Building worker service..."
	@mkdir -p $(BUILD_DIR)
	$(GO) build $(GOFLAGS) $(LDFLAGS) -o $(BUILD_DIR)/worker $(CMD_WORKER)/main.go

.PHONY: build-scheduler
build-scheduler: ## Build scheduler service
	@echo "Building scheduler service..."
	@mkdir -p $(BUILD_DIR)
	$(GO) build $(GOFLAGS) $(LDFLAGS) -o $(BUILD_DIR)/scheduler $(CMD_SCHEDULER)/main.go

.PHONY: build-linux
build-linux: clean ## Build all services for Linux (production)
	@echo "Building all services for Linux..."
	@mkdir -p $(BUILD_DIR)
	GOOS=linux GOARCH=amd64 $(GO) build $(LDFLAGS) -o $(BUILD_DIR)/api-linux-amd64 $(CMD_API)/main.go
	GOOS=linux GOARCH=amd64 $(GO) build $(LDFLAGS) -o $(BUILD_DIR)/worker-linux-amd64 $(CMD_WORKER)/main.go
	GOOS=linux GOARCH=amd64 $(GO) build $(LDFLAGS) -o $(BUILD_DIR)/scheduler-linux-amd64 $(CMD_SCHEDULER)/main.go

# ==================================================================================== #
# TESTING
# ==================================================================================== #

.PHONY: test
test: ## Run tests
	@echo "Running tests..."
	TZ=$(TZ) $(GO) test -v -race -timeout 30s ./...

.PHONY: test-coverage
test-coverage: ## Run tests with coverage
	@echo "Running tests with coverage..."
	@mkdir -p $(COVERAGE_DIR)
	TZ=$(TZ) $(GO) test -v -race -coverprofile=$(COVERAGE_DIR)/coverage.out -covermode=atomic ./...
	$(GO) tool cover -html=$(COVERAGE_DIR)/coverage.out -o $(COVERAGE_DIR)/coverage.html
	@echo "Coverage report: $(COVERAGE_DIR)/coverage.html"

.PHONY: test-integration
test-integration: ## Run integration tests
	@echo "Running integration tests..."
	TZ=$(TZ) $(GO) test -v -race -tags=integration -timeout 5m ./...

.PHONY: test-api
test-api: ## Test api service only
	@echo "Testing api service..."
	TZ=$(TZ) $(GO) test -v -race $(CMD_API)/...

.PHONY: test-worker
test-worker: ## Test worker service only
	@echo "Testing worker service..."
	TZ=$(TZ) $(GO) test -v -race $(CMD_WORKER)/...

.PHONY: test-scheduler
test-scheduler: ## Test scheduler service only
	@echo "Testing scheduler service..."
	TZ=$(TZ) $(GO) test -v -race $(CMD_SCHEDULER)/...

# ==================================================================================== #
# CODE QUALITY
# ==================================================================================== #

.PHONY: lint
lint: ## Run linter
	@echo "Running linter..."
	$(GOLANGCI_LINT) run --timeout=5m ./...

.PHONY: lint-fix
lint-fix: ## Run linter and fix issues
	@echo "Running linter with auto-fix..."
	$(GOLANGCI_LINT) run --fix --timeout=5m ./...

.PHONY: fmt
fmt: ## Format code
	@echo "Formatting code..."
	$(GO) fmt ./...
	gofmt -s -w $(GOFILES)

.PHONY: vet
vet: ## Run go vet
	@echo "Running go vet..."
	$(GO) vet ./...

.PHONY: tidy
tidy: ## Tidy go modules
	@echo "Tidying go modules..."
	$(GO) mod tidy

.PHONY: verify
verify: fmt vet lint test ## Run all verification checks

# ==================================================================================== #
# SECURITY
# ==================================================================================== #

.PHONY: sec-scan
sec-scan: ## Run security scan with gosec
	@echo "Running security scan..."
	$(GOSEC) -fmt=json -out=security-report.json ./...

.PHONY: vuln-check
vuln-check: ## Check for known vulnerabilities
	@echo "Checking for vulnerabilities..."
	$(GOVULNCHECK) ./...

# ==================================================================================== #
# DEPENDENCIES
# ==================================================================================== #

.PHONY: deps
deps: ## Download dependencies
	@echo "Downloading dependencies..."
	$(GO) mod download

.PHONY: deps-upgrade
deps-upgrade: ## Upgrade all dependencies
	@echo "Upgrading dependencies..."
	$(GO) get -u ./...
	$(GO) mod tidy

.PHONY: deps-verify
deps-verify: ## Verify dependencies
	@echo "Verifying dependencies..."
	$(GO) mod verify

# ==================================================================================== #
# MIGRATIONS
# ==================================================================================== #

.PHONY: migrate-diff
migrate-diff: ## Generate new migration (compares GORM models vs DB)
	@echo "Running migrations diff..."
	@if [ -z "$(name)" ]; then \
		echo "❌ Missing migration name. Usage: make migrate-diff name=your_migration_name"; \
		exit 1; \
	fi
	${GODOTENV} -f app.env $(ATLAS) migrate diff $(name) --env $(ENV)

.PHONY: migrate-new
migrate-new: ## Create a new empty migration file
	@echo "Running migrations new..."
	@if [ -z "$(name)" ]; then \
		echo "❌ Missing migration name. Usage: make migrate-new name=your_migration_name"; \
		exit 1; \
	fi
	${GODOTENV} -f app.env $(ATLAS) migrate new $(name) --env $(ENV)

.PHONY: migrate-apply
migrate-apply: ## Apply pending migrations
	@echo "Running migrations app..."
	${GODOTENV} -f app.env $(ATLAS) migrate apply --env $(ENV)

.PHONY: migrate-status
migrate-status: ## Show migration status
	@echo "Running migrations status..."
	${GODOTENV} -f app.env $(ATLAS) migrate status --env $(ENV)

.PHONY: migrate-lint
migrate-lint: ## Lint migrations for issues
	@echo "Running migrations lint..."
	${GODOTENV} -f app.env $(ATLAS) migrate lint --env $(ENV) --latest 1

.PHONY: migrate-validate
migrate-validate: ## Validate migration directory integrity
	@echo "Running migrations validate..."
	${GODOTENV} -f app.env $(ATLAS) migrate validate --env $(ENV)
	
.PHONY: migrate-hash
migrate-hash: ## Re-hash migration directory
	@echo "Running migrations hash..."
	${GODOTENV} -f app.env $(ATLAS) migrate hash --env $(ENV)

# ==================================================================================== #
# DOCKER
# ==================================================================================== #

.PHONY: docker-buildmm
docker-build: ## Build Docker images for all services
	@echo "Building Docker images..."
	docker build -t $(DOCKER_IMAGE)-app:$(DOCKER_TAG) -f Dockerfile.app .
	docker build -t $(DOCKER_IMAGE)-worker:$(DOCKER_TAG) -f Dockerfile.worker .
	docker build -t $(DOCKER_IMAGE)-scheduler:$(DOCKER_TAG) -f Dockerfile.scheduler .

.PHONY: docker-build-api
docker-build-api: ## Build app Docker image
	docker build -t $(DOCKER_IMAGE)-app:$(DOCKER_TAG) -t $(DOCKER_IMAGE)-app:latest -f Dockerfile.app .

.PHONY: docker-build-worker
docker-build-worker: ## Build worker Docker image
	docker build -t $(DOCKER_IMAGE)-worker:$(DOCKER_TAG) -t $(DOCKER_IMAGE)-worker:latest -f Dockerfile.worker .

.PHONY: docker-build-scheduler
docker-build-scheduler: ## Build scheduler Docker image
	docker build -t $(DOCKER_IMAGE)-scheduler:$(DOCKER_TAG) -t $(DOCKER_IMAGE)-scheduler:latest -f Dockerfile.scheduler .

.PHONY: docker-compose-up
docker-compose-up: ## Start all services with docker-compose
	docker-compose up -d

.PHONY: docker-compose-down
docker-compose-down: ## Stop all services with docker-compose
	docker-compose down

.PHONY: docker-compose-logs
docker-compose-logs: ## View logs from all services
	docker-compose logs -f

# ==================================================================================== #
# PRODUCTION
# ==================================================================================== #

.PHONY: prod-start
prod-start: build ## Start all services in production (using goreman/overmind)
	@echo "Starting all services in production mode..."
	TZ=$(TZ) $(OVERMIND) start -f Procfile

.PHONY: prod-start-app
prod-start-app: build-api ## Start only app service in production
	TZ=$(TZ) $(BUILD_DIR)/app

.PHONY: prod-start-worker
prod-start-worker: build-worker ## Start only worker service in production
	TZ=$(TZ) $(BUILD_DIR)/worker

.PHONY: prod-start-scheduler
prod-start-scheduler: build-scheduler ## Start only scheduler service in production
	TZ=$(TZ) $(BUILD_DIR)/scheduler

# ==================================================================================== #
# TOOLS INSTALLATION
# ==================================================================================== #

.PHONY: install-tools
install-tools: ## Install dev tools (air, golangci-lint, gosec, govulncheck, overmind, atlas, godotenv, lefthook, goimports, commitlint)
	@echo "Installing development tools..."
	@echo "Installing air..."
	go install github.com/air-verse/air@latest
	@echo ""
	@echo "Installing gosec..."
	go install github.com/securego/gosec/v2/cmd/gosec@latest
	@echo ""
	@echo "Installing govulncheck..."
	go install golang.org/x/vuln/cmd/govulncheck@latest
	@echo ""
	@echo "Installing atlas..."
	curl -sSf https://atlasgo.sh | sh
	@echo "Installing godotenv..."
	go install github.com/joho/godotenv/cmd/godotenv@latest
	@echo ""
	@echo "Installing golangci-lint..."
	curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/HEAD/install.sh | sh -s -- -b $(go env GOPATH)/bin v2.5.0
	@echo "Installing lefthook..."
	go install github.com/evilmartians/lefthook@v1.13.6
	@echo "Installing goimports..."
	go install golang.org/x/tools/cmd/goimports@latest
	@echo "Installing commitlint..."
	npm install --save-dev @commitlint/cli @commitlint/config-conventional
	@echo "Installing overmind..."
	go install github.com/DarthSim/overmind/v2@latest
	@echo "Tools installed successfully!"

# ==================================================================================== #
# CLEANUP
# ==================================================================================== #

.PHONY: clean
clean: ## Clean build artifacts
	@echo "Cleaning..."
	@rm -rf $(BUILD_DIR)
	@rm -rf $(COVERAGE_DIR)
	@rm -rf tmp/
	@rm -f security-report.json
	@rm -f *.log

.PHONY: clean-all
clean-all: clean ## Clean everything including caches
	@echo "Deep cleaning..."
	$(GO) clean -cache -testcache -modcache

# ==================================================================================== #
# CI/CD
# ==================================================================================== #

.PHONY: ci
ci: deps verify test-coverage ## Run CI pipeline
	@echo "CI pipeline completed successfully!"

.PHONY: pre-commit
pre-commit: fmt vet lint test ## Run pre-commit checks
	@echo "Pre-commit checks passed!"

# ==================================================================================== #
# UTILITIES
# ==================================================================================== #

.PHONY: version
version: ## Show version information
	@echo "Version:     $(VERSION)"
	@echo "Git Commit:  $(GIT_COMMIT)"
	@echo "Build Time:  $(BUILD_TIME)"
	@echo "Go Version:  $(shell go version)"

.PHONY: info
info: mm ## Show project information

.PHONY: ps
ps: ## Show running processes (requires goreman/overmind)
	@command -v $(OVERMIND) >/dev/null 2>&1 && $(OVERMIND) run ps || echo "${OVERMIND} not running"

# ==================================================================================== #
# DEFAULT
# ==================================================================================== #

.DEFAULT_GOAL := helpma