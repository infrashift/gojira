---
x-okfw-id: "01a211a8-1fa5-7407-aa98-6910aceed7e4"
title: "Tools and environment"
type: "DevelopmentCase"
tags:
  - "development-case"
  - "tools"
  - "environment"
x-okfw-created: "2026-11-25T01:42:40-06:00"
x-okfw-timestamp: "2026-11-25T04:18:32-06:00"
description: "Lists required Development tools, pinned versions in tools.lock, and run rules."
status: "stable"
---

# Tools and environment


`mcp-jira` pins its build and check toolchain in `tools.lock` and `go.mod`. `scripts/check-tools.sh` compares local binaries against those pins on every `verify` run.

## Mandatory tools

| Tool | Location | Pin | Purpose |
| :--- | :--- | :--- | :--- |
| `go` | `~/.quvr/go/1.26.11/bin/go` | `go1.26.11` | Build, test with `-race`, `gofmt`, `go vet` |
| `staticcheck` | `go tool staticcheck` | `v0.8.2` | Go static analysis via `go.mod` tool directive |
| `golangci-lint` | `~/.local/bin/golangci-lint` | `2.15.0` | Multi-linter Go suite via `.golangci.yml` |
| `semscope` | `~/.local/bin/semscope` | `74e703e` | NASA Power of 10 verification on Go code |
| `lexiscope` | `~/.local/bin/lexiscope` | `c8963c9` | ASD-STE100 verification on Markdown and comments |
| `okfw` | `~/.local/bin/okfw` | `v2026.11.5` | OKF wiki management, validation, and MCP server |
| `zmake` | `~/.local/bin/zmake` | `9d2f91b` | Primary task runner reading `ZMakefile` |
| `make` | `/usr/bin/make` | system | GNU Make runner reading `Makefile` |
| `shellcheck` | `~/.local/bin/shellcheck` | `v0.11.0` | Static analysis of `scripts/*.sh` |
| `whac` (`whac-a-leak`) | `~/.local/bin/whac` | `7a5673d` | Standard secrets scanner for work tree and Git history |

## Environment rules

- Set `GOTOOLCHAIN=local` so builds never download an unpinned compiler silently.
- Keep `Makefile` and `ZMakefile` synonymous. See [ADR-0004](/decisions/adr-0004-gnu-make-and-zmake-parity--01a211a81f81.md).
- Keep `GOMODCACHE` and `GOCACHE` on external storage when root disk space stays tight.
