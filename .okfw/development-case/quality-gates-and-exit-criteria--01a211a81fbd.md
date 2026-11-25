---
x-okfw-id: "01a211a8-1fbd-7b40-a2bf-f92d7bd2b9f8"
title: "Quality gates and exit criteria"
type: "DevelopmentCase"
tags:
  - "development-case"
  - "quality"
  - "milestones"
x-okfw-created: "2026-11-25T01:42:40-06:00"
x-okfw-timestamp: "2026-11-25T04:18:32-06:00"
description: "Specifies phase exit milestones and the mandatory red-green check loop."
status: "stable"
---

# Quality gates and exit criteria


`gojira` enforces a red-green gate at the end of every phase and at each RUP lifecycle milestone.

## Per-phase exit loop

1. Write phase code, schemas, documentation, and unit tests.
2. Run all linters (`fmt`, `vet`, `staticcheck`, `lint-go`, `lint-code`, `lint-docs`, `changelog`, `shellcheck`, `wiki`, `parity`, `cue-vet`, `secrets`, `docs-check`).
3. Fix every reported error or warning.
4. Run `go test -race ./...`.
5. Build `bin/gojira`.
6. Run `make verify`.
7. Run `zmake verify`.
8. Start the next phase only when every command exits zero.

## RUP milestone exit criteria

- **LCO (Inception exit):** Git repo, Go `1.26.11`, 8 OKF bundles, `Makefile`, `ZMakefile`, and all lint gates pass.
- **LCA (Elaboration exit):** `assert`, `sanitize`, `config`, `markup`, `templates`, and `jira` packages pass race tests and all linters.
- **IOC (Construction exit):** The Cobra CLI, Bubble Tea v2 TUI with dynamic themes, MCP v2 stdio server, service layer, and content checks pass all tests.
- **Product Release (Transition exit):** All four UAT checklists in `.okfw/uat/` pass and `make secrets` reports zero findings.

## The verify target

`make verify` runs these gates in this order: `tools`, `parity`, `shellcheck`, `fmt`, `vet`, `staticcheck`, `lint-go`, `lint-code`, `lint-docs`, `changelog`, `wiki`, `cue-vet`, `secrets`, `test`, `build`, and `docs-check`. The `ci` target runs `verify` and then `docs-build`. The CI workflow `.github/workflows/ci.yml` runs `scripts/run.sh tools-install` and `scripts/run.sh ci` on each pull request and each push to `main`. On a pull request, it also runs `scripts/run.sh changelog-entry` with `BASE` set to the target branch. The `no-changelog` label sets `SKIP_CHANGELOG=1`. See [ADR-0014](/decisions/adr-0014-zmake-targets-are-the-ci-contract--01a213eb3fd4.md).

## SARIF reports

`make secrets` writes `bin/reports/whac.sarif` and `bin/reports/whac-git.sarif`. `make lint-docs` writes `bin/reports/lexiscope.sarif`. The `tools` gate runs first and compares the tools with `tools.lock`. CI keeps the files in `bin/reports/` as a build artifact.

See [ADR-0002](/decisions/adr-0002-nasa-power-of-10-and-asd-ste100-quality-gates--01a211a81f74.md), [ADR-0009](/decisions/adr-0009-assertions-only-for-program-invariants--01a2122c8995.md), and [ADR-0012](/decisions/adr-0012-content-checks-with-whac-and-lexiscope--01a2122c8976.md).
