---
x-okfw-id: "01a211a8-2008-73ef-8da4-463f0e9b0745"
title: "Developer daily workflow"
type: "UseCase"
tags:
  - "use-case"
  - "developer"
  - "tui"
x-okfw-created: "2026-11-25T01:42:40-06:00"
x-okfw-timestamp: "2026-11-25T04:18:32-06:00"
description: "Review assigned sprint tickets, change status, log time, and post template comments."
status: "stable"
---

# Developer daily workflow


Developers check assigned sprint work, update statuses, log time, and post comments inside the terminal.

## Flow

1. Launch `gojira tui` to open the My Work tab.
2. Press `enter` on an assigned ticket to read its Markdown description and acceptance criteria.
3. Press `s` to open the transition chooser.
4. Move the ticket to In Progress.
5. Press `w` to log work time against the active ticket.
6. Press `c` to post a structured status update with the Comment CUE template.
7. Press `y` to copy the issue key or the branch name for local Git work.

See [System architecture](/architecture/system-architecture--01a211a81f5a.md) and [UAT: TUI workflows and dynamic themes](/uat/uat-tui-workflows-and-dynamic-themes--01a211a82064.md).

See [TUI keys and workflows](/guides/tui-keys-and-workflows--01a2123774a9.md) and [ISSUE-005](/issues/issue-005-tui-rework-with-forms-filters-and-glamour-issue-screens--01a21236fa88.md).
