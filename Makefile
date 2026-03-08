# Simple Makefile for a Go project

# Build executable name
APP_NAME := blog.exe
BUILD_DIR := bin

.PHONY: all build run dev test clean fmt tidy lint db-up db-down db-seed

# Default target
all: build

# Build the application
build:
	@echo "Building..."
	@go build -o $(BUILD_DIR)/$(APP_NAME) main.go

# Run the application
run:
	@echo "Running..."
	@go run main.go

# Run the application with hot-reload (requires air to be installed: github.com/air-verse/air)
dev: db-up
	@echo "Starting dev server with air..."
	@air

# Start the database container in the background
db-up:
	@echo "Starting docker containers..."
	@docker compose up -d

# Stop the database container
db-down:
	@echo "Stopping docker containers..."
	@docker compose down

# Run tests
test:
	@echo "Running tests..."
	@go test ./...

# Clean build directory and temporary files
clean:
	@echo "Cleaning..."
	@go clean
	@rm -rf $(BUILD_DIR) tmp/ build-errors.log

# Format code
fmt:
	@echo "Formatting code..."
	@go fmt ./...

# Tidy module dependencies
tidy:
	@echo "Tidying and verifying module dependencies..."
	@go mod tidy
	@go mod verify

# Lint the code (requires golangci-lint)
lint:
	@echo "Running linter..."
	@golangci-lint run

# Seed the database with sample data
db-seed:
	@echo "Seeding database..."
	@docker exec -i blog_db psql -U postgres -d blog < database/seed.sql
