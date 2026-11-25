---
x-okfw-id: "01a211a8-1fe0-7c68-9147-305b621d1b87"
title: "ISSUE-001: Core Jira REST client and CLI coverage"
type: "issue"
x-okfw-kind: "issue"
tags:
  - "issue"
  - "jira"
  - "cli"
x-okfw-created: "2026-11-25T01:42:40-06:00"
x-okfw-timestamp: "2026-11-25T04:18:32-06:00"
description: "Build typed REST v3, REST v2, Agile v1.0 methods and the generic api subcommand."
status: "stable"
---

# ISSUE-001: Core Jira REST client and CLI coverage


**State:** Done. Commit 87b9717 shipped the first version.

## Scope

Build `internal/jira` and `internal/cli` to cover Jira Cloud REST API v3, Jira Server REST API v2, and Jira Software Agile REST API v1.0.

## Deliverables

- Typed REST methods for issues, comments, worklogs, attachments, links, transitions, search, projects, users, groups, fields, workflows, dashboards, filters, webhooks, and audit.
- Agile v1.0 methods for boards, sprints, backlog, and epics.
- Bounded retry logic for HTTP `429` (`Retry-After`) and `503`.
- Generic `mcp-jira api <METHOD> <path>` command for 100% REST endpoint coverage.
- Table-driven `httptest` unit tests in `internal/jira` and `internal/cli`.

See [UAT: CLI and REST API](/uat/uat-cli-and-rest-api--01a211a82055.md).
