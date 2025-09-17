# JustiFi Go SDK Makefile

.PHONY: test unit integration lint fmt vet build clean

# Run all tests
test:
	go test -tags='unit integration' -race -v ./...

# Run only unit tests (fast)
unit:
	go test -tags='unit' -race -v ./...

# Run only integration tests (requires test credentials)
integration:
	@echo "Loading test environment..."
	@if [ -f .env.test ]; then \
		export $$(cat .env.test | grep -v '^#' | xargs) && \
		go test -tags='integration' -race -v ./...; \
	else \
		echo "Error: .env.test file not found. Please create it with test credentials."; \
		exit 1; \
	fi

# Code formatting
fmt:
	go fmt ./...

# Static analysis
vet:
	go vet ./...

# Linting (requires golangci-lint)
lint:
	golangci-lint run

# Build the SDK
build:
	go build ./...

# Clean build artifacts
clean:
	go clean ./...
	go clean -testcache

# Install development dependencies
deps:
	go mod download
	go mod verify

# Check for missing build tags in test files
check-build-tags:
	@find . -name "*_test.go" -not -path "./vendor/*" | xargs grep -L "+build" | tee /dev/stderr | \
		if read line; then echo "Missing build tags in test files" && exit 1; else exit 0; fi

# Full CI pipeline
ci: fmt vet check-build-tags unit build

# Help
help:
	@echo "Available targets:"
	@echo "  test        - Run all tests (unit + integration)"
	@echo "  unit        - Run unit tests only"
	@echo "  integration - Run integration tests only"
	@echo "  fmt         - Format code"
	@echo "  vet         - Run go vet"
	@echo "  lint        - Run golangci-lint"
	@echo "  build       - Build the SDK"
	@echo "  clean       - Clean build artifacts"
	@echo "  deps        - Install dependencies"
	@echo "  ci          - Run CI pipeline"