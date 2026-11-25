---
x-okfw-id: "01a21237-74a9-77f9-bce7-4275c9a4dec6"
title: "TUI keys and workflows"
type: "Guide"
tags:
  - "guide"
  - "tui"
  - "keys"
x-okfw-created: "2026-11-25T04:19:13-06:00"
x-okfw-timestamp: "2026-11-25T06:10:49-06:00"
description: "The keys of the TUI and the steps to read, filter, create, and edit Jira issues."
generated:
  by: "claude-code/opus-5-5"
  at: "2026-11-25T06:10:49-06:00"
---

# TUI keys and workflows

Run `gojira tui`. Add `--read-only` to turn off every write key. The TUI starts with the default project and board of the profile. See [Configuration reference](/guides/configuration-reference--01a21237f081.md).

## Global keys

| Key | Action |
|---|---|
| `1` to `5`, `tab`, `shift+tab` | Show My Work, Sprint, Backlog, Epics, or Search |
| `b` | Switch to a different board and its project for this session |
| `?` | Show all keys |
| `T` | Open the theme picker |
| `t` | Show and save the next theme |
| `r` | Read the lists again |
| `q`, `ctrl+c` | Quit |

## List keys

| Key | Action |
|---|---|
| `j`, `k`, arrows | Move down or up |
| `g`, `home`, `G`, `end` | Go to the first or the last row |
| `enter` | Open the issue screen |
| `L` | Load the next page (the TUI also loads it at the last row) |
| `f` | Filter by assignee, status, sprint, type, or text |
| `F` | Remove all filters |
| `/` | Find text in the rows of the tab |
| `:` | Search with JQL |
| `S` | Run a preset or a saved filter |

## Issue screen keys

| Key | Action |
|---|---|
| `j`, `k`, `pgup`, `pgdown`, `g`, `G` | Scroll |
| `]`, `[` | Select the next or the previous comment |
| `enter` | Open the parent, a child, or a linked issue |
| `esc`, `backspace` | Go back |
| `v` | Read the issue in `glow` |

## Write keys

These keys work on the selected row and on the issue screen. Read-only mode turns them off.

| Key | Action |
|---|---|
| `n` | New issue from a template or a blank form. An open epic, or the selected epic of the Epics tab, becomes the parent. |
| `e` | Edit the issue. Only changed fields go to Jira. |
| `c` | Add a comment from plain Markdown or a comment template |
| `E` | Edit the selected comment |
| `x` | Delete the selected comment |
| `s` | Change the status. A transition with a resolution field opens a form. |
| `a`, `m` | Assign to a user, or to me |
| `p` | Move to a sprint or to the backlog |
| `P` | Set the parent epic |
| `w` | Log work |
| `D` | Delete the issue after you type its key |

## Other keys on a row or an issue

These keys do not write to Jira. They work in read-only mode.

| Key | Action |
|---|---|
| `y` | Copy the key, the URL, a branch name, a Markdown link, or the issue as Markdown |
| `o` | Open the issue in the browser |

## Board switch

1. Press `b`. The chooser lists the boards that you can see, with the project key and the board type.
2. Type to filter the list. Press `enter` on a board.
3. The TUI uses the board and its project until you quit. The config file does not change.
4. The TUI clears the filters, because a filter can name statuses and sprints of the old project.
5. The header shows the new project and the board name.

The `b` key also works in read-only mode, because a board switch does not write to Jira.

## Transitions with a resolution

1. Press `s`. The chooser shows the target status of each transition.
2. The hint "asks for a resolution" marks a transition that requires a resolution. The hint "resolution" marks a transition with an optional resolution field.
3. Pick a transition without a resolution field. The TUI moves the issue at once.
4. Pick a transition with a resolution field. A form opens with the resolution values from Jira and an optional comment.
5. Press `ctrl+s`. A required resolution must have a value before the save.
6. The service runs the content checks on the comment. A secret finding blocks the transition.

## Form keys

| Key | Action |
|---|---|
| `tab`, `shift+tab` | Go to the next or the previous field |
| `ctrl+e` | Edit the field in `$VISUAL` or `$EDITOR` |
| `ctrl+p` | Show a Markdown preview of the field |
| `ctrl+s` | Save the form |
| `esc` | Close the form. A form with changes asks for a second `esc`. |

## Write steps

1. The form checks each field. CUE template errors show next to the field.
2. The preview shows the rendered Markdown and the result of the whac and lexiscope checks. See [ADR-0012](/decisions/adr-0012-content-checks-with-whac-and-lexiscope--01a2122c8976.md).
3. Press `enter` or `ctrl+s` to write to Jira. Press `e` to go back to the form. Press `esc` to stop.
4. A secret finding blocks the write. Remove the secret.
5. Save again.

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

## Screen tests

Golden screen files in `internal/tui/testdata/golden` keep the text of each screen at 80x24 and 120x40. See [TUI golden screen tests](/development-case/tui-golden-screen-tests--01a2129dbf23.md).
