---
x-okfw-id: "01a211a8-2055-7851-a6c7-20fb25b56d4f"
title: "UAT: CLI and REST API"
type: "UAT"
tags:
  - "uat"
  - "cli"
  - "api"
x-okfw-created: "2026-11-25T01:42:40-06:00"
x-okfw-timestamp: "2026-11-25T04:18:32-06:00"
description: "Acceptance test scenarios for typed CLI commands, pagination, and generic api calls."
status: "stable"
---

# UAT: CLI and REST API


This checklist verifies CLI ergonomics, REST API v3 and v2 support, Agile v1.0 endpoints, and the generic `api` command.

## Acceptance scenarios

1. Run `gojira config test`.
2. Verify HTTP 200 user profile output.
3. Run `gojira search "project = <PROJECT> ORDER BY updated DESC" --output json`.
4. Verify valid paginated JSON output.
5. Run `gojira issue get <KEY> --output markdown`.
6. Verify clean Markdown description output.
7. Run `gojira board list` and `gojira sprint list <BOARD_ID>`.
8. Verify Agile v1.0 records render.
9. Run `gojira api GET /rest/api/3/serverInfo`.
10. Verify raw REST endpoint access succeeds.
11. Run `gojira issue transition <KEY> "<TRANSITION>"`.
12. Verify Jira records the transition.

## Write scenarios

1. Run `gojira issue create -t Task -s "<SUMMARY>" --label gojira-uat --points 2 --no-template`.
2. Run `gojira issue update <KEY> --points 5 --due 2026-12-31`. Then run `gojira issue update <KEY> --clear due --clear points`.
3. Verify that Jira shows the values and then shows no values.
4. Run `gojira comment add <KEY> --body "<TEXT>"`. Run `gojira comment edit <KEY> <ID> --body "<NEW TEXT>"`.
5. Run `gojira search --assignee me --sprint active --status "In Progress"`.
6. Run `gojira search --label gojira-uat --limit 1 -o json`. Give `next_page_token` to `--cursor`. Verify the second page.
7. Run `gojira search --preset nope`. Verify an error.
8. Follow [Agent workflow: create tickets from templates](/guides/agent-workflow-create-tickets-from-templates--01a2124170b1.md). Verify exit code 2 for bad template data and exit code 3 for a secret.

## Automated live UAT runner

The runner reads `JIRA_BASE_URL` and `JIRA_EMAIL` from the environment or from the file `.uat.env` at the root of the repository. Git ignores `.uat.env`. The API token comes from `JIRA_API_TOKEN`, or from the file that `JIRA_TOKEN_FILE` names. The default token file is `~/.config/gojira/jira.token`.

1. Run `make uat` or `zmake uat` to run the live UAT against the `SCRUM` project. The runner removes its issues at the end.
2. Run `scripts/uat.sh tui` to drive the TUI in `tmux`.
3. Run `UAT_KEEP=1 make uat` or `scripts/uat.sh run --keep` to keep the created Jira objects for manual review.
4. Run `make uat-clean` or `zmake uat-clean` to delete all kept `gojira-uat` Jira objects after review.

## Exit criteria

Every command exits zero on valid input, returns clear error text on invalid input, and obeys `--output` formats.

See [ISSUE-001](/issues/issue-001-core-jira-rest-client-and-cli-coverage--01a211a81fe0.md) and [Live UAT runner and cleanup](/runbooks/live-uat-runner-and-cleanup--01a21237f0a7.md).
