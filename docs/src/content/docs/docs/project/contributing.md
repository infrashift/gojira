---
title: Contributor Guide
description: Build gojira, run the quality gates and follow the rules for code, documentation and the project wiki.
---

## Build

gojira needs Go `1.26.11`. The task files set `GOTOOLCHAIN=local`, so Go
does not download a different compiler.

```sh
make tools-install   # once: the pinned toolchain in .tools/ (Linux amd64)
make build           # or: zmake build
bin/gojira --help
```

`tools.lock` pins a release of each tool, Go and bun included, and the SHA-256
of its Linux amd64 file. `make tools-install` downloads the releases, checks
each SHA-256 and puts the tools in `.tools/`. The task files point every tool
path at `.tools/`. `make tools` compares the installed tools with `tools.lock`.

CI runs the same targets as a developer. `.github/workflows/ci.yml` calls
`scripts/run.sh tools-install` and `scripts/run.sh ci` on each pull request and
each push to `main`. `scripts/run.sh` runs zmake, and GNU Make when zmake cannot
run. The `ci` target runs `verify` and then `docs-build`. CI keeps the SARIF
reports of `bin/reports/` as a build artifact. Run `scripts/run.sh ci` on a
developer box for the same result.

| Tool | Use |
|---|---|
| `go` | Build, test, `gofmt` and `go vet` |
| `staticcheck` | Static analysis, pinned in `go.mod` |
| `golangci-lint` | Go linters, with the rules in `.golangci.yml` |
| `semscope` | NASA Power of 10 checks on the Go code |
| `lexiscope` | ASD-STE100 checks on Markdown and Go comments |
| `whac` | Secret scan of the work tree and the Git history |
| `okfw` | The project wiki: search, validation and the MCP server |
| `shellcheck` | Lint for `scripts/*.sh` |
| `make`, `zmake` | The task runners |

## Run the gates

Run every gate before a commit:

```sh
make verify     # or: zmake verify
```

| Gate | Check |
|---|---|
| `tools` | The installed tools agree with `tools.lock`. |
| `parity` | The `Makefile` and the `ZMakefile` agree. |
| `shellcheck` | The shell scripts pass `shellcheck`. |
| `fmt` | `gofmt` makes no change. |
| `vet` | `go vet` finds no problem. |
| `staticcheck` | `staticcheck` finds no problem. |
| `lint-go` | `golangci-lint` finds no problem. |
| `lint-code` | `semscope` finds no NASA Power of 10 error. |
| `lint-docs` | `lexiscope` finds no ASD-STE100 warning in Markdown and Go comments. |
| `changelog` | `CHANGELOG.md` follows Keep a Changelog 1.1.0. |
| `wiki` | The OKF wiki has a valid schema and no broken links. |
| `cue-vet` | The CUE template schemas are valid. |
| `secrets` | `whac` finds no secret in the work tree or in the Git history. |
| `test` | The Go tests pass with the race detector. |
| `build` | `bin/gojira` builds. |
| `docs-check` | The CLI reference page of this site agrees with the binary. |

Fix each failure. Then run `make verify` again until all gates pass. The
gates write SARIF reports to `bin/reports/`.

## Code rules

### Package layout

Put each new package under `internal/`. Only `cmd/gojira` is outside
`internal/`. Do not make a `pkg/` directory.

### NASA Power of 10

`semscope` checks the Go code with the `nasa-p10` ruleset:

* Keep each function at 60 lines or fewer.
* Give each loop an explicit upper bound. Do not use recursion.
* Put at least two meaningful assertions in each function. Use
  `assert.That` only for conditions that the program controls.
* Return an error for data from Jira, users, agents, files and the
  environment. Do not assert on this data.
* Check each error.

### One service layer

Put each Jira use case in `internal/service`. Each write goes through the
service, so the content checks run for the CLI, the TUI and the MCP server.
A front end defines the small interface that it needs.

### MCP output

The MCP server writes only JSON-RPC frames to standard output. Send each log
to standard error.

### TUI changes

Run the golden screen tests after a layout change. Write the files again
with `UPDATE_GOLDEN=1` only when the new screen is correct. Run
`make docs-demo` to update the screens on this site. See
[Tests and UAT](../testing/).

### Make targets

Add each new target to the `Makefile` and to the `ZMakefile`. Use the same
name, the same `## name: description` help line and the same commands.
`make parity` fails when the two files do not agree.

## Documentation rules

All Markdown, the wiki and the Go comments follow ASD-STE100. `lexiscope`
checks them in `make lint-docs`.

* Write short sentences. Use 20 words or fewer in a procedure and 25 words or
  fewer in other text.
* Use the active voice.
* Write one instruction in each step.
* Do not use modal verbs, such as `should` or `might`.
* Do not use contractions.
* Put commands, keys, file names and Jira values in code spans.

Never put a real secret in a document, a test or a ticket. Use a placeholder
such as `<token>`.

## The project wiki

The project wiki in `.okfw/` holds the architecture, the decisions, the
development case, the runbooks and the UAT plans. `okfw` manages it.

* Search the wiki before you start: `okfw search "<query>"`.
* Read the `index.md` of a directory before you open a concept.
* Write one idea in each concept, with a description of one sentence.
* Link each new concept to the related concepts.
* Use `okfw move` and `okfw delete`. Do not use `mv` or `rm` on wiki files,
  because `okfw` repairs the links.
* Do not edit `index.md` or `log.md`. `okfw` writes these files.
* Put custom metadata under `x-` keys.

`okfw mcp` serves the wiki to an AI agent over MCP stdio.

## Changelog

`CHANGELOG.md` follows [Keep a Changelog 1.1.0](https://keepachangelog.com/en/1.1.0/).

1. Add an entry for each notable change in the same pull request.
2. Put the entry under `## [Unreleased]` and under one change type: `Added`, `Changed`, `Deprecated`, `Removed`, `Fixed`, or `Security`.
3. Write the entry for a user of gojira. Tell what changed and what the user sees.

CI fails a pull request that changes files outside `.okfw/` with no change to `CHANGELOG.md`. The label `no-changelog` skips that check for a change with no visible effect.

## Commits

* Run `make verify` or `zmake verify` before each commit. All gates must
  pass.
* Commit the golden files and the demo screens with the code change that
  changes them.
* Add or update a wiki concept for each new ADR or runbook.
* Keep each commit on one subject. Write a subject line in the imperative
  mood, such as "Add the board switcher".

## This site

The site uses Astro Starlight. The pages are in
`docs/src/content/docs/docs/`.

```sh
make docs-dev      # run the site locally
make docs-build    # build the site into docs/dist
```

The pages follow the same ASD-STE100 rules as the rest of the project.
