---
x-okfw-id: "01a211a8-1f8f-7d8f-9677-8498fba34b81"
title: "ADR-0006: Dynamic TOML themes in Bubble Tea v2"
type: "ADR"
tags:
  - "adr"
  - "tui"
  - "themes"
x-okfw-created: "2026-11-25T01:42:40-06:00"
x-okfw-timestamp: "2026-11-25T04:18:32-06:00"
description: "Load custom TOML themes from XDG config at runtime alongside built-in palettes."
status: "stable"
---

# ADR-0006: Dynamic TOML themes in Bubble Tea v2


**Status:** Accepted
**Date:** 2026-11-25

## Context

Developers work in varied terminal palettes, light and dark backgrounds, and `NO_COLOR` sessions. Hard-coded ANSI colors hurt legibility and clash with terminal themes.

## Decision

- Follow the semantic theme design of `agentic-iam-controlplane/clients/acp-console`.
- Ship built-in palettes (`tokyonight`, `catppuccin`, `kanagawa`, `nightfox`, light variants, `high-contrast`, and `mono`).
- Load custom `.toml` theme files from `$XDG_CONFIG_HOME/mcp-jira/themes/` at startup and when the user opens the theme picker.
- Resolve theme priority as `NO_COLOR`, `--theme`, `MCP_JIRA_THEME`, `config.toml`, then terminal dark or light auto-selection.
- Save picked themes atomically to `$XDG_CONFIG_HOME/mcp-jira/config.toml` with mode `0600`.

## Consequences

- Operators change and preview themes live without a TUI restart.
- Monochrome and high-contrast modes keep selected rows, warnings, and errors distinct without color.
- See [Write TUI themes](/guides/authoring-tui-themes--01a211a81fd7.md).
