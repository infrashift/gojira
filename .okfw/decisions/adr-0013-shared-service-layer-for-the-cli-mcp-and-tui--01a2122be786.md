---
x-okfw-id: "01a2122b-e786-79b2-821a-727c2e662269"
title: "ADR-0013: Shared service layer for the CLI, MCP, and TUI"
type: "ADR"
tags:
  - "adr"
  - "architecture"
  - "service"
x-okfw-created: "2026-11-25T04:06:36-06:00"
x-okfw-timestamp: "2026-11-25T04:18:32-06:00"
description: "One service package holds the Jira use cases for every front end."
generated:
  by: "claude-code/opus-5-5"
  at: "2026-11-25T04:06:36-06:00"
status: "stable"
---

# ADR-0013: Shared service layer for the CLI, MCP, and TUI

# ADR-0013: Shared service layer for the CLI, MCP, and TUI

**Date:** 2026-11-25

## Context

The CLI, the MCP server, and the TUI each called `*jira.Client` directly. The code that converted an issue to Markdown existed three times. Template apply logic existed in two places. The default JQL existed in three places. A content check on one front end did not protect the other two.

## Decision

- Put the Jira use cases in `internal/service`. The package wraps `*jira.Client`, `config.Resolved`, the template engine, and an optional content `Checker`.
- Route every write through the service: create, edit, comment add and edit, worklog, and transition comments. The service runs the content checks before it calls Jira. See [ADR-0012](/decisions/adr-0012-content-checks-with-whac-and-lexiscope--01a2122c8976.md).
- Keep the list views in the service: `ViewMyWork`, `ViewSprint`, `ViewBacklog`, `ViewEpics`, and `ViewSearch`. Each view has a base filter. A user `jira.IssueFilter` goes on top.
- Return an opaque page cursor. Jira Cloud uses `nextPageToken`. Jira Server uses `startAt`.
- Keep one Markdown export, `service.IssueMarkdown`. The CLI, the MCP resources, and the glow key use it.
- Front ends define the interface that they need. The TUI defines `tui.Backend`.

## Consequences

- A fix in the service applies to the CLI, the MCP server, and the TUI.
- Tests of the service use an `httptest` Jira and a fake `Checker`.
- The service is the only package that decides the default project and board.
