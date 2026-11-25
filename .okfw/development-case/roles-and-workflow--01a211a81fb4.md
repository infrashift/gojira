---
x-okfw-id: "01a211a8-1fb4-7ca5-a929-1484f8797089"
title: "Roles and workflow"
type: "DevelopmentCase"
tags:
  - "development-case"
  - "roles"
  - "workflow"
x-okfw-created: "2026-11-25T01:42:40-06:00"
x-okfw-timestamp: "2026-11-25T04:18:32-06:00"
description: "Assigns responsibilities for developers, team leads, reviewers, and AI agents."
status: "stable"
---

# Roles and workflow


This concept assigns responsibilities across contributors and AI agents on `gojira`.

## Roles

- **Developer:** Writes Go packages, CUE schemas, and unit tests, runs every local gate, and updates related wiki concepts.
- **Team Lead:** Prioritizes features, reviews ADRs and UAT results, and approves phase transitions.
- **Reviewer:** Checks code clarity, NASA Power of 10 intent, test coverage, and security boundaries.
- **AI Agent:** Searches `.okfw/` before work, obeys the Development Case gates, and never weakens a linter rule to pass a check.

## Workflow rules

1. Search `.okfw/` before you design a feature or write a new concept.
2. Write code and unit tests together inside one phase.
3. Run `make verify`.
4. Run `zmake verify`.
5. Fix every finding from `go vet`, `staticcheck`, `golangci-lint`, `semscope`, `lexiscope`, `shellcheck`, `whac`, or `okfw`.
6. Repeat the checks until every gate exits zero.
7. Add an entry under `## [Unreleased]` in `CHANGELOG.md` for each notable change.
8. Use `okfw move` or `okfw delete` for wiki file changes instead of `mv` or `rm`.
9. Record architecture decisions in `.okfw/decisions/` before you close the phase.

See [Development case overview](/development-case/development-case-overview--01a211a81f96.md) and [Live UAT runner and cleanup](/runbooks/live-uat-runner-and-cleanup--01a21237f0a7.md).
