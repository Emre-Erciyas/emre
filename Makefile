.PHONY: build clean install test help setup uninstall

# Binary name
BINARY_NAME=emre

# Clean build artifacts
clean:
	@echo "Cleaning..."
	@rm -f $(BINARY_NAME)
	@echo "✓ Clean complete"

# Install to GOPATH/bin
install:
	@echo "Installing $(BINARY_NAME)..."
	@go install
	@echo "✓ Installed to $(shell go env GOPATH)/bin/$(BINARY_NAME)"

# Uninstall from GOPATH/bin
uninstall:
	@echo "Uninstalling $(BINARY_NAME)..."
	@GOPATH_BIN="$(shell go env GOPATH)/bin"; \
	if [ -f "$$GOPATH_BIN/$(BINARY_NAME)" ]; then \
		rm -f "$$GOPATH_BIN/$(BINARY_NAME)"; \
		echo "✓ Removed $(BINARY_NAME) from $$GOPATH_BIN"; \
	else \
		echo "⚠️  $(BINARY_NAME) not found in $$GOPATH_BIN"; \
	fi

# Run tests
test:
	@echo "Running tests..."
	@go test ./... -v

# Download dependencies
deps:
	@echo "Downloading dependencies..."
	@go mod download
	@go mod tidy
	@echo "✓ Dependencies updated"

# Run the CLI (example usage)
run:
	@go run main.go

# Build for multiple platforms
build-all:
	@echo "Building for multiple platforms..."
	@GOOS=darwin GOARCH=amd64 go build -o bin/$(BINARY_NAME)-darwin-amd64
	@GOOS=darwin GOARCH=arm64 go build -o bin/$(BINARY_NAME)-darwin-arm64
	@GOOS=linux GOARCH=amd64 go build -o bin/$(BINARY_NAME)-linux-amd64
	@GOOS=windows GOARCH=amd64 go build -o bin/$(BINARY_NAME)-windows-amd64.exe
	@echo "✓ Built binaries in ./bin/"

# Help command
help:
	@echo "Available targets:"
	@echo "  build      - Build the binary"
	@echo "  clean      - Remove build artifacts"
	@echo "  install    - Install to GOPATH/bin"
	@echo "  setup      - Install and check PATH configuration"
	@echo "  uninstall  - Remove from GOPATH/bin"
	@echo "  test       - Run tests"
	@echo "  deps       - Download and tidy dependencies"
	@echo "  run        - Run the CLI directly"
	@echo "  build-all  - Build for multiple platforms"
	@echo "  help       - Show this help message"

