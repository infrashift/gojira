---
x-okfw-id: "01a211a8-1fc5-7b1b-88b1-794422ef1088"
title: "Start and sign in"
type: "Guide"
tags:
  - "guide"
  - "auth"
  - "setup"
x-okfw-created: "2026-11-25T01:42:40-06:00"
x-okfw-timestamp: "2026-11-25T01:42:40-06:00"
description: "Configure Jira Cloud API tokens or Jira Server PAT credentials for mcp-jira."
---

# Start and sign in


`mcp-jira` reads settings from environment variables and `$XDG_CONFIG_HOME/mcp-jira/config.toml`. Environment variables override file values.

## Jira Cloud setup (REST API v3)

1. Generate an Atlassian API token in the Atlassian account security page.
2. Export `JIRA_BASE_URL` with the tenant URL, such as `https://example.atlassian.net`.
3. Export `JIRA_EMAIL` with the Atlassian account email address.
4. Export `JIRA_API_TOKEN` with the API token value.
5. Run `mcp-jira config test` to verify authentication against `/rest/api/3/myself`.

## Jira Server or Data Center setup (REST API v2)

1. Generate a Personal Access Token (PAT) in Jira profile settings.
2. Export `JIRA_BASE_URL` with the Jira Server base URL.
3. Export `JIRA_AUTH_MODE=pat`.
4. Export `JIRA_API_VERSION=2`.
5. Export `JIRA_PAT` with the PAT value.
6. Run `mcp-jira config test` to verify authentication against `/rest/api/2/myself`.

See [Set up and rotate tokens](/runbooks/credential-setup-and-token-rotation--01a211a8202a.md).
