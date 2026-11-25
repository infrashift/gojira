---
x-okfw-id: "01a211a8-1fea-7b08-b55f-1b5827f4ec92"
title: "ISSUE-002: Bubble Tea v2 TUI for developers and team leads"
type: "issue"
x-okfw-kind: "issue"
tags:
  - "issue"
  - "tui"
  - "themes"
x-okfw-created: "2026-11-25T01:42:40-06:00"
x-okfw-timestamp: "2026-11-25T04:18:46-06:00"
description: "Build My Work, Sprint Board, Backlog, Search views and live TOML theme picker."
status: "deprecated"
superseded_by: "/issues/issue-005-tui-rework-with-forms-filters-and-glamour-issue-screens--01a21236fa88.md"
---

# ISSUE-002: Bubble Tea v2 TUI for developers and team leads


**State:** Replaced by [ISSUE-005](/issues/issue-005-tui-rework-with-forms-filters-and-glamour-issue-screens--01a21236fa88.md).

## Scope

Build `internal/theme`, `internal/styles`, and `internal/tui` with Bubble Tea v2, Bubbles v2, and Lip Gloss v2.

## Deliverables

- Four core views: My Work, Sprint Board, Backlog and Epics, and Search and Filters.
- Issue detail viewport that converts ADF v1 or Wiki Markup to styled Markdown.
- Modals for transitions, worklogs, comments, and CUE template tickets.
- Built-in palettes and live-reloaded TOML theme files with theme picker (`T`) and cycle (`t`).
- Deterministic Bubble Tea `Update` and `View` unit tests with a mock Jira service.

See [ADR-0006](/decisions/adr-0006-dynamic-toml-themes-in-bubble-tea-v2--01a211a81f8f.md) and [UAT: TUI workflows and dynamic themes](/uat/uat-tui-workflows-and-dynamic-themes--01a211a82064.md).
