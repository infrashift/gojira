---
x-okfw-id: "01a21db2-6a39-7dc6-87fd-2f32bbabcafc"
title: "Use jiraclient from another Go service"
type: "Guide"
tags:
  - "guide"
  - "jiraclient"
  - "library"
x-okfw-created: "2026-11-27T09:49:21-06:00"
x-okfw-timestamp: "2026-11-27T09:49:21-06:00"
description: "How a Go service connects to Jira with the jiraclient module, and when to use the MCP server instead."
---

# Use jiraclient from another Go service

`jiraclient` is the Jira REST client of gojira as a public Go module ([ADR-0015](/decisions/adr-0015-a-public-jiraclient-module-for-other-go-services--01a21d9cd9a7.md)). Use it when a Go service writes Jira issues without a person, for example package-watcher.

## When to use jiraclient

- Use `jiraclient` for a Go service. The service gets structured errors, a rate limiter, and no child process.
- Use the MCP server for an AI agent on a developer computer ([MCP tools](/guides/mcp-tools-resources-and-prompts--01a21241708c.md)).
- The client does no whac or lexiscope check. The service owns its content policy.

## Steps

1. Set `GOPRIVATE=github.com/infrashift/*`, because the repository is private. Give git a GitHub token that can read the repository.
2. Run `go get github.com/infrashift/gojira/jiraclient@v0.1.0`.
3. Make a `jiraclient.Config`. For Jira Cloud, set `BaseURL`, `Email` and `APIToken`. For Jira Server or Data Center, set `AuthMode: jiraclient.AuthPAT`, `PAT` and `APIVersion: jiraclient.APIVersion2`.
4. Set `Limiter` to a `*rate.Limiter` of `golang.org/x/time/rate`.
5. Set `UserAgent` to the name of the service.
6. Send Markdown in `CreateIssueInput.DescriptionMarkdown` and `UpdateIssueInput.DescriptionMarkdown`. The client converts it to ADF or wiki markup.
7. Use `AddLabels` and `RemoveLabels`, not `Labels`, so a label that a person adds stays.
8. Use `TransitionToCategory` with `CategoryDone`, `CategoryToDo` or `CategoryInProgress`. Each workflow has its own status names, but the categories are the same.
9. Read `*jiraclient.APIError`. `Errors` names each field that Jira refused, for example a priority that the site does not have.

## Container builds

A `go mod download` in a container needs the token too. Give it as a build secret, not as a build argument, so that no image layer keeps it.

## Related

- [ISSUE-006](/issues/issue-006-a-shared-jira-client-module-for-other-go-services--01a21d9cd9b2.md)
- [Release jiraclient](/runbooks/release-jiraclient--01a21db26a44.md)
