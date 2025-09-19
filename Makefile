# Dijkstra Pathfinder - Makefile

.PHONY: run build clean test lint fmt help

# Variables
BINARY_NAME=dijkstra-pathfinder
BUILD_DIR=build
CMD_DIR=cmd/server
MAIN_FILE=$(CMD_DIR)/main.go

# Default target
help: ## Show this help message
	@echo "Available targets:"
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-15s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

run: ## Run the application in development mode
	@echo "🚀 Starting Dijkstra Pathfinder..."
	@go run $(MAIN_FILE)

build: clean ## Build the application binary
	@echo "🔨 Building application..."
	@mkdir -p $(BUILD_DIR)
	@go build -o $(BUILD_DIR)/$(BINARY_NAME) $(MAIN_FILE)
	@echo "✅ Binary built: $(BUILD_DIR)/$(BINARY_NAME)"

clean: ## Clean build artifacts
	@echo "🧹 Cleaning build artifacts..."
	@rm -rf $(BUILD_DIR)
	@go clean

test: ## Run all tests
	@echo "🧪 Running tests..."
	@go test -v ./...

lint: ## Check code quality with go vet
	@echo "🔍 Running code analysis..."
	@go vet ./...

fmt: ## Format Go code
	@echo "🎨 Formatting code..."
	@go fmt ./...

dev: fmt ## Development workflow (format + run)
	@make run

prod-build: fmt lint test build ## Production build (format + lint + test + build)
	@echo "🎉 Production build completed!"

docker-build: ## Build Docker image
	@echo "🐳 Building Docker image..."
	@docker build -t dijkstra-pathfinder:latest .
	@echo "✅ Docker image built successfully!"

docker-run: docker-build ## Run in Docker container
	@echo "🐳 Running in Docker..."
	@docker run --rm -p 8080:8080 --name dijkstra-pathfinder dijkstra-pathfinder:latest


docker-clean: ## Clean Docker images and containers
	@echo "🧹 Cleaning Docker resources..."
	@docker system prune -f
	@docker rmi dijkstra-pathfinder:latest 2>/dev/null || true

# Show available endpoints
endpoints: ## Show available API endpoints
	@echo "📡 Available endpoints:"
	@echo "  GET  /          - Web interface"
	@echo "  POST /solve     - Find shortest path"
	@echo "  GET  /health    - Health check"

# Show project structure
structure: ## Show project structure
	@echo "📁 Project structure:"
	@tree -I 'build|.git|node_modules' || find . -type f -name "*.go" | head -20
