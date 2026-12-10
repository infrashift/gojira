---
x-okfw-id: "01a25d38-aeee-7f17-8048-229259302c33"
title: "ADR-0017: Optional content check integrations"
type: "ADR"
tags:
  - "adr"
  - "security"
  - "ste100"
  - "config"
x-okfw-created: "2026-12-09T17:52:05-06:00"
x-okfw-timestamp: "2026-12-09T17:52:05-06:00"
description: "The whac and lexiscope checks run only when config.toml enables them. Each fails closed in block mode."
generated:
  by: "claude-code/opus-5-5"
  at: "2026-12-09T17:52:05-06:00"
---

# ADR-0017: Optional content check integrations

# ADR-0017: Optional content check integrations

**Date:** 2026-12-09

This ADR changes part of [ADR-0012](/decisions/adr-0012-content-checks-with-whac-and-lexiscope--01a2122c8976.md). The scan, the SARIF merge and the service layer rules of ADR-0012 stay the same.

## Context

In gojira 0.1.0, whac had the default mode `block`. A new install with no `whac` binary stopped each Jira write. The error was only `whac not found`. It did not tell where gojira looked or how to correct the problem. lexiscope in `block` mode did not stop a write when the binary was not there. So the operator got a different result from each tool.

## Decision

- Each tool is an optional integration with its own table: `[integrations.whac]` and `[integrations.lexiscope]`.
- A tool runs only when its table sets `enabled = true`. With no integration, gojira writes with no check, and the report shows `unchecked`.
- A table that has settings must also have the `enabled` key. So no tool is on or off by accident.
- The keys of each table are `enabled`, `mode` (`block` or `warn`), `bin` and the settings of the tool. The default mode of whac is `block`. The default mode of lexiscope is `warn`.
- `[checks]` keeps only `sarif_dir` and `allow_override`. An old per-tool key in `[checks]` stops the config load. The error gives the new key.
- `GOJIRA_CHECK_WHAC` and `GOJIRA_CHECK_LEXISCOPE` accept `block`, `warn` or `off`. `block` and `warn` enable the integration. `off` disables it.
- Each tool in `block` mode fails closed. When the tool cannot run, the write stops and the report holds the failure in `errors`.
- A not-found error names the tool, tells where gojira looked, and gives three corrections: install the tool, set `bin`, or set `enabled = false`.
- The `--checks warn|off` override changes only the enabled tools. It never enables a tool.

## Consequences

- gojira works with no scanner installed.
- Secret scans are opt-in. A team that needs them must enable `[integrations.whac]`.
- A 0.1.0 config with per-tool keys in `[checks]` must move them. The load error names each new key.
- The MCP result for a tool failure tells the agent not to try again, because the operator must correct the setup.
