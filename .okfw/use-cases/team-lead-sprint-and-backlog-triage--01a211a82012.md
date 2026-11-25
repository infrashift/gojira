---
x-okfw-id: "01a211a8-2012-77aa-b59d-b36d090d442d"
title: "Team lead sprint and backlog triage"
type: "UseCase"
tags:
  - "use-case"
  - "team-lead"
  - "sprint"
x-okfw-created: "2026-11-25T01:42:40-06:00"
x-okfw-timestamp: "2026-11-25T04:18:32-06:00"
description: "Inspect sprint progress, triage unassigned issues, review epics, and create stories."
status: "stable"
---

# Team lead sprint and backlog triage


Development team leads review sprint health, unblock work, groom the backlog, and track epic delivery.

## Flow

1. Press `2` in `gojira tui` to open the Sprint tab. View the done count and the story points of the active sprint.
2. Press `S` and select the `blocked` or `review` preset.
3. Press `3` to open the Backlog tab. Press `f`, then select Assignee and Unassigned.
4. Press `4` to open the Epics tab and view the epic progress bars.
5. On a list row, press `a` to assign an owner, or press `p` to move the ticket into a sprint.
6. Press `n` to create a new Epic, Story, or Task through a CUE template.

See [Write CUE templates](/guides/authoring-cue-templates--01a211a81fce.md) and [UAT: TUI workflows and dynamic themes](/uat/uat-tui-workflows-and-dynamic-themes--01a211a82064.md).

See [TUI keys and workflows](/guides/tui-keys-and-workflows--01a2123774a9.md) and [ISSUE-005](/issues/issue-005-tui-rework-with-forms-filters-and-glamour-issue-screens--01a21236fa88.md).
