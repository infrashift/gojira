# decisions

<!-- okfw:generated — maintained by okfw; edits here are overwritten -->

## Concepts

* [ADR-0001: Strict internal Go package layout](adr-0001-strict-internal-go-package-layout--01a211a81f6d.md) - Place all internal packages under internal so external modules cannot import them.
* [ADR-0002: NASA Power of 10 and ASD-STE100 quality gates](adr-0002-nasa-power-of-10-and-asd-ste100-quality-gates--01a211a81f74.md) - Enforce NASA Power of 10 with semscope and ASD-STE100 with lexiscope in every build.
* [ADR-0003: CUElang templates and Markdown to ADF conversion](adr-0003-cuelang-templates-and-markdown-to-adf-conversion--01a211a81f7a.md) - Author ticket bodies in Markdown inside CUE schemas and convert them to ADF v1 or Wiki Markup.
* [ADR-0004: GNU Make and zmake parity](adr-0004-gnu-make-and-zmake-parity--01a211a81f81.md) - Keep identical targets and dry-run output in Makefile and ZMakefile.
* [ADR-0005: MCP v2 stdio server with read-only guard](adr-0005-mcp-v2-stdio-server-with-read-only-guard--01a211a81f88.md) - Serve MCP 2026-07-28 over stdio with stderr logs and an optional read-only flag.
* [ADR-0006: Dynamic TOML themes in Bubble Tea v2](adr-0006-dynamic-toml-themes-in-bubble-tea-v2--01a211a81f8f.md) - Load custom TOML themes from XDG config at runtime alongside built-in palettes.
* [ADR-0007: TUI architecture in the acp-console style](adr-0007-tui-architecture-in-the-acp-console-style--01a2122c89c2.md) - The TUI uses the acp-console layout and calls Jira through the service layer.
* [ADR-0008: Glamour Markdown views and a glow key](adr-0008-markdown-rendering-with-glamour-and-an-external-glow-key--01a2122c8986.md) - The TUI shows descriptions and comments with glamour and opens glow on request.
* [ADR-0009: Assertions only for program invariants](adr-0009-assertions-only-for-program-invariants--01a2122c8995.md) - Assertions check program invariants; external data gets an error.
* [ADR-0010: Jira field discovery and site type](adr-0010-jira-field-discovery-and-site-type--01a2122c89a3.md) - The client finds custom field IDs by name and picks Cloud or Server payloads.
* [ADR-0011: CUE templates drive TUI forms and agent schemas](adr-0011-cue-templates-drive-tui-forms-and-agent-schemas--01a2122c89b3.md) - The TUI builds forms and agents get JSON Schema from each CUE template.
* [ADR-0012: Content checks with whac and lexiscope](adr-0012-content-checks-with-whac-and-lexiscope--01a2122c8976.md) - Each write runs whac and lexiscope, merges SARIF 2.1.0 reports, and blocks secrets.
* [ADR-0013: Shared service layer for the CLI, MCP, and TUI](adr-0013-shared-service-layer-for-the-cli-mcp-and-tui--01a2122be786.md) - One service package holds the Jira use cases for every front end.
* [ADR-0014: zmake targets are the CI contract](adr-0014-zmake-targets-are-the-ci-contract--01a213eb3fd4.md) - CI calls ZMakefile targets through scripts/run.sh. The forge only orchestrates, and a developer box runs the same workflow.
* [ADR-0015: A public jiraclient module for other Go services](adr-0015-a-public-jiraclient-module-for-other-go-services--01a21d9cd9a7.md) - Move the Jira client to a nested Go module, jiraclient, for other Go services. The module imports only the standard library.
* [ADR-0016: gojira uses the Apache License 2.0](adr-0016-gojira-uses-the-apache-license-2-0--01a237b6aaa1.md) - gojira and its jiraclient module use the Apache License 2.0, and each release archive holds LICENSE.
* [ADR-0017: Optional content check integrations](adr-0017-optional-content-check-integrations--01a25d38aeee.md) - The whac and lexiscope checks run only when config.toml enables them. Each fails closed in block mode.

