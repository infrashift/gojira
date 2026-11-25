# gojira gates for GNU Make. The ZMakefile declares the same targets in
# zmake syntax; zmake reads it before this file.
# scripts/check-make-parity.sh (make parity) proves that the two files agree.

GO ?= $(HOME)/.quvr/go/1.26.11/bin/go
GOLANGCI_LINT ?= $(HOME)/.local/bin/golangci-lint
OKFW ?= $(HOME)/.local/bin/okfw
LEXISCOPE ?= $(HOME)/.local/bin/lexiscope
SEMSCOPE ?= $(HOME)/.local/bin/semscope
ZMAKE ?= $(HOME)/.local/bin/zmake
WHAC ?= $(HOME)/.local/bin/whac
SHELLCHECK ?= $(HOME)/.local/bin/shellcheck
BUN ?= $(HOME)/.bun/bin/bun
UAT_KEEP ?= 0
HELP_FILE := Makefile
export GOTOOLCHAIN := local

.DEFAULT_GOAL := help

.PHONY: help tools tools-install parity shellcheck fmt vet staticcheck lint-go lint-code lint-docs
.PHONY: wiki cue-vet secrets build test clean verify uat uat-clean uat-fixtures
.PHONY: docs-check docs-demo docs-dev docs-build changelog

## help: list the targets
help:
	@grep -E '^## ' $(HELP_FILE) | sed -e 's/^## /  /'

## tools: compare the installed tools with tools.lock
tools:
	GO="$(GO)" GOLANGCI_LINT="$(GOLANGCI_LINT)" OKFW="$(OKFW)" LEXISCOPE="$(LEXISCOPE)" SEMSCOPE="$(SEMSCOPE)" ZMAKE="$(ZMAKE)" WHAC="$(WHAC)" SHELLCHECK="$(SHELLCHECK)" scripts/check-tools.sh

## tools-install: install the tool versions from tools.lock into ~/.local/bin (Linux amd64)
tools-install:
	scripts/install-tools.sh

## parity: prove that the Makefile and the ZMakefile agree
parity:
	ZMAKE_CMD="$(ZMAKE)" scripts/check-make-parity.sh

## shellcheck: lint the shell scripts
shellcheck:
	$(SHELLCHECK) scripts/*.sh

## fmt: fail if gofmt would change a Go file
fmt:
	GO="$(GO)" scripts/check-gofmt.sh

## vet: run go vet across all Go packages
vet:
	$(GO) vet ./...

## staticcheck: run staticcheck pinned in go.mod
staticcheck:
	$(GO) tool staticcheck ./...

## lint-go: run golangci-lint across all Go packages
lint-go:
	GO="$(GO)" GOLANGCI_LINT="$(GOLANGCI_LINT)" scripts/lint-go.sh

## lint-code: check Go code against NASA Power of 10 with semscope
lint-code:
	$(SEMSCOPE) scan --fail-level error .

## lint-docs: check Markdown and Go comments against ASD-STE100; write SARIF to bin/reports
lint-docs:
	LEXISCOPE="$(LEXISCOPE)" scripts/lint-docs.sh

## changelog: check CHANGELOG.md against Keep a Changelog 1.1.0
changelog:
	scripts/check-changelog.sh

## wiki: check the OKF wiki schema and links
wiki:
	$(OKFW) validate --all
	$(OKFW) validate --okf

## cue-vet: check CUE template schemas
cue-vet:
	GO="$(GO)" scripts/check-cue.sh

## secrets: scan work tree and git history for secrets; write SARIF to bin/reports
secrets:
	mkdir -p bin/reports
	$(WHAC) scan --output sarif=bin/reports/whac.sarif .
	$(WHAC) scan --git --output sarif=bin/reports/whac-git.sarif .

## build: build bin/gojira
build:
	mkdir -p bin
	$(GO) build -trimpath -o bin/gojira ./cmd/gojira

## test: run Go tests with the race detector
test:
	$(GO) test -race ./...

## clean: remove build artifacts
clean:
	rm -rf bin coverage.out

## verify: run every local quality gate
verify: tools parity shellcheck fmt vet staticcheck lint-go lint-code lint-docs changelog wiki cue-vet secrets test build docs-check

## docs-check: prove that the CLI reference page of the docs site agrees with the binary
docs-check: build
	scripts/docs-cli.sh --check

## docs-demo: write the TUI demo screens and the CLI reference page of the docs site
docs-demo: build
	UPDATE_GOLDEN=1 $(GO) test ./internal/tui -run TestDocsDemoScreens
	scripts/docs-cli.sh

## docs-dev: run the Astro Starlight docs site locally (bun)
docs-dev:
	cd docs && $(BUN) install && $(BUN) --bun run dev

## docs-build: build the docs site into docs/dist (what the docs workflow runs)
docs-build:
	cd docs && $(BUN) install --frozen-lockfile && $(BUN) --bun run build

## uat: run live UAT against the infrashift Jira space (UAT_KEEP=1 keeps objects)
uat: build
	UAT_KEEP="$(UAT_KEEP)" scripts/uat.sh run

## uat-clean: delete kept UAT Jira objects and local UAT state
uat-clean: build
	scripts/uat.sh clean

## uat-fixtures: create the kept OPS project, boards, and issues for TUI tests
uat-fixtures: build
	scripts/uat.sh fixtures
