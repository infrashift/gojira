---
title: Configuration
description: The keys of config.toml, the environment variables, the profiles and the order in which gojira reads them.
---

gojira reads one TOML file and the process environment. The CLI, the TUI and
the MCP server use the same settings.

## File location

| System | Path |
|---|---|
| Linux | `$XDG_CONFIG_HOME/gojira/config.toml`, or `~/.config/gojira/config.toml` |
| macOS | `~/Library/Application Support/gojira/config.toml` |

The `--config` flag selects a different file. gojira then reads themes and
templates next to that file.

```text
~/.config/gojira/
├── config.toml     settings and profiles
├── themes/         custom TOML themes
└── templates/      custom CUE templates
```

gojira writes `config.toml` with mode `0600`. The file holds no token. Keep
`JIRA_API_TOKEN` and `JIRA_PAT` in the environment or in a secret manager.

The file must be smaller than 64 KiB. An unknown key is an error.

## Order of settings

gojira uses the first value that it finds:

1. A global flag, such as `--base-url`, `--api-version` or `--theme`
2. An environment variable
3. The active profile in `config.toml`
4. The built-in default

gojira selects the active profile in this order: the `--profile` flag,
`JIRA_PROFILE`, then `active_profile` in `config.toml`.

## Example

```toml
active_profile = "work"
theme_dark = "kanagawa"
theme_light = "kanagawa-lotus"

[profiles.work]
base_url = "https://example.atlassian.net"
email = "ada@example.com"
default_project = "OPS"
default_board_id = 2

[profiles.server]
base_url = "https://jira.example.com"
auth_mode = "pat"
api_version = "2"
deployment = "server"
default_project = "ENG"

[checks]
sarif_dir = "/home/ada/.local/state/gojira/sarif"

[integrations.whac]
enabled = true
mode = "block"

[integrations.lexiscope]
enabled = true
mode = "warn"

[tui]
refresh_seconds = 60
mouse = true

[templates]
require = ["Epic", "Story", "Task", "comment"]
```

`gojira config init` writes a profile. `gojira config show` prints the
resolved settings with no secret. `gojira config test` signs in to Jira and
reads the current user.

```sh
gojira config init --name work --url https://example.atlassian.net \
  --email ada@example.com --project OPS --board-id 2
```

## Top-level keys

| Key | Meaning |
|---|---|
| `active_profile` | The profile to use when no flag and no `JIRA_PROFILE` select one |
| `theme` | The TUI theme. The `T` and `t` keys write this key. |
| `theme_dark` | The theme for a dark terminal when no other setting selects a theme |
| `theme_light` | The theme for a light terminal when no other setting selects a theme |

## Profile keys

Each profile is a table with the name `[profiles.NAME]`.

| Key | Default | Meaning |
|---|---|---|
| `base_url` | none | The Jira site, such as `https://example.atlassian.net` |
| `email` | none | The user for basic authentication |
| `auth_mode` | `basic` | `basic` (email and API token) or `pat` (personal access token) |
| `api_version` | `3` | The REST API version: `3` for Jira Cloud, `2` for Jira Server |
| `default_project` | none | The project key for the views, the create forms and the templates |
| `default_board_id` | the first board of the project | The board for the sprints |
| `deployment` | from the site | `cloud` or `server` |
| `story_points_field` | found by name | The custom field ID for story points |
| `sprint_field` | found by name | The custom field ID for the sprint |

With no `deployment` value, gojira selects `cloud` for REST API v3 and for
`atlassian.net` hosts. Set `deployment = "cloud"` for a Jira Cloud site with a
custom domain.

gojira finds the story point and sprint fields by their names. Set
`story_points_field` or `sprint_field` only when the site uses a different
name.

## Content checks

The `[checks]` table holds the settings for all content checks. See
[Content Checks](../../guides/content-checks/).

| Key | Default | Meaning |
|---|---|---|
| `sarif_dir` | none | A directory for one SARIF file for each checked write |
| `allow_override` | `false` | Lets `--checks warn` and `--checks off` change the modes |

## Integrations

Each scanner is an optional integration with its own table. A scanner runs
only when its table has `enabled = true`. A table that has settings must also
have the `enabled` key.

`[integrations.whac]` sets the secret scan:

| Key | Default | Meaning |
|---|---|---|
| `enabled` | `false` | Run whac before each write |
| `mode` | `block` | `block` or `warn` |
| `bin` | `PATH`, then `~/.local/bin` | The whac binary |
| `threshold` | `LOW` | The lowest whac severity that counts |
| `config_dir` | an empty directory | The whac rule and allowlist layers |

`[integrations.lexiscope]` sets the ASD-STE100 check:

| Key | Default | Meaning |
|---|---|---|
| `enabled` | `false` | Run lexiscope before each write |
| `mode` | `warn` | `block` or `warn` |
| `bin` | `PATH`, then `~/.local/bin` | The lexiscope binary |
| `fail_on` | `warning` | The lowest lexiscope severity that counts |
| `ruleset` | `ste-100` | The lexiscope ruleset |
| `allow_terms` | none | Approved technical terms. They go on top of the built-in project terms. |

### Upgrade from 0.1.0

gojira 0.1.0 kept these settings in `[checks]`. gojira 0.2.0 does not start
with an old key, such as `checks.whac_bin`. The error gives the new key. Move
each old key to its new place:

| Old key in `[checks]` | New key |
|---|---|
| `whac = "block"` | `[integrations.whac]` with `enabled = true` and `mode = "block"` |
| `whac = "off"` | `[integrations.whac]` with `enabled = false`, or no table |
| `lexiscope = "warn"` | `[integrations.lexiscope]` with `enabled = true` and `mode = "warn"` |
| `whac_bin` | `[integrations.whac] bin` |
| `whac_threshold` | `[integrations.whac] threshold` |
| `whac_config_dir` | `[integrations.whac] config_dir` |
| `lexiscope_bin` | `[integrations.lexiscope] bin` |
| `lexiscope_fail_on` | `[integrations.lexiscope] fail_on` |
| `lexiscope_ruleset` | `[integrations.lexiscope] ruleset` |
| `allow_terms` | `[integrations.lexiscope] allow_terms` |

A 0.1.0 config with no `[checks]` table ran whac in block mode and lexiscope
in warn mode. To keep that result in 0.2.0, add the two tables with
`enabled = true`.

## Other tables

| Key | Default | Meaning |
|---|---|---|
| `[tui] refresh_seconds` | `0` | Read the TUI lists again after this number of seconds. `0` turns it off. |
| `[tui] mouse` | `true` | Read mouse clicks and the wheel. `false` gives the mouse back to the terminal, as `gojira tui --no-mouse` does. |
| `[templates] require` | none | Issue types, such as `"Story"`, and `"comment"` that writes must create from a template |

## Environment variables

| Variable | Replaces | Meaning |
|---|---|---|
| `JIRA_BASE_URL` | `base_url` | The Jira site |
| `JIRA_EMAIL` | `email` | The user for basic authentication |
| `JIRA_API_TOKEN` | none | The Atlassian API token for basic authentication |
| `JIRA_PAT` | none | The personal access token for `auth_mode = "pat"` |
| `JIRA_AUTH_MODE` | `auth_mode` | `basic` or `pat` |
| `JIRA_API_VERSION` | `api_version` | `3` or `2` |
| `JIRA_PROJECT` | `default_project` | The default project key |
| `JIRA_BOARD_ID` | `default_board_id` | The default board ID |
| `JIRA_DEPLOYMENT` | `deployment` | `cloud` or `server` |
| `JIRA_PROFILE` | `active_profile` | The profile to use |
| `GOJIRA_THEME` | `theme` | The TUI theme |
| `NO_COLOR` | all theme settings | Any value selects the `mono` theme |
| `GOJIRA_CHECK_WHAC` | `[integrations.whac] enabled`, `mode` | `block` or `warn` enables whac with that mode. `off` disables it. |
| `GOJIRA_CHECK_LEXISCOPE` | `[integrations.lexiscope] enabled`, `mode` | `block` or `warn` enables lexiscope with that mode. `off` disables it. |
| `VISUAL`, `EDITOR` | none | The editor for `ctrl+e` in a TUI form |

## Global flags

| Flag | Meaning |
|---|---|
| `--config PATH` | Read this config file |
| `--profile NAME` | Use this profile |
| `--base-url URL` | Use this Jira site |
| `--api-version 3\|2` | Use this REST API version |
| `--theme NAME` | Use this TUI theme |
| `--no-color` | Use the `mono` theme and plain output |
| `-o`, `--output FORMAT` | `table`, `json`, `markdown`, `sarif` (checks) or `jsonschema` (template schema) |
