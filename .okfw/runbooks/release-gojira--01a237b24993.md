---
x-okfw-id: "01a237b2-4993-72cd-8471-7a076fd720d5"
title: "Release gojira"
type: "Runbook"
tags:
  - "runbook"
  - "release"
x-okfw-created: "2026-12-02T10:59:20-06:00"
x-okfw-timestamp: "2026-12-02T10:59:20-06:00"
description: "Tag a version of gojira. The release workflow then publishes the Linux archives, the SHA256SUMS file and a signed record of each build."
---

# Release gojira

# Release gojira

Release a version of the gojira binary. The jiraclient module has its own tags and its own runbook: [Release jiraclient](/runbooks/release-jiraclient--01a21db26a44.md).

## Rules

- The tag is `vX.Y.Z`, with no prefix. A tag `jiraclient/vX.Y.Z` names the client module, and the release workflow ignores it.
- Tag a commit on `main` after the merge. Never tag a branch. The workflow stops when the tag is not on `main`.
- `CHANGELOG.md` must have the section `## [X.Y.Z] - YYYY-MM-DD` before you push the tag. The release notes come from that section.
- The binary uses the jiraclient tag that `go.mod` requires, because `make package` turns off the Go workspace. To release a change in `jiraclient/`, release jiraclient first.

## Procedure: release a version

1. In a pull request, move the `[Unreleased]` items of `CHANGELOG.md` to a new section `## [X.Y.Z] - YYYY-MM-DD`.
   - Add the link definition `[X.Y.Z]: https://github.com/infrashift/gojira/releases/tag/vX.Y.Z`.
   - Make the `[unreleased]` link compare from `vX.Y.Z`.
2. Merge the pull request into `main`. Run `make verify` on `main`.
3. Run `git tag -a vX.Y.Z -m "gojira vX.Y.Z"` on the merge commit.
4. Run `git push origin vX.Y.Z`. The tag starts `.github/workflows/release.yml`.
5. Make sure that the release workflow passes. Its jobs are verify, package, smoke on amd64 and arm64, and publish.

## What the release holds

- `gojira_vX.Y.Z_linux_amd64.tar.gz` and `gojira_vX.Y.Z_linux_arm64.tar.gz`. Each archive holds the directory of the same name, with `gojira`, `LICENSE`, `README.md` and `CHANGELOG.md`.
- `SHA256SUMS`, with the SHA-256 of each archive.
- A signed record of the build of each archive. GitHub keeps the record, and `gh attestation verify` checks it.

## Check a release

1. Run `sha256sum -c --ignore-missing SHA256SUMS` in the folder of the downloads.
2. Run `gh attestation verify gojira_vX.Y.Z_linux_amd64.tar.gz --repo infrashift/gojira`.
3. Run `gojira --version`. The output is `gojira version vX.Y.Z`.

## Build the archives on a developer box

Run `make package VERSION=vX.Y.Z`. The archives and `SHA256SUMS` go into `dist/`. Two builds of one commit give the same archives.
