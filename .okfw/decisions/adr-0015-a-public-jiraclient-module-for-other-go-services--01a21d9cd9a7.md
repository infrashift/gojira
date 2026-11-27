---
x-okfw-id: "01a21d9c-d9a7-79c3-a20c-7681ac12ae9b"
title: "ADR-0015: A public jiraclient module for other Go services"
type: "ADR"
tags:
  - "adr"
  - "go"
  - "layout"
  - "jira"
x-okfw-created: "2026-11-27T09:25:48-06:00"
x-okfw-timestamp: "2026-11-27T09:25:48-06:00"
status: "stable"
description: "Move the Jira client to a nested Go module, jiraclient, for other Go services. The module imports only the standard library."
---

# ADR-0015: A public jiraclient module for other Go services

**Status:** Accepted (2026-11-27)

## Context

gojira has a complete Jira REST client in `internal/jira`. It supports Jira Cloud and Jira Server or Data Center, Basic and PAT authentication, and REST v2 and v3. It obeys `Retry-After`, and it changes Markdown to ADF or wiki markup.

package-watcher, a second Go service, has its own Jira client. It opens, updates and closes issues for CVEs and dependency drift. Two clients for one API double the maintenance. The package-watcher client also has no conversion to ADF.

[ADR-0001](/decisions/adr-0001-strict-internal-go-package-layout--01a211a81f6d.md) keeps each package under `internal/`, so another module cannot import the client. Today `internal/jira` also imports `internal/config` and `internal/templates`. Through them it imports CUE, TOML and YAML, about 150 packages.

The MCP server is not a good backend for a service:

- It uses stdio only, so the service must start a child process for each site.
- A Jira error comes back as text, so the caller cannot read the field that Jira refused.
- Each write goes through the whac and lexiscope checks ([ADR-0012](/decisions/adr-0012-content-checks-with-whac-and-lexiscope--01a2122c8976.md)). A false positive can block an automated security issue.

## Decision

- Move the Jira client to a nested Go module `github.com/infrashift/gojira/jiraclient` in the directory `jiraclient/`. The module has its own `go.mod`.
- The module has two packages: `jiraclient` (the client) and `jiraclient/markup` (Markdown to ADF and wiki markup, and back). It keeps a copy of the assertion package in `jiraclient/internal/assert`.
- The module imports only the Go standard library. Its `go` directive is `1.26.0`, so a caller does not need a newer toolchain.
- The client does no content checks. whac and lexiscope stay in `internal/service`. Each caller owns its content policy.
- The client has no configuration files, templates or profiles. `jiraclient.Config` holds all of its settings. The code that reads `config.Resolved` stays in gojira.
- The module has its own version tags, `jiraclient/vX.Y.Z`. Version 0 can change its API. Each change goes in `CHANGELOG.md`.
- For development, a `go.work` file at the root joins the two modules. From the root, the gates name both `./...` and `./jiraclient/...`.
- The gojira module requires a tagged version of `jiraclient`, because `go install ...@version` refuses a module with a `replace` directive. Until the first tag, a `replace` directive points to `./jiraclient`. Phase 6D removes it.
- Each other package stays under `internal/`. This ADR amends ADR-0001 only for `jiraclient/`.

## Consequences

- gojira and package-watcher share one Jira client. A fix in the client helps both.
- A caller gets ADF on Jira Cloud, REST v3, without its own conversion.
- The client API becomes a contract. An incompatible change needs a new minor version in v0, and a new major version after v1.
- The gates (gofmt, vet, staticcheck, golangci-lint, semscope, lexiscope, tests) must run on two modules. The `Makefile` and the `ZMakefile` get the same targets for `jiraclient/`.
- A release tags `jiraclient/vX.Y.Z` first. Then the gojira module requires that tag.

## Alternatives considered

- **`pkg/jira` in the gojira module:** rejected. A caller then gets the `go 1.26.11` directive. Each module that gojira requires also goes into the module graph of the caller.
- **A separate repository:** rejected for now. It splits one client from its main user, and a change then needs two pull requests. The nested module can move to its own repository later with no change for callers except the import path.
- **An HTTP transport for the MCP server:** rejected. It adds a network service with its own authentication, and it hides structured Jira errors.
- **Copy the client into package-watcher:** rejected. The two copies drift apart.

## Related

- [ISSUE-006](/issues/issue-006-a-shared-jira-client-module-for-other-go-services--01a21d9cd9b2.md)
- [ADR-0001](/decisions/adr-0001-strict-internal-go-package-layout--01a211a81f6d.md), [ADR-0010](/decisions/adr-0010-jira-field-discovery-and-site-type--01a2122c89a3.md), [ADR-0013](/decisions/adr-0013-shared-service-layer-for-the-cli-mcp-and-tui--01a2122be786.md)
