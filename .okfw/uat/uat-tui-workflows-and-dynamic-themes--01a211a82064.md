---
x-okfw-id: "01a211a8-2064-72da-b76d-41f73ce71590"
title: "UAT: TUI workflows and dynamic themes"
type: "UAT"
tags:
  - "uat"
  - "tui"
  - "themes"
x-okfw-created: "2026-11-25T01:42:40-06:00"
x-okfw-timestamp: "2026-11-25T07:44:15-06:00"
description: "Acceptance test scenarios for developer views, team lead views, and runtime theme files."
status: "stable"
---

# UAT: TUI workflows and dynamic themes

This checklist verifies the TUI of [ISSUE-005](/issues/issue-005-tui-rework-with-forms-filters-and-glamour-issue-screens--01a21236fa88.md) against a live Jira site. It covers the [developer workflow](/use-cases/developer-daily-workflow--01a211a82008.md) and the [team lead workflow](/use-cases/team-lead-sprint-and-backlog-triage--01a211a82012.md). Use issues with the label `gojira-uat`. The runbook [Live UAT runner](/runbooks/live-uat-runner-and-cleanup--01a21237f0a7.md) describes the setup and the cleanup.

## Read scenarios

1. Run `gojira tui`. Verify the header, the five tabs, the status bar, and the help line.
2. Press `1` to `5`. Verify that each tab shows a table with colored status values.
3. On the Sprint tab, verify the sprint name, the goal, the done count, and the points.
4. On the Epics tab, verify a progress bar for each epic.
5. Press `enter` on an issue. Verify the metadata pills, the glamour description, the child issues, and the comments.
6. Press `]` and `[`. Verify that the selected comment changes.
7. Press `enter` on the issue screen. Open a child issue. Press `esc` to go back.
8. Press `v`. Verify that `glow` shows the issue. Quit `glow` and verify that the TUI comes back.

## Filter scenarios

1. Press `f`, then select Assignee and Me. Verify the `assignee:me` chip.
2. Press `f`, then select Status. Toggle two statuses. Verify that the list shows only those statuses.
3. Press `f`, then select Sprint and Active sprint.
4. Press `/` and type a word. Verify that the list shows only the rows with that word.
5. Press `F`. Verify that all filters go away.
6. Press `:` and type JQL. Press `S` and select a preset.

## Write scenarios

1. On the Epics tab, select an epic and press `n`. Select a story template. Verify that the form shows the project and the epic key.
2. Fill the fields. Use `ctrl+e` once to edit a field in `$EDITOR`. Press `ctrl+s`.
3. In the Jira fields form, select Me and the active sprint. Press `ctrl+s`.
4. In the preview, verify the rendered Markdown and the content check result. Press `enter`.
5. Verify in Jira that the issue has the parent, the assignee, the sprint, and the label.
6. Open the issue and press `e`. Change the summary and the points. Verify that only these fields change.
7. Press `c` and select a comment template. Post it.
8. Press `]`, then `E`. Change the comment.
9. Press `ctrl+s`, then `enter`, to save the comment.
10. Press `c` and type a sentence with a modal verb and the passive voice. Verify the lexiscope warnings in the preview.
11. Press `c` and type the AWS documentation example access key ID. Verify that the preview blocks the write and that the key shows masked.
12. Press `s`, `a`, `m`, `p`, and `P`. Verify the transition, the assignee, the sprint, and the parent epic.
13. Press `w` and log 15m.
14. Press `x` on a comment and `D` on the issue. Verify that each delete needs the typed key.

## Board and transition scenarios

Run `make uat-fixtures` first. It makes the `OPS` project with a Scrum board, a Kanban board, and sample issues.

1. Press `b`. The chooser must show each board with its project key and its board type. A dot must mark the current board.
2. Select "OPS scrum board". Verify that the header shows `OPS` and the board name, and that the filters are clear.
3. Verify that the Sprint tab shows "OPS Sprint 1" and a done count of 1/4. Verify that the Epics tab shows the epic with 1/4 done.
4. Select "OPS kanban board". Verify that the Sprint tab shows "open sprints", because a Kanban board has no sprints.
5. Press `s` on an `OPS` task. The chooser must show the hint "asks for a resolution" for "Resolve Issue" and for "Close Issue".
6. Select "Resolve Issue". Press `ctrl+s` with no resolution. Verify the field error "Choose one option.".
7. Select `Won't Do`. Type a comment. Press `ctrl+s`. Verify the status, the resolution, and the comment in Jira.
8. Reopen the task. The `SCRUM` project is team-managed and has no transition screens, so its chooser shows no resolution hint.

## Theme and access scenarios

1. Put a new `.toml` file in `$XDG_CONFIG_HOME/gojira/themes/`. Press `T`. Verify the live preview. Press `enter` to save.
2. Press `t`. Verify that the next theme shows and saves.
3. Run `NO_COLOR=1 gojira tui`. Verify that the selection and the errors stay easy to see.
4. Run `gojira tui --read-only`. Verify that the write keys do nothing and do not show in the help. Verify that `b` still switches the board.
5. Make the terminal smaller than 60x12. Verify the size message.
6. Make the terminal 80x24. Verify that the header stays on the first row.
7. Click a tab. Click a row two times. Verify that the tab changes and that the issue opens.
8. Open a chooser. Turn the wheel. Verify that the cursor moves.
9. Run `gojira tui --no-mouse`. Verify that a Shift-free drag selects text in the terminal.

## Automated stages

`scripts/uat.sh tui` runs the TUI in tmux in 10 stages. It creates a story from a template, posts a comment, and opens the filter menu. Then it switches the board and opens the transition chooser. Stage 8 switches to the Kanban and Scrum boards of the `OPS` fixture project. Then it resolves a fixture task as `Won't Do` with the resolution form, and reopens the task. Stage 9 clicks a tab and a row with SGR mouse codes. Stage 10 checks that the screen fits an 80x24 terminal. The stages delete their `gojira-uat` issues at the end, unless `UAT_KEEP=1`. `make uat-fixtures` makes the fixture project; see [Live UAT runner and cleanup](/runbooks/live-uat-runner-and-cleanup--01a21237f0a7.md). [TUI golden screen tests](/development-case/tui-golden-screen-tests--01a2129dbf23.md) cover each screen without a Jira site.

## Exit criteria

- No broken terminal escapes and no panics.
- No write reaches Jira when whac finds a secret.
- Config saves are atomic with mode `0600`.
- No screen has more rows than the terminal.
