// Package tui runs the Bubble Tea v2 terminal interface for mcp-jira. It
// copies the layout of the acp-console: a header line, a tab line, a body,
// a status bar, and a help line. Every Jira call is a tea.Cmd, every list
// has a fixed bound, and the TUI strips escape sequences from Jira text.
package tui

import (
	"context"

	"github.com/infrashift/mcp-jira/internal/assert"
	"github.com/infrashift/mcp-jira/internal/config"
	"github.com/infrashift/mcp-jira/internal/contentcheck"
	"github.com/infrashift/mcp-jira/internal/jira"
	"github.com/infrashift/mcp-jira/internal/service"
	"github.com/infrashift/mcp-jira/internal/templates"
)

// Error is an immutable sentinel error for TUI startup checks.
type Error string

// Error returns the TUI error text.
func (e Error) Error() string {
	assert.That(len(e) > 0, "tui error text must not be empty")
	assert.That(string(e) != "", "tui error string must stay set")
	return string(e)
}

const errNoBackend Error = "tui: Jira backend is required"

// Backend holds the Jira use cases of the TUI. *service.Service satisfies it.
type Backend interface {
	Prepare(ctx context.Context) error
	Myself(ctx context.Context) (jira.User, error)
	Project() string
	URL(key string) string
	Config() config.Resolved
	Templates() *templates.Engine
	RequirePlain(kind string) error

	SearchView(ctx context.Context, v service.View, f jira.IssueFilter, cursor string, size int) (service.Page, error)
	Search(ctx context.Context, jql, cursor string, size int) (service.Page, error)
	EpicProgress(ctx context.Context, keys []string) (map[string]service.Progress, error)
	IssueView(ctx context.Context, key string) (service.IssueView, error)
	ActiveSprint(ctx context.Context) (jira.Sprint, error)
	Board(ctx context.Context) (int, error)
	Boards(ctx context.Context) ([]jira.Board, error)
	SwitchBoard(ctx context.Context, id int) (jira.Board, error)
	Sprints(ctx context.Context) ([]jira.Sprint, error)
	Users(ctx context.Context, query string) ([]jira.User, error)
	Statuses(ctx context.Context) ([]string, error)
	Epics(ctx context.Context) ([]jira.Issue, error)
	Filters(ctx context.Context) ([]jira.Filter, error)
	Presets() []service.Preset
	Transitions(ctx context.Context, key string) ([]jira.Transition, error)

	Transition(ctx context.Context, key, idOrName string, opts jira.TransitionOptions) (service.WriteResult, error)
	Assign(ctx context.Context, key, who string) error
	MoveToSprint(ctx context.Context, keys []string, target string) error
	EditIssue(ctx context.Context, key string, in jira.UpdateIssueInput, sprint string) (service.WriteResult, error)
	AddComment(ctx context.Context, key, md string, dryRun bool) (service.WriteResult, error)
	UpdateComment(ctx context.Context, key, id, md string, dryRun bool) (service.WriteResult, error)
	DeleteComment(ctx context.Context, key, id string) error
	AddWorklog(ctx context.Context, key, spent, md string) (service.WriteResult, error)
	CreateIssue(ctx context.Context, in jira.CreateIssueInput, ex service.Extras, dryRun bool) (service.WriteResult, error)
	ApplyTemplate(ctx context.Context, req service.TemplateRequest) (service.TemplateResult, error)
	CheckTemplate(ctx context.Context, req service.TemplateRequest) (service.TemplateResult, error)
	Check(ctx context.Context, in service.CheckInput) (contentcheck.Report, error)
	DeleteIssue(ctx context.Context, key string) error
}
