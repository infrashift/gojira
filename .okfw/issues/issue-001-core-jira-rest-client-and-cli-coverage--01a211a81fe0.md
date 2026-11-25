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


**State:** Done. Commit 15c8a6c shipped the first version.

## Scope

Build `internal/jira` and `internal/cli` to cover Jira Cloud REST API v3, Jira Server REST API v2, and Jira Software Agile REST API v1.0.

## Deliverables

- Typed REST methods for issues, comments, worklogs, attachments, links, transitions, search, projects, users, groups, fields, workflows, dashboards, filters, webhooks, and audit.
- Agile v1.0 methods for boards, sprints, backlog, and epics.
- Bounded retry logic for HTTP `429` (`Retry-After`) and `503`.
- Generic `gojira api <METHOD> <path>` command for 100% REST endpoint coverage.
- Table-driven `httptest` unit tests in `internal/jira` and `internal/cli`.

See [UAT: CLI and REST API](/uat/uat-cli-and-rest-api--01a211a82055.md).

## Status (2026-11-25)

- The work is on `main`. No version has a release yet, so `CHANGELOG.md` lists the later changes under `[Unreleased]`.
- `internal/jira` has no typed methods for groups, workflows, webhooks, and audit. The `gojira api` command reaches these endpoints.
- The client retries HTTP `429` for each method. It retries HTTP `502`, `503`, and `504` only for idempotent methods.
- Later work added search pages with `nextPageToken`, custom field discovery by name, partial updates with clears, comment edit, and transition fields.
