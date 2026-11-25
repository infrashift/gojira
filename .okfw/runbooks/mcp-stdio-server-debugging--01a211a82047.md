---
x-okfw-id: "01a211a8-2047-78a5-8b75-dcf898862ce3"
title: "Debug the MCP stdio server"
type: "Runbook"
tags:
  - "runbook"
  - "mcp"
  - "debugging"
x-okfw-created: "2026-11-25T01:42:40-06:00"
x-okfw-timestamp: "2026-11-25T04:18:32-06:00"
description: "Check stdio frames, inspect stderr logs, and test server discovery."
status: "stable"
---

# Debug the MCP stdio server


Use this runbook to diagnose MCP client startup errors, frame errors, or absent tools in `mcp-jira mcp`.

## Check stdout framing

1. Run `mcp-jira mcp --read-only` with a single `server/discover` JSON-RPC line on stdin.
2. Verify `stdout` contains only valid JSON-RPC 2.0 objects separated by newlines.
3. Verify all diagnostic logs appear on `stderr` only.

## Check missing write tools

1. Inspect the client MCP configuration arguments for `--read-only`.
2. Remove `--read-only` only when the agent workflow requires Jira mutations.

## Check Jira connectivity from the server process

1. Verify the parent MCP host exports `JIRA_BASE_URL`, `JIRA_EMAIL`, and `JIRA_API_TOKEN` (or `JIRA_PAT`).
2. Run `mcp-jira config test` in the same environment to isolate credential errors from MCP transport errors.

See [MCP v2 stdio server design](/architecture/mcp-v2-stdio-server-design--01a211a81f67.md) and [UAT: MCP v2 stdio server](/uat/uat-mcp-v2-stdio-server--01a211a82083.md).
