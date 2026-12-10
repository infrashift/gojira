---
title: Design Decisions
description: A short summary of each ADR of gojira, with the choice and the reason.
---

The project wiki keeps the full text of each ADR, with its context and its
consequences. This page gives the choice and
the reason of each ADR in short form.

## ADR-0001: Strict internal Go package layout

gojira is a tool, not a Go library. The entry point is in `cmd/gojira`. All
other packages are under `internal/`, and the project has no `pkg/`
directory. So no other module can import the internal types, and the
internal APIs can change freely.

## ADR-0002: NASA Power of 10 and ASD-STE100 quality gates

gojira calls Jira, shows text from Jira in a terminal and serves AI agents.
`semscope` checks the Go code against the NASA Power of 10 rules. `lexiscope`
checks the documentation and the Go comments against ASD-STE100. Each gate
runs in `make verify` and `zmake verify`.

## ADR-0003: CUE templates and Markdown to ADF conversion

Jira Cloud REST API v3 needs ADF v1 JSON. Jira Server REST API v2 needs Wiki
Markup. Users write Markdown in CUE templates, and `jiraclient/markup` converts
it to the format of the site. CUE finds an empty summary or an empty list of
acceptance criteria before the HTTP request.

## ADR-0004: GNU Make and zmake parity

Developers use GNU Make and `zmake`. The `Makefile` and the `ZMakefile` have
the same targets, the same help lines and the same commands.
`scripts/check-make-parity.sh` compares the dry-run output of the two files
and fails on a difference.

## ADR-0005: MCP v2 stdio server with a read-only guard

AI agents connect to local MCP servers over stdio. The server uses the
official Go SDK and sends all logs to standard error, because a stray byte on
standard output breaks the JSON-RPC frames. `--read-only` removes the write
tools, so a review agent cannot change Jira.

## ADR-0006: Dynamic TOML themes in Bubble Tea v2

Developers use dark terminals, light terminals and `NO_COLOR` sessions. The
TUI has built-in themes and reads custom TOML themes at run time. The theme
picker shows each theme at once and saves the choice to `config.toml`.

## ADR-0007: TUI architecture in the acp-console style

The first TUI was hard to read and could not create or edit issues. The new
TUI uses the five rows of the acp-console, five tabs and a stack of issue
screens. It calls Jira only through the `tui.Backend` interface. Custom form
widgets replace `huh`.

## ADR-0008: Glamour Markdown views and a glow key

Users want to read tickets as in `glow`. glow is an application, but its
Markdown engine, glamour, is a library. The issue screen renders Markdown
with glamour and the theme colors. The `v` key opens the issue in `glow`.

## ADR-0009: Assertions only for program invariants

`assert.That` panics, and the MCP SDK does not recover a panic. An assertion
on Jira data can stop the server. So assertions check only the conditions
that the program controls. Data from Jira, users, agents and files gets an
error.

## ADR-0010: Jira field discovery and site type

Each Jira site has its own custom field IDs for story points and sprints. The
client finds these fields by name, and profile keys can replace them. The
`deployment` key selects the Cloud or the Server payloads, because the search
endpoints and the user fields are different.

## ADR-0011: CUE templates drive TUI forms and agent schemas

The TUI needs forms for the template fields, and agents need a field list
before they write. The template engine walks each CUE definition and returns
the fields with labels, kinds and defaults. The TUI builds its forms from
this list. Agents get JSON Schema draft 2020-12.

## ADR-0012: Content checks with whac and lexiscope

An agent can paste a secret into a ticket by mistake. Each write runs the
pinned `whac` and `lexiscope` binaries and merges their reports into one
SARIF 2.1.0 log. ADR-0017 makes each tool optional.

## ADR-0013: Shared service layer for the CLI, MCP and TUI

The three front ends each called the Jira client, so a check on one front
end did not protect the others. `internal/service` now holds every use case
and every write. A fix in the service applies to all three front ends.

## ADR-0017: Optional content check integrations

A new install with no `whac` binary stopped each write, and the error did not
tell how to correct it. Now each tool is an optional integration in
`[integrations.whac]` or `[integrations.lexiscope]`. A tool runs only when the
config enables it. Each tool in block mode fails closed. The error tells where
gojira looked for the binary and how to correct the problem.
