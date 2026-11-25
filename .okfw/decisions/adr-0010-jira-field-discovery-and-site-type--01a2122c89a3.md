---
x-okfw-id: "01a2122c-89a3-7503-9a3a-e29a8a63ed59"
title: "ADR-0010: Jira field discovery and site type"
type: "ADR"
tags:
  - "adr"
  - "jira"
  - "config"
x-okfw-created: "2026-11-25T04:07:18-06:00"
x-okfw-timestamp: "2026-11-25T04:18:32-06:00"
description: "The client finds custom field IDs by name and picks Cloud or Server payloads."
generated:
  by: "claude-code/opus-5-5"
  at: "2026-11-25T04:07:18-06:00"
status: "stable"
---

# ADR-0010: Jira field discovery and site type

# ADR-0010: Jira field discovery and site type

**Date:** 2026-11-25

## Context

The client used the fixed field `customfield_10016` for story points and had no sprint field. Each Jira site uses its own custom field IDs. Team-managed projects use "Story point estimate". Company-managed projects often use "Story Points". Jira Server and Data Center also use user names, while Jira Cloud uses account IDs. Jira Cloud removed `GET /rest/api/3/search` (HTTP 410).

## Decision

- `jira.FieldMap` holds the story point and sprint field IDs. The defaults are `customfield_10016` and `customfield_10020`.
- `Client.DiscoverFields` reads `/field` and matches custom fields by name: "Story point estimate", then "Story Points", then "Story points", and "Sprint".
- Profile keys `story_points_field` and `sprint_field` override the discovered IDs.
- Issues keep custom field values in `IssueFields.Custom`. The client copies points and sprints into typed fields.
- The profile key `deployment` (or `JIRA_DEPLOYMENT`) selects `cloud` or `server`. With no value, REST v3 and `atlassian.net` hosts select `cloud`.
- Cloud search uses `POST /search/jql` with `nextPageToken`. Server search uses `POST /search` with `startAt`.
- Cloud user payloads use `accountId`. Server user payloads use `name`.

## Consequences

- Story points and sprints work on team-managed and company-managed projects.
- A live test (`go test -tags live ./internal/jira`) checks discovery and pages on the SCRUM site.
