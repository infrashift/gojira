---
x-okfw-id: "01a2122c-89b3-7144-9e98-35cd1fc138c8"
title: "ADR-0011: CUE templates drive TUI forms and agent schemas"
type: "ADR"
tags:
  - "adr"
  - "cue"
  - "templates"
  - "tui"
  - "agents"
x-okfw-created: "2026-11-25T04:07:18-06:00"
x-okfw-timestamp: "2026-11-25T04:18:32-06:00"
description: "The TUI builds forms and agents get JSON Schema from each CUE template."
generated:
  by: "claude-code/opus-5-5"
  at: "2026-11-25T04:07:18-06:00"
status: "stable"
---

# ADR-0011: CUE templates drive TUI forms and agent schemas

# ADR-0011: CUE templates drive TUI forms and agent schemas

**Date:** 2026-11-25

## Context

The CUE templates for epics, stories, tasks, and comments existed, but only the CLI used them. Users could add their own templates. The TUI needed forms for the template fields. AI agents needed a field list that they can read before they write a ticket.

## Decision

- `Engine.Schema(name)` walks the CUE definition in source order with bounded loops. It returns each field with a label, a kind, a default, enum options, and the minimum list length.
- The kinds are `line`, `area`, `number`, `bool`, `enum`, `list`, and `items` (a list of structs, one level deep).
- A template is an issue template when `issue_type` holds a fixed string. It is a comment template when `issue_type` is `""`. Any other value is an error.
- An optional field attribute `@form(label="As a", widget=area, help="...")` sets the label, the widget, and the help text.
- `Schema.JSONSchema()` returns JSON Schema draft 2020-12 for agents. `Engine.Example(name)` returns a payload that passes `Verify`.
- `templates.FieldErrors` maps CUE errors to top-level fields. The TUI shows them next to each field. The CLI exits with code 2 and prints them as JSON.
- The service merges JSON or YAML data with `--set field=value` and `--set list+=item` pairs. It fills `project` from the default project and the parent field from the context.
- The config key `templates.require` can require templates for some issue types and for comments.

## Consequences

- A new user template appears in the TUI and to agents with no code change.
- An issue edit changes Markdown. Templates only create new content.

See [ADR-0003](/decisions/adr-0003-cuelang-templates-and-markdown-to-adf-conversion--01a211a81f7a.md).
