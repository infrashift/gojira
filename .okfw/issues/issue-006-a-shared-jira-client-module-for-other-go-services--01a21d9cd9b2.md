---
x-okfw-id: "01a21d9c-d9b2-7153-a6a0-88087fa89bec"
title: "ISSUE-006: A shared Jira client module for other Go services"
type: "issue"
x-okfw-kind: "issue"
tags:
  - "issue"
  - "jira"
  - "library"
x-okfw-created: "2026-11-27T09:25:48-06:00"
x-okfw-timestamp: "2026-11-27T09:25:48-06:00"
description: "Make internal/jira a public module, jiraclient, with the operations that package-watcher needs."
---

# ISSUE-006: A shared Jira client module for other Go services

**State:** Done. Pull request 5 merged all phases, and the tag `jiraclient/v0.1.0` exists. The gojira module requires the tag. The design is in [ADR-0015](/decisions/adr-0015-a-public-jiraclient-module-for-other-go-services--01a21d9cd9a7.md).

## Problem

package-watcher needs a Jira client. It has its own client today. gojira has a better client in `internal/jira`. But another module cannot import it ([ADR-0001](/decisions/adr-0001-strict-internal-go-package-layout--01a211a81f6d.md)). The MCP server is not a good backend for a service. It uses stdio only, and it returns errors as text. Its content checks can also block an automated issue.

## What package-watcher needs

| Operation | In `internal/jira` today |
|---|---|
| Find an issue by a label with JQL, with its status category | `Search` with `SearchPage.Fields`. Yes. |
| Create with the type, priority, due date, labels and Markdown text | `CreateIssue`. Yes. |
| Update the fields, and add or remove labels | `UpdateIssue` with `AddLabels` and `RemoveLabels`. Yes. |
| Read the status category, the labels and the assignee ID | `GetIssue`. Yes. |
| Set or clear the assignee (account ID or user name) | `AssignIssue`. Yes. |
| Add a watcher | `AddWatcher`. Yes. |
| Remove a watcher | No. |
| Transition to a status of a status category (done, new, indeterminate) | No. `TransitionIssue` matches an ID or a name. |
| Add a comment in Markdown | `AddComment`. Yes. |
| Read the fields that Jira refused in an HTTP 400 | `APIError.Errors`. Yes. |
| Obey a request rate | No. |

## Phases

One pull request for each phase. All gates pass before the next phase.

- [x] **6A: cut the dependencies of `internal/jira`.**
  - Move the API version and the authentication mode constants into `internal/jira`. `internal/config` uses them from there.
  - Move `FromResolved` out of `internal/jira`. It is now `jiraFromResolved` in `internal/cli`.
  - Delete `CreateIssueFromTemplate`. No code called it.
  - Add a test that reads `go list -deps ./internal/jira`. The test fails for a package that is not in the standard library, `internal/assert` or `internal/markup`.
- [x] **6B: fill the gaps.**
  - `RemoveWatcher(ctx, key, user)`. It uses the query parameter `accountId` on Cloud and `username` on Server.
  - `TransitionToCategory(ctx, key, categories ...string)`. It uses the first transition whose target status has one of the categories, in the order of the categories. It returns `ErrNoTransition` when the workflow has no such transition.
  - `Config.Limiter`, an interface with `Wait(context.Context) error`. The client calls it before each request. `golang.org/x/time/rate.Limiter` obeys the interface, so the client does not import it.
  - `Config.UserAgent`.
  - Tests with `httptest` for Cloud and Server, and a live test for the watchers and the categories.
- [x] **6C: move the client to the module `jiraclient/`.**
  - Use `git mv` to move `internal/jira` to `jiraclient/` (package `jiraclient`) and `internal/markup` to `jiraclient/markup`. Copy `internal/assert` to `jiraclient/internal/assert`.
  - Write `jiraclient/go.mod` with `go 1.26.0` and no requirements. Add `go.work` at the root, and a `replace` directive until the first tag.
  - Change the imports in `internal/cli`, `internal/mcpserver`, `internal/service` and `internal/tui`.
  - Run each gate on both modules, in the `Makefile`, the `ZMakefile` and CI. Keep `make parity` green.
  - Change rule 3 in `CLAUDE.md`, the [system architecture](/architecture/system-architecture--01a211a81f5a.md) and the [standards](/development-case/standards-and-compliance--01a211a81fac.md).
- [x] **6D: documents and the first release.**
  - A package comment and `Example` tests that run: create, update the labels, transition to a category and read a refused field.
  - `jiraclient/README.md` and `jiraclient/CHANGELOG.md` with version 0.1.0.
  - The guide [Use jiraclient from another Go service](/guides/use-jiraclient-from-another-go-service--01a21db26a39.md) and the runbook [Release jiraclient](/runbooks/release-jiraclient--01a21db26a44.md).
  - `make jiraclient-check` builds a module outside the repository that imports `jiraclient`. `make verify` runs it.
  - The maintainer tags `jiraclient/v0.1.0` on `main` after the merge. The runbook tells the steps.

## Acceptance criteria

- [x] The maintainer accepts ADR-0015.
- [x] `go list -deps` of `jiraclient` shows only the standard library and the packages of the module.
- [x] A module outside this repository can import `github.com/infrashift/gojira/jiraclient`. `make jiraclient-check` does it in CI.
- [x] The CLI, the TUI and the MCP server work as before. The tests pass, and a CLI round trip passed on a Jira Cloud site.
- [x] `jiraclient/v0.1.0` exists.

## Risks

- **Two modules in one repository:** each gate, the tool versions and CI must cover both. Phase 6C changes the scripts.
- **The API becomes a contract:** gojira can no longer change the client freely. Version 0 and the changelog lower this risk.
- **The release order:** the tag of `jiraclient` comes before the change of the gojira `go.mod`.
- **A private repository:** a caller needed `GOPRIVATE` and a GitHub token. The repository is public since 2026-11-27, so a caller needs neither.

## Related

- package-watcher ISSUE-028 uses this module for its Jira adapter.
