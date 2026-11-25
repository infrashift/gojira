---
x-okfw-id: "01a211a8-2039-76c8-a55b-160ad7036c8e"
title: "Troubleshoot rate limits and API errors"
type: "Runbook"
tags:
  - "runbook"
  - "jira"
  - "troubleshooting"
x-okfw-created: "2026-11-25T01:42:40-06:00"
x-okfw-timestamp: "2026-11-25T04:18:32-06:00"
description: "Diagnose Jira HTTP 429 rate limits, auth failures, and ADF schema errors."
status: "stable"
---

# Troubleshoot rate limits and API errors


Use this runbook when Jira API requests fail with HTTP `401`, `403`, `400`, `429`, or `503`.

## HTTP 429 rate limit

- `internal/jira` reads the `Retry-After` header and retries up to three times with bounded backoff.
- Reduce page sizes or narrow JQL filters when repeated `429` responses persist.

## HTTP 502, 503, or 504 gateway error

- `internal/jira` retries these responses only for idempotent methods, such as `GET` and `PUT`.
- A `POST` gets no retry, because Jira can apply the request before the gateway fails.
- Check the result in Jira before you send a failed create again.

## HTTP 401 or 403 authentication error

1. Run `gojira config show` to inspect the active profile, base URL, and auth mode.
2. Verify `JIRA_API_TOKEN` or `JIRA_PAT` matches the target tenant.
3. Verify the Jira user holds project permissions for the target operation.

## HTTP 400 ADF rejection error

1. Verify `api_version` matches the target Jira type (`3` for Cloud, `2` for Server).
2. Run `gojira template render <name> --format adf --data <file>` to inspect the ADF JSON tree.
3. Verify no empty required fields or unsupported custom field shapes appear in the payload.

See [Markup and template pipeline](/architecture/markup-and-template-pipeline--01a211a81f60.md).

See [ADR-0010](/decisions/adr-0010-jira-field-discovery-and-site-type--01a2122c89a3.md) and [Live UAT runner and cleanup](/runbooks/live-uat-runner-and-cleanup--01a21237f0a7.md).
