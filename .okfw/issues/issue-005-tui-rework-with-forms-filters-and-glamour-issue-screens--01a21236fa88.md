---
x-okfw-id: "01a21236-fa88-79f5-b70e-4dd0d99e76d9"
title: "ISSUE-005: TUI rework with forms, filters, and glamour issue screens"
type: "issue"
x-okfw-kind: "issue"
tags:
  - "issue"
  - "tui"
  - "forms"
  - "templates"
x-okfw-created: "2026-11-25T04:18:42-06:00"
x-okfw-timestamp: "2026-11-25T04:18:42-06:00"
description: "Rebuild the TUI in the acp-console style with create, edit, comment, and filter flows."
generated:
  by: "claude-code/opus-5-5"
  at: "2026-11-25T04:18:42-06:00"
---

# ISSUE-005: TUI rework with forms, filters, and glamour issue screens

# ISSUE-005: TUI rework with forms, filters, and glamour issue screens

**State:** Done on branch `feat/tui-rework-and-agent-templates`.

## Problem

The first TUI ([ISSUE-002](/issues/issue-002-bubble-tea-v2-tui-for-developers-and-team-leads--01a211a81fea.md)) was hard to read. It showed raw Markdown in a fixed dialog. It could not create or edit issues and comments, and it could not filter lists.

## Deliverables

- The acp-console layout. See [ADR-0007](/decisions/adr-0007-tui-architecture-in-the-acp-console-style--01a2122c89c2.md).
- Five tabs: My Work, Sprint, Backlog, Epics with progress bars, and Search.
- An issue screen with glamour Markdown, child issues, and comments. The `v` key opens `glow`. See [ADR-0008](/decisions/adr-0008-markdown-rendering-with-glamour-and-an-external-glow-key--01a2122c8986.md).
- Create flows for epics, stories, tasks, bugs, and subtasks, from CUE templates or blank forms. See [ADR-0011](/decisions/adr-0011-cue-templates-drive-tui-forms-and-agent-schemas--01a2122c89b3.md).
- Edit flows for issues and comments. Only changed fields go to Jira.
- Filters by assignee, status, sprint, type, and text. Saved filters and presets.
- Assign, assign to me, transition, sprint move, parent epic, worklog, copy, browser, and delete.
- A preview of each write with the whac and lexiscope findings. See [ADR-0012](/decisions/adr-0012-content-checks-with-whac-and-lexiscope--01a2122c8976.md).
- `--read-only` mode.

## Verification

- Unit tests drive the model with a fake backend.
- [UAT: TUI workflows and dynamic themes](/uat/uat-tui-workflows-and-dynamic-themes--01a211a82064.md).
- [Guide: TUI keys and workflows](/guides/tui-keys-and-workflows--01a2123774a9.md).
