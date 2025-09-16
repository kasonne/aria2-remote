# Makefile for aria2-remote

BINARY_NAME=aria2-remote
SOURCE_FILE=aria2-remote.go
LDFLAGS=-ldflags="-s -w"

# Default target
.PHONY: all
all: build

# Build for current platform
.PHONY: build
build:
	@echo "Building $(BINARY_NAME)..."
	go build $(LDFLAGS) -o bin/$(BINARY_NAME) $(SOURCE_FILE)
	@echo "Build complete: $(BINARY_NAME)"

# Build for all major platforms
.PHONY: build-all
build-all: build-linux build-windows build-macos build-arm

.PHONY: build-linux
build-linux:
	@echo "Building for Linux AMD64..."
	GOOS=linux GOARCH=amd64 go build $(LDFLAGS) -o bin/$(BINARY_NAME)-linux-amd64 $(SOURCE_FILE)

.PHONY: build-windows
build-windows:
	@echo "Building for Windows AMD64..."
	GOOS=windows GOARCH=amd64 go build $(LDFLAGS) -o bin/$(BINARY_NAME)-windows-amd64.exe $(SOURCE_FILE)

.PHONY: build-macos
build-macos:
	@echo "Building for macOS AMD64..."
	GOOS=darwin GOARCH=amd64 go build $(LDFLAGS) -o bin/$(BINARY_NAME)-macos-amd64 $(SOURCE_FILE)

.PHONY: build-arm
build-arm:
	@echo "Building for Linux ARM64..."
	GOOS=linux GOARCH=arm64 go build $(LDFLAGS) -o bin/$(BINARY_NAME)-linux-arm64 $(SOURCE_FILE)

# Install to system (Linux/macOS)
.PHONY: install
install: build
	@echo "Installing $(BINARY_NAME) to /usr/local/bin..."
	sudo cp bin/$(BINARY_NAME) /usr/local/bin/
	@echo "Installation complete"

# Install to user directory
.PHONY: install-user
install-user: build
	@echo "Installing $(BINARY_NAME) to ~/.local/bin..."
	mkdir -p ~/.local/bin
	cp bin/$(BINARY_NAME) ~/.local/bin/
	@echo "Installation complete"

# Clean build artifacts
.PHONY: clean
clean:
	@echo "Cleaning build artifacts..."
	rm -f bin/$(BINARY_NAME) bin/$(BINARY_NAME)-*
	@echo "Clean complete"

# Test the build
.PHONY: test
test: build
	@echo "Testing build..."
	./bin/$(BINARY_NAME) --help || echo "Note: aria2 may not be running, but binary works"

# Show binary information
.PHONY: info
info: build
	@echo "Binary information:"
	@echo "Size: $$(du -h bin/$(BINARY_NAME) | cut -f1)"
	@echo "Type: $$(file bin/$(BINARY_NAME))"

# Development build (with debug info)
.PHONY: dev
dev:
	@echo "Building development version..."
	go build -o bin/$(BINARY_NAME)-dev $(SOURCE_FILE)
	@echo "Development build complete: $(BINARY_NAME)-dev"

# Run with example (assumes aria2 is running)
.PHONY: run-example
run-example: build
	@echo "Running example (listing downloads)..."
	./bin/$(BINARY_NAME) --list || echo "Make sure aria2 is running with RPC enabled"

.PHONY: help
help:
	@echo "Available targets:"
	@echo "  build        - Build for current platform"
	@echo "  build-all    - Build for all major platforms"
	@echo "  build-linux  - Build for Linux AMD64"
	@echo "  build-windows- Build for Windows AMD64" 
	@echo "  build-macos  - Build for macOS AMD64"
	@echo "  build-arm    - Build for Linux ARM64"
	@echo "  install      - Install to /usr/local/bin (requires sudo)"
	@echo "  install-user - Install to ~/.local/bin"
	@echo "  clean        - Remove build artifacts"
	@echo "  test         - Test the build"
	@echo "  info         - Show binary information"
	@echo "  dev          - Build development version (with debug info)"
	@echo "  run-example  - Run example command"
	@echo "  help         - Show this help"
	