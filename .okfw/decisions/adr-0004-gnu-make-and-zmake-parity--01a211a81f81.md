---
x-okfw-id: "01a211a8-1f81-7bf1-806b-b1373d534dae"
title: "ADR-0004: GNU Make and zmake parity"
type: "ADR"
tags:
  - "adr"
  - "build"
  - "zmake"
x-okfw-created: "2026-11-25T01:42:40-06:00"
x-okfw-timestamp: "2026-11-25T04:18:32-06:00"
description: "Keep identical targets and dry-run output in Makefile and ZMakefile."
status: "stable"
---

# ADR-0004: GNU Make and zmake parity


**Status:** Accepted
**Date:** 2026-11-25

## Context

Developers run local gates with GNU Make and with `zmake`. Two separate build files drift apart without an automated check.

## Decision

- Keep `Makefile` for GNU Make with `.PHONY` declarations and tab-indented recipes.
- Keep `ZMakefile` for `zmake` with `@target:` task declarations and four-space recipes.
- Keep identical target names, identical `## target: description` help lines, and single-command recipes that call `scripts/`.
- Verify parity with `scripts/check-make-parity.sh` in `make parity`, `zmake parity`, and `verify`.

## Consequences

- Every new build target requires an update to both files.
- `scripts/check-make-parity.sh` compares `make -n` and `zmake -n` output for every target and fails on any difference.
- See [Tools and environment](/development-case/tools-and-environment--01a211a81fa5.md).

## Update (2026-11-25)

Not all recipes are single commands that call `scripts/`. Some targets run a tool directly (for example `vet` and `lint-code`), and some run more than one command (for example `wiki` and `secrets`). `scripts/check-make-parity.sh` still compares the dry-run output of each target in the two files.

## Update (2026-11-25): CI

CI now calls the targets through `scripts/run.sh`, which runs zmake and falls back to GNU Make. The parity gate keeps both runners equal. See [ADR-0014](/decisions/adr-0014-zmake-targets-are-the-ci-contract--01a213eb3fd4.md).
