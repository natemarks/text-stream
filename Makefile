.DEFAULT_GOAL := help

.PHONY: help static check-tools install-tools fmt imports vet lint deadcode vuln cyclo git-clean build

CYCLO_MAX ?= 15
BIN_DIR ?= bin
GOBIN ?= $(shell go env GOBIN)
ifeq ($(GOBIN),)
GO_BIN := $(shell go env GOPATH)/bin
else
GO_BIN := $(GOBIN)
endif

DEADCODE_PKG ?= golang.org/x/tools/cmd/deadcode@latest
GOVULNCHECK_PKG ?= golang.org/x/vuln/cmd/govulncheck@latest
GOLANGCI_LINT_PKG ?= github.com/golangci/golangci-lint/cmd/golangci-lint@latest
GOIMPORTS_PKG ?= golang.org/x/tools/cmd/goimports@latest
GOCYCLO_PKG ?= github.com/fzipp/gocyclo/cmd/gocyclo@latest

help: ## Show available Make targets.
	@fgrep -h "##" $(MAKEFILE_LIST) | fgrep -v fgrep | sed -e 's/\\$$//' | sed -e 's/##//'

static: ## Run all static checks for Go code.
	@if ! find . -type f -name '*.go' -not -path './vendor/*' -print -quit | grep -q .; then \
		echo "No Go files found. Static checks skipped."; \
	elif [ ! -f go.mod ]; then \
		echo "go.mod not found. Initialize a Go module before running static checks."; \
		exit 1; \
	else \
		$(MAKE) check-tools && \
		$(MAKE) install-tools && \
		$(MAKE) fmt && \
		$(MAKE) imports && \
		$(MAKE) vet && \
		$(MAKE) lint && \
		$(MAKE) deadcode && \
		$(MAKE) vuln && \
		$(MAKE) cyclo; \
	fi

check-tools: ## Verify Go toolchain is installed.
	@command -v go >/dev/null 2>&1 || { echo "Missing required tool: go"; exit 1; }

install-tools: ## Install required static-analysis tools with go install.
	@echo "Installing static tools into $(GO_BIN)..."
	@go install $(DEADCODE_PKG)
	@go install $(GOVULNCHECK_PKG)
	@go install $(GOLANGCI_LINT_PKG)
	@go install $(GOIMPORTS_PKG)
	@go install $(GOCYCLO_PKG)

fmt: ## Run go fmt.
	@echo "Running go fmt..."
	@go fmt ./...

imports: ## Check import formatting with goimports.
	@echo "Checking goimports formatting..."
	@UNFORMATTED="$$(find . -type f -name '*.go' -not -path './vendor/*' -print0 | xargs -0 $(GO_BIN)/goimports -l)"; \
	if [ -n "$$UNFORMATTED" ]; then \
		echo "goimports formatting required for:"; \
		echo "$$UNFORMATTED"; \
		exit 1; \
	fi

vet: ## Run go vet.
	@echo "Running go vet..."
	@go vet ./...

lint: ## Run golangci-lint.
	@echo "Running golangci-lint..."
	@$(GO_BIN)/golangci-lint run ./...

deadcode: ## Detect unused code paths.
	@echo "Running deadcode analysis..."
	@$(GO_BIN)/deadcode ./...

vuln: ## Run vulnerability checks.
	@echo "Running govulncheck..."
	@$(GO_BIN)/govulncheck ./...

cyclo: ## Check cyclomatic complexity threshold.
	@echo "Running cyclomatic complexity check (max $(CYCLO_MAX))..."
	@$(GO_BIN)/gocyclo -over $(CYCLO_MAX) .

git-clean: ## Fail if git working tree is not clean.
	@command -v git >/dev/null 2>&1 || { echo "Missing required tool: git"; exit 1; }
	@git rev-parse --is-inside-work-tree >/dev/null 2>&1 || { echo "Not a git repository."; exit 1; }
	@if [ -n "$$(git status --porcelain)" ]; then \
		echo "Git working tree is not clean. Commit or stash changes before build."; \
		git status --short; \
		exit 1; \
	fi

build: git-clean static ## Build application binaries from clean tree.
	@mkdir -p $(BIN_DIR)
	@go build -o $(BIN_DIR)/agent ./cmd/agent
	@go build -o $(BIN_DIR)/local-engine ./cmd/local-engine
	@echo "Built binaries in $(BIN_DIR)/"
