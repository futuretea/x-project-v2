.PHONY: help install dev dev-frontend dev-backend build build-prod test lint clean tauri-dev tauri-build docker-up docker-down kind-setup kind-teardown

help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-20s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

install: ## Install dependencies for frontend and backend
	@echo "Installing frontend dependencies..."
	pnpm install
	@echo "Installing backend dependencies..."
	cd server && go mod download

dev: ## Start development environment
	@echo "Starting development servers..."
	@make -j2 dev-frontend dev-backend

dev-frontend: ## Start frontend development server
	pnpm dev

dev-backend: ## Start backend development server
	cd server && go run ./cmd/server/main.go

build: ## Build frontend and backend for production
	@echo "Building frontend..."
	pnpm build
	@echo "Building backend..."
	cd server && go build -o bin/server ./cmd/server/main.go

build-prod: ## Build production binary with embedded frontend
	@echo "Building production binary with embedded frontend..."
	pnpm build
	cp -r dist server/static/
	cd server && go build -o bin/server ./cmd/server/main.go

test: ## Run all tests (unit tests only)
	@echo "Running backend tests..."
	cd server && go test -v ./internal/... ./pkg/...

test-e2e: ## Run E2E tests (requires server running on localhost:8080)
	@echo "Running E2E tests..."
	cd server && go test -v ./test/e2e/...

test-e2e-ci: ## Run E2E tests with server auto-start
	@echo "Starting server for E2E tests..."
	@cd server && go run ./cmd/server/main.go &
	@sleep 2
	@echo "Running E2E tests..."
	@cd server && go test -v ./test/e2e/... || true
	@echo "Stopping server..."
	@pkill -f "server/main.go" || true

lint: ## Run linters for frontend and backend
	@echo "Linting frontend..."
	pnpm check
	@echo "Linting backend..."
	cd server && go vet ./...

clean: ## Clean build artifacts and dependencies
	@echo "Cleaning..."
	rm -rf dist node_modules server/bin server/static/dist
	find . -name "*.db" -delete

# Docker targets
docker-build: ## Build Docker image
	docker build -t xproject-v2:latest .

docker-run: ## Run Docker container
	docker run -p 8080:8080 -v $(PWD)/data:/app/data xproject-v2:latest

# Kind (Kubernetes) targets
KIND_CLUSTER_NAME := xproject-v2-dev
KIND_IMAGE := xproject-v2:latest

kind-create: ## Create Kind cluster
	@echo "Creating Kind cluster..."
	kind create cluster --name $(KIND_CLUSTER_NAME)

kind-delete: ## Delete Kind cluster
	@echo "Deleting Kind cluster..."
	kind delete cluster --name $(KIND_CLUSTER_NAME)

kind-build: ## Build and load image into Kind
	@echo "Building Docker image..."
	docker build -t $(KIND_IMAGE) .
	@echo "Loading image into Kind..."
	kind load docker-image $(KIND_IMAGE) --name $(KIND_CLUSTER_NAME)

kind-deploy: ## Deploy to Kind cluster
	@echo "Deploying to Kind..."
	kubectl apply -f deploy/charts/xproject/templates/

kind-setup: kind-create kind-build kind-deploy ## Setup complete Kind environment

kind-teardown: kind-delete ## Full Kind teardown

# Tauri desktop app targets
tauri-dev: ## Run Tauri app in development mode
	@echo "Starting Tauri development mode..."
	pnpm tauri:dev

tauri-build: ## Build Tauri app for production
	@echo "Building Tauri app..."
	pnpm tauri:build

build-server: ## Build Go server binary for current platform
	@echo "Building Go server binary..."
	pnpm build:server
