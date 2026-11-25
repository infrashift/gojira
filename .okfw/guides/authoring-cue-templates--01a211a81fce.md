---
x-okfw-id: "01a211a8-1fce-71a5-adbb-ba2febe59f6b"
title: "Write CUE templates"
type: "Guide"
tags:
  - "guide"
  - "cue"
  - "templates"
x-okfw-created: "2026-11-25T01:42:40-06:00"
x-okfw-timestamp: "2026-11-25T04:18:32-06:00"
description: "Write or override Epic, User Story, Task, and Comment CUE schemas."
status: "stable"
---

# Write CUE templates


`mcp-jira` embeds built-in CUE schemas for Epic, User Story, Task, and Comment in `internal/templates/schemas/`. See [ADR-0003](/decisions/adr-0003-cuelang-templates-and-markdown-to-adf-conversion--01a211a81f7a.md).

## Override a built-in template

1. Create `$XDG_CONFIG_HOME/mcp-jira/templates/` if the directory does not exist.
2. Copy the base schema with `mcp-jira template show story > ~/.config/mcp-jira/templates/story.cue`.
3. Add project fields or stricter CUE constraints to the schema.
4. Check the schema with `mcp-jira template validate story --data sample.yaml`.
5. Preview Markdown, ADF v1, or Wiki output with `mcp-jira template render story --data sample.yaml`.

## Schema rules

- Every template defines a `markdown` string field for the ticket or comment body.
- Keep field bounds explicit so invalid inputs fail before any Jira API call.
- `internal/templates` reads at most 64 user `.cue` files up to 64 KiB each.
