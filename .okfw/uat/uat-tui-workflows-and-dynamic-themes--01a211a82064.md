---
x-okfw-id: "01a211a8-2064-72da-b76d-41f73ce71590"
title: "UAT: TUI workflows and dynamic themes"
type: "UAT"
tags:
  - "uat"
  - "tui"
  - "themes"
x-okfw-created: "2026-11-25T01:42:40-06:00"
x-okfw-timestamp: "2026-11-25T01:42:40-06:00"
description: "Acceptance test scenarios for developer views, team lead views, and runtime theme files."
---

# UAT: TUI workflows and dynamic themes


This checklist verifies developer and team lead TUI workflows, live TOML themes, and accessibility fallbacks.

## Acceptance scenarios

1. Launch `mcp-jira tui`.
2. Verify My Work, Sprint Board, Backlog and Epics, and Search tabs switch cleanly.
3. Open an issue detail view.
4. Verify Markdown conversion, metadata badges, and comments render cleanly.
5. Trigger status transition (`s`), worklog (`w`), and comment (`c`) modals.
6. Verify state refreshes after each action.
7. Drop a new `.toml` file into `$XDG_CONFIG_HOME/mcp-jira/themes/` while the TUI runs.
8. Press `T` to reload themes without a restart.
9. Preview the new theme live and press `Enter` to save.
10. Restart `mcp-jira tui`.
11. Verify the saved theme loads from `config.toml`.
12. Launch `NO_COLOR=1 mcp-jira tui`.
13. Verify the `mono` theme keeps selection and danger states legible.

## Exit criteria

Zero broken terminal escapes, zero panics on narrow terminal resize, and atomic `0600` config saves.
