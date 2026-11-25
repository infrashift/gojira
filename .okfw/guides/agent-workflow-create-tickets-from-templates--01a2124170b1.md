---
x-okfw-id: "01a21241-70b1-7c17-87d3-dbc3027bd106"
title: "Agent workflow: create tickets from templates"
type: "Guide"
tags:
  - "guide"
  - "agents"
  - "templates"
  - "cli"
  - "mcp"
x-okfw-created: "2026-11-25T04:30:08-06:00"
x-okfw-timestamp: "2026-11-25T04:30:08-06:00"
description: "How an AI agent creates epics, stories, tasks, and comments from CUE templates with the CLI or MCP."
generated:
  by: "claude-code/opus-5-5"
  at: "2026-11-25T04:30:08-06:00"
---

# Agent workflow: create tickets from templates

# Agent workflow: create tickets from templates

An agent creates Jira content from the CUE templates. The templates give each ticket the same sections. The content checks stop secrets and report ASD-STE100 problems. See [ADR-0011](/decisions/adr-0011-cue-templates-drive-tui-forms-and-agent-schemas--01a2122c89b3.md) and [ADR-0012](/decisions/adr-0012-content-checks-with-whac-and-lexiscope--01a2122c8976.md).

## Steps

1. Find the template: `mcp-jira template list -o json`.
2. Read the fields: `mcp-jira template schema story -o jsonschema`.
3. Get example data: `mcp-jira template example story > story.json`.
4. Write the data. Use short sentences, the active voice, and approved words. Never put a secret in a ticket. Write the name of the secret or its vault path.
5. Check the content: `mcp-jira check --template story --data story.json`.
6. Fix each finding and check again.
7. Do a dry run: `mcp-jira issue create --template story --data story.json --dry-run`.
8. Create the issue. Remove `--dry-run`.

## CLI examples

Create a story under an epic, assign it to the caller, and put it in the active sprint:

```sh
mcp-jira -o json issue create --template story --data story.json \
  --set epic_key=SCRUM-7 --assignee me --sprint active
```

Read the data from standard input and set single fields:

```sh
mcp-jira template example task | mcp-jira -o json issue create --template task --data - \
  --set summary="Add the sprint filter" --set implementation_steps+="Add the flag"
```

Post a comment from the comment template:

```sh
printf 'kind: status-update\nsummary: Sprint filter done\ndetails: The filter works on the CLI.\n' |
  mcp-jira comment add SCRUM-12 --template comment --data -
```

Edit a comment: `mcp-jira comment edit SCRUM-12 10001 --body-file note.md`.

## Exit codes

| Code | Meaning | Output with `-o json` |
|---|---|---|
| 0 | Done | The result |
| 1 | An error | The error text on stderr |
| 2 | A template field error | `{"errors":[{"field":"...","message":"..."}]}` |
| 3 | The content checks block the write | The check report. Use `-o sarif` for the SARIF log. |

## MCP steps

1. Call `jira_get_template_schema` with the template name.
2. Call `jira_check_content` with the template name and the data.
3. Fix the findings.
4. Call `jira_create_from_template` with `dry_run: true`, then with `dry_run: false`.
5. For a comment, give `issue_key`.

The `author_jira_content` prompt holds these steps. See [MCP tools, resources, and prompts](/guides/mcp-tools-resources-and-prompts--01a21241708c.md).

## Policy

Set `templates.require` in `config.toml` to make templates necessary for some issue types and for comments. The CLI then needs `--no-template` for a plain write. MCP plain writes return an error that names the template tools.
