---
x-okfw-id: "01a21237-f0a7-78b3-83fa-25cd88e6bcde"
title: "Live UAT runner and cleanup"
type: "Runbook"
tags:
  - "runbook"
  - "uat"
  - "testing"
x-okfw-created: "2026-11-25T04:19:45-06:00"
x-okfw-timestamp: "2026-11-25T04:19:45-06:00"
description: "Run the live checks against a Jira site and remove the test issues."
generated:
  by: "claude-code/opus-5-5"
  at: "2026-11-25T04:19:45-06:00"
---

# Live UAT runner and cleanup

# Live UAT runner and cleanup

The live checks use a real Jira site. They create issues with the label `mcp-jira-uat` and remove them at the end.

## Setup

1. Put the API token in `~/.config/acp-test/jira.token`, or set `JIRA_API_TOKEN`.
2. Set `JIRA_BASE_URL` and `JIRA_EMAIL`, or use the defaults in `scripts/uat.sh`.
3. Set `UAT_PROJECT` (default `SCRUM`) and `UAT_BOARD` (default `1`).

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

1. Start the TUI in `tmux` with a fixed size: `tmux new-session -d -s mj -x 140 -y 44 'mcp-jira tui'`.
2. Send keys with `tmux send-keys -t mj`. Read the screen with `tmux capture-pane -t mj -p`.
3. Follow [UAT: TUI workflows and dynamic themes](/uat/uat-tui-workflows-and-dynamic-themes--01a211a82064.md).
4. Remove the test issues with `make uat-clean`, or delete issues with the label `mcp-jira-uat`.

## Problems

- HTTP 410 from search: the client uses `/search/jql` on Jira Cloud. Set `deployment = "cloud"` when the site uses a custom domain.
- New issues do not show at once: Jira search needs a few seconds. The TUI reads the lists again after 2 seconds.
- See [Rate limits and API errors](/runbooks/rate-limit-and-api-troubleshooting--01a211a82039.md).
