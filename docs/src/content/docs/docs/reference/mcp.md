---
title: MCP Tools and Prompts
description: The tools, resources and prompts that gojira mcp serves, with their annotations.
---

`gojira mcp` serves 29 tools, 4 resource templates and 7 prompts. With
`--read-only`, the server serves the 18 read tools only. See
[AI Agents over MCP](../../guides/mcp-agents/).

## Read tools

Each read tool has the annotation `readOnlyHint: true`. The read tools stay
in read-only mode.

| Tool | Purpose |
|---|---|
| `jira_search_jql` | Run JQL. Give `page_token` to read the next page. The result holds `next_page_token` and `is_last`. |
| `jira_search_issues` | Search with fields: assignee, statuses, sprint, types, labels, epic, text and a view |
| `jira_search_users` | List the users that a project can assign |
| `jira_get_issue` | Read one issue, with the description as Markdown |
| `jira_list_comments` | List the comments of an issue as Markdown, with their IDs |
| `jira_list_transitions` | List the workflow transitions of an issue |
| `jira_get_edit_meta` | List the fields that the caller can edit, with the allowed values |
| `jira_get_myself` | Read the profile of the caller |
| `jira_list_projects` | List the projects that the caller can see |
| `jira_list_boards` | List the Scrum and Kanban boards |
| `jira_list_sprints` | List the sprints of a board |
| `jira_get_sprint_issues` | List the issues in a sprint |
| `jira_list_epics` | List the epics of a board |
| `jira_api_get` | Send a GET request to a Jira REST path |
| `jira_list_templates` | List the CUE templates |
| `jira_get_template_schema` | Return the JSON Schema, the field list and example data of a template |
| `jira_render_template` | Check data against a template and render Markdown, ADF v1 and Wiki Markup, with no write |
| `jira_check_content` | Run the enabled scanners (whac, lexiscope) on Markdown or a rendered template, with no write. The result holds the SARIF log. |

## Write tools

`--read-only` removes these tools from discovery and from dispatch. Each
write runs the enabled content checks first. A block returns `isError` with the
findings and the SARIF log. When a scanner cannot run, the result has an
`errors` list and tells the agent not to try again. See
[Content Checks](../../guides/content-checks/).

| Tool | Destructive | Idempotent | Purpose |
|---|---|---|---|
| `jira_create_from_template` | no | no | Create an issue, or a comment with `issue_key`, from a template. `dry_run` checks with no write. Other fields: `assignee`, `sprint`, `story_points`, `labels`, `parent`. |
| `jira_create_issue` | no | no | Create an issue from plain fields. `templates.require` can block this tool for some issue types. |
| `jira_add_comment` | no | no | Add a Markdown comment |
| `jira_update_comment` | yes | yes | Replace the body of a comment |
| `jira_update_issue` | yes | yes | Set fields, add or remove labels, clear fields with `clear`, move to a sprint |
| `jira_assign_issue` | yes | yes | Give `account_id`, or `unassign: true`. One of the two is necessary. |
| `jira_transition_issue` | yes | no | Move an issue to a different status, with an optional `resolution` and `comment` |
| `jira_log_work` | no | no | Record the time spent on an issue |
| `jira_move_issues_to_sprint` | yes | yes | Move issues into a sprint |
| `jira_move_issues_to_backlog` | yes | yes | Move issues out of their sprint to the backlog |
| `jira_link_issues` | no | no | Link two issues with a link type |

Each write tool has the annotation `openWorldHint: true`, because it calls
Jira. The four template and check tools have `openWorldHint: false`, because
they do not call Jira.

## Resources

| URI template | Content |
|---|---|
| `jira://issue/{key}` | The issue, its child issues and its comments as Markdown |
| `jira://project/{key}` | The project as JSON |
| `jira://sprint/{id}` | The issues of the sprint as Markdown |
| `jira://templates/{name}` | The CUE source of a template |

The issue resource and the CLI `-o markdown` output use the same Markdown
export.

## Prompts

| Prompt | Purpose |
|---|---|
| `author_jira_content` | The author loop: read the schema, write a draft, check it, fix it and write it |
| `draft_epic` | Write an epic with the `epic` template |
| `draft_user_story` | Write a story with the `story` template |
| `draft_task` | Write a task with the `task` template |
| `draft_comment` | Write a comment with the `comment` template |
| `sprint_standup_summary` | Make a summary of the active sprint |
| `triage_backlog` | Find backlog issues with no owner, no estimate or a high priority |

## Protocol

* Transport: stdio. Standard output carries only newline-delimited JSON-RPC
  2.0 frames.
* Logs: standard error, through `log/slog`.
* Protocol version: `2026-07-28`, with `server/discover` and stateless
  requests. The server also accepts `2025-*` clients.
* SDK: `github.com/modelcontextprotocol/go-sdk`.
