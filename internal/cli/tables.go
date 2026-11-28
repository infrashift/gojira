package cli

import (
	"strconv"

	"github.com/infrashift/gojira/internal/assert"
	"github.com/infrashift/gojira/internal/service"
	"github.com/infrashift/gojira/jiraclient"
)

// writeIssues prints issues as a table.
func (a *App) writeIssues(issues []jiraclient.Issue) error {
	assert.That(a != nil, "app must not be nil")
	rows := make([][]string, 0, len(issues))
	for _, iss := range issues {
		rows = append(rows, []string{
			iss.Key, iss.Fields.IssueType.Name, iss.Fields.Status.Name,
			service.UserName(iss.Fields.Assignee), iss.Fields.Summary,
		})
	}
	assert.That(len(rows) == len(issues), "every issue needs a row")
	return a.writeTable([]string{"KEY", "TYPE", "STATUS", "ASSIGNEE", "SUMMARY"}, rows)
}

// writeIssueList prints v as JSON, or the issues as a table.
func (a *App) writeIssueList(v any, issues []jiraclient.Issue) error {
	assert.That(a != nil, "app must not be nil")
	assert.That(v != nil, "JSON value must not be nil")
	if a.Output == outJSON {
		return a.writeJSON(v)
	}
	return a.writeIssues(issues)
}

// writeUsers prints users as JSON or as a table.
func (a *App) writeUsers(users []jiraclient.User) error {
	assert.That(a != nil, "app must not be nil")
	assert.That(len(users) < 1<<16, "user list must stay bounded")
	if a.Output == outJSON {
		return a.writeJSON(users)
	}
	rows := make([][]string, 0, len(users))
	for _, u := range users {
		id := u.AccountID
		if id == "" {
			id = u.Name
		}
		rows = append(rows, []string{id, u.DisplayName, u.EmailAddress, strconv.FormatBool(u.Active)})
	}
	return a.writeTable([]string{"ACCOUNT", "NAME", "EMAIL", "ACTIVE"}, rows)
}
