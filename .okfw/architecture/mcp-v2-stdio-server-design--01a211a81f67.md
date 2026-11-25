---
x-okfw-id: "01a211a8-1f67-758d-a3a7-bd1163296b63"
title: "MCP v2 stdio server design"
type: "Architecture"
tags:
  - "architecture"
  - "mcp"
  - "stdio"
x-okfw-created: "2026-11-25T01:42:40-06:00"
x-okfw-timestamp: "2026-11-25T04:18:32-06:00"
description: "How gojira serves stateless MCP 2026-07-28 tools, resources, and prompts over stdio."
status: "stable"
---

# MCP v2 stdio server design


`gojira mcp` runs a local stdio server that conforms to the Model Context Protocol v2 (`2026-07-28`) standard. See [ADR-0005](/decisions/adr-0005-mcp-v2-stdio-server-with-read-only-guard--01a211a81f88.md).

## Transport and framing

- The server uses `github.com/modelcontextprotocol/go-sdk` with `StdioTransport`.
- `os.Stdout` carries only newline-delimited JSON-RPC 2.0 frames.
- `os.Stderr` carries all diagnostic logs through `log/slog`.
- The server handles `server/discover` and stateless requests for `2026-07-28`, and keeps backward compatibility for `2025-*` clients.

## Capabilities

- **Tools:** Search JQL, read issues, boards, sprints, epics, and template schemas, render CUE templates, and check content. Write tools mutate Jira when they stay active. Each tool has read-only, destructive, and idempotent hints.
- **Resources:** Expose `jira://issue/{key}`, `jira://project/{key}`, `jira://sprint/{id}`, and `jira://templates/{name}` as Markdown, JSON (projects), or CUE text. See [MCP tools, resources, and prompts](/guides/mcp-tools-resources-and-prompts--01a21241708c.md).
- **Prompts:** `author_jira_content` guides authors to write content that passes the content checks. Other prompts draft Epics, User Stories, Tasks, comments, sprint standup summaries, and backlog triage.

## Writes and content checks

Each write tool calls `internal/service`. The service runs the `whac` and `lexiscope` content checks before it calls Jira. A blocked write returns the SARIF findings with `isError`. The read-only `jira_check_content` tool runs the same checks with no write. See [ADR-0012](/decisions/adr-0012-content-checks-with-whac-and-lexiscope--01a2122c8976.md) and [ADR-0013](/decisions/adr-0013-shared-service-layer-for-the-cli-mcp-and-tui--01a2122be786.md).

## Read-only guard

The `--read-only` flag on `gojira mcp` omits every write tool from discovery and dispatch. See [Run agents over MCP v2](/use-cases/agent-automation-over-mcp-v2--01a211a8201d.md).
