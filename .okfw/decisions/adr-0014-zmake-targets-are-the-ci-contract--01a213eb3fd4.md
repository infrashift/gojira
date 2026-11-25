---
x-okfw-id: "01a213eb-3fd4-7ebc-b956-129d6e4be93c"
title: "ADR-0014: zmake targets are the CI contract"
type: "ADR"
tags:
  - "adr"
  - "ci"
  - "zmake"
  - "build"
x-okfw-created: "2026-11-25T12:15:14-06:00"
x-okfw-timestamp: "2026-11-25T12:15:14-06:00"
description: "CI calls ZMakefile targets through scripts/run.sh. The forge only orchestrates, and a developer box runs the same workflow."
generated:
  by: "claude-code/opus-5-5"
  at: "2026-11-25T12:15:14-06:00"
---

# ADR-0014: zmake targets are the CI contract

# ADR-0014: zmake targets are the CI contract

**Status:** Accepted (2026-11-25)

## Context

The first CI workflow knew the tools. It installed Go with a GitHub action, passed `GO=` to Make, and built the docs site with an Astro action. A developer box ran other steps to get the same result. A change to the tools needed a change to the workflow, and a move to another forge needed a new pipeline.

## Decision

1. The `ZMakefile` holds the golden workflow. The `ci` target runs `verify` and then `docs-build`. The `Makefile` keeps the same targets, and the `parity` gate proves it ([ADR-0004](/decisions/adr-0004-gnu-make-and-zmake-parity--01a211a81f81.md)).
2. `make tools-install` puts the pinned toolchain from `tools.lock` in `.tools/`: zmake, Go, bun, golangci-lint, shellcheck, okfw, semscope, lexiscope, and whac. Each download must match its SHA-256 in `tools.lock`. The task files point every tool path and the Go caches at `.tools/`, and put `.tools` first on the `PATH`.
3. `scripts/run.sh TARGET [NAME=VALUE]` is the one entry point for a CI runner. It runs zmake, and installs zmake first when it is not there. GNU Make runs the targets only when zmake cannot run. A target that fails with zmake does not run again with GNU Make.
4. Targets take explicit inputs, such as `changelog-entry BASE=origin/main SKIP_CHANGELOG=1`. No target reads a forge variable such as `GITHUB_BASE_REF`.
5. Targets write their outputs to fixed paths: `bin/reports/` for SARIF and `docs/dist/` for the site.
6. The forge workflow is a thin adapter. It checks out the code, caches `.tools/`, calls `scripts/run.sh`, maps forge data to target inputs, and publishes the outputs. It names no build tool.

## Consequences

- When `scripts/run.sh ci` passes on a developer box, it passes on the CI runner. Both use the same binaries.
- A move to another forge needs a new copy of the adapter only. `TOOLS_GITHUB_URL` and `TOOLS_GO_URL` let a mirror serve the release files.
- `install-tools.sh` supports Linux amd64 only. semscope and lexiscope have no macOS release, so a macOS box installs the tools by hand.
- zmake v0.2.0 does not set `CURDIR`. The task files use `$(shell pwd)` instead.
- The first install downloads about 250 MB. CI caches `.tools/` with a key from `tools.lock`, `go.sum`, and `docs/bun.lock`.

See [Tools and environment](/development-case/tools-and-environment--01a211a81fa5.md) and [Quality gates and exit criteria](/development-case/quality-gates-and-exit-criteria--01a211a81fbd.md).
