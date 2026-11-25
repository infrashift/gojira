---
x-okfw-id: "01a211a8-1f5a-76fe-b0e7-bcd27c4cdc7c"
title: "System architecture"
type: "Architecture"
tags:
  - "architecture"
  - "overview"
x-okfw-created: "2026-11-25T01:42:40-06:00"
x-okfw-timestamp: "2026-11-25T04:18:32-06:00"
description: "The binary surfaces, internal packages, and request flow of mcp-jira."
status: "stable"
---

# System architecture


`mcp-jira` compiles into a single Go binary at `cmd/mcp-jira`. Every internal package lives under `internal/` so external modules cannot import internal code. See [ADR-0001](/decisions/adr-0001-strict-internal-go-package-layout--01a211a81f6d.md).

## Surfaces

- **Cobra CLI (`internal/cli`):** Exposes typed subcommands for Jira REST resource groups and a generic `api` subcommand.
- **Terminal interface (`internal/tui`):** Runs Bubble Tea v2, Bubbles v2, and Lip Gloss v2 with dynamic TOML themes. See [ADR-0006](/decisions/adr-0006-dynamic-toml-themes-in-bubble-tea-v2--01a211a81f8f.md).
- **MCP v2 stdio server (`internal/mcpserver`):** Serves stateless MCP `2026-07-28` tools, resources, and prompts over standard input and output. See [MCP v2 stdio server design](/architecture/mcp-v2-stdio-server-design--01a211a81f67.md).

## Shared core packages

- `internal/jira`: Calls Jira Cloud REST API v3, Agile REST API v1.0, and Jira Server REST API v2.
- `internal/templates`: Checks Epic, User Story, Task, and Comment inputs against CUE schemas. See [Markup and template pipeline](/architecture/markup-and-template-pipeline--01a211a81f60.md).
- `internal/markup`: Converts Markdown to ADF v1 JSON or Atlassian Wiki Markup and converts both back to Markdown.
- `internal/config`: Loads XDG TOML settings and environment overrides and writes `config.toml` atomically with mode `0600`.
- `internal/theme` and `internal/styles`: Load built-in palettes and custom TOML theme files and build Lip Gloss v2 styles.
- `internal/assert` and `internal/sanitize`: Enforce NASA Power of 10 assertions and strip ANSI escapes from untrusted text.
