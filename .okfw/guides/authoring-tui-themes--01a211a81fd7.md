---
x-okfw-id: "01a211a8-1fd7-7434-b732-5c252c0d6b36"
title: "Write TUI themes"
type: "Guide"
tags:
  - "guide"
  - "tui"
  - "themes"
x-okfw-created: "2026-11-25T01:42:40-06:00"
x-okfw-timestamp: "2026-11-25T04:20:20-06:00"
description: "Create custom TOML theme files for the terminal interface."
status: "stable"
---

# Write TUI themes


The TUI ships built-in themes and loads custom TOML files from `$XDG_CONFIG_HOME/mcp-jira/themes/`. See [ADR-0006](/decisions/adr-0006-dynamic-toml-themes-in-bubble-tea-v2--01a211a81f8f.md).

## Create a custom theme

1. Create `$XDG_CONFIG_HOME/mcp-jira/themes/nord-custom.toml`.
2. Set `name = "nord-custom"` to match the file name without `.toml`.
3. Set `dark = true` for a dark background or `dark = false` for a light background.
4. Set any color slots (`background`, `surface`, `border`, `foreground`, `muted`, `accent`, `ok`, `warn`, `danger`, `info`).
5. Press `T` inside `mcp-jira tui` to reload themes and preview the new file live.
6. Press `Enter` to save the choice to `$XDG_CONFIG_HOME/mcp-jira/config.toml`.

## Color formats

Each slot accepts `#rgb`, `#rrggbb`, an ANSI index from `0` to `255`, an ANSI name like `bright-blue`, or `default`. Setting `NO_COLOR=1` selects the built-in `mono` theme.


## Theme keys and limits

- `T` opens the theme picker. The picker reads the theme directory again, so new files show at once. `enter` saves the theme. `esc` brings back the previous theme.
- `t` shows the next theme and saves it to `config.toml` at once.
- The built-in themes are `tokyonight`, `tokyonight-day`, `catppuccin`, `catppuccin-latte`, `kanagawa`, `kanagawa-lotus`, `nightfox`, `dayfox`, `high-contrast`, and `mono`.
- `theme_dark` and `theme_light` in `config.toml` select the themes for a dark or a light terminal when no flag, variable, or config key selects a theme.
- The order is `NO_COLOR`, `--theme`, `MCP_JIRA_THEME`, `theme` in `config.toml`, then the terminal background.
- mcp-jira reads at most 64 theme files of at most 16 KiB each. A theme file with an unknown key is an error.
- Glamour uses the theme colors for Markdown headings, links, code, and quotes. See [ADR-0008](/decisions/adr-0008-markdown-rendering-with-glamour-and-an-external-glow-key--01a2122c8986.md).
