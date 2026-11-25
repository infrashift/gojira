---
x-okfw-id: "01a211a8-1f88-7d5f-ac29-ee8871436b67"
title: "ADR-0005: MCP v2 stdio server with read-only guard"
type: "ADR"
tags:
  - "adr"
  - "mcp"
  - "security"
x-okfw-created: "2026-11-25T01:42:40-06:00"
x-okfw-timestamp: "2026-11-25T04:18:32-06:00"
description: "Serve MCP 2026-07-28 over stdio with stderr logs and an optional read-only flag."
status: "stable"
---

# ADR-0005: MCP v2 stdio server with read-only guard


**Status:** Accepted
**Date:** 2026-11-25

## Context

AI agents connect to local MCP servers over stdio. Protocol version `2026-07-28` introduces stateless requests and `server/discover`. Stray bytes on `os.Stdout` break JSON-RPC frames.

## Decision

- Use `github.com/modelcontextprotocol/go-sdk` with `StdioTransport`.
- Direct every log handler strictly to `os.Stderr`.
- Expose Jira tools, resources, and prompts under `mcp-jira mcp`.
- Support `--read-only` to omit every write tool from discovery and dispatch.

## Consequences

- Agents inspect capabilities through `server/discover` and call Jira operations cleanly over stdio.
- Teams can grant read-only Jira access to review agents without risk of unintended writes.
- See [MCP v2 stdio server design](/architecture/mcp-v2-stdio-server-design--01a211a81f67.md).
