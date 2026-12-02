# gojira gates for GNU Make. The ZMakefile declares the same targets in
# zmake syntax; zmake reads it before this file.
# scripts/check-make-parity.sh (make parity) proves that the two files agree.

# make tools-install puts the pinned toolchain from tools.lock in .tools/.
# Every tool path below points there, so a developer box and a CI runner use
# the same binaries. Set a variable on the command line to use another binary.
TOOLS ?= $(shell pwd)/.tools
GO ?= $(TOOLS)/go/bin/go
GOLANGCI_LINT ?= $(TOOLS)/bin/golangci-lint
OKFW ?= $(TOOLS)/bin/okfw
LEXISCOPE ?= $(TOOLS)/bin/lexiscope
SEMSCOPE ?= $(TOOLS)/bin/semscope
ZMAKE ?= $(TOOLS)/bin/zmake
WHAC ?= $(TOOLS)/bin/whac
SHELLCHECK ?= $(TOOLS)/bin/shellcheck
BUN ?= $(TOOLS)/bin/bun
# The Go caches go in .tools/ too, unless the environment sets them, so a CI
# runner caches one folder.
GOMODCACHE ?= $(TOOLS)/cache/mod
GOCACHE ?= $(TOOLS)/cache/build
export GOMODCACHE GOCACHE
export PATH := $(TOOLS)/go/bin:$(TOOLS)/bin:$(PATH)
UAT_KEEP ?= 0
BASE ?=
SKIP_CHANGELOG ?= 0
# VERSION is the release tag that a build puts in the binary: the newest vX.Y.Z
# tag, else the commit. The pattern skips the jiraclient/vX.Y.Z module tags.
VERSION ?= $(shell git describe --tags --match 'v[0-9]*' --always --dirty 2>/dev/null || echo dev)
LDFLAGS := -X github.com/infrashift/gojira/internal/version.Version=$(VERSION)
HELP_FILE := Makefile
export GOTOOLCHAIN := local

.DEFAULT_GOAL := help

.PHONY: help tools tools-install parity shellcheck fmt vet staticcheck lint-go lint-code lint-docs
.PHONY: wiki cue-vet jiraclient-check secrets build test clean verify uat uat-clean uat-fixtures
.PHONY: docs-check docs-demo docs-dev docs-build changelog changelog-entry ci version package

## help: list the targets
help:
	@grep -E '^## ' $(HELP_FILE) | sed -e 's/^## /  /'

## tools: compare the installed tools with tools.lock
tools:
	GO="$(GO)" GOLANGCI_LINT="$(GOLANGCI_LINT)" OKFW="$(OKFW)" LEXISCOPE="$(LEXISCOPE)" SEMSCOPE="$(SEMSCOPE)" ZMAKE="$(ZMAKE)" WHAC="$(WHAC)" SHELLCHECK="$(SHELLCHECK)" scripts/check-tools.sh

## tools-install: install the pinned toolchain from tools.lock into .tools/ (Linux amd64)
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

## vet: run go vet across all Go packages of both modules
vet:
	$(GO) vet ./... ./jiraclient/...

## staticcheck: run staticcheck pinned in go.mod
staticcheck:
	$(GO) tool staticcheck ./... ./jiraclient/...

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

## changelog-entry: require a CHANGELOG.md change against BASE (inputs: BASE, SKIP_CHANGELOG=1)
changelog-entry:
	SKIP_CHANGELOG="$(SKIP_CHANGELOG)" scripts/check-changelog.sh --require-entry "$(BASE)"

## wiki: check the OKF wiki schema and links
wiki:
	$(OKFW) validate --all
	$(OKFW) validate --okf

## jiraclient-check: build a module outside the repository that imports jiraclient
jiraclient-check:
	GO="$(GO)" scripts/check-jiraclient-consumer.sh

## cue-vet: check CUE template schemas
cue-vet:
	GO="$(GO)" scripts/check-cue.sh

## secrets: scan work tree and git history for secrets; write SARIF to bin/reports
secrets:
	mkdir -p bin/reports
	$(WHAC) scan --output sarif=bin/reports/whac.sarif .
	$(WHAC) scan --git --output sarif=bin/reports/whac-git.sarif .

## build: build bin/gojira, and build the jiraclient module with no workspace
build:
	mkdir -p bin
	$(GO) build -trimpath -ldflags '$(LDFLAGS)' -o bin/gojira ./cmd/gojira
	cd jiraclient && GOWORK=off $(GO) build ./...

## test: run Go tests with the race detector
test:
	$(GO) test -race ./... ./jiraclient/...

## clean: remove build artifacts
clean:
	rm -rf bin dist coverage.out

## version: print the version that a build puts in the binary
version:
	@echo $(VERSION)

## package: build the release archives and SHA256SUMS into dist/ (input: VERSION=vX.Y.Z)
package:
	VERSION="$(VERSION)" GO="$(GO)" scripts/package.sh

## verify: run every local quality gate
verify: tools parity shellcheck fmt vet staticcheck lint-go lint-code lint-docs changelog wiki cue-vet secrets test build jiraclient-check docs-check

## ci: the CI workflow: every quality gate, then the docs site build (run tools-install first)
ci: verify docs-build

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

## uat: run live UAT against the Jira site in .uat.env (UAT_KEEP=1 keeps objects)
uat: build
	UAT_KEEP="$(UAT_KEEP)" scripts/uat.sh run

## uat-clean: delete kept UAT Jira objects and local UAT state
uat-clean: build
	scripts/uat.sh clean

## uat-fixtures: create the kept OPS project, boards, and issues for TUI tests
uat-fixtures: build
	scripts/uat.sh fixtures
