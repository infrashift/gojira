---
title: Themes
description: Select a built-in theme for the terminal interface, or write a TOML theme of your own.
---

The TUI has ten built-in themes. It also reads custom TOML themes from the
config directory. A theme sets the colors of the tables, the forms, the
status values and the Markdown in the issue screen.

## Built-in themes

| Dark | Light |
|---|---|
| `tokyonight` | `tokyonight-day` |
| `catppuccin` | `catppuccin-latte` |
| `kanagawa` | `kanagawa-lotus` |
| `nightfox` | `dayfox` |
| `high-contrast` | |
| `mono` | |

`mono` uses no color. `high-contrast` and `mono` keep the selected row, the
warnings and the errors different without color.

## Change the theme in the TUI

| Key | Action |
|---|---|
| `T` | Open the theme picker. Press `j` and `k` to see each theme at once. |
| `enter` | In the picker, save the theme to `config.toml` |
| `esc` | In the picker, go back to the old theme |
| `t` | Show the next theme and save it at once |

The picker reads the theme directory again each time it opens. A new theme
file shows with no restart.

## Select the theme

gojira selects the first theme in this list:

1. `NO_COLOR` set to any value, or the `--no-color` flag: the `mono` theme
2. The `--theme` flag
3. The `GOJIRA_THEME` environment variable
4. The `theme` key in `config.toml`
5. The terminal background: `theme_dark` on a dark terminal, `theme_light` on
   a light terminal

With no `theme_dark` and no `theme_light`, gojira uses `tokyonight` or
`tokyonight-day`.

```toml
# Follow the terminal background.
theme_dark = "kanagawa"
theme_light = "kanagawa-lotus"
```

The `T` and `t` keys write the `theme` key. Remove the `theme` key to follow
the terminal background again.

```sh
gojira --theme catppuccin tui
GOJIRA_THEME=dayfox gojira tui
NO_COLOR=1 gojira tui
```

## Write a custom theme

1. Make the file `~/.config/gojira/themes/nord-custom.toml`.
2. Set `name` to the file name with no `.toml` extension.
3. Set `dark` to `true` for a dark background, or to `false` for a light
   background.
4. Set the color slots.
5. Press `T` in the TUI and select the new theme.

```toml
name = "nord-custom"
dark = true

background = "#2e3440"
surface    = "#3b4252"
border     = "#4c566a"
foreground = "#eceff4"
muted      = "#7b88a1"
accent     = "#88c0d0"
ok         = "#a3be8c"
warn       = "#ebcb8b"
danger     = "#bf616a"
info       = "#81a1c1"
```

### Color slots

| Slot | Use |
|---|---|
| `background` | The text on the active tab and on the badges |
| `surface` | The header, the status bar, the selected row and the comment heads |
| `border` | Panel borders, rules and the separators of the help line |
| `foreground` | The main text |
| `muted` | Help text, the inactive tabs and the statuses of the "To Do" category |
| `accent` | The active tab, titles, keys in the help line and dialog borders |
| `ok` | The statuses of the "Done" category |
| `warn` | Medium priority and the badges, such as `READ-ONLY` |
| `danger` | High priorities, blocked statuses, errors and the box of a blocked write |
| `info` | The statuses of the "In Progress" category and the comment authors |

### Color formats

Each slot accepts one of these formats:

* `#rgb` or `#rrggbb`
* An ANSI index from `0` to `255`
* An ANSI name, such as `bright-blue`
* `default` for the terminal color

### Limits

* gojira reads at most 64 theme files of at most 16 KiB each.
* A theme file with an unknown key is an error.
* A custom theme can have the name of a built-in theme. The file then
  replaces the built-in theme.

## Markdown colors

The issue screen renders Markdown with glamour. gojira gives glamour the
theme colors for headings, links, code, quotes and list markers. The `mono`
theme and `NO_COLOR` use a glamour style with no color.
