# jiraclient

`github.com/infrashift/gojira/jiraclient` is the Jira REST client of gojira as a Go module that other Go services can import ([ADR-0015](../.okfw/decisions/adr-0015-a-public-jiraclient-module-for-other-go-services--01a21d9cd9a7.md)).

- Jira Cloud (REST API v3) and Jira Server or Data Center (REST API v2), and the Agile REST API v1.0.
- Basic authentication with an API token, or a personal access token.
- Markdown in, ADF (v3) or wiki markup (v2) out. The package `jiraclient/markup` converts both ways.
- Label add and remove operations, so a label that a person adds stays.
- Transitions by status category: `TransitionToCategory(ctx, key, jiraclient.CategoryDone)`.
- Retries for HTTP 429, 502, 503 and 504 with `Retry-After`. A POST retries only on HTTP 429.
- `Config.Limiter` for a request rate, and `Config.UserAgent`.
- `*APIError` with the fields that Jira refused in `Errors`.

The module imports only the Go standard library. It does no content checks: each caller owns its content policy.

## Install

The repository is private. Tell Go to fetch it directly, and give git a GitHub token:

```sh
go env -w GOPRIVATE=github.com/infrashift/*
go get github.com/infrashift/gojira/jiraclient@v0.1.0
```

## Use

```go
c, err := jiraclient.New(jiraclient.Config{
	BaseURL:  "https://example.atlassian.net",
	Email:    "bot@example.com",
	APIToken: token,
	Limiter:  rate.NewLimiter(1, 5),
})
issue, err := c.CreateIssue(ctx, jiraclient.CreateIssueInput{
	ProjectKey: "OPS", IssueType: "Task", Summary: "Upgrade example.com/mod",
	DescriptionMarkdown: "Run `go get example.com/mod@v1.2.4`.",
	Labels: []string{"dependency-drift"}, DueDate: "2026-12-31",
})
_, err = c.TransitionToCategory(ctx, issue.Key, jiraclient.CategoryDone)
```

`example_test.go` has examples that run. The [changelog](CHANGELOG.md) lists the versions.

## Versions

The tags are `jiraclient/vX.Y.Z`. In version 0, a minor version can change the API. The changelog tells each change.
