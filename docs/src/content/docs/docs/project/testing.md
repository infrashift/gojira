---
title: Tests and UAT
description: Unit tests, golden screen tests, live UAT against a Jira site and the quality gates of gojira.
---

gojira has three levels of tests. Unit tests and golden screen tests run with
no network. The live UAT runs against a real Jira site.

## Unit tests

```sh
make test       # go test -race ./...
zmake test
```

* The service tests use an `httptest` Jira server and a fake content
  checker.
* The CLI tests run the Cobra commands against the same fake server.
* The TUI tests drive the Bubble Tea model with keys and a fake backend. They
  need no terminal.
* The content check tests use a fake process runner and check the merged
  SARIF log.

## Golden screen tests

The golden tests keep the plain text of each TUI screen in
`internal/tui/testdata/golden/`. A golden file is a screenshot with no color.

* Each scenario runs at 80x24 and at 120x40.
* The scenarios include the list tabs, the issue screen, the help, the filter
  menu and the new issue chooser.
* Other scenarios show the story form, the comment preview, the transition
  chooser and the transition form.
* More scenarios show the board chooser, a board switch, the delete box and
  the box of a blocked write.
* One more file keeps the message for a terminal that is too small.
* A fixed clock keeps the relative times the same in each run.

After a layout change:

1. Run `go test ./internal/tui -run TestGolden`. The test fails and shows the
   old and the new screen.
2. Read the diff.
3. When the new screen is correct, write the files again:

   ```sh
   UPDATE_GOLDEN=1 go test ./internal/tui -run TestGolden
   ```

4. Commit the golden files with the code change.

Each golden file must fit in its terminal size. A wide help line once pushed
the header off an 80x24 screen. The golden files found this fault.

### Demo screens

`TestDocsDemoScreens` uses the same method for the screens on this site. It
drives the TUI with sample data and compares the text with the files in
`docs/src/demo/`. `make docs-demo` writes these files and the CLI reference
page again.

## Live UAT

The live checks create issues with the label `gojira-uat` in a test project.
They remove the issues at the end. Use a test site. Do not use the live site
of the team.

### Setup

1. Set `JIRA_BASE_URL` and `JIRA_EMAIL`, or put them in `.uat.env` at the
   root of the repository. Git ignores this file.
2. Put the API token in the file that `JIRA_TOKEN_FILE` names. The default is
   `~/.config/gojira/jira.token`. You can also set `JIRA_API_TOKEN`.
3. Set `UAT_PROJECT` (default `SCRUM`) and `UAT_BOARD` (default `1`).

### CLI and MCP checks

```sh
make uat                 # run the checks and remove the issues
make uat UAT_KEEP=1      # keep the issues for a manual check
make uat-clean           # remove kept issues and .uat-state.json
```

The `zmake` targets have the same names.

### TUI checks

```sh
scripts/uat.sh tui
```

The script starts the TUI in `tmux`, sends keys and reads the screen. It then
checks the results in Jira with the CLI.

For a manual check, start the TUI in `tmux` with a fixed size:

```sh
tmux new-session -d -s gj -x 140 -y 44 'gojira tui'
tmux send-keys -t gj 2
tmux capture-pane -t gj -p
```

### The OPS fixture project

The TUI checks need a second project with more boards and a workflow that
asks for a resolution. `make uat-fixtures` makes these objects. They stay in
Jira. The command needs a Jira administrator account. You can run it again
at any time. It makes only the objects that are not there.

The fixtures are:

* The company-managed project `OPS`
* An issue type scheme with Epic, Story, Task and Subtask
* A workflow scheme with the Jira system workflow. The "Resolve Issue" and
  "Close Issue" transitions ask for a resolution.
* The resolutions `Won't Do` and `Duplicate`
* A Scrum board and a Kanban board, with one active sprint and one future
  sprint
* Sample issues with the label `gojira-fixture`
* A task that stage 8 of the TUI check resolves and then opens again

Stage 8 switches to the `OPS` boards with the `b` key and uses the
resolution form. The script skips this stage when the fixture task is not
there. `make uat-clean` does not delete the fixtures.

### Live Go tests

```sh
JIRA_BASE_URL=https://example.atlassian.net JIRA_EMAIL=ada@example.com \
JIRA_API_TOKEN=<token> UAT_PROJECT=SCRUM \
  go test -tags live -run Live ./internal/jira
```

The read test checks field discovery, search pages, statuses, issue types,
users, edit metadata and transitions. The write test creates an epic and a
task, changes their fields and deletes them.

### UAT plans

The project wiki has four UAT plans:

* CLI and REST API
* CUE templates and markup conversion
* MCP v2 stdio server
* TUI workflows and dynamic themes

A release needs all four plans to pass and `make secrets` to report zero
findings.

## Quality gates

`make verify` and `zmake verify` run every gate, then the tests and the
build:

```text
tools parity shellcheck fmt vet staticcheck lint-go lint-code lint-docs
wiki cue-vet secrets test build docs-check
```

Each command must exit with code `0`. See the [contributor guide](../contributing/)
and [Make Targets](../../reference/make-targets/).
