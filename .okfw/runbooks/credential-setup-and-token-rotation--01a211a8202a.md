---
x-okfw-id: "01a211a8-202a-7f0f-b73c-691cc1dda9ca"
title: "Set up and rotate tokens"
type: "Runbook"
tags:
  - "runbook"
  - "auth"
  - "security"
x-okfw-created: "2026-11-25T01:42:40-06:00"
x-okfw-timestamp: "2026-11-25T04:18:32-06:00"
description: "Rotate Atlassian API tokens or PATs and verify config file permissions."
status: "stable"
---

# Set up and rotate tokens


Use this runbook to set up credentials, rotate Atlassian API tokens or PATs, and verify local file permissions.

## Rotate an Atlassian API token

1. Create a new API token in the Atlassian security console.
2. Update `JIRA_API_TOKEN` in the local shell environment or secret store.
3. Run `mcp-jira config test` to verify authentication succeeds with the new token.
4. Revoke the old API token in the Atlassian security console.

## Verify config permissions

1. Check `$XDG_CONFIG_HOME/mcp-jira/config.toml` permissions with `stat -c '%a %n' ~/.config/mcp-jira/config.toml`.
2. Verify the file mode equals `600` and the directory mode equals `700`.
3. Never commit API tokens or PAT values to Git; run `make secrets` (`whac-a-leak`) to check work tree and history.

See [Start and sign in](/guides/getting-started-and-authentication--01a211a81fc5.md).
