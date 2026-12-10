---
x-okfw-id: "01a21237-f081-7999-98e1-5a2b06565ea6"
title: "Configuration reference"
type: "Guide"
tags:
  - "guide"
  - "config"
x-okfw-created: "2026-11-25T04:19:45-06:00"
x-okfw-timestamp: "2026-11-25T04:19:45-06:00"
description: "The keys of config.toml, the environment variables, and the order in which gojira reads them."
generated:
  by: "claude-code/opus-5-5"
  at: "2026-11-25T04:19:45-06:00"
---

# Configuration reference

# Configuration reference

gojira finds the config directory with Go `os.UserConfigDir()`. On Linux the file is `~/.config/gojira/config.toml`, or `$XDG_CONFIG_HOME/gojira/config.toml`. On macOS the file is `~/Library/Application Support/gojira/config.toml`. The `--config` flag selects a different file. Theme files go in `themes/` and user templates go in `templates/`, next to the config file. So `--config` also moves the theme and template directories. gojira saves the file with mode `0600`. The file must be smaller than 64 KiB. An unknown key is an error. Keep secrets in environment variables, not in the file.

## Order

1. Global flags, such as `--base-url`, `--api-version`, and `--theme`.
2. Environment variables.
3. The active profile in `config.toml`.
4. Built-in defaults.

gojira selects the active profile from `--profile`, then `JIRA_PROFILE`, then `active_profile`.

## Top-level keys

| Key | Meaning |
|---|---|
| `active_profile` | The profile that gojira uses when no flag or `JIRA_PROFILE` selects one |
| `theme` | The TUI theme. The theme picker writes it. |
| `theme_dark`, `theme_light` | The themes for a dark or a light terminal when no theme is pinned |

## Profile keys (`[profiles.NAME]`)

| Key | Meaning |
|---|---|
| `base_url` | The Jira site, such as `https://example.atlassian.net` |
| `email` | The user for basic auth |
| `auth_mode` | `basic` (email and API token) or `pat` (personal access token) |
| `api_version` | `3` (default) or `2` |
| `default_project` | The project key for views, create, and templates |
| `default_board_id` | The board for sprints. With no value, gojira uses the first board of the project. |
| `deployment` | `cloud` or `server`. See [ADR-0010](/decisions/adr-0010-jira-field-discovery-and-site-type--01a2122c89a3.md). |
| `story_points_field`, `sprint_field` | Custom field IDs that replace the discovered IDs |

## Content checks (`[checks]`)

See [ADR-0012](/decisions/adr-0012-content-checks-with-whac-and-lexiscope--01a2122c8976.md) and [ADR-0017](/decisions/adr-0017-optional-content-check-integrations--01a25d38aeee.md).

| Key | Default | Meaning |
|---|---|---|
| `sarif_dir` | no value | A directory for one SARIF report for each checked write |
| `allow_override` | `false` | Lets `--checks warn` or `--checks off` change the modes of the enabled tools |

## Integrations (`[integrations.whac]`, `[integrations.lexiscope]`)

Each tool runs only when its table sets `enabled = true`. A table that has settings must also have the `enabled` key. An old per-tool key in `[checks]` stops the config load, and the error gives the new key.

| Key | Default | Meaning |
|---|---|---|
| `whac.enabled`, `lexiscope.enabled` | `false` | Run the tool before each write |
| `whac.mode` | `block` | `block` or `warn` for secrets |
| `lexiscope.mode` | `warn` | `block` or `warn` for ASD-STE100 style |
| `whac.bin`, `lexiscope.bin` | `PATH`, then `~/.local/bin` | The tool binaries |
| `whac.threshold` | `LOW` | The lowest whac severity that counts |
| `whac.config_dir` | an empty directory | The whac rule and allowlist layers |
| `lexiscope.fail_on` | `warning` | The lowest lexiscope severity that counts |
| `lexiscope.ruleset` | `ste-100` | The lexiscope ruleset |
| `lexiscope.allow_terms` | no value | More approved technical terms for lexiscope. They go on top of the built-in project terms. |

## Other tables

| Key | Meaning |
|---|---|
| `[tui] refresh_seconds` | Read the TUI lists again after this time. Zero turns it off. |
| `[tui] mouse` | Read mouse clicks and the wheel (default `true`). `false` gives the mouse back to the terminal, as `gojira tui --no-mouse` does. |
| `[templates] require` | Issue types (such as `"Story"`) and `"comment"` that writes must create from a template |

## Environment variables

| Variable | Meaning |
|---|---|
| `JIRA_BASE_URL`, `JIRA_EMAIL`, `JIRA_API_TOKEN`, `JIRA_PAT`, `JIRA_AUTH_MODE`, `JIRA_API_VERSION` | Connection settings |
| `JIRA_PROJECT`, `JIRA_BOARD_ID`, `JIRA_PROFILE`, `JIRA_DEPLOYMENT` | Profile settings |
| `GOJIRA_THEME`, `NO_COLOR` | Theme settings |
| `VISUAL`, `EDITOR` | The editor for `ctrl+e` in a TUI form |
| `GOJIRA_CHECK_WHAC`, `GOJIRA_CHECK_LEXISCOPE` | Content check modes |

## Example

```toml
active_profile = "work"
theme = "nightfox"

[profiles.work]
base_url = "https://example.atlassian.net"
email = "dev@example.com"
default_project = "SCRUM"
default_board_id = 1

[checks]
whac = "block"
lexiscope = "warn"
sarif_dir = "/home/dev/.local/state/gojira/sarif"

[templates]
require = ["Epic", "Story", "Task", "comment"]
```

See [Start and sign in](/guides/getting-started-and-authentication--01a211a81fc5.md) and [TUI keys and workflows](/guides/tui-keys-and-workflows--01a2123774a9.md).
