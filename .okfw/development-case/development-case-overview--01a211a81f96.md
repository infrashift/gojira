---
x-okfw-id: "01a211a8-1f96-7a95-878e-ee903295f982"
title: "Development Case overview"
type: "DevelopmentCase"
tags:
  - "development-case"
  - "rup"
  - "process"
x-okfw-created: "2026-11-25T01:42:40-06:00"
x-okfw-timestamp: "2026-11-25T04:18:32-06:00"
description: "Tailors the Rational Unified Process lifecycle and phases for gojira, and records the current status."
status: "stable"
---

# Development Case overview


This Development Case tailors the Rational Unified Process (RUP) for `gojira`. It defines the lifecycle phases, iteration rules, tool requirements, standards, roles, and exit criteria.

## Scope

The Development Case applies to every source file, CUE schema, shell script, build file, and wiki concept in the `gojira` repository.

## Tailored RUP lifecycle

- **Inception:** Establish scope, repository layout, Go `1.26.11` toolchain, OKF wiki bundles, and automated quality gates.
- **Elaboration:** Build core safety, config, Markdown-to-ADF/Wiki markup, CUE template engine, and Jira REST client packages.
- **Construction:** Build the Cobra CLI, Bubble Tea v2 TUI with dynamic themes, MCP v2 stdio server, service layer, and content checks in phases.
- **Transition:** Run the [UAT bundle](/uat/index.md), check all runbooks, and verify zero open findings across every gate.

## Current status

The code holds the full Construction scope. `CHANGELOG.md` records this work under `## [Unreleased]`, and no version has a release yet. The Transition phase is open: the team runs the manual UAT.

## Related Development Case documents

- [Disciplines and artifacts](/development-case/disciplines-and-artifacts--01a211a81f9d.md)
- [Tools and environment](/development-case/tools-and-environment--01a211a81fa5.md)
- [Standards and rules](/development-case/standards-and-compliance--01a211a81fac.md)
- [Roles and workflow](/development-case/roles-and-workflow--01a211a81fb4.md)
- [Quality gates and exit criteria](/development-case/quality-gates-and-exit-criteria--01a211a81fbd.md)

See [Roles and workflow](/development-case/roles-and-workflow--01a211a81fb4.md) and [Disciplines and artifacts](/development-case/disciplines-and-artifacts--01a211a81f9d.md).
