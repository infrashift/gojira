---
title: TUI Keys
description: All keys of the gojira terminal interface, by screen.
---

Press `?` in the TUI to see the keys. The help line at the bottom of the
screen shows the keys for the current screen. See
[Terminal Interface](../../guides/tui/) for the workflows.

## Global keys

| Key | Action |
|---|---|
| `1` to `5` | Show My Work, Sprint, Backlog, Epics or Search |
| `tab`, `shift+tab` | Show the next or the previous tab |
| `b` | Switch to a different board and its project for this session |
| `r` | Read the lists again |
| `T` | Open the theme picker |
| `t` | Show the next theme and save it |
| `?` | Show all keys |
| `q`, `ctrl+c` | Quit |

## List keys

| Key | Action |
|---|---|
| `j`, `k`, `↓`, `↑` | Move down or up |
| `g`, `home` | Go to the first row |
| `G`, `end` | Go to the last row |
| `enter` | Open the issue screen |
| `L` | Load the next page. The TUI also loads it at the last row. |
| `f` | Filter by assignee, status, sprint, type or text |
| `F` | Remove all filters |
| `/` | Find text in the rows of the tab |
| `:` | Search with JQL |
| `S` | Run a preset or a saved filter |

## Issue screen keys

| Key | Action |
|---|---|
| `j`, `k`, `pgup`, `pgdown` | Scroll |
| `g`, `G` | Go to the top or the bottom |
| `]`, `[` | Select the next or the previous comment |
| `enter` | Open the parent, a child or a linked issue |
| `esc`, `backspace` | Go back |
| `v` | Read the issue in `glow` |

## Write keys

These keys work on the selected row and on the issue screen. Read-only mode
turns them off.

| Key | Action |
|---|---|
| `n` | New issue from a template or a blank form. An open epic, or the selected epic of the Epics tab, becomes the parent. |
| `e` | Edit the issue. Only the changed fields go to Jira. |
| `c` | Add a comment from plain Markdown or from a comment template |
| `E` | Edit the selected comment |
| `x` | Delete the selected comment |
| `s` | Change the status. A transition with a resolution field opens a form. |
| `a` | Assign the issue to a user |
| `m` | Assign the issue to the current user |
| `p` | Move the issue to a sprint or to the backlog |
| `P` | Set the parent epic |
| `w` | Log work |
| `D` | Delete the issue. Type the issue key to confirm. |

## Other keys on a row or an issue

These keys do not write to Jira. They work in read-only mode.

| Key | Action |
|---|---|
| `y` | Copy the key, the URL, a branch name, a Markdown link or the issue as Markdown |
| `o` | Open the issue in the browser |

## Form keys

| Key | Action |
|---|---|
| `tab`, `shift+tab` | Go to the next or the previous field |
| `ctrl+e` | Edit the field in `$VISUAL` or `$EDITOR` |
| `ctrl+p` | Show a Markdown preview of the field |
| `ctrl+s` | Save the form |
| `esc` | Close the form. A form with changes asks for a second `esc`. |

## Preview keys

The preview shows the Markdown and the result of the content checks before
the write.

| Key | Action |
|---|---|
| `enter`, `ctrl+s` | Write to Jira |
| `e` | Go back to the form |
| `esc` | Stop. The TUI does not write to Jira. |

## Chooser keys

A chooser is a list overlay, such as the board chooser or the transition
chooser.

| Key | Action |
|---|---|
| Any text | Filter the list |
| `↑`, `↓`, `ctrl+p`, `ctrl+n` | Move up or down |
| `enter` | Select the row |
| `esc` | Close the chooser |

## Theme picker keys

| Key | Action |
|---|---|
| `j`, `k` | Show the next or the previous theme |
| `enter` | Save the theme to `config.toml` |
| `esc` | Go back to the old theme |

## Mouse

The TUI reads the mouse by default.

| Action | Result |
| --- | --- |
| Click a tab | Show that tab. The issue screens close. |
| Click a row | Select the issue. |
| Click the selected row | Open the issue, as `enter` does. |
| Click a child issue on an issue screen | Open the child issue. |
| Click an item in a chooser | Pick the item, as `enter` does. |
| Turn the wheel | Move the row cursor, scroll the issue screen, or move the cursor of a chooser or the theme picker. |

While the TUI reads the mouse, most terminals select text only with Shift and a drag. To give the mouse back to the terminal, start the TUI with `gojira tui --no-mouse`. Or set `mouse = false` in the `[tui]` table of `config.toml`.
