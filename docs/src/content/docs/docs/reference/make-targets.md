---
title: Make Targets
description: The GNU Make and zmake targets that build, check, test and document gojira.
---

gojira has two task files with the same targets. GNU Make reads the
`Makefile`. `zmake` reads the `ZMakefile`.
Each target has the same name, the same help line and the same commands in
the two files. `make parity` proves that the two files agree.

Run each target with `make <target>` or with `zmake <target>`. Run `make help`
to list the targets. The task files export `GOTOOLCHAIN=local`, so a build
never downloads a different Go compiler.

## Quality gates

| Target | Description |
|---|---|
| `tools` | Compare the installed tools with `tools.lock` |
| `tools-install` | Install the pinned toolchain from `tools.lock` in `.tools/` (Linux amd64); check each SHA-256 |
| `parity` | Prove that the `Makefile` and the `ZMakefile` agree |
| `shellcheck` | Lint the shell scripts in `scripts/` |
| `fmt` | Fail if `gofmt` changes a Go file |
| `vet` | Run `go vet` across all Go packages |
| `staticcheck` | Run `staticcheck`, pinned in `go.mod` |
| `lint-go` | Run `golangci-lint` across all Go packages |
| `lint-code` | Check the Go code against NASA Power of 10 with `semscope` |
| `lint-docs` | Check Markdown and Go comments against ASD-STE100 with `lexiscope`. Write SARIF to `bin/reports/`. |
| `changelog` | Check `CHANGELOG.md` against Keep a Changelog 1.1.0 |
| `changelog-entry` | Require a `CHANGELOG.md` change against `BASE`. Inputs: `BASE`, `SKIP_CHANGELOG=1` |
| `ci` | The CI workflow: `verify`, then `docs-build` |
| `wiki` | Check the schema and the links of the OKF wiki with `okfw` |
| `cue-vet` | Check the CUE template schemas |
| `jiraclient-check` | Build a module outside the repository that imports `jiraclient`. Fail when it needs a package outside the standard library. |
| `secrets` | Scan the work tree and the Git history with `whac`. Write SARIF to `bin/reports/`. |
| `docs-check` | Prove that the CLI reference page of this site agrees with the binary |
| `verify` | Run every gate above, then `test` and `build` |

## Build and test

| Target | Description |
|---|---|
| `build` | Build `bin/gojira` |
| `test` | Run the Go tests with the race detector |
| `clean` | Remove `bin/` and the coverage file |
| `help` | List the targets |

## Documentation site

| Target | Description |
|---|---|
| `docs-demo` | Write the TUI demo screens in `docs/src/demo/` and the CLI reference page again |
| `docs-dev` | Run this site locally with bun |
| `docs-build` | Build this site into `docs/dist`, the same build as the docs workflow |

Run `make docs-demo` after a change to the TUI layout or to a CLI flag. Then
`make docs-check` passes again.

## Live UAT

These targets call a real Jira site. See [Tests and UAT](../../project/testing/).

| Target | Description |
|---|---|
| `uat` | Run the live CLI and MCP checks. `UAT_KEEP=1` keeps the test issues. |
| `uat-clean` | Delete the kept UAT issues and the local UAT state file |
| `uat-fixtures` | Make the `OPS` fixture project, its boards and its issues for the TUI checks |

## Before a commit

Run `make verify` or `zmake verify`. Fix each failure. Then run the gates
again until all pass.
