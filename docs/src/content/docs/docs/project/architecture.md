---
title: Architecture
description: The packages of gojira, the shared service layer and the flow of a write request.
---

gojira is one Go binary with three front ends: the CLI, the TUI and the MCP
server. The three front ends call one service layer. The service layer holds
the Jira use cases, the templates and the content checks.

## Package layout

`cmd/gojira` holds only the entry point. All other packages are under
`internal/`, so other Go modules cannot import them. See
[ADR-0001](../decisions/#adr-0001-strict-internal-go-package-layout).

| Package | Role |
|---|---|
| `cmd/gojira` | The entry point. It builds the Cobra command tree and sets the exit code. |
| `internal/cli` | The Cobra commands, the output formats and the exit codes |
| `internal/tui` | The Bubble Tea v2 terminal interface |
| `internal/tui/form` | The form widgets of the TUI |
| `internal/mcpserver` | The MCP stdio server: tools, resources and prompts |
| `internal/service` | The Jira use cases for all front ends |
| `jiraclient` | The REST client for Jira Cloud v3, Jira Server v2 and Agile v1.0, with bounded retries |
| `internal/templates` | The CUE template engine: load, check, render, field lists and JSON Schema |
| `jiraclient/markup` | Markdown to ADF v1 and Wiki Markup, and back |
| `internal/contentcheck` | Runs the enabled tools, whac and lexiscope, as separate processes |
| `internal/sarif` | A small SARIF 2.1.0 model. It merges the two reports. |
| `internal/config` | Reads `config.toml` and the environment, and resolves the profile |
| `internal/theme` | The built-in themes and the TOML theme loader |
| `internal/styles` | Lip Gloss v2 styles from a theme |
| `internal/sanitize` | Removes terminal escape sequences from text that comes from Jira |
| `internal/assert` | Runtime checks of program invariants (NASA Power of 10 rule 5) |
| `internal/version` | The build version |

## The service layer

Before the service layer, each front end called the Jira client directly.
The Markdown export existed three times. A content check on one front end
did not protect the other two. See
[ADR-0013](../decisions/#adr-0013-shared-service-layer-for-the-cli-mcp-and-tui).

Now `internal/service` holds:

* Each write: create, edit, comment add and edit, worklog and the comment of
  a transition. The service runs the content checks before it calls Jira.
* The list views: My Work, Sprint, Backlog, Epics and Search. Each view has a
  base JQL filter. A user filter goes on top.
* An opaque page cursor. Jira Cloud uses `nextPageToken`. Jira Server uses
  `startAt`.
* One Markdown export, `service.IssueMarkdown`. The CLI `-o markdown` output,
  the MCP issue resource and the TUI glow key use it.
* The default project and the default board.

Each front end defines the interface that it needs. The TUI defines
`tui.Backend`, and `*service.Service` satisfies it. The TUI tests use a fake
backend and no terminal.

## Flow of a write

```text
 CLI command        TUI form           MCP tool call
      │                 │                    │
      └────────┬────────┴─────────┬──────────┘
               ▼                  │
        internal/service  ◄───────┘
               │
   1. templates: merge --data and --set, check with CUE, render Markdown
               │
   2. contentcheck: write the text to a private temporary file
               │      ├── whac scan       (secrets, if enabled)
               │      └── lexiscope scan  (ASD-STE100, if enabled)
               │      merge into one SARIF 2.1.0 log
               │
        block? ──yes──► stop, return the findings (exit code 3, isError)
               │ no
   3. markup: Markdown to ADF v1 (REST v3) or Wiki Markup (REST v2)
               │
   4. jira: send the request, with bounded retries
               │
               ▼
          Jira Cloud or Jira Server
```

A read goes the other way. The Jira client gets ADF or Wiki Markup, and
`jiraclient/markup` converts it to Markdown. The sanitize package removes
escape sequences before the TUI shows the text.

## Templates and markup

Jira Cloud REST API v3 needs ADF v1 JSON. Jira Server REST API v2 needs Wiki
Markup. gojira accepts Markdown in all places and converts it. The markup
parser uses loops with fixed upper bounds and no recursion. See
[CUE Ticket Templates](../../guides/templates/).

## Jira field discovery

Each Jira site has its own custom field IDs. The client reads `/field` and
finds the story point field and the sprint field by name. The profile keys
`story_points_field` and `sprint_field` replace the discovered IDs. The
`deployment` key selects the Cloud or the Server payloads.

## MCP server

The MCP server uses `github.com/modelcontextprotocol/go-sdk` with the stdio
transport. Standard output carries only JSON-RPC frames. All logs go to
standard error. `--read-only` removes the write tools from discovery and from
dispatch. See [MCP Tools and Prompts](../../reference/mcp/).

## TUI

The TUI follows the layout of the acp-console: header, tabs, body, status
bar and help line. Each Jira call runs in a `tea.Cmd`. A sequence number
removes list results that are too old. Glamour renders Markdown in `Update`,
never in `View`. See [Terminal Interface](../../guides/tui/).
