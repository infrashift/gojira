---
x-okfw-id: "01a2129d-bf23-73a2-a4be-88fdd1e67932"
title: "TUI golden screen tests"
type: "Guide"
tags:
  - "tui"
  - "testing"
  - "golden"
x-okfw-created: "2026-11-25T06:10:57-06:00"
x-okfw-timestamp: "2026-11-25T06:10:57-06:00"
description: "The TUI tests compare the plain text of each screen with golden files at two terminal sizes."
generated:
  by: "claude-code/opus-5-5"
  at: "2026-11-25T06:10:57-06:00"
---

# TUI golden screen tests

# TUI golden screen tests

`internal/tui/golden_test.go` drives the TUI model with keys and a fake Jira backend. Each test removes the color codes from `View` and compares the text with a file in `internal/tui/testdata/golden`. A golden file is a screenshot without color.

## Scope

- Each scenario runs at 80x24 and at 120x40.
- The scenarios include the list tabs, the issue screen, the help, the filter menu, and the new issue chooser.
- Other scenarios show the story form, the comment preview, the transition chooser, and the transition form.
- More scenarios show the board chooser, a board switch, the delete box, and the findings box.
- One more file keeps the message for a terminal that is too small.
- A fixed clock keeps the relative times the same in each run.

## Rules

1. Run `go test ./internal/tui -run TestGolden` after a layout change. The test fails and shows the old and the new screen.
2. Read the diff. Write the files again only when the new screen is correct: `UPDATE_GOLDEN=1 go test ./internal/tui -run TestGolden`.
3. Commit the golden files with the code change.
4. Each golden file must have no more rows and columns than its terminal size. A wide help line once pushed the header off an 80x24 screen. The golden files found this fault.

## Related

- [TUI keys and workflows](/guides/tui-keys-and-workflows--01a2123774a9.md)
- [ADR-0007: TUI architecture](/decisions/adr-0007-tui-architecture-in-the-acp-console-style--01a2122c89c2.md)
- [Quality gates and exit criteria](/development-case/quality-gates-and-exit-criteria--01a211a81fbd.md)
