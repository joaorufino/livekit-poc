.PHONY: help build run test clean deps lint

# Default target
help:
	@echo "Available commands:"
	@echo "  build    - Build the application"
	@echo "  run      - Run the application"
	@echo "  test     - Run tests"
	@echo "  clean    - Clean build artifacts"
	@echo "  deps     - Download dependencies"
	@echo "  lint     - Run linter"
	@echo "  docker   - Run LiveKit server in Docker"

# Build the application
build:
	@echo "Building application..."
	go build -o bin/livekit-poc main.go

# Run the application
run:
	@echo "Running application..."
	go run main.go

# Run tests
test:
	@echo "Running tests..."
	go test ./...

# Clean build artifacts
clean:
	@echo "Cleaning build artifacts..."
	rm -rf bin/
	go clean

# Download dependencies
deps:
	@echo "Downloading dependencies..."
	go mod download
	go mod tidy

# Run linter
lint:
	@echo "Running linter..."
	golangci-lint run

# Run LiveKit server in Docker
docker:
	@echo "Starting LiveKit server in Docker..."
	docker run --rm -p 7880:7880 -p 7881:7881 -v $(PWD)/livekit.yaml:/config/livekit.yaml:ro livekit/livekit-server --config /config/livekit.yaml

# Install development tools
tools:
	@echo "Installing development tools..."
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest

# Setup development environment
setup: tools deps
	@echo "Development environment setup complete!"
	@echo "Next steps:"
	@echo "1. Copy env.example to .env"
	@echo "2. Configure your LiveKit credentials in .env"
	@echo "3. Run 'make run' to start the application"
