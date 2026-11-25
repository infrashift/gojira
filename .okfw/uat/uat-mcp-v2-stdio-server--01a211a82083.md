---
x-okfw-id: "01a211a8-2083-762f-ab3c-eea37924e738"
title: "UAT: MCP v2 stdio server"
type: "UAT"
tags:
  - "uat"
  - "mcp"
  - "stdio"
x-okfw-created: "2026-11-25T01:42:40-06:00"
x-okfw-timestamp: "2026-11-25T04:18:32-06:00"
description: "Acceptance test scenarios for MCP 2026-07-28 discovery, tools, resources, and read-only mode."
status: "stable"
---

# UAT: MCP v2 stdio server


This checklist verifies MCP v2 (`2026-07-28`) stdio protocol rules, tool calls, resources, prompts, and read-only safety.

## Acceptance scenarios

1. Send a `server/discover` JSON-RPC 2.0 request to `gojira mcp`.
2. Verify protocol version `2026-07-28` appears.
3. Send `tools/list` to `gojira mcp --read-only`.
4. Verify zero write tools appear.
5. Call `jira_search_jql` and `jira_get_issue`.
6. Verify Markdown issue text returns cleanly.
7. Read `jira://templates/story`.
8. Verify the CUE schema text returns cleanly.
9. Call `jira_render_template` with invalid fields.
10. Verify structured CUE error text returns.
11. Verify `os.Stdout` emits only newline-delimited JSON-RPC frames and `os.Stderr` holds all logs.
12. Call `jira_check_content` with the AWS documentation example access key ID in the Markdown.
13. Verify that the result blocks the write and that the SARIF log has a `whac` run.

Stage 7 of `make uat` runs `gojira mcp --read-only` against a live site. It checks the discovery, the tool list, the resources, and the content check.

## Exit criteria

All automated stdio protocol tests pass under `go test -race ./internal/mcpserver/...` with zero broken frames.

See [ISSUE-003](/issues/issue-003-mcp-v2-stdio-server-tools-resources-and-prompts--01a211a81ff4.md), [ADR-0005](/decisions/adr-0005-mcp-v2-stdio-server-with-read-only-guard--01a211a81f88.md), and [Agents on MCP v2](/use-cases/agent-automation-over-mcp-v2--01a211a8201d.md).
