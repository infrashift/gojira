---
x-okfw-id: "01a211a8-1ff4-7836-ab1a-a15ec6336cba"
title: "ISSUE-003: MCP v2 stdio server tools, resources, and prompts"
type: "issue"
x-okfw-kind: "issue"
tags:
  - "issue"
  - "mcp"
  - "stdio"
x-okfw-created: "2026-11-25T01:42:40-06:00"
x-okfw-timestamp: "2026-11-25T04:18:32-06:00"
description: "Serve Jira operations over MCP 2026-07-28 stdio with read-only mode support."
status: "stable"
---

# ISSUE-003: MCP v2 stdio server tools, resources, and prompts


**State:** Done. Commit 87b9717 shipped the first version.

## Scope

Build `internal/mcpserver` with `github.com/modelcontextprotocol/go-sdk` over `StdioTransport` for MCP v2 (`2026-07-28`).

## Deliverables

- Stateless request dispatch and `server/discover` support.
- Read and write Jira tools, Markdown and CUE resources, and workflow prompts.
- `--read-only` flag to exclude write tools.
- Strict `os.Stderr` logging with zero non-JSON-RPC writes on `os.Stdout`.
- End-to-end stdio JSON-RPC unit tests.

See [ADR-0005](/decisions/adr-0005-mcp-v2-stdio-server-with-read-only-guard--01a211a81f88.md) and [UAT: MCP v2 stdio server](/uat/uat-mcp-v2-stdio-server--01a211a82083.md).
