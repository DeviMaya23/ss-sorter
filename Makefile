.PHONY: build build-mac build-windows clean help

BINARY_NAME := ss-sorter
BUILD_DIR := ./bin

help:
	@echo "Available targets:"
	@echo "  make build          - Build for current OS"
	@echo "  make build-mac      - Build macOS binary (Intel)"
	@echo "  make build-windows  - Build Windows binary"
	@echo "  make clean          - Remove all built binaries"

build: build-mac build-windows

build-mac:
	@echo "Building for macOS..."
	GOOS=darwin GOARCH=amd64 go build -o $(BUILD_DIR)/$(BINARY_NAME)-mac main.go folder.go
	@echo "✓ Created $(BUILD_DIR)/$(BINARY_NAME)-mac"

build-windows:
	@echo "Building for Windows..."
	GOOS=windows GOARCH=amd64 go build -o $(BUILD_DIR)/$(BINARY_NAME)-windows.exe main.go folder.go
	@echo "✓ Created $(BUILD_DIR)/$(BINARY_NAME)-windows.exe"

clean:
	@echo "Cleaning up binaries..."
	@rm -rf $(BUILD_DIR)
	@echo "✓ Cleaned"
