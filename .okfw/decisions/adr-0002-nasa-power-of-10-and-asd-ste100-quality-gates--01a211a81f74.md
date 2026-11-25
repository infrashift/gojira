---
x-okfw-id: "01a211a8-1f74-74aa-a215-d03243461099"
title: "ADR-0002: NASA Power of 10 and ASD-STE100 quality gates"
type: "ADR"
tags:
  - "adr"
  - "quality"
  - "semscope"
  - "lexiscope"
x-okfw-created: "2026-11-25T01:42:40-06:00"
x-okfw-timestamp: "2026-11-25T04:18:32-06:00"
description: "Enforce NASA Power of 10 with semscope and ASD-STE100 with lexiscope in every build."
status: "stable"
---

# ADR-0002: NASA Power of 10 and ASD-STE100 quality gates


**Status:** Accepted
**Date:** 2026-11-25

## Context

`gojira` interacts with external Jira APIs, renders untrusted terminal strings, and serves AI agents over stdio. Unchecked errors, unbounded loops, and unclear documentation create operational risk.

## Decision

- Run `~/.local/bin/semscope scan --fail-level error .` to check Go packages against NASA Power of 10 rules.
- Run `scripts/lint-docs.sh` to check Markdown files and Go comments against ASD-STE100 rules.
- Run `~/.local/bin/golangci-lint run ./...`, `go vet ./...`, and `go tool staticcheck ./...` on every Go package.
- Run every gate through `make verify` and `zmake verify` before each phase change.

## Consequences

- Functions stay at 60 lines or fewer, loops keep explicit bounds, and `internal/assert` enforces runtime invariants.
- Documentation stays concise, active, and consistent across `README.md`, `.okfw/`, and Go doc comments.
- See [Quality gates and exit criteria](/development-case/quality-gates-and-exit-criteria--01a211a81fbd.md).

## Update (2026-11-25)

The gate tools now live in `.tools/bin/`, not `~/.local/bin/`. `make tools-install` puts the pinned releases there. See [ADR-0014](/decisions/adr-0014-zmake-targets-are-the-ci-contract--01a213eb3fd4.md).
