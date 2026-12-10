---
x-okfw-id: "01a21237-f0b6-7ca6-b29b-3fdb8b140016"
title: "Content check findings and false positives"
type: "Runbook"
tags:
  - "runbook"
  - "security"
  - "ste100"
  - "sarif"
x-okfw-created: "2026-11-25T04:19:45-06:00"
x-okfw-timestamp: "2026-11-25T04:19:45-06:00"
description: "What to do when whac or lexiscope blocks or warns on a ticket or comment write."
generated:
  by: "claude-code/opus-5-5"
  at: "2026-11-25T04:19:45-06:00"
---

# Content check findings and false positives

# Content check findings and false positives

Every ticket and comment write runs the enabled tools (whac, lexiscope) first. See [ADR-0012](/decisions/adr-0012-content-checks-with-whac-and-lexiscope--01a2122c8976.md) and [ADR-0017](/decisions/adr-0017-optional-content-check-integrations--01a25d38aeee.md).

## A whac finding blocks the write

1. Read the finding. The report shows the rule, the line, and a masked value.
2. Remove the secret from the text. Put a vault path or a secret name in the ticket instead.
3. Write again.
4. When the secret was real, rotate it. Jira did not get it, but other copies can exist.

## The finding is a false positive

1. Run the check with SARIF output: `gojira -o sarif check FILE`.
2. Copy the `partialFingerprints["whacFingerprint/v1"]` value of the result.
3. Add the fingerprint to an allowlist directory: `whac --config-dir DIR allow add FINGERPRINT --reason "REASON"`.
4. whac writes the entry to `DIR/allowlist.cue`. Write a reason for each entry.
5. Set `config_dir` in `[integrations.whac]` in `config.toml` to `DIR`.
6. Run the check again.
7. Never add a real secret to the allowlist.

## A tool is not on the PATH

In block mode the write stops. The write also stops when the tool fails or times out. This rule applies to whac and to lexiscope. The error tells where gojira looked for the binary. Do one of these steps:

1. Run `make tools-install`. It puts the version in `tools.lock` in `.tools/bin/`. Put that folder on the `PATH`.
2. Set `bin` in `[integrations.whac]` or `[integrations.lexiscope]` to the full path of the binary.
3. Set `enabled = false` in the integration table to stop the check.

## lexiscope warns

1. Read each warning. Each has a rule ID, such as `STE-100-03` (passive voice) or `STE-100-04` (modal verbs).
2. Write short sentences in the active voice with approved words.
3. Add technical words that the team approves to `allow_terms` in `[integrations.lexiscope]`.

## Find old reports

Set `checks.sarif_dir`. Each checked write saves one SARIF 2.1.0 file there with mode `0600`.

See [Configuration reference](/guides/configuration-reference--01a21237f081.md).
