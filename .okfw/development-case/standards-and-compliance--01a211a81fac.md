---
x-okfw-id: "01a211a8-1fac-7e3b-860f-ea1136ef441a"
title: "Standards and rules"
type: "DevelopmentCase"
tags:
  - "development-case"
  - "standards"
  - "compliance"
x-okfw-created: "2026-11-25T01:42:40-06:00"
x-okfw-timestamp: "2026-11-25T04:18:32-06:00"
description: "Defines mandatory code, documentation, protocol, and security standards with automated checks."
status: "stable"
---

# Standards and rules


Every change in `gojira` obeys seven binding standards. Automated gates verify each standard before a phase closes.

## Binding standards

- **NASA Power of 10 (`semscope`):** Keep functions at 60 lines or fewer, bound loops, and avoid recursion. Check returns, limit pointers, and assert invariants via `internal/assert`.
- **ASD-STE100 (`lexiscope`):** Limit steps to 20 words and sentences to 25 words, use active voice, write one instruction per step, and use approved terms.
- **Go lint (`gofmt`, `go vet`, `staticcheck`, `golangci-lint`):** Format every Go file with `gofmt` and keep zero findings across `go vet`, `staticcheck`, and `.golangci.yml`.
- **Open Knowledge Format v0.3 (`okfw`):** Keep valid YAML frontmatter, intact internal links, and generated `index.md` files across all eight bundles.
- **MCP Server v2 (`2026-07-28`):** Serve stateless stdio JSON-RPC 2.0 via `github.com/modelcontextprotocol/go-sdk`, handle `server/discover`, and write all logs strictly to `os.Stderr`.
- **Keep a Changelog 1.1.0 (`make changelog`):** Record each notable change under `## [Unreleased]` in `CHANGELOG.md`. See [Changelog: Keep a Changelog 1.1.0](/development-case/changelog-keep-a-changelog-1-1-0--01a213b6a10d.md).
- **Security and boundaries:** Keep all packages under `internal/`, except the public `jiraclient/` module ([ADR-0015](/decisions/adr-0015-a-public-jiraclient-module-for-other-go-services--01a21d9cd9a7.md)), and write local config files with mode `0600`. Strip terminal escapes via `internal/sanitize` and scan secrets with `whac-a-leak` (`whac`). Run the `whac` and `lexiscope` content checks in `internal/service` before each Jira write.

See [ADR-0001](/decisions/adr-0001-strict-internal-go-package-layout--01a211a81f6d.md) and [ADR-0002](/decisions/adr-0002-nasa-power-of-10-and-asd-ste100-quality-gates--01a211a81f74.md).
