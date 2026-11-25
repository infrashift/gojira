---
x-okfw-id: "01a211a8-1f60-7f1d-bfdc-6436800c55c9"
title: "Markup and template pipeline"
type: "Architecture"
tags:
  - "architecture"
  - "cue"
  - "adf"
  - "markdown"
x-okfw-created: "2026-11-25T01:42:40-06:00"
x-okfw-timestamp: "2026-11-25T04:18:32-06:00"
description: "How CUE schemas check Markdown inputs and convert them to ADF v1 and Wiki Markup."
status: "stable"
---

# Markup and template pipeline


Jira REST APIs do not accept raw CommonMark strings directly. Jira Cloud REST API v3 requires Atlassian Document Format (ADF v1) JSON. Jira Server REST API v2 requires Atlassian Wiki Markup. See [ADR-0003](/decisions/adr-0003-cuelang-templates-and-markdown-to-adf-conversion--01a211a81f7a.md).

## Pipeline steps

1. Load built-in CUE schemas from `internal/templates/schemas/`.
2. Load user override schemas from `$XDG_CONFIG_HOME/gojira/templates/`.
3. Unify caller data with the target schema (`#Epic`, `#UserStory`, `#Task`, or `#Comment`).
4. Verify concrete field constraints with `cuelang.org/go`.
5. Render the canonical Markdown body from the concrete CUE value.
6. Run the `whac` and `lexiscope` content checks on the Markdown in `internal/service`. See [ADR-0012](/decisions/adr-0012-content-checks-with-whac-and-lexiscope--01a2122c8976.md).
7. Convert Markdown to ADF v1 JSON for REST API v3.
8. Convert Markdown to Wiki Markup for REST API v2.

`internal/jira` selects step 7 or step 8 from the API version of the profile.

## Reverse conversion

When `internal/jira` reads an issue or comment, `internal/markup` converts ADF v1 JSON or Wiki Markup into clean Markdown. The CLI, TUI, and MCP server show consistent Markdown without raw JSON trees.

## Safety bounds

The markup parser uses explicit iterative loops with fixed upper bounds instead of recursion. This design obeys NASA Power of 10 rules 1 and 2. See [Standards and rules](/development-case/standards-and-compliance--01a211a81fac.md).
