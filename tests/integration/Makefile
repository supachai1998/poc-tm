# Makefile for Integration Tests

.PHONY: help test test-short test-verbose test-coverage test-performance test-bench clean deps setup-db docker-up docker-down docker-test

# Default database URL
TEST_DB_URL ?= postgres://postgres:postgres@localhost:5432/activity_test?sslmode=disable
DOCKER_COMPOSE_FILE := ../../docker-compose.test.yml

help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-20s\033[0m %s\n", $$1, $$2}'

deps: ## Install test dependencies
	@echo "Installing dependencies..."
	@cd ../.. && go mod download
	@echo "Dependencies installed successfully"

docker-up: ## Start PostgreSQL container using docker-compose
	@echo "Starting PostgreSQL container..."
	@docker-compose -f $(DOCKER_COMPOSE_FILE) up -d
	@echo "Waiting for PostgreSQL to be ready..."
	@sleep 5
	@echo "PostgreSQL container is ready"

docker-down: ## Stop PostgreSQL container
	@echo "Stopping PostgreSQL container..."
	@docker-compose -f $(DOCKER_COMPOSE_FILE) down
	@echo "PostgreSQL container stopped"

docker-logs: ## Show logs from PostgreSQL container
	@docker-compose -f $(DOCKER_COMPOSE_FILE) logs -f

docker-test: docker-up ## Run tests using docker-compose database
	@echo "Running tests with docker-compose database..."
	@TEST_DATABASE_URL=$(TEST_DB_URL) go test -v || (make docker-down && exit 1)
	@make docker-down

setup-db: ## Setup test database (requires PostgreSQL running)
	@echo "Setting up test database..."
	@psql -h localhost -U postgres -c "DROP DATABASE IF EXISTS activity_test;"
	@psql -h localhost -U postgres -c "CREATE DATABASE activity_test;"
	@echo "Test database created successfully"

run-migrations: ## Run migrations on test database
	@echo "Running migrations..."
	@export TEST_DATABASE_URL=$(TEST_DB_URL) && \
	cd ../../migrations && \
	for file in *.sql; do \
		echo "Running migration: $$file"; \
		psql $(TEST_DB_URL) -f $$file; \
	done
	@echo "Migrations completed successfully"

test: ## Run all tests (uses testcontainers - no setup needed)
	@echo "Running all integration tests with testcontainers..."
	@echo "Note: Docker must be running. Tests will automatically start PostgreSQL container."
	@go test -v

test-short: ## Run tests excluding performance tests (uses testcontainers)
	@echo "Running tests (excluding performance tests) with testcontainers..."
	@go test -v -short

test-verbose: ## Run tests with verbose output and race detection (uses testcontainers)
	@echo "Running tests with verbose output and race detection..."
	@go test -v -race

test-coverage: ## Run tests with coverage report (uses testcontainers)
	@echo "Running tests with coverage..."
	@go test -v -cover -coverprofile=coverage.out
	@go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

test-performance: ## Run only performance tests
	@echo "Running performance tests..."
	@TEST_DATABASE_URL=$(TEST_DB_URL) go test -v -run Performance

test-bench: ## Run benchmarks
	@echo "Running benchmarks..."
	@TEST_DATABASE_URL=$(TEST_DB_URL) go test -bench=. -benchmem

test-workflow: ## Run only workflow tests
	@echo "Running activity-event workflow tests..."
	@TEST_DATABASE_URL=$(TEST_DB_URL) go test -v -run TestActivity

test-state: ## Run only state transition tests
	@echo "Running state transition tests..."
	@TEST_DATABASE_URL=$(TEST_DB_URL) go test -v -run TestValid

test-progress: ## Run only progress calculation tests
	@echo "Running progress calculation tests..."
	@TEST_DATABASE_URL=$(TEST_DB_URL) go test -v -run TestProgress

test-edge: ## Run only edge case tests
	@echo "Running edge case tests..."
	@TEST_DATABASE_URL=$(TEST_DB_URL) go test -v -run TestEdge

clean: ## Clean test artifacts
	@echo "Cleaning test artifacts..."
	@rm -f coverage.out coverage.html
	@echo "Clean complete"

full-setup: deps setup-db run-migrations ## Full setup: deps + database + migrations (manual mode)
	@echo "Full setup complete! Ready to run tests."

ci: deps test-coverage ## Run tests for CI/CD with testcontainers (automatic)
	@echo "CI test run complete"

test-with-external-db: ## Run tests using external database (set TEST_DATABASE_URL)
	@echo "Running tests with external database..."
	@if [ -z "$(TEST_DATABASE_URL)" ]; then \
		echo "Error: TEST_DATABASE_URL environment variable not set"; \
		exit 1; \
	fi
	@TEST_DATABASE_URL=$(TEST_DATABASE_URL) go test -v

check-db: ## Check if database is accessible
	@echo "Checking database connection..."
	@psql $(TEST_DB_URL) -c "SELECT version();" || (echo "Database not accessible. Run 'make setup-db' first." && exit 1)
	@echo "Database connection OK"

list-tests: ## List all available tests
	@echo "Available test functions:"
	@grep -h "^func Test" *.go | sed 's/func //' | sed 's/(t \*testing.T) {//' | sort

watch: ## Watch for changes and run tests (requires entr)
	@echo "Watching for changes... (press Ctrl+C to stop)"
	@ls *.go | entr -c make test-short

.DEFAULT_GOAL := help
