---
x-okfw-id: "01a211a8-201d-757d-bcaa-d2d1e7dc0444"
title: "Run agents over MCP v2"
type: "UseCase"
tags:
  - "use-case"
  - "mcp"
  - "agent"
x-okfw-created: "2026-11-25T01:42:40-06:00"
x-okfw-timestamp: "2026-11-25T04:18:32-06:00"
description: "Connect an AI agent to gojira over stdio to search, read, and update Jira safely."
status: "stable"
---

# Run agents over MCP v2


An AI agent spawns `gojira mcp` as a local stdio subprocess to inspect and update Jira tickets safely.

## Flow

1. Configure the agent MCP client to run `gojira mcp` or `gojira mcp --read-only`.
2. Call `server/discover` to inspect protocol version `2026-07-28`. Call `tools/list` to get the available tools.
3. Call `jira_search_jql` or read `jira://issue/{key}` to fetch ticket context as Markdown.
4. Call `jira_render_template` to verify CUE constraints before a write call.
5. Call `jira_check_content` to run the whac and lexiscope checks before a write call.
6. When writes stay active, call `jira_create_from_template` or `jira_add_comment` to update Jira.

See [MCP v2 stdio server design](/architecture/mcp-v2-stdio-server-design--01a211a81f67.md) and [Debug the MCP stdio server](/runbooks/mcp-stdio-server-debugging--01a211a82047.md).
