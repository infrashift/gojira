// Package tui runs the Bubble Tea v2 terminal interface for mcp-jira. It focuses
// on developer and team lead tasks with dynamically loaded TOML themes.
package tui

import (
	"context"

	"github.com/infrashift/mcp-jira/internal/assert"
	"github.com/infrashift/mcp-jira/internal/jira"
)

// Error is an immutable sentinel error for TUI startup checks.
type Error string

// Error returns the TUI error text.
func (e Error) Error() string {
	assert.That(len(e) > 0, "tui error text must not be empty")
	assert.That(string(e) != "", "tui error string must stay set")
	return string(e)
}

const errNoService Error = "tui: Jira service is required"

// JiraService defines the Jira API calls used by the TUI. *jira.Client satisfies it.
type JiraService interface {
	GetMyself(ctx context.Context) (jira.User, error)
	SearchJQL(ctx context.Context, jql string, startAt, maxResults int) (jira.SearchResult, error)
	GetIssue(ctx context.Context, key string) (jira.Issue, error)
	ListTransitions(ctx context.Context, key string) ([]jira.Transition, error)
	TransitionIssue(ctx context.Context, key, idOrName string) error
	AddComment(ctx context.Context, key, markdownBody string) (jira.Comment, error)
	AddWorklog(ctx context.Context, key, timeSpent, commentMD string) (jira.Worklog, error)
	ListBoards(ctx context.Context, projectKey string, startAt, maxResults int) (jira.BoardList, error)
	ListBoardSprints(ctx context.Context, boardID int, state string) (jira.SprintList, error)
	ListSprintIssues(ctx context.Context, sprintID int, startAt, maxResults int) (jira.SearchResult, error)
	ListBoardBacklog(ctx context.Context, boardID int, startAt, maxResults int) (jira.SearchResult, error)
	ListBoardEpics(ctx context.Context, boardID int, startAt, maxResults int) (jira.EpicList, error)
	ListFilters(ctx context.Context) ([]jira.Filter, error)
}
