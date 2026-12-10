---
x-okfw-id: "01a2122c-8976-784b-8698-fe98e101d2eb"
title: "ADR-0012: Content checks with whac and lexiscope"
type: "ADR"
tags:
  - "adr"
  - "security"
  - "ste100"
  - "sarif"
x-okfw-created: "2026-11-25T04:07:18-06:00"
x-okfw-timestamp: "2026-12-09T17:52:10-06:00"
description: "Each write runs whac and lexiscope, merges SARIF 2.1.0 reports, and blocks secrets."
generated:
  by: "claude-code/opus-5-5"
  at: "2026-12-09T17:52:10-06:00"
status: "stable"
---

# ADR-0012: Content checks with whac and lexiscope

**Date:** 2026-11-25

## Context

AI agents create and edit Jira tickets and comments through the MCP server and the CLI. An agent can paste a secret into a ticket by mistake. Ticket text also follows the ASD-STE100 rules of the project. The two scanners, `whac` (secrets) and `lexiscope` (ASD-STE100), keep their Go code in `internal/` packages. Other modules cannot import them.

## Decision

- Run the pinned `whac` and `lexiscope` binaries from `internal/contentcheck`. Do not import their code.
- Write the Markdown to a `0600` file in a private `0700` directory. Remove the directory after the check.
- Run `whac scan --format sarif` and `lexiscope scan --format sarif --sarif-version 2.1.0` at the same time, each with a timeout and an output limit.
- Merge the two reports into one SARIF 2.1.0 log with two runs in `internal/sarif`. Replace the temporary path with a logical URI such as `jira:comment/SCRUM-9/10001`.
- Default modes: `whac = "block"` and `lexiscope = "warn"`. Set them in the `[checks]` table of `config.toml` or with `GOJIRA_CHECK_WHAC` and `GOJIRA_CHECK_LEXISCOPE`.
- Fail closed for secrets. In block mode, the write stops when the `whac` binary is not there or when `whac` fails.
- Never pass `--no-redact`. Reports never contain the secret text.
- Run the check in the service, so the CLI, the MCP server, and the TUI cannot skip it. See [ADR-0013](/decisions/adr-0013-shared-service-layer-for-the-cli-mcp-and-tui--01a2122be786.md).
- Give agents a read-only `jira_check_content` tool and the `author_jira_content` prompt. Agents then fix the text before they write.
- Write each report to `checks.sarif_dir` when the config holds a directory.
- A `--checks warn|off` override needs `checks.allow_override = true`, so an agent cannot turn the checks off by itself.

## Consequences

- A blocked write never reaches Jira. The caller gets the SARIF log.
- SARIF viewers and code scan tools read the saved reports.
- Each write takes up to one more second for the two scans.

## Amendment

[ADR-0017](/decisions/adr-0017-optional-content-check-integrations--01a25d38aeee.md) replaces the default modes, the `[checks]` keys for each tool and the fail-closed rule of this ADR. Each tool is now an optional integration in `[integrations.whac]` or `[integrations.lexiscope]`. Each tool in block mode fails closed.
