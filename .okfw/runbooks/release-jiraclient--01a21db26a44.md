---
x-okfw-id: "01a21db2-6a44-7003-887a-6a1ccd96820a"
title: "Release jiraclient"
type: "Runbook"
tags:
  - "runbook"
  - "jiraclient"
  - "release"
x-okfw-created: "2026-11-27T09:49:21-06:00"
x-okfw-timestamp: "2026-11-27T09:49:21-06:00"
description: "Tag and push a version of the jiraclient module, and move the gojira module to the tag."
---

# Release jiraclient

Release a version of the Go module `jiraclient` ([ADR-0015](/decisions/adr-0015-a-public-jiraclient-module-for-other-go-services--01a21d9cd9a7.md)).

## Rules

- The tag is `jiraclient/vX.Y.Z`. A tag without the prefix `jiraclient/` names the gojira module, not the client.
- Tag a commit on `main` after the merge. Never tag a branch.
- In version 0, a minor version can change the API. Tell each change in `jiraclient/CHANGELOG.md`.

## Procedure: release a version

1. Merge the pull request into `main`. Run `make verify` on `main`.
2. Move the `[Unreleased]` items of `jiraclient/CHANGELOG.md` to a new version section with the date.
3. Run `git tag -a jiraclient/vX.Y.Z -m "jiraclient vX.Y.Z"` on the merge commit.
4. Run `git push origin jiraclient/vX.Y.Z`.
5. Make sure that the tag resolves: `GOPRIVATE=github.com/infrashift/* go list -m github.com/infrashift/gojira/jiraclient@vX.Y.Z`.

## Procedure: the first release

1. Do the steps of the procedure "release a version" for `v0.1.0`.
2. In the gojira `go.mod`, require `jiraclient` `v0.1.0`.
3. Remove the `replace` directive.
4. Run `make verify`. The `go.work` file still joins the two modules for local work.
5. Open a pull request with the change.

## Procedure: a caller

1. In the caller, run `go get github.com/infrashift/gojira/jiraclient@vX.Y.Z`.
2. Read `jiraclient/CHANGELOG.md` for the changes since the last version.
