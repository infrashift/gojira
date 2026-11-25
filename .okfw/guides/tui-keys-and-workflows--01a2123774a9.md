---
x-okfw-id: "01a21237-74a9-77f9-bce7-4275c9a4dec6"
title: "TUI keys and workflows"
type: "Guide"
tags:
  - "guide"
  - "tui"
  - "keys"
x-okfw-created: "2026-11-25T04:19:13-06:00"
x-okfw-timestamp: "2026-11-25T04:19:13-06:00"
description: "The keys of the TUI and the steps to read, filter, create, and edit Jira issues."
generated:
  by: "claude-code/opus-5-5"
  at: "2026-11-25T04:19:13-06:00"
---

# TUI keys and workflows

# TUI keys and workflows

Run `mcp-jira tui`. Add `--read-only` to turn off every write key. The TUI uses the default project and board of the profile. See [Configuration reference](/guides/configuration-reference--01a21237f081.md).

## Global keys

| Key | Action |
|---|---|
| `1` to `5`, `tab`, `shift+tab` | Show My Work, Sprint, Backlog, Epics, or Search |
| `?` | Show all keys |
| `T` | Open the theme picker |
| `t` | Show and save the next theme |
| `r` | Read the lists again |
| `q`, `ctrl+c` | Quit |

## List keys

| Key | Action |
|---|---|
| `j`, `k`, arrows, `g`, `G` | Move in the list |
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
| `esc` | Go back |
| `v` | Read the issue in `glow` |

## Write keys

These keys work on the selected row and on the issue screen.

| Key | Action |
|---|---|
| `n` | New issue from a template or a blank form. An open epic, or the selected epic of the Epics tab, becomes the parent. |
| `e` | Edit the issue. Only changed fields go to Jira. |
| `c` | Add a comment from plain Markdown or a comment template |
| `E` | Edit the selected comment |
| `x` | Delete the selected comment |
| `s` | Change the status |
| `a`, `m` | Assign to a user, or to me |
| `p` | Move to a sprint or to the backlog |
| `P` | Set the parent epic |
| `w` | Log work |
| `D` | Delete the issue after you type its key |
| `y` | Copy the key, the URL, a branch name, a link, or the issue as Markdown |
| `o` | Open the issue in the browser |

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
3. Press `enter` to write to Jira, `e` to go back to the form, or `esc` to stop.
4. A secret finding blocks the write. Remove the secret.
5. Save again.
