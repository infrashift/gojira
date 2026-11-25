---
x-okfw-id: "01a211a8-1f7a-7e9b-9577-1e3b36538b88"
title: "ADR-0003: CUElang templates and Markdown to ADF conversion"
type: "ADR"
tags:
  - "adr"
  - "cue"
  - "markdown"
  - "adf"
x-okfw-created: "2026-11-25T01:42:40-06:00"
x-okfw-timestamp: "2026-11-25T04:18:32-06:00"
description: "Author ticket bodies in Markdown inside CUE schemas and convert them to ADF v1 or Wiki Markup."
status: "stable"
---

# ADR-0003: CUElang templates and Markdown to ADF conversion


**Status:** Accepted
**Date:** 2026-11-25

## Context

Jira Cloud REST API v3 rejects raw Markdown strings and requires ADF v1 JSON. Jira Server REST API v2 requires Atlassian Wiki Markup. Developers and agents prefer to write clean Markdown inside structured ticket templates.

## Decision

- Define `#Epic`, `#UserStory`, `#Task`, and `#Comment` schemas in CUE under `internal/templates/schemas/`.
- Allow local CUE overrides under `$XDG_CONFIG_HOME/mcp-jira/templates/`.
- Evaluate concrete template values with `cuelang.org/go` to produce canonical Markdown and structured Jira fields.
- Convert Markdown to ADF v1 JSON for REST API v3 and to Wiki Markup for REST API v2 inside `internal/markup`.
- Convert ADF v1 and Wiki Markup back to Markdown when the client reads tickets and comments.

## Consequences

- One template definition works across Jira Cloud, Jira Server, the CLI, the TUI, and the MCP server.
- CUE catches absent acceptance criteria, bad priorities, and empty summaries before any HTTP request runs.
- See [Markup and template pipeline](/architecture/markup-and-template-pipeline--01a211a81f60.md).
