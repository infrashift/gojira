---
title: CLI
description: The help text of each gojira command, from the binary itself.
---

<!-- This page is generated. Run make docs-demo to write it again. -->

This page shows the help text of each `gojira` command. The `make docs-demo` target writes it from the binary, so it agrees with the code. Run `gojira <command> --help` for the same text.

## gojira

```text
Atlassian Jira CLI, terminal interface, CUE templates, and MCP v2 server

Usage:
  gojira [command]

Available Commands:
  api         Send a raw authenticated HTTP request to any Jira REST endpoint
  attachment  Upload issue attachments
  board       Inspect Jira Software agile boards
  check       Run the whac and lexiscope content checks on Markdown or a rendered template, with no write
  comment     List, add, edit, and delete issue comments
  completion  Generate the autocompletion script for the specified shell
  config      Manage gojira profiles and connection tests
  epic        Inspect and update Jira agile epics
  help        Help about any command
  issue       Create, read, update, transition, and link Jira issues
  mcp         Serve Jira tools, resources, and prompts over MCP v2 stdio
  meta        Inspect Jira fields, issue types, priorities, statuses, filters, dashboards, and server info
  project     Inspect Jira projects, components, and versions
  search      Search Jira issues with JQL, a named preset, or filter flags
  sprint      Manage Jira Software sprints
  template    List, describe, check, render, and apply CUElang templates
  tui         Launch the Bubble Tea v2 Jira terminal interface
  user        Inspect Jira user profiles
  worklog     List and add issue worklogs

Flags:
      --api-version string   Override Jira REST API version (3 or 2)
      --base-url string      Override Jira base URL
      --config string        Path to config.toml
  -h, --help                 help for gojira
      --no-color             Force monochrome output
  -o, --output string        Output format: table, json, markdown, sarif (checks), or jsonschema (template schema) (default "table")
      --profile string       Named Jira profile from config.toml
      --theme string         TUI theme name
  -v, --version              version for gojira

Use "gojira [command] --help" for more information about a command.
```

## gojira api

```text
Send a raw authenticated HTTP request to any Jira REST endpoint

Usage:
  gojira api <METHOD> <path> [flags]

Flags:
  -b, --body string         JSON body string or @path/to/file.json
  -h, --help                help for api
  -q, --query stringArray   Query pair key=value (repeatable)

Global Flags:
      --api-version string   Override Jira REST API version (3 or 2)
      --base-url string      Override Jira base URL
      --config string        Path to config.toml
      --no-color             Force monochrome output
  -o, --output string        Output format: table, json, markdown, sarif (checks), or jsonschema (template schema) (default "table")
      --profile string       Named Jira profile from config.toml
      --theme string         TUI theme name
```

## gojira attachment

```text
Upload issue attachments

Usage:
  gojira attachment [command]

Available Commands:
  upload      Upload a file attachment to an issue

Flags:
  -h, --help   help for attachment

Global Flags:
      --api-version string   Override Jira REST API version (3 or 2)
      --base-url string      Override Jira base URL
      --config string        Path to config.toml
      --no-color             Force monochrome output
  -o, --output string        Output format: table, json, markdown, sarif (checks), or jsonschema (template schema) (default "table")
      --profile string       Named Jira profile from config.toml
      --theme string         TUI theme name

Use "gojira attachment [command] --help" for more information about a command.
```

## gojira attachment upload

```text
Upload a file attachment to an issue

Usage:
  gojira attachment upload <key> <file> [flags]

Flags:
  -h, --help   help for upload

Global Flags:
      --api-version string   Override Jira REST API version (3 or 2)
      --base-url string      Override Jira base URL
      --config string        Path to config.toml
      --no-color             Force monochrome output
  -o, --output string        Output format: table, json, markdown, sarif (checks), or jsonschema (template schema) (default "table")
      --profile string       Named Jira profile from config.toml
      --theme string         TUI theme name
```

## gojira board

```text
Inspect Jira Software agile boards

Usage:
  gojira board [command]

Available Commands:
  backlog     List backlog issues on a board
  epics       List epics on a board
  list        List agile boards

Flags:
  -h, --help   help for board

Global Flags:
      --api-version string   Override Jira REST API version (3 or 2)
      --base-url string      Override Jira base URL
      --config string        Path to config.toml
      --no-color             Force monochrome output
  -o, --output string        Output format: table, json, markdown, sarif (checks), or jsonschema (template schema) (default "table")
      --profile string       Named Jira profile from config.toml
      --theme string         TUI theme name

Use "gojira board [command] --help" for more information about a command.
```

## gojira board backlog

```text
List backlog issues on a board

Usage:
  gojira board backlog <board-id> [flags]

Flags:
  -h, --help   help for backlog

Global Flags:
      --api-version string   Override Jira REST API version (3 or 2)
      --base-url string      Override Jira base URL
      --config string        Path to config.toml
      --no-color             Force monochrome output
  -o, --output string        Output format: table, json, markdown, sarif (checks), or jsonschema (template schema) (default "table")
      --profile string       Named Jira profile from config.toml
      --theme string         TUI theme name
```

## gojira board epics

```text
List epics on a board

Usage:
  gojira board epics <board-id> [flags]

Flags:
  -h, --help   help for epics

Global Flags:
      --api-version string   Override Jira REST API version (3 or 2)
      --base-url string      Override Jira base URL
      --config string        Path to config.toml
      --no-color             Force monochrome output
  -o, --output string        Output format: table, json, markdown, sarif (checks), or jsonschema (template schema) (default "table")
      --profile string       Named Jira profile from config.toml
      --theme string         TUI theme name
```

## gojira board list

```text
List agile boards

Usage:
  gojira board list [flags]

Flags:
  -h, --help             help for list
  -p, --project string   Filter boards by project key

Global Flags:
      --api-version string   Override Jira REST API version (3 or 2)
      --base-url string      Override Jira base URL
      --config string        Path to config.toml
      --no-color             Force monochrome output
  -o, --output string        Output format: table, json, markdown, sarif (checks), or jsonschema (template schema) (default "table")
      --profile string       Named Jira profile from config.toml
      --theme string         TUI theme name
```

## gojira check

```text
Check Markdown from FILE or stdin, or a rendered template, with the content checks.
The exit code is 3 when the checks block the content, 2 when template data is not valid, and 0 otherwise.
Templates: comment (comment), epic (Epic), story (Story), task (Task).
Run 'gojira template schema NAME' to see the fields of a template.

Usage:
  gojira check [FILE|-] [flags]

Flags:
      --checks string      Content check mode: default, warn, or off
  -d, --data string        Template data: a YAML, JSON, or CUE file, @file, or - for stdin
  -h, --help               help for check
      --kind string        Content kind: issue or comment (default "issue")
      --sarif-out string   Write the merged SARIF log to this file (mode 0600)
      --set stringArray    Template field as field=value, or list+=item (repeatable)
      --summary string     Issue summary to check with the Markdown
      --template string    Template name; see template list

Global Flags:
      --api-version string   Override Jira REST API version (3 or 2)
      --base-url string      Override Jira base URL
      --config string        Path to config.toml
      --no-color             Force monochrome output
  -o, --output string        Output format: table, json, markdown, sarif (checks), or jsonschema (template schema) (default "table")
      --profile string       Named Jira profile from config.toml
      --theme string         TUI theme name
```

## gojira comment

```text
List, add, edit, and delete issue comments

Usage:
  gojira comment [command]

Available Commands:
  add         Add a checked Markdown comment, or a comment from a CUE template
  delete      Delete a comment from an issue
  edit        Replace the body of a comment after content checks
  list        List comments on an issue

Flags:
  -h, --help   help for comment

Global Flags:
      --api-version string   Override Jira REST API version (3 or 2)
      --base-url string      Override Jira base URL
      --config string        Path to config.toml
      --no-color             Force monochrome output
  -o, --output string        Output format: table, json, markdown, sarif (checks), or jsonschema (template schema) (default "table")
      --profile string       Named Jira profile from config.toml
      --theme string         TUI theme name

Use "gojira comment [command] --help" for more information about a command.
```

## gojira comment add

```text
Add a comment to an issue. Content checks run before the write.
Templates: comment (comment), epic (Epic), story (Story), task (Task).
Run 'gojira template schema NAME' to see the fields of a template.

Usage:
  gojira comment add <key> [-] [flags]

Flags:
  -b, --body string        Markdown comment body, or - for stdin
      --body-file string   File with the Markdown comment body, or - for stdin
      --checks string      Content check mode: default, warn, or off (warn and off need checks.allow_override)
  -d, --data string        Template data: a YAML, JSON, or CUE file, @file, or - for stdin
      --dry-run            Render and check the content, but do not write to Jira
  -h, --help               help for add
      --no-template        Skip the templates.require policy for a plain comment
      --set stringArray    Template field as field=value, or list+=item (repeatable)
      --template string    Template name; see template list

Global Flags:
      --api-version string   Override Jira REST API version (3 or 2)
      --base-url string      Override Jira base URL
      --config string        Path to config.toml
      --no-color             Force monochrome output
  -o, --output string        Output format: table, json, markdown, sarif (checks), or jsonschema (template schema) (default "table")
      --profile string       Named Jira profile from config.toml
      --theme string         TUI theme name
```

## gojira comment delete

```text
Delete a comment from an issue

Usage:
  gojira comment delete <key> <comment-id> [flags]

Flags:
  -h, --help   help for delete

Global Flags:
      --api-version string   Override Jira REST API version (3 or 2)
      --base-url string      Override Jira base URL
      --config string        Path to config.toml
      --no-color             Force monochrome output
  -o, --output string        Output format: table, json, markdown, sarif (checks), or jsonschema (template schema) (default "table")
      --profile string       Named Jira profile from config.toml
      --theme string         TUI theme name
```

## gojira comment edit

```text
Replace the body of a comment after content checks

Usage:
  gojira comment edit <key> <comment-id> [-] [flags]

Flags:
  -b, --body string        Markdown comment body, or - for stdin
      --body-file string   File with the Markdown comment body, or - for stdin
      --checks string      Content check mode: default, warn, or off (warn and off need checks.allow_override)
      --dry-run            Render and check the content, but do not write to Jira
  -h, --help               help for edit
      --no-template        Skip the templates.require policy for a plain comment

Global Flags:
      --api-version string   Override Jira REST API version (3 or 2)
      --base-url string      Override Jira base URL
      --config string        Path to config.toml
      --no-color             Force monochrome output
  -o, --output string        Output format: table, json, markdown, sarif (checks), or jsonschema (template schema) (default "table")
      --profile string       Named Jira profile from config.toml
      --theme string         TUI theme name
```

## gojira comment list

```text
List comments on an issue

Usage:
  gojira comment list <key> [flags]

Flags:
  -h, --help   help for list

Global Flags:
      --api-version string   Override Jira REST API version (3 or 2)
      --base-url string      Override Jira base URL
      --config string        Path to config.toml
      --no-color             Force monochrome output
  -o, --output string        Output format: table, json, markdown, sarif (checks), or jsonschema (template schema) (default "table")
      --profile string       Named Jira profile from config.toml
      --theme string         TUI theme name
```

## gojira config

```text
Manage gojira profiles and connection tests

Usage:
  gojira config [command]

Available Commands:
  init        Write a named profile to config.toml with mode 0600
  show        Print resolved non-secret settings
  test        Verify Jira authentication against /myself

Flags:
  -h, --help   help for config

Global Flags:
      --api-version string   Override Jira REST API version (3 or 2)
      --base-url string      Override Jira base URL
      --config string        Path to config.toml
      --no-color             Force monochrome output
  -o, --output string        Output format: table, json, markdown, sarif (checks), or jsonschema (template schema) (default "table")
      --profile string       Named Jira profile from config.toml
      --theme string         TUI theme name

Use "gojira config [command] --help" for more information about a command.
```

## gojira config init

```text
Write a named profile to config.toml with mode 0600

Usage:
  gojira config init [flags]

Flags:
      --auth-mode string   Auth mode: basic or pat (default "basic")
      --board-id int       Default agile board ID
      --email string       Atlassian account email
  -h, --help               help for init
      --name string        Profile name (default "default")
      --project string     Default Jira project key
      --url string         Jira base URL
      --version string     REST API version: 3 or 2 (default "3")

Global Flags:
      --api-version string   Override Jira REST API version (3 or 2)
      --base-url string      Override Jira base URL
      --config string        Path to config.toml
      --no-color             Force monochrome output
  -o, --output string        Output format: table, json, markdown, sarif (checks), or jsonschema (template schema) (default "table")
      --profile string       Named Jira profile from config.toml
      --theme string         TUI theme name
```

## gojira config show

```text
Print resolved non-secret settings

Usage:
  gojira config show [flags]

Flags:
  -h, --help   help for show

Global Flags:
      --api-version string   Override Jira REST API version (3 or 2)
      --base-url string      Override Jira base URL
      --config string        Path to config.toml
      --no-color             Force monochrome output
  -o, --output string        Output format: table, json, markdown, sarif (checks), or jsonschema (template schema) (default "table")
      --profile string       Named Jira profile from config.toml
      --theme string         TUI theme name
```

## gojira config test

```text
Verify Jira authentication against /myself

Usage:
  gojira config test [flags]

Flags:
  -h, --help   help for test

Global Flags:
      --api-version string   Override Jira REST API version (3 or 2)
      --base-url string      Override Jira base URL
      --config string        Path to config.toml
      --no-color             Force monochrome output
  -o, --output string        Output format: table, json, markdown, sarif (checks), or jsonschema (template schema) (default "table")
      --profile string       Named Jira profile from config.toml
      --theme string         TUI theme name
```

## gojira epic

```text
Inspect and update Jira agile epics

Usage:
  gojira epic [command]

Available Commands:
  issues      List issues assigned to an epic
  move        Assign issues to an epic

Flags:
  -h, --help   help for epic

Global Flags:
      --api-version string   Override Jira REST API version (3 or 2)
      --base-url string      Override Jira base URL
      --config string        Path to config.toml
      --no-color             Force monochrome output
  -o, --output string        Output format: table, json, markdown, sarif (checks), or jsonschema (template schema) (default "table")
      --profile string       Named Jira profile from config.toml
      --theme string         TUI theme name

Use "gojira epic [command] --help" for more information about a command.
```

## gojira epic issues

```text
List issues assigned to an epic

Usage:
  gojira epic issues <epic-key> [flags]

Flags:
  -h, --help   help for issues

Global Flags:
      --api-version string   Override Jira REST API version (3 or 2)
      --base-url string      Override Jira base URL
      --config string        Path to config.toml
      --no-color             Force monochrome output
  -o, --output string        Output format: table, json, markdown, sarif (checks), or jsonschema (template schema) (default "table")
      --profile string       Named Jira profile from config.toml
      --theme string         TUI theme name
```

## gojira epic move

```text
Assign issues to an epic

Usage:
  gojira epic move <epic-key> <issue-key>... [flags]

Flags:
  -h, --help   help for move

Global Flags:
      --api-version string   Override Jira REST API version (3 or 2)
      --base-url string      Override Jira base URL
      --config string        Path to config.toml
      --no-color             Force monochrome output
  -o, --output string        Output format: table, json, markdown, sarif (checks), or jsonschema (template schema) (default "table")
      --profile string       Named Jira profile from config.toml
      --theme string         TUI theme name
```

## gojira issue

```text
Create, read, update, transition, and link Jira issues

Usage:
  gojira issue [command]

Available Commands:
  assign      Assign an issue to a user, or unassign it with none
  create      Create a Jira issue from Markdown or from a CUE template
  delete      Delete a Jira issue by key
  get         Fetch a Jira issue by key; -o markdown adds comments and child issues
  link        Link two Jira issues
  transition  Move an issue to another workflow status, with an optional resolution and comment
  transitions List available workflow transitions for an issue
  update      Update fields on a Jira issue; flags that you do not give stay as they are
  vote        Vote for a Jira issue
  watch       Add a watcher to an issue

Flags:
  -h, --help   help for issue

Global Flags:
      --api-version string   Override Jira REST API version (3 or 2)
      --base-url string      Override Jira base URL
      --config string        Path to config.toml
      --no-color             Force monochrome output
  -o, --output string        Output format: table, json, markdown, sarif (checks), or jsonschema (template schema) (default "table")
      --profile string       Named Jira profile from config.toml
      --theme string         TUI theme name

Use "gojira issue [command] --help" for more information about a command.
```

## gojira issue assign

```text
Assign an issue to a user, or unassign it with none

Usage:
  gojira issue assign <key> <me|none|account-id|email> [flags]

Flags:
  -h, --help   help for assign

Global Flags:
      --api-version string   Override Jira REST API version (3 or 2)
      --base-url string      Override Jira base URL
      --config string        Path to config.toml
      --no-color             Force monochrome output
  -o, --output string        Output format: table, json, markdown, sarif (checks), or jsonschema (template schema) (default "table")
      --profile string       Named Jira profile from config.toml
      --theme string         TUI theme name
```

## gojira issue create

```text
Create a Jira issue. Content checks run before the write.
Use --template with --data and --set to create from a CUE template.
Templates: comment (comment), epic (Epic), story (Story), task (Task).
Run 'gojira template schema NAME' to see the fields of a template.

Usage:
  gojira issue create [flags]

Flags:
      --assignee string           Assignee: me, none, an account ID, or an email address
      --checks string             Content check mode: default, warn, or off (warn and off need checks.allow_override)
  -d, --data string               Template data: a YAML, JSON, or CUE file, @file, or - for stdin
      --description string        Markdown description, or - for stdin
      --description-file string   File with the Markdown description, or - for stdin
      --dry-run                   Render and check the content, but do not write to Jira
      --due string                Due date as YYYY-MM-DD
  -h, --help                      help for create
      --label stringArray         Issue label (repeatable)
      --no-template               Skip the templates.require policy for a plain write
      --parent string             Parent or epic key
      --points float              Story point estimate
      --priority string           Priority name
  -p, --project string            Project key (default: default_project)
      --set stringArray           Template field as field=value, or list+=item (repeatable)
      --sprint string             Sprint: active, backlog, or a sprint ID
  -s, --summary string            Issue summary
      --template string           Template name; see template list
  -t, --type string               Issue type (default "Task")

Global Flags:
      --api-version string   Override Jira REST API version (3 or 2)
      --base-url string      Override Jira base URL
      --config string        Path to config.toml
      --no-color             Force monochrome output
  -o, --output string        Output format: table, json, markdown, sarif (checks), or jsonschema (template schema) (default "table")
      --profile string       Named Jira profile from config.toml
      --theme string         TUI theme name
```

## gojira issue delete

```text
Delete a Jira issue by key

Usage:
  gojira issue delete <key> [flags]

Flags:
      --delete-subtasks   Delete child subtasks too
  -h, --help              help for delete

Global Flags:
      --api-version string   Override Jira REST API version (3 or 2)
      --base-url string      Override Jira base URL
      --config string        Path to config.toml
      --no-color             Force monochrome output
  -o, --output string        Output format: table, json, markdown, sarif (checks), or jsonschema (template schema) (default "table")
      --profile string       Named Jira profile from config.toml
      --theme string         TUI theme name
```

## gojira issue get

```text
Fetch a Jira issue by key; -o markdown adds comments and child issues

Usage:
  gojira issue get <key> [flags]

Flags:
  -h, --help   help for get

Global Flags:
      --api-version string   Override Jira REST API version (3 or 2)
      --base-url string      Override Jira base URL
      --config string        Path to config.toml
      --no-color             Force monochrome output
  -o, --output string        Output format: table, json, markdown, sarif (checks), or jsonschema (template schema) (default "table")
      --profile string       Named Jira profile from config.toml
      --theme string         TUI theme name
```

## gojira issue link

```text
Link two Jira issues

Usage:
  gojira issue link <type> <inward-key> <outward-key> [flags]

Flags:
  -h, --help   help for link

Global Flags:
      --api-version string   Override Jira REST API version (3 or 2)
      --base-url string      Override Jira base URL
      --config string        Path to config.toml
      --no-color             Force monochrome output
  -o, --output string        Output format: table, json, markdown, sarif (checks), or jsonschema (template schema) (default "table")
      --profile string       Named Jira profile from config.toml
      --theme string         TUI theme name
```

## gojira issue transition

```text
Move an issue to another workflow status, with an optional resolution and comment

Usage:
  gojira issue transition <key> <id-or-name> [flags]

Flags:
      --checks string         Content check mode: default, warn, or off
      --comment string        Markdown comment for the transition, or - for stdin
      --comment-file string   File with the Markdown comment, or - for stdin
  -h, --help                  help for transition
      --resolution string     Resolution name, such as Done or Won't Do

Global Flags:
      --api-version string   Override Jira REST API version (3 or 2)
      --base-url string      Override Jira base URL
      --config string        Path to config.toml
      --no-color             Force monochrome output
  -o, --output string        Output format: table, json, markdown, sarif (checks), or jsonschema (template schema) (default "table")
      --profile string       Named Jira profile from config.toml
      --theme string         TUI theme name
```

## gojira issue transitions

```text
List available workflow transitions for an issue

Usage:
  gojira issue transitions <key> [flags]

Flags:
  -h, --help   help for transitions

Global Flags:
      --api-version string   Override Jira REST API version (3 or 2)
      --base-url string      Override Jira base URL
      --config string        Path to config.toml
      --no-color             Force monochrome output
  -o, --output string        Output format: table, json, markdown, sarif (checks), or jsonschema (template schema) (default "table")
      --profile string       Named Jira profile from config.toml
      --theme string         TUI theme name
```

## gojira issue update

```text
Update fields on a Jira issue; flags that you do not give stay as they are

Usage:
  gojira issue update <key> [flags]

Flags:
      --add-label stringArray      Add a label (repeatable)
      --assignee string            Assignee: me, none, an account ID, or an email address
      --checks string              Content check mode: default, warn, or off
      --clear stringArray          Clear a field: assignee, parent, points, due, description, or priority (repeatable)
      --description string         New Markdown description, or - for stdin
      --description-file string    File with the new Markdown description, or - for stdin
      --due string                 New due date as YYYY-MM-DD
  -h, --help                       help for update
      --label stringArray          Replace all labels (repeatable)
      --parent string              New parent or epic key
      --points float               New story point estimate
      --priority string            New priority name
      --remove-label stringArray   Remove a label (repeatable)
      --sprint string              Move to a sprint: active, backlog, or a sprint ID
  -s, --summary string             New summary

Global Flags:
      --api-version string   Override Jira REST API version (3 or 2)
      --base-url string      Override Jira base URL
      --config string        Path to config.toml
      --no-color             Force monochrome output
  -o, --output string        Output format: table, json, markdown, sarif (checks), or jsonschema (template schema) (default "table")
      --profile string       Named Jira profile from config.toml
      --theme string         TUI theme name
```

## gojira issue vote

```text
Vote for a Jira issue

Usage:
  gojira issue vote <key> [flags]

Flags:
  -h, --help   help for vote

Global Flags:
      --api-version string   Override Jira REST API version (3 or 2)
      --base-url string      Override Jira base URL
      --config string        Path to config.toml
      --no-color             Force monochrome output
  -o, --output string        Output format: table, json, markdown, sarif (checks), or jsonschema (template schema) (default "table")
      --profile string       Named Jira profile from config.toml
      --theme string         TUI theme name
```

## gojira issue watch

```text
Add a watcher to an issue

Usage:
  gojira issue watch <key> <account-id> [flags]

Flags:
  -h, --help   help for watch

Global Flags:
      --api-version string   Override Jira REST API version (3 or 2)
      --base-url string      Override Jira base URL
      --config string        Path to config.toml
      --no-color             Force monochrome output
  -o, --output string        Output format: table, json, markdown, sarif (checks), or jsonschema (template schema) (default "table")
      --profile string       Named Jira profile from config.toml
      --theme string         TUI theme name
```

## gojira mcp

```text
Serve Jira tools, resources, and prompts over MCP v2 stdio

Usage:
  gojira mcp [flags]

Flags:
  -h, --help        help for mcp
      --read-only   Omit write tools from MCP discovery and dispatch

Global Flags:
      --api-version string   Override Jira REST API version (3 or 2)
      --base-url string      Override Jira base URL
      --config string        Path to config.toml
      --no-color             Force monochrome output
  -o, --output string        Output format: table, json, markdown, sarif (checks), or jsonschema (template schema) (default "table")
      --profile string       Named Jira profile from config.toml
      --theme string         TUI theme name
```

## gojira meta

```text
Inspect Jira fields, issue types, priorities, statuses, filters, dashboards, and server info

Usage:
  gojira meta [command]

Available Commands:
  dashboards  List dashboards
  fields      List Jira fields
  filters     List favorite filters
  issuetypes  List issue types
  priorities  List priorities
  resolutions List resolutions
  server-info Show Jira server info
  statuses    List statuses

Flags:
  -h, --help   help for meta

Global Flags:
      --api-version string   Override Jira REST API version (3 or 2)
      --base-url string      Override Jira base URL
      --config string        Path to config.toml
      --no-color             Force monochrome output
  -o, --output string        Output format: table, json, markdown, sarif (checks), or jsonschema (template schema) (default "table")
      --profile string       Named Jira profile from config.toml
      --theme string         TUI theme name

Use "gojira meta [command] --help" for more information about a command.
```

## gojira meta dashboards

```text
List dashboards

Usage:
  gojira meta dashboards [flags]

Flags:
  -h, --help   help for dashboards

Global Flags:
      --api-version string   Override Jira REST API version (3 or 2)
      --base-url string      Override Jira base URL
      --config string        Path to config.toml
      --no-color             Force monochrome output
  -o, --output string        Output format: table, json, markdown, sarif (checks), or jsonschema (template schema) (default "table")
      --profile string       Named Jira profile from config.toml
      --theme string         TUI theme name
```

## gojira meta fields

```text
List Jira fields

Usage:
  gojira meta fields [flags]

Flags:
  -h, --help   help for fields

Global Flags:
      --api-version string   Override Jira REST API version (3 or 2)
      --base-url string      Override Jira base URL
      --config string        Path to config.toml
      --no-color             Force monochrome output
  -o, --output string        Output format: table, json, markdown, sarif (checks), or jsonschema (template schema) (default "table")
      --profile string       Named Jira profile from config.toml
      --theme string         TUI theme name
```

## gojira meta filters

```text
List favorite filters

Usage:
  gojira meta filters [flags]

Flags:
  -h, --help   help for filters

Global Flags:
      --api-version string   Override Jira REST API version (3 or 2)
      --base-url string      Override Jira base URL
      --config string        Path to config.toml
      --no-color             Force monochrome output
  -o, --output string        Output format: table, json, markdown, sarif (checks), or jsonschema (template schema) (default "table")
      --profile string       Named Jira profile from config.toml
      --theme string         TUI theme name
```

## gojira meta issuetypes

```text
List issue types

Usage:
  gojira meta issuetypes [flags]

Flags:
  -h, --help   help for issuetypes

Global Flags:
      --api-version string   Override Jira REST API version (3 or 2)
      --base-url string      Override Jira base URL
      --config string        Path to config.toml
      --no-color             Force monochrome output
  -o, --output string        Output format: table, json, markdown, sarif (checks), or jsonschema (template schema) (default "table")
      --profile string       Named Jira profile from config.toml
      --theme string         TUI theme name
```

## gojira meta priorities

```text
List priorities

Usage:
  gojira meta priorities [flags]

Flags:
  -h, --help   help for priorities

Global Flags:
      --api-version string   Override Jira REST API version (3 or 2)
      --base-url string      Override Jira base URL
      --config string        Path to config.toml
      --no-color             Force monochrome output
  -o, --output string        Output format: table, json, markdown, sarif (checks), or jsonschema (template schema) (default "table")
      --profile string       Named Jira profile from config.toml
      --theme string         TUI theme name
```

## gojira meta resolutions

```text
List resolutions

Usage:
  gojira meta resolutions [flags]

Flags:
  -h, --help   help for resolutions

Global Flags:
      --api-version string   Override Jira REST API version (3 or 2)
      --base-url string      Override Jira base URL
      --config string        Path to config.toml
      --no-color             Force monochrome output
  -o, --output string        Output format: table, json, markdown, sarif (checks), or jsonschema (template schema) (default "table")
      --profile string       Named Jira profile from config.toml
      --theme string         TUI theme name
```

## gojira meta server-info

```text
Show Jira server info

Usage:
  gojira meta server-info [flags]

Flags:
  -h, --help   help for server-info

Global Flags:
      --api-version string   Override Jira REST API version (3 or 2)
      --base-url string      Override Jira base URL
      --config string        Path to config.toml
      --no-color             Force monochrome output
  -o, --output string        Output format: table, json, markdown, sarif (checks), or jsonschema (template schema) (default "table")
      --profile string       Named Jira profile from config.toml
      --theme string         TUI theme name
```

## gojira meta statuses

```text
List statuses

Usage:
  gojira meta statuses [flags]

Flags:
  -h, --help   help for statuses

Global Flags:
      --api-version string   Override Jira REST API version (3 or 2)
      --base-url string      Override Jira base URL
      --config string        Path to config.toml
      --no-color             Force monochrome output
  -o, --output string        Output format: table, json, markdown, sarif (checks), or jsonschema (template schema) (default "table")
      --profile string       Named Jira profile from config.toml
      --theme string         TUI theme name
```

## gojira project

```text
Inspect Jira projects, components, and versions

Usage:
  gojira project [command]

Available Commands:
  components  List components of a project
  get         Fetch one Jira project
  list        List visible Jira projects
  versions    List release versions of a project

Flags:
  -h, --help   help for project

Global Flags:
      --api-version string   Override Jira REST API version (3 or 2)
      --base-url string      Override Jira base URL
      --config string        Path to config.toml
      --no-color             Force monochrome output
  -o, --output string        Output format: table, json, markdown, sarif (checks), or jsonschema (template schema) (default "table")
      --profile string       Named Jira profile from config.toml
      --theme string         TUI theme name

Use "gojira project [command] --help" for more information about a command.
```

## gojira project components

```text
List components of a project

Usage:
  gojira project components <key> [flags]

Flags:
  -h, --help   help for components

Global Flags:
      --api-version string   Override Jira REST API version (3 or 2)
      --base-url string      Override Jira base URL
      --config string        Path to config.toml
      --no-color             Force monochrome output
  -o, --output string        Output format: table, json, markdown, sarif (checks), or jsonschema (template schema) (default "table")
      --profile string       Named Jira profile from config.toml
      --theme string         TUI theme name
```

## gojira project get

```text
Fetch one Jira project

Usage:
  gojira project get <key> [flags]

Flags:
  -h, --help   help for get

Global Flags:
      --api-version string   Override Jira REST API version (3 or 2)
      --base-url string      Override Jira base URL
      --config string        Path to config.toml
      --no-color             Force monochrome output
  -o, --output string        Output format: table, json, markdown, sarif (checks), or jsonschema (template schema) (default "table")
      --profile string       Named Jira profile from config.toml
      --theme string         TUI theme name
```

## gojira project list

```text
List visible Jira projects

Usage:
  gojira project list [flags]

Flags:
  -h, --help   help for list

Global Flags:
      --api-version string   Override Jira REST API version (3 or 2)
      --base-url string      Override Jira base URL
      --config string        Path to config.toml
      --no-color             Force monochrome output
  -o, --output string        Output format: table, json, markdown, sarif (checks), or jsonschema (template schema) (default "table")
      --profile string       Named Jira profile from config.toml
      --theme string         TUI theme name
```

## gojira project versions

```text
List release versions of a project

Usage:
  gojira project versions <key> [flags]

Flags:
  -h, --help   help for versions

Global Flags:
      --api-version string   Override Jira REST API version (3 or 2)
      --base-url string      Override Jira base URL
      --config string        Path to config.toml
      --no-color             Force monochrome output
  -o, --output string        Output format: table, json, markdown, sarif (checks), or jsonschema (template schema) (default "table")
      --profile string       Named Jira profile from config.toml
      --theme string         TUI theme name
```

## gojira search

```text
Search Jira issues. Give raw JQL, --preset, or filter flags; do not mix them.
Presets: my-sprint, assigned, unassigned, review, blocked, recent.
Use --cursor with the next page token of the last page to read the next page.

Usage:
  gojira search [jql] [flags]

Flags:
      --assignee string      Assignee: me, none, or an account ID
      --cursor string        Opaque next page token from the last page
      --epic string          Parent epic key
  -h, --help                 help for search
      --label stringArray    Label (repeatable)
      --limit int            Maximum issues on one page (1-100) (default 50)
      --preset string        Preset: my-sprint, assigned, unassigned, review, blocked, or recent
  -p, --project string       Project key (default: default_project)
      --sprint string        Sprint: active, future, backlog, or a sprint ID
      --status stringArray   Status name (repeatable)
      --text string          Text in the summary, description, or comments
      --type stringArray     Issue type (repeatable)

Global Flags:
      --api-version string   Override Jira REST API version (3 or 2)
      --base-url string      Override Jira base URL
      --config string        Path to config.toml
      --no-color             Force monochrome output
  -o, --output string        Output format: table, json, markdown, sarif (checks), or jsonschema (template schema) (default "table")
      --profile string       Named Jira profile from config.toml
      --theme string         TUI theme name
```

## gojira sprint

```text
Manage Jira Software sprints

Usage:
  gojira sprint [command]

Available Commands:
  create      Create a new sprint on a board
  issues      List issues in a sprint
  list        List sprints on a board
  move        Move issues into a sprint, or to the backlog with --backlog

Flags:
  -h, --help   help for sprint

Global Flags:
      --api-version string   Override Jira REST API version (3 or 2)
      --base-url string      Override Jira base URL
      --config string        Path to config.toml
      --no-color             Force monochrome output
  -o, --output string        Output format: table, json, markdown, sarif (checks), or jsonschema (template schema) (default "table")
      --profile string       Named Jira profile from config.toml
      --theme string         TUI theme name

Use "gojira sprint [command] --help" for more information about a command.
```

## gojira sprint create

```text
Create a new sprint on a board

Usage:
  gojira sprint create <board-id> <name> [flags]

Flags:
      --goal string   Sprint goal text
  -h, --help          help for create

Global Flags:
      --api-version string   Override Jira REST API version (3 or 2)
      --base-url string      Override Jira base URL
      --config string        Path to config.toml
      --no-color             Force monochrome output
  -o, --output string        Output format: table, json, markdown, sarif (checks), or jsonschema (template schema) (default "table")
      --profile string       Named Jira profile from config.toml
      --theme string         TUI theme name
```

## gojira sprint issues

```text
List issues in a sprint

Usage:
  gojira sprint issues <sprint-id> [flags]

Flags:
  -h, --help   help for issues

Global Flags:
      --api-version string   Override Jira REST API version (3 or 2)
      --base-url string      Override Jira base URL
      --config string        Path to config.toml
      --no-color             Force monochrome output
  -o, --output string        Output format: table, json, markdown, sarif (checks), or jsonschema (template schema) (default "table")
      --profile string       Named Jira profile from config.toml
      --theme string         TUI theme name
```

## gojira sprint list

```text
List sprints on a board

Usage:
  gojira sprint list <board-id> [flags]

Flags:
  -h, --help           help for list
      --state string   Filter sprint state: active, future, or closed

Global Flags:
      --api-version string   Override Jira REST API version (3 or 2)
      --base-url string      Override Jira base URL
      --config string        Path to config.toml
      --no-color             Force monochrome output
  -o, --output string        Output format: table, json, markdown, sarif (checks), or jsonschema (template schema) (default "table")
      --profile string       Named Jira profile from config.toml
      --theme string         TUI theme name
```

## gojira sprint move

```text
Move issues into a sprint, or to the backlog with --backlog

Usage:
  gojira sprint move <sprint-id|active> <issue-key>... | move --backlog <issue-key>... [flags]

Flags:
      --backlog   Move the issues to the backlog
  -h, --help      help for move

Global Flags:
      --api-version string   Override Jira REST API version (3 or 2)
      --base-url string      Override Jira base URL
      --config string        Path to config.toml
      --no-color             Force monochrome output
  -o, --output string        Output format: table, json, markdown, sarif (checks), or jsonschema (template schema) (default "table")
      --profile string       Named Jira profile from config.toml
      --theme string         TUI theme name
```

## gojira template

```text
List, describe, check, render, and apply CUElang templates

Usage:
  gojira template [command]

Available Commands:
  create      Create a Jira issue or comment from a checked CUE template
  example     Print example JSON data for a template; use it as --data input
  list        List available built-in and custom CUE templates
  render      Render a CUE template as markdown, adf, or wiki
  schema      Print the fields of a template; -o json for the schema, -o jsonschema for JSON Schema
  show        Print the raw CUE schema of a template
  verify      Check YAML, JSON, or CUE input data against a template schema

Flags:
  -h, --help   help for template

Global Flags:
      --api-version string   Override Jira REST API version (3 or 2)
      --base-url string      Override Jira base URL
      --config string        Path to config.toml
      --no-color             Force monochrome output
  -o, --output string        Output format: table, json, markdown, sarif (checks), or jsonschema (template schema) (default "table")
      --profile string       Named Jira profile from config.toml
      --theme string         TUI theme name

Use "gojira template [command] --help" for more information about a command.
```

## gojira template create

```text
Render a template, run the content checks, and create the issue or comment.
Use --dry-run to print the rendered Markdown and the payload with no write.
Templates: comment (comment), epic (Epic), story (Story), task (Task).
Run 'gojira template schema NAME' to see the fields of a template.

Usage:
  gojira template create <name> [flags]

Flags:
      --assignee string     Assignee: me, none, an account ID, or an email address
      --checks string       Content check mode: default, warn, or off (warn and off need checks.allow_override)
  -d, --data string         Template data: a YAML, JSON, or CUE file, @file, or - for stdin
      --dry-run             Render and check the content, but do not write to Jira
  -h, --help                help for create
      --issue string        Target issue key of a comment template
      --label stringArray   Issue label (repeatable)
      --parent string       Parent or epic key
      --points float        Story point estimate
      --set stringArray     Template field as field=value, or list+=item (repeatable)
      --sprint string       Sprint: active, backlog, or a sprint ID

Global Flags:
      --api-version string   Override Jira REST API version (3 or 2)
      --base-url string      Override Jira base URL
      --config string        Path to config.toml
      --no-color             Force monochrome output
  -o, --output string        Output format: table, json, markdown, sarif (checks), or jsonschema (template schema) (default "table")
      --profile string       Named Jira profile from config.toml
      --theme string         TUI theme name
```

## gojira template example

```text
Print example JSON data for a template; use it as --data input

Usage:
  gojira template example <name> [flags]

Flags:
  -h, --help   help for example

Global Flags:
      --api-version string   Override Jira REST API version (3 or 2)
      --base-url string      Override Jira base URL
      --config string        Path to config.toml
      --no-color             Force monochrome output
  -o, --output string        Output format: table, json, markdown, sarif (checks), or jsonschema (template schema) (default "table")
      --profile string       Named Jira profile from config.toml
      --theme string         TUI theme name
```

## gojira template list

```text
List available built-in and custom CUE templates

Usage:
  gojira template list [flags]

Flags:
  -h, --help   help for list

Global Flags:
      --api-version string   Override Jira REST API version (3 or 2)
      --base-url string      Override Jira base URL
      --config string        Path to config.toml
      --no-color             Force monochrome output
  -o, --output string        Output format: table, json, markdown, sarif (checks), or jsonschema (template schema) (default "table")
      --profile string       Named Jira profile from config.toml
      --theme string         TUI theme name
```

## gojira template render

```text
Render a CUE template as markdown, adf, or wiki

Usage:
  gojira template render <name> [flags]

Flags:
  -d, --data string     YAML, JSON, or CUE data file, @file, or - for stdin
  -f, --format string   Output format: markdown, adf, wiki, or json (default "markdown")
  -h, --help            help for render

Global Flags:
      --api-version string   Override Jira REST API version (3 or 2)
      --base-url string      Override Jira base URL
      --config string        Path to config.toml
      --no-color             Force monochrome output
  -o, --output string        Output format: table, json, markdown, sarif (checks), or jsonschema (template schema) (default "table")
      --profile string       Named Jira profile from config.toml
      --theme string         TUI theme name
```

## gojira template schema

```text
Print the fields of a template; -o json for the schema, -o jsonschema for JSON Schema

Usage:
  gojira template schema <name> [flags]

Flags:
  -h, --help   help for schema

Global Flags:
      --api-version string   Override Jira REST API version (3 or 2)
      --base-url string      Override Jira base URL
      --config string        Path to config.toml
      --no-color             Force monochrome output
  -o, --output string        Output format: table, json, markdown, sarif (checks), or jsonschema (template schema) (default "table")
      --profile string       Named Jira profile from config.toml
      --theme string         TUI theme name
```

## gojira template show

```text
Print the raw CUE schema of a template

Usage:
  gojira template show <name> [flags]

Flags:
  -h, --help   help for show

Global Flags:
      --api-version string   Override Jira REST API version (3 or 2)
      --base-url string      Override Jira base URL
      --config string        Path to config.toml
      --no-color             Force monochrome output
  -o, --output string        Output format: table, json, markdown, sarif (checks), or jsonschema (template schema) (default "table")
      --profile string       Named Jira profile from config.toml
      --theme string         TUI theme name
```

## gojira template verify

```text
Check YAML, JSON, or CUE input data against a template schema

Usage:
  gojira template verify <name> [flags]

Aliases:
  verify, validate

Flags:
  -d, --data string   YAML, JSON, or CUE data file, @file, or - for stdin
  -h, --help          help for verify

Global Flags:
      --api-version string   Override Jira REST API version (3 or 2)
      --base-url string      Override Jira base URL
      --config string        Path to config.toml
      --no-color             Force monochrome output
  -o, --output string        Output format: table, json, markdown, sarif (checks), or jsonschema (template schema) (default "table")
      --profile string       Named Jira profile from config.toml
      --theme string         TUI theme name
```

## gojira tui

```text
Launch the Bubble Tea v2 Jira terminal interface

Usage:
  gojira tui [flags]

Flags:
  -h, --help        help for tui
      --no-mouse    Do not read the mouse, so the terminal can select text
      --read-only   Turn off every write key in the TUI

Global Flags:
      --api-version string   Override Jira REST API version (3 or 2)
      --base-url string      Override Jira base URL
      --config string        Path to config.toml
      --no-color             Force monochrome output
  -o, --output string        Output format: table, json, markdown, sarif (checks), or jsonschema (template schema) (default "table")
      --profile string       Named Jira profile from config.toml
      --theme string         TUI theme name
```

## gojira user

```text
Inspect Jira user profiles

Usage:
  gojira user [command]

Available Commands:
  myself      Fetch the authenticated user profile
  search      Search Jira users; --assignable limits the list to the default project

Flags:
  -h, --help   help for user

Global Flags:
      --api-version string   Override Jira REST API version (3 or 2)
      --base-url string      Override Jira base URL
      --config string        Path to config.toml
      --no-color             Force monochrome output
  -o, --output string        Output format: table, json, markdown, sarif (checks), or jsonschema (template schema) (default "table")
      --profile string       Named Jira profile from config.toml
      --theme string         TUI theme name

Use "gojira user [command] --help" for more information about a command.
```

## gojira user myself

```text
Fetch the authenticated user profile

Usage:
  gojira user myself [flags]

Flags:
  -h, --help   help for myself

Global Flags:
      --api-version string   Override Jira REST API version (3 or 2)
      --base-url string      Override Jira base URL
      --config string        Path to config.toml
      --no-color             Force monochrome output
  -o, --output string        Output format: table, json, markdown, sarif (checks), or jsonschema (template schema) (default "table")
      --profile string       Named Jira profile from config.toml
      --theme string         TUI theme name
```

## gojira user search

```text
Search Jira users; --assignable limits the list to the default project

Usage:
  gojira user search <query> [flags]

Flags:
      --assignable   Only users that can take issues in the default project
  -h, --help         help for search

Global Flags:
      --api-version string   Override Jira REST API version (3 or 2)
      --base-url string      Override Jira base URL
      --config string        Path to config.toml
      --no-color             Force monochrome output
  -o, --output string        Output format: table, json, markdown, sarif (checks), or jsonschema (template schema) (default "table")
      --profile string       Named Jira profile from config.toml
      --theme string         TUI theme name
```

## gojira worklog

```text
List and add issue worklogs

Usage:
  gojira worklog [command]

Available Commands:
  add         Record time spent on an issue
  list        List worklogs on an issue

Flags:
  -h, --help   help for worklog

Global Flags:
      --api-version string   Override Jira REST API version (3 or 2)
      --base-url string      Override Jira base URL
      --config string        Path to config.toml
      --no-color             Force monochrome output
  -o, --output string        Output format: table, json, markdown, sarif (checks), or jsonschema (template schema) (default "table")
      --profile string       Named Jira profile from config.toml
      --theme string         TUI theme name

Use "gojira worklog [command] --help" for more information about a command.
```

## gojira worklog add

```text
Record time spent on an issue

Usage:
  gojira worklog add <key> [flags]

Flags:
      --checks string    Content check mode: default, warn, or off
      --comment string   Optional Markdown worklog comment
  -h, --help             help for add
      --time string      Time spent (for example 1h 30m)

Global Flags:
      --api-version string   Override Jira REST API version (3 or 2)
      --base-url string      Override Jira base URL
      --config string        Path to config.toml
      --no-color             Force monochrome output
  -o, --output string        Output format: table, json, markdown, sarif (checks), or jsonschema (template schema) (default "table")
      --profile string       Named Jira profile from config.toml
      --theme string         TUI theme name
```

## gojira worklog list

```text
List worklogs on an issue

Usage:
  gojira worklog list <key> [flags]

Flags:
  -h, --help   help for list

Global Flags:
      --api-version string   Override Jira REST API version (3 or 2)
      --base-url string      Override Jira base URL
      --config string        Path to config.toml
      --no-color             Force monochrome output
  -o, --output string        Output format: table, json, markdown, sarif (checks), or jsonschema (template schema) (default "table")
      --profile string       Named Jira profile from config.toml
      --theme string         TUI theme name
```

