---
title: Content Checks
description: gojira scans each ticket and comment for secrets with whac and for ASD-STE100 style with lexiscope before the write.
---

Before each write of a ticket or a comment, gojira runs two scanners on the
text:

* [whac](https://infrashift.github.io/whac-a-leak/) finds secrets, such as
  API keys and private keys.
* lexiscope checks the text against the ASD-STE100 rules of Simplified
  Technical English.

The service layer runs the checks. The CLI, the TUI and the MCP server cannot
skip them. A blocked write never gets to Jira.

## Which writes are checked

* Issue create and issue update (the summary and the description)
* Comment add and comment edit
* The comment of a transition
* The comment of a worklog
* Each write from a template

## Modes

Each scanner has a mode:

| Mode | Result of a finding |
|---|---|
| `block` | The write stops. The command exits with code `3`. |
| `warn` | The write continues. The report shows the findings. |
| `off` | The scanner does not run. |

The defaults are `whac = "block"` and `lexiscope = "warn"`. Set the modes in
`config.toml` or in the environment:

```toml
[checks]
whac = "block"
lexiscope = "warn"
```

```sh
export GOJIRA_CHECK_LEXISCOPE=block
```

### Fail closed

In block mode, whac must run. The write stops when the `whac` binary is not
there, when whac fails or when whac times out. Install whac or set
`checks.whac_bin`.

### Override for one command

The write commands have a `--checks` flag with the values `default`, `warn`
and `off`. `warn` and `off` set both scanners. They work only when the config
has `checks.allow_override = true`. So an agent cannot turn the checks off by
itself.

## Check text with no write

`gojira check` runs the two scanners and does not call Jira.

```sh
gojira check note.md                       # a Markdown file
cat note.md | gojira check -               # standard input
gojira check --template story --data story.json
gojira check --kind comment note.md
gojira check --summary "Restore the backups" note.md
```

An example result:

```text
TOOL       RULE        LEVEL    LINE  MESSAGE
lexiscope  STE-100-03  warning  1     "being retried" can be passive voice. Name the actor and use the active voice.
lexiscope  STE-100-04  error    1     Do not use "should".
decision: warned (0 secret, 2 style finding(s))
```

| Exit code | Meaning |
|---|---|
| `0` | No block. Warnings can show. |
| `2` | The template data is not valid. |
| `3` | The checks block the content. |

## SARIF 2.1.0 output

gojira merges the two reports into one SARIF 2.1.0 log with two runs. The log
uses a logical URI for the text, such as `jira:comment/OPS-41/10001`. It never
shows the path of the temporary file.

* `gojira -o sarif check note.md` writes the log to standard output.
* `gojira check --sarif-out report.sarif note.md` writes the log to a file
  with mode `0600`.
* `checks.sarif_dir` in `config.toml` keeps one SARIF file for each checked
  write.

These write commands also accept `-o sarif`: `issue create`, `issue update`,
`issue transition`, `comment add`, `comment edit`, `template create` and
`worklog add`.

The reports never contain a secret. whac shows a masked value, such as
`AKIA****`.

## A secret blocks the write

1. Read the finding. It shows the rule, the line and a masked value.
2. Remove the secret from the text. Write the name of the secret or its vault
   path.
3. Write again.
4. Rotate the secret if it is real. Jira did not get it, but other copies can
   exist.

## False positives

### whac

Use an allowlist only for a false positive. Never allowlist a real secret.

1. Get the SARIF log: `gojira -o sarif check note.md`.
2. Copy the `whacFingerprint/v1` value from `partialFingerprints`.
3. Add the fingerprint to an allowlist directory:

   ```sh
   mkdir -p ~/.config/gojira/whac
   whac --config-dir ~/.config/gojira/whac allow add <fingerprint> --reason "test fixture"
   ```

4. Set `checks.whac_config_dir` to that directory:

   ```toml
   [checks]
   whac_config_dir = "/home/dev/.config/gojira/whac"
   ```

5. Run the check again.

The [whac allowlist guide](https://infrashift.github.io/whac-a-leak/docs/guides/allowlists/)
shows the other ways to hide a false positive.

### lexiscope

Each lexiscope finding has a rule ID, such as `STE-100-03` (passive voice) or
`STE-100-04` (modal verbs). Write short sentences in the active voice with
approved words.

lexiscope does not know all technical words. gojira gives lexiscope a list of
project terms, such as `Epic`, `Sprint`, `Backlog`, `JQL` and `Jira`. Add the
terms of the team to `checks.allow_terms`:

```toml
[checks]
allow_terms = ["Kubernetes", "runbook"]
```

The new terms go on top of the built-in list.

## Other settings

| Key | Default | Meaning |
|---|---|---|
| `whac_bin`, `lexiscope_bin` | `PATH`, then `~/.local/bin` | The scanner binaries |
| `whac_threshold` | `LOW` | The lowest whac severity that counts |
| `lexiscope_fail_on` | `warning` | The lowest lexiscope severity that counts |
| `lexiscope_ruleset` | `ste-100` | The lexiscope ruleset |

Each scanner has a timeout of 10 seconds. The two scanners run at the same
time. See [Configuration](../../reference/configuration/) for all keys.
