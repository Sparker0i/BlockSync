# TwitterSync Makefile
.PHONY: help setup build dev clean migrate test lint docker-up docker-down logs

# Colors for output
RED=\033[0;31m
GREEN=\033[0;32m
YELLOW=\033[1;33m
BLUE=\033[0;34m
NC=\033[0m # No Color

help: ## Show this help message
	@echo "$(BLUE)TwitterSync - Multi-Account Blocklist Synchronization$(NC)"
	@echo ""
	@echo "$(YELLOW)Available commands:$(NC)"
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "$(GREEN)%-15s$(NC) %s\n", $$1, $$2}' $(MAKEFILE_LIST)

setup: ## Setup the development environment
	@echo "$(BLUE)Setting up development environment...$(NC)"
	@if [ ! -f .env ]; then cp .env.example .env; echo "$(GREEN)Created .env file from example$(NC)"; fi
	@if [ ! -f backend/.env ]; then cp backend/.env.example backend/.env; echo "$(GREEN)Created backend/.env file$(NC)"; fi
	@if [ ! -f frontend/.env.local ]; then cp frontend/.env.example frontend/.env.local; echo "$(GREEN)Created frontend/.env.local file$(NC)"; fi
	@echo "$(YELLOW)Please edit .env files with your actual API keys before running the application$(NC)"

build: ## Build all services
	@echo "$(BLUE)Building all services...$(NC)"
	docker-compose build

dev: ## Start development environment
	@echo "$(BLUE)Starting development environment...$(NC)"
	docker-compose up -d postgres redis
	@echo "$(GREEN)Database and Redis started$(NC)"
	@echo "$(YELLOW)Run 'make dev-backend' and 'make dev-frontend' in separate terminals$(NC)"

dev-backend: ## Start backend development server
	@echo "$(BLUE)Starting backend development server...$(NC)"
	cd backend && go run cmd/server/main.go

dev-frontend: ## Start frontend development server
	@echo "$(BLUE)Starting frontend development server...$(NC)"
	cd frontend && npm run dev

migrate: ## Run database migrations
	@echo "$(BLUE)Running database migrations...$(NC)"
	cd backend && go run cmd/migrate/main.go

test: ## Run tests
	@echo "$(BLUE)Running backend tests...$(NC)"
	cd backend && go test ./...
	@echo "$(BLUE)Running frontend tests...$(NC)"
	cd frontend && npm test

lint: ## Run linters
	@echo "$(BLUE)Running backend linter...$(NC)"
	cd backend && go fmt ./... && go vet ./...
	@echo "$(BLUE)Running frontend linter...$(NC)"
	cd frontend && npm run lint

docker-up: ## Start all services with Docker
	@echo "$(BLUE)Starting all services with Docker...$(NC)"
	docker-compose up -d
	@echo "$(GREEN)All services started!$(NC)"
	@echo "$(YELLOW)Frontend: http://localhost:3000$(NC)"
	@echo "$(YELLOW)Backend API: http://localhost:8080$(NC)"

docker-down: ## Stop all Docker services
	@echo "$(BLUE)Stopping all Docker services...$(NC)"
	docker-compose down
	@echo "$(GREEN)All services stopped$(NC)"

docker-logs: ## View logs from all services
	docker-compose logs -f

logs-backend: ## View backend logs
	docker-compose logs -f backend

logs-frontend: ## View frontend logs
	docker-compose logs -f frontend

logs-db: ## View database logs
	docker-compose logs -f postgres

clean: ## Clean up Docker containers and volumes
	@echo "$(BLUE)Cleaning up Docker containers and volumes...$(NC)"
	docker-compose down -v
	docker system prune -f
	@echo "$(GREEN)Cleanup complete$(NC)"

prod-build: ## Build production images
	@echo "$(BLUE)Building production images...$(NC)"
	docker-compose -f docker-compose.yml -f docker-compose.prod.yml build

prod-up: ## Start production environment
	@echo "$(BLUE)Starting production environment...$(NC)"
	docker-compose -f docker-compose.yml -f docker-compose.prod.yml up -d

install-deps: ## Install dependencies
	@echo "$(BLUE)Installing backend dependencies...$(NC)"
	cd backend && go mod download
	@echo "$(BLUE)Installing frontend dependencies...$(NC)"
	cd frontend && npm install

update-deps: ## Update dependencies
	@echo "$(BLUE)Updating backend dependencies...$(NC)"
	cd backend && go mod tidy
	@echo "$(BLUE)Updating frontend dependencies...$(NC)"
	cd frontend && npm update

health: ## Check service health
	@echo "$(BLUE)Checking service health...$(NC)"
	@curl -s http://localhost:8080/health || echo "$(RED)Backend not responding$(NC)"
	@curl -s http://localhost:3000 > /dev/null && echo "$(GREEN)Frontend is healthy$(NC)" || echo "$(RED)Frontend not responding$(NC)"

backup-db: ## Backup database
	@echo "$(BLUE)Creating database backup...$(NC)"
	docker exec twitter-sync-postgres pg_dump -U postgres twitter_sync > backup_$(shell date +%Y%m%d_%H%M%S).sql
	@echo "$(GREEN)Database backup created$(NC)"

restore-db: ## Restore database (requires BACKUP_FILE variable)
	@if [ -z "$(BACKUP_FILE)" ]; then echo "$(RED)Please specify BACKUP_FILE=filename$(NC)"; exit 1; fi
	@echo "$(BLUE)Restoring database from $(BACKUP_FILE)...$(NC)"
	docker exec -i twitter-sync-postgres psql -U postgres twitter_sync < $(BACKUP_FILE)
	@echo "$(GREEN)Database restored$(NC)"