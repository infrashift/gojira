---
x-okfw-id: "01a21237-f0a7-78b3-83fa-25cd88e6bcde"
title: "Live UAT runner and cleanup"
type: "Runbook"
tags:
  - "runbook"
  - "uat"
  - "testing"
x-okfw-created: "2026-11-25T04:19:45-06:00"
x-okfw-timestamp: "2026-11-25T08:20:18-06:00"
description: "Run the live checks against a Jira site and remove the test issues."
generated:
  by: "claude-code/opus-5-5"
  at: "2026-11-25T08:20:18-06:00"
---

# Live UAT runner and cleanup

The live checks use a real Jira site. They create issues with the label `gojira-uat` and remove them at the end.

## Setup

1. Put the API token in `~/.config/gojira/jira.token`, or set `JIRA_API_TOKEN`. Set `JIRA_TOKEN_FILE` for a different token file.
2. Put `JIRA_BASE_URL` and `JIRA_EMAIL` in `.uat.env` at the repository root. Git ignores this file, so the site and the account stay out of the repository.
3. Set `UAT_PROJECT` (default `SCRUM`) and `UAT_BOARD` (default `1`).

## Fixture project

The TUI check needs a second project with more boards. It also needs a workflow that asks for a resolution. `scripts/uat-fixtures.sh` makes these objects, and they stay in Jira.

1. Run `make uat-fixtures` or `zmake uat-fixtures`. You need a Jira administrator account.
2. Run the command again at any time. It makes only the objects that are not there.

The script makes these objects:

- The project `OPS` ("gojira UAT Ops"). It is company-managed.
- The issue type scheme "gojira UAT issue types" with Epic, Story, Task, and Subtask.
- The workflow scheme "gojira UAT classic workflow". It uses the Jira system workflow `jira`. The "Resolve Issue" and "Close Issue" transitions ask for a resolution.
- The resolutions `Won't Do` and `Duplicate`.
- The boards "OPS scrum board" and "OPS kanban board", with one active sprint and one future sprint.
- Sample issues with the label `gojira-fixture`: an epic, stories, tasks, a subtask, one resolved task, and backlog items.
- The task "Resolve and reopen from the TUI tests". The TUI check resolves it and then reopens it.

The default permission scheme gives the delete permission only to the project Administrators role. The script adds the current account to that role in `OPS` only.

`make uat-clean` searches only `UAT_PROJECT`. It does not delete the fixtures. The TUI check does not create or delete issues in `OPS`.

## CLI and MCP UAT

1. Run `make uat` or `zmake uat`.
2. To keep the issues for a manual check, run `make uat UAT_KEEP=1`.
3. Run `make uat-clean` to remove kept issues and the local state file `.uat-state.json`.

## Live Go tests

Run this command:

```sh
JIRA_BASE_URL=... JIRA_EMAIL=... JIRA_API_TOKEN=... UAT_PROJECT=SCRUM \
  go test -tags live -run Live ./internal/jira
```

The read test checks field discovery, search pages, statuses, issue types, users, edit metadata, and transitions. The write test creates an epic and a task. It sets and clears the parent, points, due date, and assignee. It edits a comment and deletes both issues.

## TUI check

1. Run `scripts/uat.sh tui`. The script drives the TUI in `tmux` and checks the results with the CLI.
2. Stage 8 switches to the `OPS` boards and resolves the fixture task with the resolution form. The script skips this stage when the fixture task is not there.
3. For a manual check, start the TUI in `tmux` with a fixed size: `tmux new-session -d -s mj -x 140 -y 44 'gojira tui'`.
4. Send keys with `tmux send-keys -t mj`. Read the screen with `tmux capture-pane -t mj -p`.
5. Follow [UAT: TUI workflows and dynamic themes](/uat/uat-tui-workflows-and-dynamic-themes--01a211a82064.md).

## Problems

- HTTP 410 from search: the client uses `/search/jql` on Jira Cloud. Set `deployment = "cloud"` when the site uses a custom domain.
- New issues do not show at once: Jira search needs a few seconds. The TUI reads the lists again after 2 seconds.
- HTTP 403 on an `OPS` delete: the account is not in the project Administrators role. Run `make uat-fixtures` again. Jira can need a few seconds to apply the role.
- See [Rate limits and API errors](/runbooks/rate-limit-and-api-troubleshooting--01a211a82039.md).
