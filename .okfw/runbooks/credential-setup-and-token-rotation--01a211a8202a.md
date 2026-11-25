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
3. Run `gojira config test` to verify authentication succeeds with the new token.
4. Revoke the old API token in the Atlassian security console.

## Rotate a Jira Server PAT

1. Create a new Personal Access Token (PAT) in the Jira profile settings.
2. Update `JIRA_PAT` in the local shell environment or secret store.
3. Run `gojira config test` to verify authentication with the new PAT.
4. Revoke the old PAT in the Jira profile settings.

## Verify config permissions

1. On Linux, check the permissions with `stat -c '%a %n' ~/.config/gojira/config.toml`.
2. On macOS, check the permissions with `stat -f '%Lp %N' ~/Library/Application\ Support/gojira/config.toml`.
3. Verify the file mode equals `600` and the directory mode equals `700`.
4. Never commit API tokens or PAT values to Git; run `make secrets` (`whac-a-leak`) to check work tree and history. The target writes SARIF reports to `bin/reports/`.

See [Start and sign in](/guides/getting-started-and-authentication--01a211a81fc5.md).
