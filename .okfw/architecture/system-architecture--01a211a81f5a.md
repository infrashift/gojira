---
x-okfw-id: "01a211a8-1f5a-76fe-b0e7-bcd27c4cdc7c"
title: "System architecture"
type: "Architecture"
tags:
  - "architecture"
  - "overview"
x-okfw-created: "2026-11-25T01:42:40-06:00"
x-okfw-timestamp: "2026-11-25T04:18:32-06:00"
description: "The binary surfaces, internal packages, and request flow of gojira."
status: "stable"
---

# System architecture


`gojira` compiles into a single Go binary at `cmd/gojira`. Every internal package lives under `internal/` so external modules cannot import internal code. See [ADR-0001](/decisions/adr-0001-strict-internal-go-package-layout--01a211a81f6d.md).

## Surfaces

- **Cobra CLI (`internal/cli`):** Exposes typed subcommands for Jira REST resource groups and a generic `api` subcommand.
- **Terminal interface (`internal/tui`):** Runs Bubble Tea v2, Bubbles v2, and Lip Gloss v2 with dynamic TOML themes. See [ADR-0006](/decisions/adr-0006-dynamic-toml-themes-in-bubble-tea-v2--01a211a81f8f.md). The TUI calls Jira only through the `tui.Backend` interface. `internal/tui/form` holds the form widgets. See [ADR-0007](/decisions/adr-0007-tui-architecture-in-the-acp-console-style--01a2122c89c2.md).
- **MCP v2 stdio server (`internal/mcpserver`):** Serves stateless MCP `2026-07-28` tools, resources, and prompts over standard input and output. See [MCP v2 stdio server design](/architecture/mcp-v2-stdio-server-design--01a211a81f67.md).

## Service layer

`internal/service` holds the Jira use cases for the three surfaces. It runs each write, the list views, the page cursor, and the Markdown export. The service runs the content checks before each write. See [ADR-0013](/decisions/adr-0013-shared-service-layer-for-the-cli-mcp-and-tui--01a2122be786.md).

## Shared core packages

- `internal/jira`: Calls Jira Cloud REST API v3, Agile REST API v1.0, and Jira Server REST API v2 with bounded retries. It imports only the standard library, `internal/assert`, and `internal/markup` ([ADR-0015](/decisions/adr-0015-a-public-jiraclient-module-for-other-go-services--01a21d9cd9a7.md)).
- `internal/templates`: Checks Epic, User Story, Task, and Comment inputs against CUE schemas. It also gives the field lists and the JSON Schema of each template. See [Markup and template pipeline](/architecture/markup-and-template-pipeline--01a211a81f60.md).
- `internal/markup`: Converts Markdown to ADF v1 JSON or Atlassian Wiki Markup and converts both back to Markdown.
- `internal/config`: Loads XDG TOML settings and environment overrides and writes `config.toml` atomically with mode `0600`.
- `internal/theme` and `internal/styles`: Load built-in palettes and custom TOML theme files and build Lip Gloss v2 styles.
- `internal/contentcheck`: Runs the `whac` and `lexiscope` binaries on the text of each write. See [ADR-0012](/decisions/adr-0012-content-checks-with-whac-and-lexiscope--01a2122c8976.md).
- `internal/sarif`: Holds a small SARIF 2.1.0 model and merges the two scan reports into one log.
- `internal/assert` and `internal/sanitize`: Check program invariants (NASA Power of 10 rule 5) and strip ANSI escapes from untrusted text. See [ADR-0009](/decisions/adr-0009-assertions-only-for-program-invariants--01a2122c8995.md).
- `internal/version`: Holds the build version.

## Request flow

1. A surface (CLI command, TUI form, or MCP tool call) sends the request to `internal/service`.
2. For a template request, the service merges the data. `internal/templates` checks the data with CUE and renders Markdown.
3. `internal/contentcheck` scans the Markdown. A blocked result stops the write and returns the SARIF findings.
4. `internal/jira` converts the Markdown to ADF v1 (REST v3) or Wiki Markup (REST v2) through `internal/markup`.
5. `internal/jira` sends the request to Jira.

A read goes the other way. `internal/markup` converts ADF v1 or Wiki Markup to Markdown, and `internal/sanitize` removes escape sequences before the TUI shows the text.
