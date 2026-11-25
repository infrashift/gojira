---
x-okfw-id: "01a211a8-1fc5-7b1b-88b1-794422ef1088"
title: "Start and sign in"
type: "Guide"
tags:
  - "guide"
  - "auth"
  - "setup"
x-okfw-created: "2026-11-25T01:42:40-06:00"
x-okfw-timestamp: "2026-11-25T04:20:20-06:00"
description: "Configure Jira Cloud API tokens or Jira Server PAT credentials for gojira."
status: "stable"
---

# Start and sign in


`gojira` reads settings from global flags, environment variables, and `config.toml`. On Linux the file is `~/.config/gojira/config.toml`. On macOS the file is `~/Library/Application Support/gojira/config.toml`. Flags override environment variables, and environment variables override file values.

## Jira Cloud setup (REST API v3)

1. Generate an Atlassian API token in the Atlassian account security page.
2. Export `JIRA_BASE_URL` with the tenant URL, such as `https://example.atlassian.net`.
3. Export `JIRA_EMAIL` with the Atlassian account email address.
4. Export `JIRA_API_TOKEN` with the API token value.
5. Run `gojira config test` to verify authentication against `/rest/api/3/myself`.

## Jira Server or Data Center setup (REST API v2)

1. Generate a Personal Access Token (PAT) in Jira profile settings.
2. Export `JIRA_BASE_URL` with the Jira Server base URL.
3. Export `JIRA_AUTH_MODE=pat`.
4. Export `JIRA_API_VERSION=2`.
5. Export `JIRA_PAT` with the PAT value.
6. Run `gojira config test` to verify authentication against `/rest/api/2/myself`.

See [Set up and rotate tokens](/runbooks/credential-setup-and-token-rotation--01a211a8202a.md).


## Project, board, and profile

- Set `JIRA_PROJECT` or `default_project` for the views, the create forms, and the templates.
- Set `JIRA_BOARD_ID` or `default_board_id` for sprints. With no value, gojira uses the first board of the project.
- Set `JIRA_PROFILE` or `active_profile` to select a profile.
- Set `JIRA_DEPLOYMENT` to `cloud` or `server` when the site uses a custom domain with REST v2.

See [Configuration reference](/guides/configuration-reference--01a21237f081.md) for every key and variable.
