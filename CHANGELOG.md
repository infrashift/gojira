# Changelog

This file records all notable changes to gojira.

The format follows [Keep a Changelog 1.1.0](https://keepachangelog.com/en/1.1.0/). The version numbers follow [SemVer 2.0.0](https://semver.org/spec/v2.0.0.html). `make changelog` checks the format.

## [Unreleased]

## [0.2.0] - 2026-12-09

### Added

- `[integrations.whac]` and `[integrations.lexiscope]` in `config.toml` configure each content check tool. Each table has `enabled`, `mode`, `bin` and the settings of the tool. See ADR-0017.
- The report of a content check has a `tools` list and an `errors` list. The result `unchecked` tells that the config enables no tool.

### Changed

- **Incompatible:** The content check tools are optional. A tool runs only when its integration sets `enabled = true`. With no integration, gojira writes with no check.
- **Incompatible:** The per-tool keys of `[checks]` moved to the integration tables. An old key, such as `checks.whac_bin`, stops the config load, and the error gives the new key. `[checks]` keeps `sarif_dir` and `allow_override`.
- `GOJIRA_CHECK_WHAC` and `GOJIRA_CHECK_LEXISCOPE` enable an integration with `block` or `warn`, and disable it with `off`.
- The `--checks warn|off` override changes only the enabled tools.
- A blocked content check gives the error `content check blocked: REASON` with no repeated prefix.
- The README gives the link to the documentation site at <https://infrashift.github.io/gojira/>. GitHub Pages publishes the site from `main`.
- gojira requires `jiraclient` v0.1.1, the first version of the module with the Apache License 2.0 in `LICENSE`. The code of the client does not change.

### Fixed

- lexiscope in `block` mode fails closed. Before, the write continued when the `lexiscope` binary was not there or when lexiscope failed.
- When gojira cannot find a content check tool, the error names the tool and tells where gojira looked. It tells the operator to install the tool, set `bin`, or set `enabled = false`.
- An MCP result for a tool failure tells the agent not to try again, because the operator must correct the setup.

## [0.1.0] - 2026-12-02

### Added

- The Apache License 2.0 in `LICENSE`, with a copy for the `jiraclient` module. Each release archive holds `LICENSE`.
- Release archives for Linux on amd64 and arm64, with a `SHA256SUMS` file and a signed record of each build. A tag `vX.Y.Z` on `main` starts the release workflow. `make package` builds the archives, and `make version` shows the version that a build puts in the binary.
- Terminal interface in the acp-console style: five tabs, issue screens with glamour Markdown, and a key that opens glow.
- TUI forms to create and edit epics, stories, tasks, subtasks, comments, and worklogs, from CUE templates or blank.
- TUI filters by assignee, status, sprint, type, and text, plus a quick filter and JQL search.
- TUI board switcher (`b`) for the current session. A dot marks the current board.
- TUI form for transitions that ask for a resolution, with an optional comment.
- TUI mouse support: a click selects a tab, a row, a child issue, or a chooser item. The wheel also moves the cursor in choosers. `gojira tui --no-mouse` and `[tui] mouse = false` turn the mouse off.
- Shared service layer for the CLI, the MCP server, and the TUI.
- Content checks on each ticket and comment write: `whac` finds secrets and `lexiscope` checks ASD-STE100. The merged report is SARIF 2.1.0.
- `gojira check` command and MCP tool `jira_check_content`.
- Template schemas for agents: `template schema`, `template example`, `--data -`, `--set`, and `--dry-run`. Field errors come back as JSON with exit code 2.
- MCP tools for comment edit, user search, filtered search, backlog moves, and edit metadata. Each MCP tool has read-only, destructive, and idempotent hints.
- Jira client: search pages with `nextPageToken`, custom field discovery by name, partial updates with clears, comment edit, and transition fields.
- Astro Starlight documentation site in `docs/`, with real TUI screens and a CLI reference from the help text.
- CI workflow that runs `make verify`, and a docs workflow that builds the site.
- `make tools-install` installs the pinned tool releases and checks each SHA-256.
- Live UAT for the TUI in tmux, and `make uat-fixtures` for a second Jira project with Scrum and Kanban boards.
- Golden screen tests for the TUI at 80x24 and 120x40.
- This changelog and the `changelog` gate.
- The Jira client is the public Go module `github.com/infrashift/gojira/jiraclient`, with the package `jiraclient/markup`. It imports only the standard library, so other Go services can use it ([ADR-0015](.okfw/decisions/adr-0015-a-public-jiraclient-module-for-other-go-services--01a21d9cd9a7.md)).
- `make jiraclient-check` builds a module outside the repository that imports `jiraclient`. The module has a README, a changelog, and examples that run.
- Jira client: `RemoveWatcher`, `TransitionToCategory` with `ErrNoTransition`, the status category constants, `Config.Limiter` for a request rate, and `Config.UserAgent`.

### Changed

- `gojira --version` shows the release tag, for example `gojira version v0.1.0`. A build from a commit without a tag shows the commit, and a plain `go build` shows `dev`.
- The project name is now gojira. The Go module is `github.com/infrashift/gojira` and the binary is `gojira`.
- The environment variables are now `GOJIRA_THEME`, `GOJIRA_CHECK_WHAC`, and `GOJIRA_CHECK_LEXISCOPE`. The config folder is now `~/.config/gojira`.
- `tools.lock` pins a release of each gate tool, Go and bun included, with the SHA-256 of each Linux amd64 file. `make tools-install` puts them in `.tools/`, and the task files use them from there.
- CI calls Make targets through `scripts/run.sh`, which runs zmake and falls back to GNU Make. The golden workflow is the `ci` target, so CI and a developer box run the same steps. One workflow replaces the separate docs workflow.
- The CUE gate always runs `cue vet`, through `go tool cue` from `go.mod`.
- The UAT script reads the site URL and the account from a local `.uat.env` file.
- The gojira module requires the tag `jiraclient/v0.1.0`. The `replace` directive is gone, so `go install` with a version works. `go.work` still joins the two modules for local work.
- The Jira client imports only the Go standard library, `internal/assert`, and `internal/markup`. A test checks the list. The client owns the authentication mode and API version constants, and the CLI builds the client from the config ([ADR-0015](.okfw/decisions/adr-0015-a-public-jiraclient-module-for-other-go-services--01a21d9cd9a7.md)).

### Removed

- Support for the old `MCP_JIRA_*` environment variables and the `~/.config/mcp-jira` folder.
- The Jira client function `CreateIssueFromTemplate`. No code called it.

### Fixed

- Search pages: the MCP `start_at` argument returned the same page each time.
- The `--theme` flag and the theme environment variable had no effect.
- The `review` preset gave a JQL error.
- `jira_assign_issue` with no account removed the assignee.
- Markdown to ADF gave empty text nodes and repeated task IDs, and Jira refused the result.
- ADF to Markdown lost nested lists and blocks. An edit could delete that content.
- On an 80x24 terminal, the help line wrapped and pushed the header off the screen.
- A new JQL search showed the old rows under the new title, so `enter` could open the wrong issue.

### Security

- Assertions no longer stop the MCP server on bad data from Jira or from a user. The client returns an error.
- A secret in a ticket or a comment blocks the write. The report masks the secret.

[unreleased]: https://github.com/infrashift/gojira/compare/v0.2.0...HEAD
[0.2.0]: https://github.com/infrashift/gojira/releases/tag/v0.2.0
[0.1.0]: https://github.com/infrashift/gojira/releases/tag/v0.1.0
