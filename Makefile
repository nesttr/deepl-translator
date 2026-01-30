# Project Variables
BINARY_NAME=deepl-translator
VERSION=1.0.0
BUILD_DIR=bin

# Colors for terminal output
BLUE=\033[0;34m
NC=\033[0m

.PHONY: all build clean help build-all

all: build

## help: Show available commands
help:
	@echo "Available commands:"
	@sed -n 's/^##//p' $< | column -t -s ':' |  sed -e 's/^/ /'

## build: Compile for current OS
build:
	@echo "$(BLUE)Building $(BINARY_NAME)...$(NC)"
	@mkdir -p $(BUILD_DIR)
	@go build -o $(BUILD_DIR)/$(BINARY_NAME) main.go
	@echo "Done: $(BUILD_DIR)/$(BINARY_NAME)"

## build-all: Compile for all platforms (Mac Intel/ARM, Linux, Windows)
build-all: clean
	@echo "$(BLUE)Cross-compiling for all platforms...$(NC)"
	
	# macOS Apple Silicon
	GOOS=darwin GOARCH=arm64 go build -o $(BUILD_DIR)/$(BINARY_NAME)-darwin-arm64 main.go
	
	# macOS Intel
	GOOS=darwin GOARCH=amd64 go build -o $(BUILD_DIR)/$(BINARY_NAME)-darwin-amd64 main.go
	
	# Linux 64-bit
	GOOS=linux GOARCH=amd64 go build -o $(BUILD_DIR)/$(BINARY_NAME)-linux-amd64 main.go
	
	# Windows 64-bit
	GOOS=windows GOARCH=amd64 go build -o $(BUILD_DIR)/$(BINARY_NAME)-windows-amd64.exe main.go
	
	@echo "All binaries are ready in the '$(BUILD_DIR)' directory."

## clean: Remove build artifacts
clean:
	@echo "$(BLUE)Cleaning up...$(NC)"
	@rm -rf $(BUILD_DIR)
	@mkdir -p $(BUILD_DIR)

## run: Quick run (Usage: make run FILE=data.json LANG=TR)
run:
	@DEEPL_TOKEN=$(DEEPL_TOKEN) go run main.go $(FILE) $(LANG)