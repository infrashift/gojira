# mcp-jira

`mcp-jira` is an Atlassian Jira client in Go. It includes a Cobra CLI, a Bubble Tea v2 terminal interface, a CUElang template engine, and an MCP v2 stdio server.

## Capabilities

- **Jira REST client (`internal/jira`):** Calls Jira Cloud REST API v3, Jira Software Agile REST API v1.0, and Jira Server REST API v2.
- **Cobra CLI (`internal/cli`):** Exposes typed subcommands for Jira resource groups and a generic `api` subcommand.
- **Terminal interface (`internal/tui`):** Focuses on developer and team lead tasks with dynamically loaded TOML themes.
- **CUElang templates (`internal/templates`):** Checks Epic, User Story, Task, and Comment inputs against CUE schemas and renders Markdown.
- **Markup converter (`internal/markup`):** Converts Markdown to Atlassian Document Format (ADF v1) for REST v3 and to Wiki Markup for REST v2.
- **MCP v2 stdio server (`internal/mcpserver`):** Serves Jira tools, resources, and prompts over standard input and output.

## Quick start

1. Build the binary with `make build` or `zmake build`.
2. Run every quality gate with `make verify` or `zmake verify`.
3. Open the project wiki in `.okfw/` with `okfw search`.

## Package layout

All packages live under `internal/`. External Go modules cannot import internal packages as a library. `cmd/mcp-jira` holds only the binary entry point.
