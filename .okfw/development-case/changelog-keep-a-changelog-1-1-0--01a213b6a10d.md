---
x-okfw-id: "01a213b6-a10d-7461-987a-b3b3431db550"
title: "Changelog: Keep a Changelog 1.1.0"
type: "DevelopmentCase"
tags:
  - "development-case"
  - "changelog"
  - "release"
x-okfw-created: "2026-11-25T11:17:45-06:00"
x-okfw-timestamp: "2026-11-25T11:17:45-06:00"
description: "Each notable change goes into CHANGELOG.md in the Keep a Changelog 1.1.0 format, and a gate checks the file."
generated:
  by: "claude-code/opus-5-5"
  at: "2026-11-25T11:17:45-06:00"
---

# Changelog: Keep a Changelog 1.1.0

# Changelog: Keep a Changelog 1.1.0

`CHANGELOG.md` at the repository root records each notable change to gojira for people. The file follows [Keep a Changelog 1.1.0](https://keepachangelog.com/en/1.1.0/). Version numbers follow SemVer 2.0.0.

## Rules

1. Add an entry for each notable change in the same pull request as the change.
2. Put new entries under `## [Unreleased]`.
3. Put each entry under one change type: `Added`, `Changed`, `Deprecated`, `Removed`, `Fixed`, or `Security`.
4. Write each entry for a user of gojira, not for a reviewer of the code. Tell what changed and what the user sees.
5. Write the entries in ASD-STE100. `make lint-docs` checks them with `lexiscope`.
6. Do not record wiki-only changes, refactors with no visible effect, or test-only changes.

## Release steps

1. Rename `## [Unreleased]` to `## [X.Y.Z] - YYYY-MM-DD`. Use the release date in ISO 8601 form.
2. Add a new, empty `## [Unreleased]` section above it.
3. Add a link definition for the release, such as `[1.0.0]: https://github.com/infrashift/gojira/releases/tag/v1.0.0`.
4. Point `[unreleased]` at the compare view from the new tag to `HEAD`.
5. Tag the release as `vX.Y.Z`.

To mark a release that the team pulled back, add ` [YANKED]` after the date.

## Gates

- `make changelog` (and `zmake changelog`) runs `scripts/check-changelog.sh`. `make verify` includes it. The script checks the title, the order of the sections, the heading form, the six change types, the list items, and the link definitions.
- The CI workflow runs `scripts/check-changelog.sh --require-entry` on each pull request. A pull request that changes files outside `.okfw/` must also change `CHANGELOG.md`.
- The pull request label `no-changelog` skips the entry check for a change with no visible effect.

See [Standards and rules](/development-case/standards-and-compliance--01a211a81fac.md) and [Quality gates and exit criteria](/development-case/quality-gates-and-exit-criteria--01a211a81fbd.md).
