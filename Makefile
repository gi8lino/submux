.DEFAULT_GOAL := help

## Tool Versions

# renovate: datasource=github-releases depName=golangci/golangci-lint
GOLANGCI_LINT_VERSION ?= v2.15.0

# renovate: datasource=github-releases depName=gi8lino/dev-tools
DEV_TOOLS_VERSION ?= v0.9.0

## Shared Development Tools

include bin/dev-tools.mk

GOLANGCI_LINT := bin/golangci-lint

## Build Configuration

BINARY ?= build/submux
COMMAND ?= ./cmd/submux
BUILD_VERSION ?= dev
LDFLAGS ?= -s -w -X main.Version=$(BUILD_VERSION)
RUN_ARGS ?=
GOOS ?= $(shell go env GOOS)
GOARCH ?= $(shell go env GOARCH)

.PHONY: help
help: ## Show available targets.
	@grep -hE '^[a-z-]+:.*## ' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*## "}; {printf "%-15s %s\n", $$1, $$2}'

.PHONY: build
build: ## Build the submux binary.
	@mkdir -p "$(dir $(BINARY))"
	CGO_ENABLED=0 GOOS=$(GOOS) GOARCH=$(GOARCH) go build -trimpath -ldflags="$(LDFLAGS)" -o "$(BINARY)" "$(COMMAND)"

.PHONY: run
run: ## Run submux locally.
	go run "$(COMMAND)" $(RUN_ARGS)

.PHONY: clean
clean: ## Remove built binaries and coverage reports.
	rm -rf build
	rm -f coverage.out coverage.html

.PHONY: test
test: ## Run Go tests.
	go test -count=1 -timeout=3m ./...

.PHONY: test-race
test-race: ## Run Go tests with the race detector.
	go test -race -count=1 -timeout=3m ./...

.PHONY: cover
cover: ## Generate and view Go test coverage.
	go test -coverprofile=coverage.out -covermode=set -count=1 -timeout=3m ./...
	go tool cover -html=coverage.out

.PHONY: fmt
fmt: ## Format Go source code.
	go fmt ./...

.PHONY: check-format
check-format: ## Verify Go source formatting.
	@set -e; unformatted="$$(gofmt -l cmd internal)"; \
	if [ -n "$$unformatted" ]; then printf 'Go files need formatting:\n%s\n' "$$unformatted"; exit 1; fi

.PHONY: vet
vet: ## Run Go static analysis.
	go vet ./...

.PHONY: lint
lint: golangci-lint ## Run golangci-lint.
	$(call run-tool,$(GOLANGCI_LINT),run)

.PHONY: lint-fix
lint-fix: golangci-lint ## Run golangci-lint and apply fixes.
	$(call run-tool,$(GOLANGCI_LINT),run --fix)

.PHONY: modernize
modernize: ## Show Go modernization opportunities.
	go fix -diff ./...

.PHONY: modernize-fix
modernize-fix: ## Apply Go modernization fixes.
	go fix ./...

.PHONY: verify
verify: check-format vet test-race lint ## Run all local checks.

.PHONY: tidy
tidy: ## Resolve module dependencies.
	go mod tidy

.PHONY: dev-tools
dev-tools: $(GO_INSTALL_TOOL) ## Download shared development tools.

.PHONY: golangci-lint
golangci-lint: $(GO_INSTALL_TOOL) ## Install the pinned golangci-lint version.
	@$(GO_INSTALL_TOOL) --target "$(GOLANGCI_LINT)" --package github.com/golangci/golangci-lint/v2/cmd/golangci-lint --tool-version "$(GOLANGCI_LINT_VERSION)"

.PHONY: smoke
smoke: build ## Run integration tests with MKVToolNix.
	bash scripts/smoke.sh "$(BINARY)"
