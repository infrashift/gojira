---
title: Get Started
description: Build gojira from source, connect it to a Jira site and open the terminal interface.
---

## Build

gojira needs Go 1.26 or later. The build makes one static binary.

```sh
git clone https://github.com/infrashift/gojira
cd gojira
make build        # or: zmake build
bin/gojira --version
```

The content checks are optional. They use two more tools: `whac` (secret scan) and `lexiscope` (ASD-STE100 style). Install them on the `PATH` or in `~/.local/bin`, then enable them in `config.toml`:

```toml
[integrations.whac]
enabled = true

[integrations.lexiscope]
enabled = true
```

With no integration, gojira writes to Jira with no check. See [Content Checks](../guides/content-checks/).

## Connect to Jira Cloud

1. Make an API token on the security page of the Atlassian account.
2. Export the settings:

   ```sh
   export JIRA_BASE_URL=https://example.atlassian.net
   export JIRA_EMAIL=ada@example.com
   export JIRA_API_TOKEN=<token>
   export JIRA_PROJECT=OPS
   ```

3. Run `bin/gojira config test`. The command calls `/rest/api/3/myself` and shows the account.

## Connect to Jira Server or Data Center

1. Make a Personal Access Token (PAT) in the Jira profile settings.
2. Export `JIRA_BASE_URL`, `JIRA_AUTH_MODE=pat`, `JIRA_API_VERSION=2` and `JIRA_PAT`.
3. Run `bin/gojira config test`.

## Keep the settings in a profile

`gojira config init` writes a profile to `~/.config/gojira/config.toml` with mode `0600`. The file keeps no secret. Keep the token in an environment variable.

```sh
bin/gojira config init --name work --url https://example.atlassian.net \
  --email ada@example.com --project OPS --board-id 2
bin/gojira config show
```

Environment variables override the file. See [Configuration](../reference/configuration/) for each key.

## First steps

```sh
bin/gojira tui                          # the terminal interface
bin/gojira search --assignee me         # the open issues of the caller
bin/gojira issue get OPS-41 -o markdown # one issue as Markdown
bin/gojira template list                # the CUE ticket templates
bin/gojira mcp --read-only              # the MCP server, with no write tools
```

## Next

- [Terminal Interface](../guides/tui/): the tabs, the keys and the forms.
- [CUE Ticket Templates](../guides/templates/): create tickets from a schema.
- [AI Agents over MCP](../guides/mcp-agents/): connect an agent.
