# Garage COSI Driver Makefile

# Variables
BINARY_NAME := garage-cosi-driver
IMAGE_REGISTRY ?= ghcr.io/insignia96
IMAGE_NAME := $(IMAGE_REGISTRY)/$(BINARY_NAME)
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")

# Go parameters
GOCMD := go
GOBUILD := $(GOCMD) build
GOTEST := $(GOCMD) test
GOMOD := $(GOCMD) mod
GOFMT := gofmt
GOVET := $(GOCMD) vet

# Build output directory
BIN_DIR := bin

.PHONY: all build test clean container push lint fmt vet mod-tidy help deploy undeploy

# Default target
all: test build

## Build targets

# Build the binary
build:
	@echo "Building $(BINARY_NAME)..."
	@mkdir -p $(BIN_DIR)
	CGO_ENABLED=0 $(GOBUILD) -ldflags="-w -s -X main.version=$(VERSION)" \
		-o $(BIN_DIR)/$(BINARY_NAME) ./cmd/garage-cosi-driver

# Build for multiple platforms
build-all: build-linux-amd64 build-linux-arm64

build-linux-amd64:
	@echo "Building for linux/amd64..."
	@mkdir -p $(BIN_DIR)
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 $(GOBUILD) -ldflags="-w -s -X main.version=$(VERSION)" \
		-o $(BIN_DIR)/$(BINARY_NAME)-linux-amd64 ./cmd/garage-cosi-driver

build-linux-arm64:
	@echo "Building for linux/arm64..."
	@mkdir -p $(BIN_DIR)
	CGO_ENABLED=0 GOOS=linux GOARCH=arm64 $(GOBUILD) -ldflags="-w -s -X main.version=$(VERSION)" \
		-o $(BIN_DIR)/$(BINARY_NAME)-linux-arm64 ./cmd/garage-cosi-driver

## Test targets

# Run tests
test:
	@echo "Running tests..."
	$(GOTEST) -v -race -cover ./...

# Run tests with coverage report
test-coverage:
	@echo "Running tests with coverage..."
	$(GOTEST) -v -race -coverprofile=coverage.out ./...
	$(GOCMD) tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report: coverage.html"

## Container targets

# Build container image
container:
	@echo "Building container image $(IMAGE_NAME):$(VERSION)..."
	docker build --build-arg VERSION=$(VERSION) -t $(IMAGE_NAME):$(VERSION) -t $(IMAGE_NAME):latest .

# Push container image
push: container
	@echo "Pushing container image..."
	docker push $(IMAGE_NAME):$(VERSION)
	docker push $(IMAGE_NAME):latest

## Code quality targets

# Run linter (requires golangci-lint)
lint:
	@echo "Running linter..."
	@which golangci-lint > /dev/null || (echo "golangci-lint not found, please install it" && exit 1)
	golangci-lint run ./...

# Format code
fmt:
	@echo "Formatting code..."
	$(GOFMT) -s -w .

# Run go vet
vet:
	@echo "Running go vet..."
	$(GOVET) ./...

## Dependency targets

# Tidy go modules
mod-tidy:
	@echo "Tidying go modules..."
	$(GOMOD) tidy

# Download dependencies
mod-download:
	@echo "Downloading dependencies..."
	$(GOMOD) download

## Deployment targets

# Deploy to Kubernetes (requires kubectl and kustomize)
deploy:
	@echo "Deploying to Kubernetes..."
	kubectl apply -k deploy/

# Remove from Kubernetes
undeploy:
	@echo "Removing from Kubernetes..."
	kubectl delete -k deploy/ --ignore-not-found

## Cleanup

# Clean build artifacts
clean:
	@echo "Cleaning..."
	rm -rf $(BIN_DIR)
	rm -f coverage.out coverage.html

## Help

# Show help
help:
	@echo "Garage COSI Driver Makefile"
	@echo ""
	@echo "Usage: make [target]"
	@echo ""
	@echo "Build targets:"
	@echo "  build           Build the binary"
	@echo "  build-all       Build for linux/amd64 and linux/arm64"
	@echo ""
	@echo "Test targets:"
	@echo "  test            Run tests"
	@echo "  test-coverage   Run tests with coverage report"
	@echo ""
	@echo "Container targets:"
	@echo "  container       Build container image"
	@echo "  push            Build and push container image"
	@echo ""
	@echo "Code quality targets:"
	@echo "  lint            Run golangci-lint"
	@echo "  fmt             Format code"
	@echo "  vet             Run go vet"
	@echo ""
	@echo "Dependency targets:"
	@echo "  mod-tidy        Tidy go modules"
	@echo "  mod-download    Download dependencies"
	@echo ""
	@echo "Deployment targets:"
	@echo "  deploy          Deploy to Kubernetes"
	@echo "  undeploy        Remove from Kubernetes"
	@echo ""
	@echo "Other targets:"
	@echo "  clean           Clean build artifacts"
	@echo "  help            Show this help"
