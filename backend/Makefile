.PHONY: build run test clean deps

# Build the application
build:
	go build -o bin/instacric-backend cmd/main.go

# Run the application
run:
	go run cmd/main.go

# Download dependencies
deps:
	go mod download
	go mod tidy

# Test the application
test:
	go test ./...

# Clean build artifacts
clean:
	rm -rf bin/

# Install development tools
dev-tools:
	go install github.com/air-verse/air@latest

# Run with hot reload (requires air)
dev:
	air

# Run with race detection
run-race:
	go run -race cmd/main.go

# Build for production
build-prod:
	CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o bin/instacric-backend cmd/main.go

# Docker build
docker-build:
	docker build -t instacric-backend .

# Docker run
docker-run:
	docker run -p 8080:8080 instacric-backend

# Help
help:
	@echo "Available commands:"
	@echo "  build      - Build the application"
	@echo "  run        - Run the application"
	@echo "  deps       - Download and tidy dependencies"
	@echo "  test       - Run tests"
	@echo "  clean      - Clean build artifacts"
	@echo "  dev-tools  - Install development tools"
	@echo "  dev        - Run with hot reload"
	@echo "  run-race   - Run with race detection"
	@echo "  build-prod - Build for production"
	@echo "  docker-build - Build Docker image"
	@echo "  docker-run - Run Docker container"
