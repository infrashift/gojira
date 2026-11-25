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

1. Run `mcp-jira config test`.
2. Verify HTTP 200 user profile output.
3. Run `mcp-jira search "project = <KEY> ORDER BY updated DESC" --output json`.
4. Verify valid paginated JSON output.
5. Run `mcp-jira issue get <KEY> --output markdown`.
6. Verify clean Markdown description output.
7. Run `mcp-jira board list` and `mcp-jira sprint list <BOARD_ID>`.
8. Verify Agile v1.0 records render.
9. Run `mcp-jira api GET /rest/api/3/serverInfo`.
10. Verify raw REST endpoint access succeeds.
11. Run `mcp-jira issue transition <KEY> "<STATUS>"`.
12. Verify Jira records the transition.

## Automated live UAT runner

1. Run `make uat` or `zmake uat` to execute live UAT against the `infrashift` (`SCRUM`) space and clean up automatically.
2. Run `UAT_KEEP=1 make uat` or `scripts/uat.sh run --keep` to keep the created Jira objects for manual review.
3. Run `make uat-clean` or `zmake uat-clean` to delete all kept `mcp-jira-uat` Jira objects after review.

## Exit criteria

Every command exits zero on valid input, returns clear error text on invalid input, and obeys `--output` formats.

See [ISSUE-001](/issues/issue-001-core-jira-rest-client-and-cli-coverage--01a211a81fe0.md) and [Live UAT runner and cleanup](/runbooks/live-uat-runner-and-cleanup--01a21237f0a7.md).
