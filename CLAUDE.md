<!-- BEGIN okfw -->
## Project knowledge base (okfw)

`gojira` keeps a local-first Open Knowledge Format (OKF) wiki in `.okfw/`. Each concept uses Markdown with YAML frontmatter and links to related concepts. `okfw` computes search results and the link graph directly from the files. `okfw` updates each directory `index.md` on every change.

- **Search before work.** Run `okfw search "<query>"` or call `okfw_search`. The wiki records architecture decisions, development rules, runbooks, use cases, and UAT plans.
- **Browse top-down.** Read a directory `index.md` before opening individual concepts.
- **Search before write.** Link a new concept to related concepts instead of duplicating content.
- **Link actively.** Use root-relative links like `[Title](/decisions/file.md)` or relative links like `./file.md`.
- **One idea per concept.** Write a single-sentence `description` in frontmatter.
- **Use `okfw move` and `okfw delete`.** Never run `mv` or `rm` on wiki files. `okfw` repairs links and updates `index.md`.
- **Keep `status` for lifecycle.** Use `draft`, `stable`, or `deprecated` for lifecycle state.
- **Name custom metadata keys `x-<producer>-<name>`.** The OKF schema rejects other undeclared top-level keys. okfw writes `x-okfw-id`, `x-okfw-created`, and `x-okfw-timestamp`.
- **Do not edit `index.md` or `log.md`.** `okfw` generates both files.

`okfw mcp` serves the wiki over MCP stdio as `okfw_*` tools.
<!-- END okfw -->

## Engineering gates

1. Run `make verify` or `zmake verify` before commit. Run `make tools-install` once to put the pinned toolchain in `.tools/`.
2. Follow the rules in `.okfw/development-case/`.
3. Keep all Go packages under `internal/` except `cmd/gojira` and the `jiraclient/` module (ADR-0015). `jiraclient` imports only the standard library and its own packages.
4. Keep all documentation and Go comments compliant with ASD-STE100 (`lexiscope`).
5. Keep all Go source code compliant with NASA Power of 10 (`semscope`).
6. Record each notable change under `## [Unreleased]` in `CHANGELOG.md` (Keep a Changelog 1.1.0; `make changelog`).
