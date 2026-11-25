---
x-okfw-id: "01a2122c-8986-79ec-84d3-33c9c582c29e"
title: "ADR-0008: Glamour Markdown views and a glow key"
type: "ADR"
tags:
  - "adr"
  - "tui"
  - "markdown"
x-okfw-created: "2026-11-25T04:07:18-06:00"
x-okfw-timestamp: "2026-11-25T04:18:32-06:00"
description: "The TUI shows descriptions and comments with glamour and opens glow on request."
generated:
  by: "claude-code/opus-5-5"
  at: "2026-11-25T04:07:18-06:00"
status: "stable"
---

# ADR-0008: Glamour Markdown views and a glow key

# ADR-0008: Glamour Markdown views and a glow key

**Date:** 2026-11-25

## Context

Users want to read tickets and comments as in `glow`. `glow` is an application, not a library. Its Markdown engine is `glamour`. Version `charm.land/glamour/v2` uses Lip Gloss v2, the same version as the TUI.

## Decision

- Render the description and each comment with `glamour/v2` in the issue screen `viewport`.
- Start from the glamour dark or light style. Use the theme colors for headings, links, code, quotes, and list markers. Use the `notty` style for `NO_COLOR` and `mono`.
- Strip escape sequences from Jira text before glamour renders it.
- Show GitHub alert markers such as `[!WARNING]` as a symbol and a bold label, because glamour shows them as plain text.
- Keep one glamour renderer for each width and theme, with a limit of 8 renderers.
- Render in `Update` when data, size, or theme changes. Never render in `View`.
- The `v` key writes the issue as Markdown to a private file and opens it in `glow -p` with `tea.ExecProcess`. When `glow` is not on `PATH`, the status bar tells the user.

## Consequences

- The TUI shows headings, lists, tables, task lists, and code blocks with color.
- The glow export uses `service.IssueMarkdown`, the same text as the CLI `-o markdown` output.

See [ADR-0007](/decisions/adr-0007-tui-architecture-in-the-acp-console-style--01a2122c89c2.md).
