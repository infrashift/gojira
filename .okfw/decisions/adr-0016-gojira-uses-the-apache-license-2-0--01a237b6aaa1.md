---
x-okfw-id: "01a237b6-aaa1-7361-93bc-5cf4c7cc9ded"
title: "ADR-0016: gojira uses the Apache License 2.0"
type: "ADR"
tags:
  - "adr"
  - "license"
  - "release"
x-okfw-created: "2026-12-02T11:04:07-06:00"
x-okfw-timestamp: "2026-12-02T11:04:41-06:00"
description: "gojira and its jiraclient module use the Apache License 2.0, and each release archive holds LICENSE."
status: "stable"
---

# ADR-0016: gojira uses the Apache License 2.0

# ADR-0016: gojira uses the Apache License 2.0

**Status:** Accepted
**Date:** 2026-12-02
**Source:** The user selected the license on 2026-12-02, before the first binary release (v0.1.0).

## Context

- The repository had no `LICENSE` file. So a user had no right to use, copy or change gojira or the `jiraclient` module.
- The first release of gojira publishes binaries, and the `jiraclient` module is for other Go services ([ADR-0015](/decisions/adr-0015-a-public-jiraclient-module-for-other-go-services--01a21d9cd9a7.md)).
- The Go dependencies of the binary use MIT, BSD and Apache-2.0 terms. Each of them fits the Apache License 2.0. No dependency uses MPL or a GPL license.
- lexiscope, semscope and ztree use the Apache License 2.0.

## Decision

- `LICENSE` holds the text of the Apache License 2.0, without changes. Its SHA-256 is `cfc7749b96f63bd31c3c42b5c471bf756814053e847c10f3eb003417bc523d30`, the hash of `LICENSE-2.0.txt` from apache.org. lexiscope and semscope use the same file.
- `jiraclient/LICENSE` is a copy. The Go module zip of `jiraclient` holds only the files below `jiraclient/`, so the module needs its own copy.
- Each release archive holds `LICENSE` next to the binary ([Release gojira](/runbooks/release-gojira--01a237b24993.md)).
- `README.md` names the license.

## Consequences

- A user can use, copy, change and distribute gojira under the terms of the Apache License 2.0, with its patent grant.
- The tag `jiraclient/v0.1.0` has no `LICENSE`. The next `jiraclient` tag gives the license to the users of the module.
- A new dependency must use a license that fits Apache-2.0.

## Alternatives considered

- **MIT.** Rejected: the user selected Apache-2.0. Apache-2.0 also has an explicit patent grant, and the other infrashift tools use it.
- **No license.** Rejected: without a license, a user has no right to use the code or the binaries.
