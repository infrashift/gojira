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


The TUI ships built-in themes and loads custom TOML files from `themes/` next to `config.toml`. On Linux the directory is `~/.config/gojira/themes/`. On macOS the directory is `~/Library/Application Support/gojira/themes/`. The `--config` flag also moves the theme directory. See [ADR-0006](/decisions/adr-0006-dynamic-toml-themes-in-bubble-tea-v2--01a211a81f8f.md).

## Create a custom theme

1. Create `nord-custom.toml` in the theme directory, such as `~/.config/gojira/themes/nord-custom.toml` on Linux.
2. Set `name = "nord-custom"` to match the file name without `.toml`.
3. Set `dark = true` for a dark background or `dark = false` for a light background.
4. Set any color slots (`background`, `surface`, `border`, `foreground`, `muted`, `accent`, `ok`, `warn`, `danger`, `info`).
5. Press `T` inside `gojira tui` to reload themes and preview the new file live.
6. Press `enter` to save the choice to `config.toml`.

## Color formats

Each slot accepts `#rgb`, `#rrggbb`, an ANSI index from `0` to `255`, an ANSI name like `bright-blue`, or `default`. `NO_COLOR` with any value, or the `--no-color` flag, selects the built-in `mono` theme.


## Theme keys and limits

- `T` opens the theme picker. The picker reads the theme directory again, so new files show at once. `enter` saves the theme. `esc` brings back the previous theme.
- `t` shows the next theme and saves it to `config.toml` at once.
- The built-in themes are `tokyonight`, `tokyonight-day`, `catppuccin`, `catppuccin-latte`, `kanagawa`, `kanagawa-lotus`, `nightfox`, `dayfox`, `high-contrast`, and `mono`.
- `theme_dark` and `theme_light` in `config.toml` select the themes for a dark or a light terminal when no flag, variable, or config key selects a theme.
- The order is `NO_COLOR` or `--no-color`, `--theme`, `GOJIRA_THEME`, `theme` in `config.toml`, then the terminal background. With no `theme_dark` and no `theme_light`, gojira uses `tokyonight` or `tokyonight-day`.
- gojira reads at most 64 theme files of at most 16 KiB each. A theme file with an unknown key is an error. A custom theme with the name of a built-in theme replaces the built-in theme.
- Glamour uses the theme colors for Markdown headings, links, code, and quotes. See [ADR-0008](/decisions/adr-0008-markdown-rendering-with-glamour-and-an-external-glow-key--01a2122c8986.md).
