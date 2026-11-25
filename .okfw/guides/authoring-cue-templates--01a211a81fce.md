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


`gojira` embeds built-in CUE schemas for Epic, User Story, Task, and Comment in `internal/templates/schemas/`. See [ADR-0003](/decisions/adr-0003-cuelang-templates-and-markdown-to-adf-conversion--01a211a81f7a.md).

## Template directory

gojira reads user templates from `templates/` next to `config.toml`. The default directory comes from Go `os.UserConfigDir()`:

- Linux: `~/.config/gojira/templates/`, or `$XDG_CONFIG_HOME/gojira/templates/`.
- macOS: `~/Library/Application Support/gojira/templates/`.

The `--config` flag also moves the template directory next to the selected config file.

## Override a built-in template

A file with the name of a built-in template, such as `story.cue`, replaces that template. The file keeps the built-in definition name, such as `#UserStory`.

1. Create the template directory if it does not exist, such as `~/.config/gojira/templates/` on Linux.
2. Copy the base schema with `gojira template show story > ~/.config/gojira/templates/story.cue`.
3. Add project fields or stricter CUE constraints to the schema. Keep the definition name `#UserStory`.
4. Check the schema with `gojira template verify story --data sample.yaml`.
5. Preview Markdown, ADF v1, or Wiki output with `gojira template render story --data sample.yaml`.

`validate` is an alias of `verify`.

## Write a new template

A file with a new name gives a new template. The schema must define `#Template`.

1. Copy a built-in schema with a new file name, such as `gojira template show task > ~/.config/gojira/templates/bug.cue`.
2. Change the definition name to `#Template`.
3. Set `issue_type` to the Jira issue type, such as `"Bug"`. For a comment template, set `issue_type` to `""`.
4. Change the fields and the `markdown` field.
5. Run `gojira template list`. The `bug` row shows the path of the file.

## Schema rules

- Every template defines a `markdown` string field for the ticket or comment body.
- `issue_type` must be a concrete string. An empty string makes a comment template.
- Keep field bounds explicit so invalid inputs fail before any Jira API call.
- `internal/templates` reads at most 64 user `.cue` files up to 64 KiB each.

## Form attributes

The `@form` attribute sets how a field shows in the TUI form and in the schema for agents. An example is `@form(label="I want", widget=area, help="The capability that the user wants.")`.

- `label` sets the text next to the field.
- `widget` is `line` for one line of text, or `area` for a multi-line Markdown field.
- `help` sets the help text under the field.
- `widget` works only on a string field. A `widget` on an enum, a number, a bool, or a list is an error.
- Any key other than `label`, `widget`, and `help` is an error.
- A field with no `@form` attribute gets a label from its name. The kind of the field comes from its CUE type.
