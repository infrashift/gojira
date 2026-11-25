---
x-okfw-id: "01a211a8-1f6d-789a-bdc2-79748e543090"
title: "ADR-0001: Strict internal Go package layout"
type: "ADR"
tags:
  - "adr"
  - "go"
  - "layout"
x-okfw-created: "2026-11-25T01:42:40-06:00"
x-okfw-timestamp: "2026-11-25T04:18:32-06:00"
description: "Place all internal packages under internal so external modules cannot import them."
status: "stable"
---

# ADR-0001: Strict internal Go package layout


**Status:** Accepted
**Date:** 2026-11-25

## Context

`mcp-jira` ships an executable tool, not a public Go library. Packages at the repository root or in `pkg/` let external Go modules import internal types and couple to unstable APIs.

## Decision

- Place the binary entry point in `cmd/mcp-jira/`.
- Place every internal package under `internal/`.
- Do not create a `pkg/` directory.

## Consequences

- The Go compiler rejects any external module import that targets `github.com/infrashift/mcp-jira/internal/...`.
- Internal packages can evolve freely without harm to external callers.
- See [System architecture](/architecture/system-architecture--01a211a81f5a.md) and [Standards and rules](/development-case/standards-and-compliance--01a211a81fac.md).
