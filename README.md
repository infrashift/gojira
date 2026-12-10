# gojira

`gojira` is an Atlassian Jira client in Go. It has a Cobra CLI, a Bubble Tea v2 terminal interface, a CUE template engine, and an MCP v2 stdio server. All three front ends use one service layer. Before each ticket or comment write, the service runs the enabled content check integrations: `whac` (secrets) and `lexiscope` (ASD-STE100).

Read the documentation at <https://infrashift.github.io/gojira/>.

## Capabilities

- **Jira REST client (`jiraclient`):** Calls Jira Cloud REST API v3, Jira Software Agile REST API v1.0, and Jira Server REST API v2. It finds custom field IDs by name and follows search pages.
- **Service layer (`internal/service`):** Holds the list views, the issue views, the template writes, and the content checks.
- **Cobra CLI (`internal/cli`):** Gives typed subcommands for Jira resource groups, filters, templates, `check`, and a generic `api` subcommand.
- **Terminal interface (`internal/tui`):** Shows five tabs, issue screens with glamour Markdown, filters, and forms to create and edit issues and comments. It uses the layout of the acp-console.
- **CUE templates (`internal/templates`):** Checks Epic, User Story, Task, and Comment data against CUE schemas. It gives each template as a field list and as JSON Schema.
- **Content checks (`internal/contentcheck`, `internal/sarif`):** Runs the enabled tools, `whac` and `lexiscope`, and merges their SARIF 2.1.0 reports.
- **Markup converter (`jiraclient/markup`):** Converts Markdown to Atlassian Document Format (ADF v1) and to Wiki Markup, and back.
- **MCP v2 stdio server (`internal/mcpserver`):** Serves Jira tools, resources, and prompts over standard input and output.

## Quick start

1. Install the pinned toolchain in `.tools/` with `make tools-install` (Linux amd64). Then build the binary with `make build` or `zmake build`.
2. Set `JIRA_BASE_URL`, `JIRA_EMAIL`, `JIRA_API_TOKEN`, and `JIRA_PROJECT`.
3. Run `bin/gojira tui` for the terminal interface, or `bin/gojira mcp` for the MCP server.
4. Run every quality gate with `make verify` or `zmake verify`. The gates write SARIF reports to `bin/reports/`. `scripts/run.sh ci` runs the same workflow as CI.
5. Open the project wiki in `.okfw/` with `okfw search`.

## Documentation

The Astro Starlight site in `docs/` holds the user documentation. Run `make docs-dev` (or `zmake docs-dev`) to read it on a local server. It needs `bun`. The published site is at <https://infrashift.github.io/gojira/>. The wiki pages below hold the design records.

- [TUI keys and workflows](.okfw/guides/tui-keys-and-workflows--01a2123774a9.md)
- [Configuration reference](.okfw/guides/configuration-reference--01a21237f081.md)
- [Agent workflow: create tickets from templates](.okfw/guides/agent-workflow-create-tickets-from-templates--01a2124170b1.md)
- [MCP tools, resources, and prompts](.okfw/guides/mcp-tools-resources-and-prompts--01a21241708c.md)
- [Content check findings and false positives](.okfw/runbooks/content-check-findings-and-false-positives--01a21237f0b6.md)
- [Live UAT runner and cleanup](.okfw/runbooks/live-uat-runner-and-cleanup--01a21237f0a7.md)

## Text for AGENTS.md

Copy this text into the `AGENTS.md` or `CLAUDE.md` file of a project that uses gojira:

```markdown
## Jira tickets

- Create epics, stories, tasks, and comments from the gojira CUE templates.
- Read the fields first: `gojira template schema <name> -o jsonschema`, or the MCP tool `jira_get_template_schema`.
- Check the text before a write: `gojira check --template <name> --data <file>`, or the MCP tool `jira_check_content`.
- Write short sentences in the active voice (ASD-STE100). Fix each lexiscope finding.
- Never put a secret in a ticket or a comment. Write the vault path instead.
- Exit code 2 means a template field error. Exit code 3 means that the content checks blocked the write.
```

## Package layout

All packages are below `internal/`. External Go modules cannot import internal packages as a library. `cmd/gojira` holds only the binary entry point.

## License

gojira uses the Apache License 2.0. `LICENSE` holds the text. The `jiraclient` module has a copy in `jiraclient/LICENSE` ([ADR-0016](.okfw/decisions/adr-0016-gojira-uses-the-apache-license-2-0--01a237b6aaa1.md)).
