SHELL := /bin/bash
.DEFAULT_GOAL := help

VERSION ?= $(shell git describe --tags --exact-match 2>/dev/null || echo dev)
LDFLAGS := -X main.version=$(VERSION)

##@ Setup

help: ## Display this help
	@awk 'BEGIN {FS = ":.*##"; printf "\nUsage:\n  make \033[36m<target>\033[0m\n"} /^[a-zA-Z0-9_-]+:.*?##/ { printf "  \033[36m%-15s\033[0m %s\n", $$1, $$2 } /^##@/ { printf "\n\033[1m%s\033[0m\n", substr($$0, 5) } ' $(MAKEFILE_LIST)

hooks: ## Install git hooks and the commit message template
	@git config core.hooksPath .githooks
	@git config commit.template .gitmessage

##@ Quality

build: ## Build commands into bin/ with the version injected
	@case "$(VERSION)" in \
		dev|v[0-9]*.[0-9]*.[0-9]*) ;; \
		*) echo "invalid VERSION '$(VERSION)': expected dev or vX.Y.Z[-suffix]" >&2; exit 1 ;; \
	esac
	@go build -trimpath -ldflags "$(LDFLAGS)" -o bin/ ./cmd/...

version: ## Print the version that builds would inject
	@echo $(VERSION)

fmt: ## Format code and group imports (gofmt + goimports)
	@golangci-lint fmt ./...

lint: ## Run linters and apply safe fixes
	@golangci-lint run --fix ./...

modernize: ## Apply Go 1.27 modernizers
	@go fix ./...

test: ## Run tests without cache
	@go test ./... -count=1

fix: modernize lint fmt ## Apply every automatic fix, then format

check: ## Verify formatting, lint and tests (pre-commit/CI gate)
	@golangci-lint fmt --diff ./...
	@golangci-lint run ./...
	@go test ./... -count=1
