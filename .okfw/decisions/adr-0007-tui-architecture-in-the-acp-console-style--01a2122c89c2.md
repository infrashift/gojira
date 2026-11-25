---
x-okfw-id: "01a2122c-89c2-7549-b88f-898c2c2da4fd"
title: "ADR-0007: TUI architecture in the acp-console style"
type: "ADR"
tags:
  - "adr"
  - "tui"
  - "architecture"
x-okfw-created: "2026-11-25T04:07:18-06:00"
x-okfw-timestamp: "2026-11-25T04:18:32-06:00"
description: "The TUI uses the acp-console layout and calls Jira through the service layer."
generated:
  by: "claude-code/opus-5-5"
  at: "2026-11-25T04:07:18-06:00"
status: "stable"
---

# ADR-0007: TUI architecture in the acp-console style

# ADR-0007: TUI architecture in the acp-console style

**Date:** 2026-11-25

## Context

The first TUI drew rows with `fmt`, showed the issue in a fixed dialog, and had no keymap or help line. Users found it hard to read. It could not create or edit issues, and it could not filter lists. The `acp-console` of `agentic-iam-controlplane` uses the same Bubble Tea v2, Bubbles v2, and Lip Gloss v2 versions and has a clear layout.

## Decision

- Use the five rows of the acp-console: header, tabs, body, status bar, and help line. The `fit` function cuts the body to size.
- Show five tabs on `bubbles/table`: My Work, Sprint, Backlog, Epics, and Search. The Summary column takes the rest of the width.
- Push issue screens on a stack with a limit of 8. Each screen holds a `viewport` with the description, the child issues, and the comments.
- Show overlays in the body: help, theme picker, chooser, a `DangerBox` that asks for a typed key, prompt, and form.
- Keep every Jira call in a `tea.Cmd`. Drop stale list results with a sequence number.
- Call Jira only through the `tui.Backend` interface. `*service.Service` satisfies it, so the TUI uses the same content checks and templates as the CLI and MCP. See [ADR-0013](/decisions/adr-0013-shared-service-layer-for-the-cli-mcp-and-tui--01a2122be786.md).
- Build forms from custom Bubbles widgets in `internal/tui/form`. Do not use `huh`.
- `--read-only` turns off every write key and removes it from the help line.

## Consequences

- The TUI looks like the acp-console, and the two projects share the theme format.
- Unit tests drive the model with a fake `Backend` and no terminal.
- A new list view needs a `service.View` and a base JQL filter only.

See [ADR-0006](/decisions/adr-0006-dynamic-toml-themes-in-bubble-tea-v2--01a211a81f8f.md).
