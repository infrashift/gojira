---
x-okfw-id: "01a211a8-1f9d-7d48-9dc4-3de9931b42d5"
title: "Disciplines and artifacts"
type: "DevelopmentCase"
tags:
  - "development-case"
  - "rup"
  - "artifacts"
x-okfw-created: "2026-11-25T01:42:40-06:00"
x-okfw-timestamp: "2026-11-25T04:18:32-06:00"
description: "Maps each RUP discipline to concrete repository directories and OKF wiki bundles."
status: "stable"
---

# Disciplines and artifacts


This matrix maps tailored RUP disciplines to concrete repository directories and `.okfw/` wiki bundles.

## Discipline-to-artifact map

| RUP discipline | Tailored status | Primary artifacts |
| :--- | :--- | :--- |
| Requirements | Active | `.okfw/use-cases/`, `.okfw/issues/` |
| Analysis and design | Active | `.okfw/architecture/`, `.okfw/decisions/` (ADRs) |
| Implementation | Active | `cmd/gojira/`, `internal/`, `internal/templates/schemas/` |
| Test and verification | Active | `*_test.go`, `internal/tui/testdata/golden/`, `.okfw/uat/`, `scripts/` |
| Deployment and operations | Active | `.okfw/runbooks/`, `.okfw/guides/`, `README.md`, `docs/` |
| Configuration and change | Active | Git history, `CHANGELOG.md`, `tools.lock`, `go.mod`, `go.sum`, `cue.mod/` |
| Environment | Active | `.okfw/development-case/`, `Makefile`, `ZMakefile`, `.golangci.yml`, `.github/workflows/` |
| Business modeling | Omitted | Scope focuses on developer and team lead Jira tooling. |

## Artifact governance rules

- Record every major design choice as an ADR in `.okfw/decisions/`.
- Record every operator procedure as a runbook in `.okfw/runbooks/`.
- Keep all wiki concepts valid under `okfw validate --all` and `okfw validate --okf`.
- Keep all code and documentation inside the repository in sync during the same phase.

See [Development case overview](/development-case/development-case-overview--01a211a81f96.md) and [Quality gates and exit criteria](/development-case/quality-gates-and-exit-criteria--01a211a81fbd.md).
