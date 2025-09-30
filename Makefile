# CloudShift Makefile
# Comprehensive build and deployment automation

# Variables
PROJECT_NAME := cloudshift
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
COMMIT_HASH ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")
BUILD_TIME := $(shell date -u +"%Y-%m-%dT%H:%M:%SZ")

# Go build variables
GO_VERSION := 1.21
GOOS ?= linux
GOARCH ?= amd64
CGO_ENABLED ?= 0

# Container variables
REGISTRY ?= localhost:5000
PODMAN_BUILD_ARGS := --format=docker
IMAGE_TAG := $(VERSION)

# Kubernetes variables
NAMESPACE ?= cloudshift
KIND_CLUSTER_NAME ?= cloudshift-dev
KUBECTL_CONTEXT ?= kind-$(KIND_CLUSTER_NAME)

# Directories
BUILD_DIR := bin
DIST_DIR := dist
TOOLS_DIR := tools

# Build targets
BINARIES := cloudshift-api
API_BINARY := $(BUILD_DIR)/cloudshift-api

# Colors for output
RED := \033[0;31m
GREEN := \033[0;32m
YELLOW := \033[0;33m
BLUE := \033[0;34m
NC := \033[0m # No Color

.DEFAULT_GOAL := help

# Help target
.PHONY: help
help: ## Show this help message
	@echo "$(BLUE)CloudShift Build System$(NC)"
	@echo "Available targets:"
	@awk 'BEGIN {FS = ":.*##"; printf "\n"} /^[a-zA-Z_-]+:.*?##/ { printf "  $(GREEN)%-20s$(NC) %s\n", $$1, $$2 }' $(MAKEFILE_LIST)

# Development targets
.PHONY: dev
dev: check-tools build ## Start development environment
	@echo "$(GREEN)Starting development environment...$(NC)"
	@docker-compose up -d postgresql keycloak
	@echo "$(GREEN)Development environment started$(NC)"

.PHONY: build
build: clean $(API_BINARY) ## Build API service
	@echo "$(GREEN)Build completed successfully$(NC)"

.PHONY: clean
clean: ## Clean build artifacts and test resources
	@echo "$(YELLOW)Cleaning build artifacts...$(NC)"
	@rm -rf $(BUILD_DIR) $(DIST_DIR)
	@go clean -cache -testcache
	@echo "$(GREEN)Cleanup completed$(NC)"

# Build individual binaries
$(API_BINARY): $(BUILD_DIR)
	@echo "$(BLUE)Building cloudshift-api...$(NC)"
	@CGO_ENABLED=$(CGO_ENABLED) GOOS=$(GOOS) GOARCH=$(GOARCH) go build \
		-ldflags "-X main.version=$(VERSION) -X main.commit=$(COMMIT_HASH) -X main.buildTime=$(BUILD_TIME)" \
		-o $@ ./cmd/cloudshift-api


$(BUILD_DIR):
	@mkdir -p $(BUILD_DIR)

# Testing targets
.PHONY: test
test: ## Run unit tests
	@echo "$(BLUE)Running unit tests...$(NC)"
	@go test -v -race -cover ./...

.PHONY: test-all
test-all: test integration-test ## Run all tests (unit + integration)
	@echo "$(GREEN)All tests completed$(NC)"

.PHONY: integration-test
integration-test: ## Run integration tests (requires manual setup)
	@echo "$(BLUE)Running integration tests...$(NC)"
	@echo "$(YELLOW)Note: Integration tests require CloudShift API at localhost:8080$(NC)"
	@echo "$(YELLOW)For automated setup, run: make integration-test-auto$(NC)"
	@go test -v -tags=integration ./test/integration/...

.PHONY: integration-test-auto
integration-test-auto: build ## Run integration tests with temporary local setup
	@echo "$(BLUE)Running integration tests with local setup...$(NC)"
	@echo "$(YELLOW)This will start a temporary PostgreSQL container$(NC)"
	@./scripts/test-integration-local.sh

.PHONY: integration-test-kind
integration-test-kind: kind-cluster-create ## Run integration tests against Kind (future enhancement)
	@echo "$(BLUE)Kind-based integration tests not yet implemented$(NC)"
	@echo "$(YELLOW)Use 'make integration-test-auto' for local testing$(NC)"

# Linting and code quality
.PHONY: lint
lint: check-tools ## Run linters on all Go code
	@echo "$(BLUE)Running linters...$(NC)"
	@golangci-lint run ./...
	@go vet ./...
	@gofmt -l -s .

.PHONY: lint-fix
lint-fix: check-tools ## Run linters with auto-fix
	@echo "$(BLUE)Running linters with auto-fix...$(NC)"
	@golangci-lint run --fix ./...
	@gofmt -l -s -w .

# Container build targets
.PHONY: build-podman
build-podman: build ## Build Podman image for API service
	@echo "$(BLUE)Building Podman images...$(NC)"
	@podman build $(PODMAN_BUILD_ARGS) -t $(REGISTRY)/$(PROJECT_NAME)-api:$(IMAGE_TAG) -f deploy/docker/Dockerfile.api .
	@echo "$(GREEN)Podman images built successfully$(NC)"

.PHONY: push-podman
push-podman: build-podman ## Push Podman images to registry
	@echo "$(BLUE)Pushing images to registry...$(NC)"
	@podman push $(REGISTRY)/$(PROJECT_NAME)-api:$(IMAGE_TAG)
	@echo "$(GREEN)Images pushed successfully$(NC)"

.PHONY: clean-podman
clean-podman: ## Clean Podman images
	@echo "$(YELLOW)Cleaning Podman images...$(NC)"
	@podman rmi -f $(REGISTRY)/$(PROJECT_NAME)-api:$(IMAGE_TAG) || true

# Deployment targets
.PHONY: deploy
deploy: build-podman ## Deploy services using Helm
	@echo "$(BLUE)Deploying CloudShift...$(NC)"
	@helm upgrade --install $(PROJECT_NAME) deploy/helm/cloudshift \
		--namespace $(NAMESPACE) \
		--create-namespace \
		--set image.tag=$(IMAGE_TAG) \
		--set image.registry=$(REGISTRY)
	@echo "$(GREEN)Deployment completed$(NC)"

.PHONY: deploy-dev
deploy-dev: build-podman ## Deploy to development environment
	@echo "$(BLUE)Deploying to development environment...$(NC)"
	@helm upgrade --install $(PROJECT_NAME)-dev deploy/helm/cloudshift \
		--namespace $(NAMESPACE)-dev \
		--create-namespace \
		--values deploy/helm/cloudshift/values-dev.yaml \
		--set image.tag=$(IMAGE_TAG) \
		--set image.registry=$(REGISTRY)

.PHONY: deploy-prod
deploy-prod: build-podman ## Deploy to production environment
	@echo "$(RED)Deploying to production environment...$(NC)"
	@helm upgrade --install $(PROJECT_NAME) deploy/helm/cloudshift \
		--namespace $(NAMESPACE) \
		--create-namespace \
		--values deploy/helm/cloudshift/values-prod.yaml \
		--set image.tag=$(IMAGE_TAG) \
		--set image.registry=$(REGISTRY)

.PHONY: undeploy
undeploy: ## Remove deployed services
	@echo "$(YELLOW)Removing deployment...$(NC)"
	@helm uninstall $(PROJECT_NAME) --namespace $(NAMESPACE) || true
	@kubectl delete namespace $(NAMESPACE) || true

# Kind cluster management
.PHONY: kind-cluster-create
kind-cluster-create: ## Create Kind cluster for development
	@echo "$(BLUE)Creating Kind cluster...$(NC)"
	@if ! kind get clusters | grep -q $(KIND_CLUSTER_NAME); then \
		kind create cluster --name $(KIND_CLUSTER_NAME) --config test/integration/infrastructure/kind-cluster.yaml; \
	else \
		echo "$(YELLOW)Kind cluster $(KIND_CLUSTER_NAME) already exists$(NC)"; \
	fi
	@kubectl config use-context $(KUBECTL_CONTEXT)

.PHONY: kind-cluster-delete
kind-cluster-delete: ## Delete Kind cluster
	@echo "$(YELLOW)Deleting Kind cluster...$(NC)"
	@kind delete cluster --name $(KIND_CLUSTER_NAME) || true

.PHONY: kind-cluster-reset
kind-cluster-reset: kind-cluster-delete kind-cluster-create ## Reset Kind cluster
	@echo "$(GREEN)Kind cluster reset completed$(NC)"

# Utility targets
.PHONY: status
status: ## Show deployment status
	@echo "$(BLUE)Deployment Status:$(NC)"
	@kubectl get pods -n $(NAMESPACE) 2>/dev/null || echo "No pods found in namespace $(NAMESPACE)"
	@kubectl get services -n $(NAMESPACE) 2>/dev/null || echo "No services found in namespace $(NAMESPACE)"

.PHONY: logs
logs: ## Show logs for all services
	@echo "$(BLUE)CloudShift API Logs:$(NC)"
	@kubectl logs -l app=cloudshift-api -n $(NAMESPACE) --tail=50 || true

.PHONY: port-forward
port-forward: ## Port forward to cloudshift-api service
	@echo "$(BLUE)Port forwarding to cloudshift-api...$(NC)"
	@kubectl port-forward service/cloudshift-api 8080:8080 -n $(NAMESPACE)

.PHONY: check-tools
check-tools: ## Check if required tools are installed
	@echo "$(BLUE)Checking required tools...$(NC)"
	@command -v go >/dev/null 2>&1 || { echo "$(RED)Go is not installed$(NC)"; exit 1; }
	@command -v podman >/dev/null 2>&1 || { echo "$(RED)Podman is not installed$(NC)"; exit 1; }
	@command -v kind >/dev/null 2>&1 || { echo "$(RED)Kind is not installed$(NC)"; exit 1; }
	@command -v kubectl >/dev/null 2>&1 || { echo "$(RED)kubectl is not installed$(NC)"; exit 1; }
	@command -v helm >/dev/null 2>&1 || { echo "$(RED)Helm is not installed$(NC)"; exit 1; }
	@echo "$(GREEN)All required tools are available$(NC)"

.PHONY: install-tools
install-tools: ## Install development tools
	@echo "$(BLUE)Installing development tools...$(NC)"
	@go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	@echo "$(GREEN)Development tools installed$(NC)"

# CI/CD targets
.PHONY: ci
ci: check-tools lint test build ## Run complete CI pipeline
	@echo "$(GREEN)CI pipeline completed successfully$(NC)"

.PHONY: all
all: clean lint test build build-podman ## Run all targets (clean, lint, test, build, container build)
	@echo "$(GREEN)All targets completed successfully$(NC)"

# Go module management
.PHONY: mod-tidy
mod-tidy: ## Clean up go.mod and go.sum
	@echo "$(BLUE)Tidying Go modules...$(NC)"
	@go mod tidy
	@go mod verify

.PHONY: mod-download
mod-download: ## Download Go modules
	@echo "$(BLUE)Downloading Go modules...$(NC)"
	@go mod download

# Database management
.PHONY: db-migrate
db-migrate: ## Run database migrations
	@echo "$(BLUE)Running database migrations...$(NC)"
	@$(API_BINARY) migrate || echo "$(RED)Migration failed - ensure database is running$(NC)"

.PHONY: db-reset
db-reset: ## Reset database (WARNING: destroys all data)
	@echo "$(RED)WARNING: This will destroy all database data!$(NC)"
	@read -p "Are you sure? [y/N] " -n 1 -r; \
	if [[ $$REPLY =~ ^[Yy]$$ ]]; then \
		echo ""; \
		echo "$(YELLOW)Resetting database...$(NC)"; \
		kubectl delete pod -l app=postgresql -n $(NAMESPACE) || true; \
	else \
		echo ""; \
		echo "$(GREEN)Database reset cancelled$(NC)"; \
	fi

# Release targets
.PHONY: release
release: all ## Create a release build
	@echo "$(BLUE)Creating release build...$(NC)"
	@mkdir -p $(DIST_DIR)
	@tar -czf $(DIST_DIR)/$(PROJECT_NAME)-$(VERSION)-$(GOOS)-$(GOARCH).tar.gz -C $(BUILD_DIR) .
	@echo "$(GREEN)Release build created: $(DIST_DIR)/$(PROJECT_NAME)-$(VERSION)-$(GOOS)-$(GOARCH).tar.gz$(NC)"

# Development shortcuts
.PHONY: run-api
run-api: $(API_BINARY) ## Run API server locally
	@echo "$(BLUE)Starting CloudShift API server...$(NC)"
	@$(API_BINARY)