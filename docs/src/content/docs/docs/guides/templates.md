---
title: CUE Ticket Templates
description: Create epics, stories, tasks and comments from checked CUE templates, and write templates of your own.
---

A template is a CUE schema for one kind of ticket or comment. gojira checks
the data against the schema before it calls Jira. The schema then renders
the Markdown body. The CLI, the TUI forms and the MCP server use the same
templates.

## Built-in templates

| Name | Kind | Issue type | Definition | Main fields |
|---|---|---|---|---|
| `epic` | issue | Epic | `#Epic` | summary, business goal, problem statement, scope, milestones, acceptance criteria |
| `story` | issue | Story | `#UserStory` | summary, `as_a`, `i_want`, `so_that`, acceptance criteria |
| `task` | issue | Task | `#Task` | summary, objective, implementation steps, verification steps |
| `comment` | comment | none | `#Comment` | kind, summary, details, action items, references |

Run `gojira template list` to see the built-in templates and the templates in
the user directory.

```text
NAME     KIND     ISSUE TYPE  DEFINITION  SOURCE
comment  comment              #Comment    built-in
epic     issue    Epic        #Epic       built-in
story    issue    Story       #UserStory  built-in
task     issue    Task        #Task       built-in
```

## Read the fields of a template

```sh
gojira template schema story                  # a table of fields
gojira -o json template schema story          # the field list as JSON
gojira -o jsonschema template schema story    # JSON Schema draft 2020-12
gojira template show story                    # the CUE source
```

Each field has a kind: `line`, `area`, `number`, `bool`, `enum`, `list` or
`items`. An `items` field is a list of objects, such as the action items of a
comment.

## Create from a template

1. Write example data to a file:

   ```sh
   gojira template example story > story.json
   ```

2. Replace the values in `story.json`.
3. Check the data and the text:

   ```sh
   gojira check --template story --data story.json
   ```

4. Do a dry run. It renders the Markdown and runs the content checks. It does
   not write to Jira.

   ```sh
   gojira issue create --template story --data story.json --dry-run
   ```

5. Remove `--dry-run` to create the issue.

`gojira template create story --data story.json` does the same as
`gojira issue create --template story`.

### The data flags

| Flag | Use |
|---|---|
| `--data FILE` | Read YAML, JSON or CUE data from a file |
| `--data @FILE` | The same as `--data FILE` |
| `--data -` | Read the data from standard input |
| `--set field=value` | Set one field. The flag is repeatable. |
| `--set list+=item` | Add one item to a list field |
| `--dry-run` | Render and check, with no write |

The `--set` values go on top of the `--data` values. gojira fills `project`
from the default project when the data has no project.

```sh
gojira -o json issue create --template story --data story.json \
  --set epic_key=OPS-40 --assignee me --sprint active

gojira template example task |
  gojira issue create --template task --data - \
    --set summary="Add the sprint filter" \
    --set implementation_steps+="Add the flag"
```

`--assignee`, `--sprint`, `--points`, `--label` and `--parent` set Jira
fields that are not in the template.

### Comments from a template

```sh
printf 'kind: blocker\nsummary: The restore test fails\ndetails: The bucket key is not valid.\n' |
  gojira comment add OPS-41 --template comment --data -
```

The `blocker` kind adds a warning callout. The `resolution` kind adds a tip
callout.

## Render a template

`gojira template render` shows the output of a template with no Jira call.

```sh
gojira template render story --data story.json               # Markdown
gojira template render story --data story.json --format adf  # ADF v1 JSON
gojira template render story --data story.json --format wiki # Wiki Markup
```

Jira Cloud (REST API v3) gets ADF. Jira Server (REST API v2) gets Wiki
Markup. `gojira template verify story --data story.json` checks the data
only. `validate` is an alias of `verify`.

## Exit codes

| Code | Meaning | Output with `-o json` |
|---|---|---|
| `0` | The command passed. | The result |
| `1` | A general error occurred. | The error text on standard error |
| `2` | The template data is not valid. | `{"errors":[{"field":"...","message":"..."}]}` |
| `3` | The content checks blocked the write. | The check report |

An example of exit code 2:

```text
$ gojira check --template story --set summary="Restore test"
error: template story: project: value is required; as_a: value is required; ...
$ echo $?
2
```

## Require templates

Set `templates.require` in `config.toml` to make templates necessary for some
issue types and for comments:

```toml
[templates]
require = ["Epic", "Story", "Task", "comment"]
```

A plain write of one of these types then fails. The CLI needs `--no-template`
for a plain write. The MCP plain write tools return an error that names the
template tools.

## Override a built-in template

gojira reads user templates from `templates/` next to `config.toml`. On Linux
the directory is `~/.config/gojira/templates/`. A file with the name of a
built-in template replaces that template.

1. Make the directory:

   ```sh
   mkdir -p ~/.config/gojira/templates
   ```

2. Copy the built-in schema:

   ```sh
   gojira template show story > ~/.config/gojira/templates/story.cue
   ```

3. Add fields or stricter CUE constraints. Keep the definition name
   `#UserStory`.
4. Check the template with sample data:

   ```sh
   gojira template verify story --data story.json
   ```

5. Preview the output with `gojira template render story --data story.json`.

## Write a new template

A new file name gives a new template. The schema must define `#Template`.

1. Copy a built-in schema with a new file name:

   ```sh
   gojira template show task > ~/.config/gojira/templates/bug.cue
   ```

2. Change the definition name to `#Template`.
3. Set `issue_type` to the Jira issue type, such as `"Bug"`. For a comment
   template, set `issue_type` to `""`.
4. Change the fields and the `markdown` field.
5. Run `gojira template list`. The `bug` row shows the path of the file.

The new template shows in the TUI and to agents with no code change.

### Schema rules

* Each template must have a `markdown` string field. This field is the body
  of the ticket or the comment.
* `issue_type` must be a fixed string. A template with a different value is
  not valid.
* Give each field explicit bounds, such as `strings.MinRunes(1)`. Bad data
  then fails before the Jira call.
* gojira reads at most 64 user `.cue` files of at most 64 KiB each.

### Form attributes

The `@form` attribute sets how a field shows in the TUI form and in the
schema for agents:

```cue
i_want: string & strings.MinRunes(1) @form(label="I want", widget=area, help="The capability that the user wants.")
```

| Key | Meaning |
|---|---|
| `label` | The text next to the field |
| `widget` | `line` for one line of text, or `area` for a multi-line Markdown field |
| `help` | The help text under the field |

A field with no `@form` attribute gets a label from its name. The `widget`
key applies only to string fields. Other keys are an error. The kind of the
field comes from its CUE type. A fixed list of string values, such as the
`priority` field, gives an `enum`.
