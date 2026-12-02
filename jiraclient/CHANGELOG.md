# Changelog

This file records the notable changes to the Go module `github.com/infrashift/gojira/jiraclient`. The tags are `jiraclient/vX.Y.Z`.

The format follows [Keep a Changelog 1.1.0](https://keepachangelog.com/en/1.1.0/). The version numbers follow [SemVer 2.0.0](https://semver.org/spec/v2.0.0.html). In version 0, a minor version can change the API.

## [Unreleased]

## [0.1.1] - 2026-12-02

### Added

- `LICENSE` with the text of the Apache License 2.0. The license of the module was not stated before.

## [0.1.0] - 2026-11-27

### Added

- The Jira REST client of gojira as a public module. It imports only the Go standard library.
- Jira Cloud (REST API v3), Jira Server and Data Center (REST API v2), and the Agile REST API v1.0.
- Issues, comments, worklogs, attachments, links, watchers, votes, transitions, search, users, projects, boards, sprints, and epics.
- `RemoveWatcher`, and `TransitionToCategory` with `ErrNoTransition` and the status category constants.
- `Config.Limiter` for a request rate, and `Config.UserAgent`.
- The package `markup`: Markdown to ADF v1 and wiki markup, and back.

[unreleased]: https://github.com/infrashift/gojira/compare/jiraclient/v0.1.1...HEAD
[0.1.1]: https://github.com/infrashift/gojira/compare/jiraclient/v0.1.0...jiraclient/v0.1.1
[0.1.0]: https://github.com/infrashift/gojira/releases/tag/jiraclient/v0.1.0
