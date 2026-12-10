---
title: AI Agents over MCP
description: Connect an AI agent to Jira with the gojira MCP server, and let it write checked tickets from templates.
---

`gojira mcp` serves Jira tools, resources and prompts over MCP stdio. The
server uses MCP protocol version `2026-07-28` and also accepts `2025-*`
clients. Standard output carries only JSON-RPC frames. Logs go to standard
error.

```sh
gojira mcp               # all tools
gojira mcp --read-only   # read tools only
```

The server uses the same configuration as the CLI. Set the connection in
`config.toml` or in the `JIRA_*` environment variables. See
[Get Started](../../get-started/) and [Configuration](../../reference/configuration/).

## Connect Claude Code

Add the server to the project:

```sh
claude mcp add --scope project jira -- gojira mcp --read-only
```

This command writes a `.mcp.json` file. Other MCP clients use the same
format:

```json
{
  "mcpServers": {
    "jira": {
      "command": "gojira",
      "args": ["--profile", "work", "mcp", "--read-only"],
      "env": {
        "JIRA_API_TOKEN": "${JIRA_API_TOKEN}"
      }
    }
  }
}
```

* Put global flags, such as `--profile`, before `mcp`.
* Keep the token in the environment. Do not write it in `.mcp.json`.
* Remove `--read-only` when the agent must write to Jira.

## Read-only mode

`--read-only` removes each write tool from discovery and from dispatch. The
agent cannot see the write tools and cannot call them. The read tools, the
resources, the prompts and `jira_check_content` stay available.

Use read-only mode for review agents, triage agents and status reports.

## The author loop

An agent writes Jira content from a template in four steps:

1. Read the schema. Call `jira_get_template_schema` with the template name.
   The result holds JSON Schema, the field list and example data.
2. Write a draft of the data.
3. Call `jira_check_content` with the template name and the data. The tool
   runs the enabled scanners with no write. Fix each finding and check again.
4. Call `jira_create_from_template` with `dry_run: true`, then with
   `dry_run: false`. For a comment, give `issue_key`.

The `author_jira_content` prompt gives the agent these steps.

A write tool runs the content checks again before it calls Jira. When the
checks block the write, the tool returns `isError` with the findings and the
SARIF log. When a scanner cannot run, the result has an `errors` list and
tells the agent not to try again: the operator must correct the setup. See
[Content Checks](../content-checks/).

The agent cannot turn the checks off. A `warn` or `off` override needs
`checks.allow_override = true` in `config.toml`.

## The same loop with the CLI

An agent with a shell can use the CLI:

```sh
gojira -o json template list
gojira -o jsonschema template schema story
gojira template example story > story.json
# The agent edits story.json.
gojira check --template story --data story.json
gojira issue create --template story --data story.json --dry-run
gojira -o json issue create --template story --data story.json
```

Exit code `2` tells the agent about a template field error. Exit code `3`
tells the agent that the content checks blocked the write.

## Text for AGENTS.md

Copy this text into the `AGENTS.md` or `CLAUDE.md` file of a project that
uses gojira:

```markdown
## Jira tickets

- Create epics, stories, tasks, and comments from the gojira CUE templates.
- Read the fields first: `gojira template schema <name> -o jsonschema`, or the MCP tool `jira_get_template_schema`.
- Check the text before a write: `gojira check --template <name> --data <file>`, or the MCP tool `jira_check_content`.
- Write short sentences in the active voice (ASD-STE100). Fix each lexiscope finding.
- Never put a secret in a ticket or a comment. Write the vault path instead.
- Exit code 2 means a template field error. Exit code 3 means that the content checks blocked the write.
```

## Other prompts

| Prompt | Use |
|---|---|
| `draft_epic`, `draft_user_story`, `draft_task`, `draft_comment` | Write content with one template |
| `sprint_standup_summary` | Make a summary of the active sprint |
| `triage_backlog` | Find backlog issues with no owner, no estimate or a high priority |

The [MCP reference](../../reference/mcp/) lists all tools, resources and
prompts.

## Debug the server

* The server writes logs to standard error. Most MCP clients keep these logs.
* Run `gojira config test` to make sure that the connection works.
* A wrapper script around `gojira mcp` must not write to standard output. A
  stray byte breaks the JSON-RPC frames.
