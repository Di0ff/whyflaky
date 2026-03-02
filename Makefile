.PHONY: help build install test lint clean run-example build-all quick-test fmt deps

VERSION ?= v0.1.0-beta
BUILD_DATE := $(shell date -u +"%Y-%m-%dT%H:%M:%SZ")
GIT_COMMIT := $(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")

LDFLAGS := -X main.version=$(VERSION) \
           -X main.buildDate=$(BUILD_DATE) \
           -X main.gitCommit=$(GIT_COMMIT)

help:
	@echo "WhyFlaky - AI-Powered Flaky Test Diagnostics"
	@echo ""
	@echo "Usage: make [target]"
	@echo ""
	@echo "Targets:"
	@echo "  build         Build whyflaky binary"
	@echo "  install       Install to /usr/local/bin"
	@echo "  test          Run all tests"
	@echo "  lint          Run linters (golangci-lint)"
	@echo "  fmt           Format code"
	@echo "  clean         Clean build artifacts"
	@echo "  run-jest      Run on Jest example"
	@echo "  run-pytest    Run on Pytest example"
	@echo "  run-html      Generate HTML report"
	@echo "  build-all     Build for all platforms"
	@echo ""

build:
	@echo "Building whyflaky $(VERSION)..."
	@go build -ldflags "$(LDFLAGS)" -o whyflaky ./cmd/agent

install: build
	@sudo mv whyflaky /usr/local/bin/
	@echo "Installed to /usr/local/bin/whyflaky"

test:
	@go test -v -race -coverprofile=coverage.txt ./internal/... ./pkg/... ./test/...
	@go tool cover -func=coverage.txt | tail -1

lint:
	@golangci-lint run --timeout=5m

fmt:
	@gofmt -w -s .
	@goimports -w .

clean:
	@rm -f whyflaky coverage.txt
	@rm -rf dist/ whyflaky-reports/

run-jest: build
	@./whyflaky diagnose examples/jest-example/login.test.js

run-pytest: build
	@./whyflaky diagnose examples/pytest-example/test_login.py --framework pytest

run-html: build
	@./whyflaky diagnose examples/jest-example/login.test.js --output html --save
	@echo "HTML report: whyflaky-reports/report.html"

build-all:
	@mkdir -p dist
	@GOOS=linux GOARCH=amd64 go build -ldflags "$(LDFLAGS)" -o dist/whyflaky-linux-amd64 ./cmd/agent
	@GOOS=linux GOARCH=arm64 go build -ldflags "$(LDFLAGS)" -o dist/whyflaky-linux-arm64 ./cmd/agent
	@GOOS=darwin GOARCH=amd64 go build -ldflags "$(LDFLAGS)" -o dist/whyflaky-darwin-amd64 ./cmd/agent
	@GOOS=darwin GOARCH=arm64 go build -ldflags "$(LDFLAGS)" -o dist/whyflaky-darwin-arm64 ./cmd/agent
	@GOOS=windows GOARCH=amd64 go build -ldflags "$(LDFLAGS)" -o dist/whyflaky-windows-amd64.exe ./cmd/agent
	@echo "Built: dist/"

quick-test:
	@go vet ./...

deps:
	@go mod verify
	@go mod tidy
