---
x-okfw-id: "01a211a8-2074-7473-8046-28e94755d816"
title: "UAT: CUE templates and markup conversion"
type: "UAT"
tags:
  - "uat"
  - "cue"
  - "markup"
x-okfw-created: "2026-11-25T01:42:40-06:00"
x-okfw-timestamp: "2026-11-25T04:18:32-06:00"
description: "Acceptance test scenarios for Epic, Story, Task, Comment schemas and ADF conversion."
status: "stable"
---

# UAT: CUE templates and markup conversion


This checklist verifies CUE schemas and bidirectional Markdown, ADF v1, and Wiki Markup conversion.

## Acceptance scenarios

1. Run `gojira template list`.
2. Verify `epic`, `story`, `task`, and `comment` appear.
3. Run `gojira template verify story --data <FILE>` with a data file that has no acceptance criteria.
4. Verify CUE returns a clear field error.
5. Run `gojira template render epic --format markdown --data <FILE>` with valid data.
6. Verify structured Markdown output appears.
7. Run `gojira template render epic --format adf --data <FILE>`.
8. Verify valid ADF v1 JSON (`type: "doc"`, `version: 1`) appears.
9. Run `gojira template render epic --format wiki --data <FILE>`.
10. Verify valid Atlassian Wiki Markup appears.
11. Place a custom override `.cue` file in `$XDG_CONFIG_HOME/gojira/templates/`.
12. Verify the override takes effect.

## Exit criteria

All four built-in schemas pass `cue vet`, reject invalid inputs before network calls, and round-trip Markdown cleanly.

See [ADR-0003](/decisions/adr-0003-cuelang-templates-and-markdown-to-adf-conversion--01a211a81f7a.md), [ADR-0011](/decisions/adr-0011-cue-templates-drive-tui-forms-and-agent-schemas--01a2122c89b3.md), and [Write CUE templates](/guides/authoring-cue-templates--01a211a81fce.md).
