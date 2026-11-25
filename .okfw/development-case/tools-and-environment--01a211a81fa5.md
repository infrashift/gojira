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


`gojira` pins its build and check toolchain in `tools.lock` and `go.mod`. `make tools-install` puts each pinned release in `.tools/` and checks its SHA-256. The task files point every tool path at `.tools/`, so a developer box and the CI runner use the same binaries. `scripts/check-tools.sh` compares the installed tools with the pins on every `verify` run. See [ADR-0014](/decisions/adr-0014-zmake-targets-are-the-ci-contract--01a213eb3fd4.md).

## Mandatory tools

| Tool | Location | Pin | Purpose |
| :--- | :--- | :--- | :--- |
| `go` | `.tools/go/bin/go` | `go1.26.11` | Build, test with `-race`, `gofmt`, `go vet` |
| `staticcheck` | `go tool staticcheck` | `v0.8.2` | Go static analysis via `go.mod` tool directive |
| `golangci-lint` | `.tools/bin/golangci-lint` | `2.15.0` | Multi-linter Go suite via `.golangci.yml` |
| `semscope` | `.tools/bin/semscope` | `v0.1.0` (`ea8cccc`) | NASA Power of 10 verification on Go code |
| `lexiscope` | `.tools/bin/lexiscope` | `v0.1.0` (`86bae22`) | ASD-STE100 verification on Markdown and comments |
| `okfw` | `.tools/bin/okfw` | `v2026.11.6` | OKF wiki management, validation, and MCP server |
| `zmake` | `.tools/bin/zmake` | `v0.2.0` (`d81e719`) | Primary task runner reading `ZMakefile` |
| `make` | `/usr/bin/make` | system | GNU Make runner reading `Makefile`; the fallback of `scripts/run.sh` |
| `bun` | `.tools/bin/bun` | `1.3.9` | Install and build the docs site in `docs/` |
| `cue` | `go tool cue` | `v0.17.1` | `cue vet` on the template schemas, pinned in `go.mod` |
| `shellcheck` | `.tools/bin/shellcheck` | `v0.11.0` | Static analysis of `scripts/*.sh` |
| `whac` (`whac-a-leak`) | `.tools/bin/whac` | `v0.2.0` (`f327201`) | Standard secrets scanner for work tree and Git history |

## Environment rules

- Set `GOTOOLCHAIN=local` so builds never download an unpinned compiler silently.
- Keep `Makefile` and `ZMakefile` synonymous. See [ADR-0004](/decisions/adr-0004-gnu-make-and-zmake-parity--01a211a81f81.md).
- The task files put `GOMODCACHE` and `GOCACHE` in `.tools/cache/` unless the environment sets them. Set both on external storage when root disk space stays tight.
- Run `scripts/run.sh TARGET` for the same entry point that CI uses. It runs zmake, and GNU Make when zmake cannot run.
