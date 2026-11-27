// Package jiraclient calls the Jira REST APIs v3 and v2 and the Agile REST
// API v1.0, with bounded retries.
//
// The module imports only the Go standard library (ADR-0015 of gojira). It
// does no content checks. Each caller owns its content policy.
//
// # Connect
//
// New makes a Client from a Config. Jira Cloud uses Basic authentication
// with an email address and an API token. Jira Server and Data Center use a
// personal access token (AuthPAT) and the REST API v2:
//
//	c, err := jiraclient.New(jiraclient.Config{
//		BaseURL:  "https://example.atlassian.net",
//		Email:    "bot@example.com",
//		APIToken: token,
//		Limiter:  rate.NewLimiter(1, 5),
//	})
//
// # Write
//
// CreateIssue and UpdateIssue take Markdown. The client converts it to ADF
// for the REST API v3 and to wiki markup for the REST API v2. UpdateIssue
// adds and removes labels one by one, so a label that a person adds stays.
// TransitionToCategory moves an issue to a status of a status category, so
// the caller does not need the names of the workflow.
//
// # Errors
//
// A Jira error is an *APIError. Its Errors map names each field that Jira
// refused. ErrNoTransition tells that a workflow has no transition to a
// category.
//
// # Retries and rate
//
// The client retries HTTP 429 for each method, and HTTP 502, 503 and 504
// only for the idempotent methods. It obeys Retry-After. Config.Limiter
// controls the request rate.
package jiraclient
