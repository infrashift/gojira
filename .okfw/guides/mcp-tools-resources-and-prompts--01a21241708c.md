---
x-okfw-id: "01a21241-708c-79d8-a77b-07221dfa7298"
title: "MCP tools, resources, and prompts"
type: "Guide"
tags:
  - "guide"
  - "mcp"
  - "agents"
x-okfw-created: "2026-11-25T04:30:08-06:00"
x-okfw-timestamp: "2026-11-25T04:30:08-06:00"
description: "The tools, resources, and prompts that gojira serves over MCP, with their annotations."
generated:
  by: "claude-code/opus-5-5"
  at: "2026-11-25T04:30:08-06:00"
---

# MCP tools, resources, and prompts

# MCP tools, resources, and prompts

Run `gojira mcp` to serve MCP over stdio. Add `--read-only` to remove every write tool. See [ADR-0005](/decisions/adr-0005-mcp-v2-stdio-server-with-read-only-guard--01a211a81f88.md) and [MCP v2 stdio server design](/architecture/mcp-v2-stdio-server-design--01a211a81f67.md).

## Read tools

These tools have `readOnlyHint`. They stay in read-only mode.

| Tool | Use |
|---|---|
| `jira_search_jql` | Run JQL. Give `page_token` to read the next page. The result holds `next_page_token` and `is_last`. |
| `jira_search_issues` | Search with fields: assignee, statuses, sprint, types, labels, epic, text, and a view |
| `jira_search_users` | List assignable users of a project |
| `jira_get_issue` | Read one issue with the description as Markdown |
| `jira_list_comments` | List comments as Markdown with their IDs |
| `jira_list_transitions` | List workflow transitions |
| `jira_get_edit_meta` | List the fields that the caller can edit, with allowed values |
| `jira_get_myself` | Read the caller profile |
| `jira_list_projects`, `jira_list_boards`, `jira_list_sprints`, `jira_get_sprint_issues`, `jira_list_epics` | Read projects and Agile data |
| `jira_api_get` | Send a GET to any Jira REST path |
| `jira_list_templates`, `jira_get_template_schema`, `jira_render_template` | Read templates. The schema tool returns JSON Schema, the field list, and example data. |
| `jira_check_content` | Run whac and lexiscope on Markdown or a rendered template, with no write. The result holds the SARIF log. |

## Write tools

Every write runs the content checks first. A block returns `isError` with the findings and the SARIF log. See [ADR-0012](/decisions/adr-0012-content-checks-with-whac-and-lexiscope--01a2122c8976.md).

| Tool | Hints | Use |
|---|---|---|
| `jira_create_from_template` | not idempotent | Create an issue, or a comment with `issue_key`, from a template. `dry_run` checks with no write. Extras: assignee, sprint, story_points, labels, parent. |
| `jira_create_issue` | not idempotent | Create an issue from plain fields. `templates.require` can turn it off for some types. |
| `jira_add_comment` | not idempotent | Add a Markdown comment |
| `jira_update_comment` | destructive, idempotent | Replace a comment |
| `jira_update_issue` | destructive, idempotent | Set fields, add or remove labels, clear fields with `clear`, move to a sprint |
| `jira_assign_issue` | destructive, idempotent | Give `account_id`, or `unassign: true`. One of the two is necessary. |
| `jira_transition_issue` | destructive | Move an issue. Optional `resolution` and `comment`. |
| `jira_log_work` | not idempotent | Record time spent |
| `jira_move_issues_to_sprint`, `jira_move_issues_to_backlog` | destructive, idempotent | Move issues |
| `jira_link_issues` | not idempotent | Link two issues |

Each write tool has `openWorldHint: true`, because it calls Jira. The four template and check tools have `openWorldHint: false`, because they do not call Jira.

## Resources

| URI | Content |
|---|---|
| `jira://issue/{key}` | The issue, its child issues, and its comments as Markdown |
| `jira://project/{key}` | The project as JSON |
| `jira://sprint/{id}` | The sprint issues as Markdown |
| `jira://templates/{name}` | The CUE source of a template |

## Prompts

| Prompt | Use |
|---|---|
| `author_jira_content` | The write loop: read the schema, draft, check, fix, and write |
| `draft_epic`, `draft_user_story`, `draft_task`, `draft_comment` | Draft content with one template |
| `sprint_standup_summary` | Summarize the active sprint |
| `triage_backlog` | Find backlog issues with no owner, no estimate, or a high priority |

See [Agent workflow: create tickets from templates](/guides/agent-workflow-create-tickets-from-templates--01a2124170b1.md).
