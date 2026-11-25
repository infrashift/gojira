---
x-okfw-id: "01a2122c-8995-7aba-b9bb-dff9853fedb7"
title: "ADR-0009: Assertions only for program invariants"
type: "ADR"
tags:
  - "adr"
  - "nasa-p10"
  - "quality"
x-okfw-created: "2026-11-25T04:07:18-06:00"
x-okfw-timestamp: "2026-11-25T04:18:32-06:00"
description: "Assertions check program invariants; external data gets an error."
generated:
  by: "claude-code/opus-5-5"
  at: "2026-11-25T04:07:18-06:00"
status: "stable"
---

# ADR-0009: Assertions only for program invariants

# ADR-0009: Assertions only for program invariants

**Date:** 2026-11-25

## Context

NASA Power of 10 rule 5 asks for two assertions in each function. `assert.That` panics. The MCP server runs every tool call in one process. The MCP SDK does not recover panics. An assertion on a Jira response, a flag size, or an ADF mark count could stop the server.

## Decision

- Use `assert.That` only for conditions that the program controls: pointers that the program sets, loop limits, constants, and results of its own functions.
- Return an error for data from Jira, users, agents, files, environment variables, and external tools.
- Every function has at least two meaningful assertions. Do not add assertions that are always true.
- `semscope` checks the average for each Go module with the `nasa-p10` ruleset. Test files do not count.

## Consequences

- Bad input from Jira or an agent gives an error, not a crash.
- Reviewers reject assertions on external data.

See [ADR-0002](/decisions/adr-0002-nasa-power-of-10-and-asd-ste100-quality-gates--01a211a81f74.md).
