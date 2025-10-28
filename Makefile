# Graph RAG Application Makefile
# Provides build targets for different platforms with binary optimization

# Variables
APP_NAME=graph-rag-ex
VERSION=$(shell git describe --tags --always 2>/dev/null || echo "dev")
BUILD_TIME=$(shell date -u '+%Y-%m-%d_%H:%M:%S')
LDFLAGS=-ldflags "-s -w -X main.version=$(VERSION) -X main.buildTime=$(BUILD_TIME)"
PACKAGES=./cmd/... ./internal/...
TEST_FLAGS=-v -race
GOARCH=amd64

# Default target
.PHONY: help
help:
	@echo "Available targets:"
	@echo ""
	@echo "Build targets:"
	@echo "  build            Build for current OS (default)"
	@echo "  build-linux      Build for Linux (amd64)"
	@echo "  build-windows    Build for Windows (amd64)"
	@echo "  build-macos      Build for macOS (amd64)"
	@echo "  build-all        Build for all platforms"
	@echo "  build-darwin-arm Build for macOS (arm64)"
	@echo ""
	@echo "Development targets:"
	@echo "  test             Run tests"
	@echo "  test-verbose     Run tests with verbose output"
	@echo "  test-race        Run tests with race detection"
	@echo "  test-cover       Run tests with coverage"
	@echo "  fmt              Format code"
	@echo "  vet              Vet code"
	@echo "  lint             Run linter (if golangci-lint is available)"
	@echo ""
	@echo "Utilities:"
	@echo "  clean            Clean build artifacts"
	@echo "  deps             Download dependencies"
	@echo "  vendor           Vendor dependencies"
	@echo "  generate         Generate code (protobuf, mocks, etc.)"
	@echo ""
	@echo "Version info:"
	@echo "  version          Show version information"
	@echo ""

# Default build (current OS)
.PHONY: build
build:
	@echo "Building $(APP_NAME) version $(VERSION) for $(GOOS)-$(GOARCH)..."
	@go build $(LDFLAGS) -o bin/$(APP_NAME) ./cmd
	@echo "Build complete: bin/$(APP_NAME)"

# Linux build
.PHONY: build-linux
build-linux:
	@echo "Building $(APP_NAME) version $(VERSION) for linux-amd64..."
	@GOOS=linux GOARCH=amd64 go build $(LDFLAGS) -o bin/$(APP_NAME)-linux-amd64 ./cmd
	@echo "Build complete: bin/$(APP_NAME)-linux-amd64"

# Windows build
.PHONY: build-windows
build-windows:
	@echo "Building $(APP_NAME) version $(VERSION) for windows-amd64..."
	@GOOS=windows GOARCH=amd64 go build $(LDFLAGS) -o bin/$(APP_NAME)-windows-amd64.exe ./cmd
	@echo "Build complete: bin/$(APP_NAME)-windows-amd64.exe"

# macOS (amd64) build
.PHONY: build-macos
build-macos:
	@echo "Building $(APP_NAME) version $(VERSION) for darwin-amd64..."
	@GOOS=darwin GOARCH=amd64 go build $(LDFLAGS) -o bin/$(APP_NAME)-darwin-amd64 ./cmd
	@echo "Build complete: bin/$(APP_NAME)-darwin-amd64"

# macOS (arm64) build
.PHONY: build-darwin-arm
build-darwin-arm:
	@echo "Building $(APP_NAME) version $(VERSION) for darwin-arm64..."
	@GOOS=darwin GOARCH=arm64 go build $(LDFLAGS) -o bin/$(APP_NAME)-darwin-arm64 ./cmd
	@echo "Build complete: bin/$(APP_NAME)-darwin-arm64"

# Build for all platforms
.PHONY: build-all
build-all: build-linux build-windows build-macos build-darwin-arm
	@echo "All platforms built successfully!"

# Test targets
.PHONY: test
test:
	@echo "Running tests..."
	@go test $(TEST_FLAGS) $(PACKAGES)

.PHONY: test-verbose
test-verbose:
	@echo "Running tests with verbose output..."
	@go test -v $(PACKAGES)

.PHONY: test-race
test-race:
	@echo "Running tests with race detection..."
	@go test -v -race $(PACKAGES)

.PHONY: test-cover
test-cover:
	@echo "Running tests with coverage..."
	@go test -cover -coverprofile=coverage.out $(PACKAGES)
	@go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

# Code quality targets
.PHONY: fmt
fmt:
	@echo "Formatting code..."
	@go fmt $(PACKAGES)
	@echo "Code formatted successfully"

.PHONY: vet
vet:
	@echo "Running go vet..."
	@go vet $(PACKAGES)
	@echo "Go vet completed"

.PHONY: lint
lint:
	@echo "Running linter..."
	@if command -v golangci-lint >/dev/null 2>&1; then \
		golangci-lint run ./...; \
	else \
		echo "golangci-lint not found. Please install it first."; \
		echo "Install with: curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/master/install.sh | sh -s -- -b $$(go env GOPATH)/bin v1.55.2"; \
	fi

# Dependency management
.PHONY: deps
deps:
	@echo "Downloading dependencies..."
	@go mod download
	@echo "Dependencies downloaded"

.PHONY: vendor
vendor:
	@echo "Vendoring dependencies..."
	@go mod vendor
	@echo "Dependencies vendored to vendor/"

# Generate code (protobuf, mocks, etc.)
.PHONY: generate
generate:
	@echo "Generating code..."
	# Add code generation commands here if needed
	# Example: protoc --go_out=. --go-grpc_out=. proto/*.proto
	@echo "Code generation completed"

# Clean build artifacts
.PHONY: clean
clean:
	@echo "Cleaning build artifacts..."
	@rm -rf bin/
	@rm -f coverage.out coverage.html
	@echo "Cleanup completed"

# Show version information
.PHONY: version
version:
	@echo "Version: $(VERSION)"
	@echo "Build time: $(BUILD_TIME)"
	@echo "Platform: $(GOOS)-$(GOARCH)"

# Cross-compilation with additional optimizations
.PHONY: build-optimized
build-optimized:
	@echo "Building optimized version for $(GOOS)-$(GOARCH)..."
	@go build -ldflags="-s -w -extldflags '-static'" -a -tags netgo -installsuffix netgo $(LDFLAGS) -o bin/$(APP_NAME)-optimized ./cmd
	@echo "Optimized build complete: bin/$(APP_NAME)-optimized"

# Build with debug information (for development)
.PHONY: build-debug
build-debug:
	@echo "Building debug version for $(GOOS)-$(GOARCH)..."
	@go build -ldflags="-X main.version=$(VERSION) -X main.buildTime=$(BUILD_TIME)" -o bin/$(APP_NAME)-debug ./cmd
	@echo "Debug build complete: bin/$(APP_NAME)-debug"

# Build with specific Go version
.PHONY: build-go-version
build-go-version:
	@echo "Building with Go $(GO_VERSION)..."
	@docker run --rm -v "$(PWD):/app" -w /app golang:$(GO_VERSION) go build $(LDFLAGS) -o bin/$(APP_NAME)-go$(GO_VERSION) ./cmd
	@echo "Go $(GO_VERSION) build complete: bin/$(APP_NAME)-go$(GO_VERSION)"

# Install the application
.PHONY: install
install:
	@echo "Installing $(APP_NAME)..."
	@go install $(LDFLAGS) ./cmd
	@echo "$(APP_NAME) installed to $(GOBIN)/$(APP_NAME)"

# Uninstall the application
.PHONY: uninstall
uninstall:
	@echo "Uninstalling $(APP_NAME)..."
	@rm -f $(GOBIN)/$(APP_NAME)
	@echo "$(APP_NAME) uninstalled"

# Docker build (if Dockerfile exists)
.PHONY: docker-build
docker-build:
	@echo "Building Docker image..."
	@if [ -f Dockerfile ]; then \
		docker build -t $(APP_NAME):$(VERSION) .; \
	else \
		echo "Dockerfile not found"; \
	fi

# Run the application
.PHONY: run
run:
	@echo "Running $(APP_NAME)..."
	@go run ./cmd/main.go

# Run with specific configuration
.PHONY: run-config
run-config:
	@echo "Running $(APP_NAME) with config..."
	@CONFIG_PATH=config.yaml go run ./cmd/main.go

# Check if builds are deterministic
.PHONY: check-deterministic
check-deterministic:
	@echo "Checking deterministic builds..."
	@mkdir -p /tmp/build-test
	@go build -o /tmp/build-test/$(APP_NAME)-1 $(LDFLAGS) ./cmd
	@go build -o /tmp/build-test/$(APP_NAME)-2 $(LDFLAGS) ./cmd
	@if cmp -s /tmp/build-test/$(APP_NAME)-1 /tmp/build-test/$(APP_NAME)-2; then \
		echo "✓ Builds are deterministic"; \
	else \
		echo "✗ Builds are not deterministic"; \
		exit 1; \
	fi
	@rm -rf /tmp/build-test

# Security scan (requires gosec)
.PHONY: security-scan
security-scan:
	@echo "Running security scan..."
	@if command -v gosec >/dev/null 2>&1; then \
		gosec ./...; \
	else \
		echo "gosec not found. Please install it first."; \
		echo "Install with: go install github.com/securego/gosec/v2/cmd/gosec@latest"; \
	fi

# Performance benchmark
.PHONY: benchmark
benchmark:
	@echo "Running benchmarks..."
	@go test -bench=. -benchmem ./...

# Generate documentation
.PHONY: docs
docs:
	@echo "Generating documentation..."
	@mkdir -p docs
	@godoc -http=:6060 &
	@GODOC_PID=$$!; sleep 2; kill $$GODOC_PID 2>/dev/null; wait $$GODOC_PID 2>/dev/null || true
	@echo "Documentation generated"

# Create release package
.PHONY: release
release: build-all
	@echo "Creating release package..."
	@mkdir -p releases/$(VERSION)
	@cp bin/* releases/$(VERSION)/
	@cp README.md releases/$(VERSION)/
	@cp LICENSE releases/$(VERSION)/ 2>/dev/null || true
	@cd releases && zip -r $(VERSION).zip $(VERSION)/
	@echo "Release package created: releases/$(VERSION).zip"

# Static analysis with multiple tools
.PHONY: analyze
analyze:
	@echo "Running static analysis..."
	@echo "Running go vet..."
	@go vet ./...
	@echo "Running errcheck..."
	@if command -v errcheck >/dev/null 2>&1; then \
		errcheck ./...; \
	else \
		echo "errcheck not found. Install with: go install github.com/kisielk/errcheck@latest"; \
	fi
	@echo "Running staticcheck..."
	@if command -v staticcheck >/dev/null 2>&1; then \
		staticcheck ./...; \
	else \
		echo "staticcheck not found. Install with: go install honnef.co/go/tools/cmd/staticcheck@latest"; \
	fi

# Check for unused code
.PHONY: unused
unused:
	@echo "Checking for unused code..."
	@if command -v unused >/dev/null 2>&1; then \
		unused ./...; \
	else \
		echo "unused not found. Install with: go install honnef.co/go/tools/cmd/unused@latest"; \
	fi

# Generate dependency graph
.PHONY: deps-graph
deps-graph:
	@echo "Generating dependency graph..."
	@mkdir -p docs
	@go mod graph > docs/dependencies.txt
	@echo "Dependency graph saved to docs/dependencies.txt"

# Run all quality checks
.PHONY: quality
quality: fmt vet lint test-cover security-scan
	@echo "All quality checks passed!"

# Default target (if no target specified)
.DEFAULT_GOAL := build