package mcpserver

import (
	"context"
	"fmt"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/infrashift/gojira/internal/assert"
	"github.com/infrashift/gojira/internal/service"
	"github.com/infrashift/gojira/jiraclient"
)

const (
	defaultPageSize = 50
	maxPageSize     = 100
)

type searchInput struct {
	JQL        string `json:"jql" jsonschema:"Jira Query Language expression"`
	PageToken  string `json:"page_token,omitempty" jsonschema:"Opaque next_page_token from the last page"`
	MaxResults int    `json:"max_results,omitempty" jsonschema:"Maximum issues to return (1-100)"`
}

type searchIssuesInput struct {
	View       string   `json:"view,omitempty" jsonschema:"View: search (default), my-work, sprint, backlog, or epics"`
	Project    string   `json:"project,omitempty" jsonschema:"Project key (default: the configured project)"`
	Assignee   string   `json:"assignee,omitempty" jsonschema:"Assignee: me, none, or an account ID"`
	Statuses   []string `json:"statuses,omitempty" jsonschema:"Status names"`
	Sprint     string   `json:"sprint,omitempty" jsonschema:"Sprint: active, future, backlog, or a sprint ID"`
	Types      []string `json:"types,omitempty" jsonschema:"Issue type names"`
	Labels     []string `json:"labels,omitempty" jsonschema:"Labels"`
	Epic       string   `json:"epic,omitempty" jsonschema:"Parent epic key"`
	Text       string   `json:"text,omitempty" jsonschema:"Text in the summary, description, or comments"`
	PageToken  string   `json:"page_token,omitempty" jsonschema:"Opaque next_page_token from the last page"`
	MaxResults int      `json:"max_results,omitempty" jsonschema:"Maximum issues to return (1-100)"`
}

type searchUsersInput struct {
	Query      string `json:"query" jsonschema:"Part of a name or an email address"`
	ProjectKey string `json:"project_key,omitempty" jsonschema:"Project key (default: the configured project)"`
}

func registerSearchTools(srv *mcp.Server, h *handlers) {
	assert.That(srv != nil && h != nil, "server and handlers must not be nil")
	assert.That(h.svc != nil, "service must not be nil")
	mcp.AddTool(srv, newTool("jira_search_jql",
		"Search Jira issues with a JQL expression. Pass next_page_token back as page_token to read the next page.", readAnn(true)), h.searchJQL)
	mcp.AddTool(srv, newTool("jira_search_issues",
		"Search Jira issues with structured filters (no JQL). Pass next_page_token back as page_token to read the next page.", readAnn(true)), h.searchIssues)
	mcp.AddTool(srv, newTool("jira_search_users",
		"Find users that can take issues in a project. Use the account ID with jira_assign_issue.", readAnn(true)), h.searchUsers)
}

// pageSize returns a page size in the range 1 to maxPageSize.
func pageSize(n int) int {
	assert.That(maxPageSize >= defaultPageSize, "max page must not be below the default")
	if n <= 0 {
		return defaultPageSize
	}
	out := min(n, maxPageSize)
	assert.That(out > 0 && out <= maxPageSize, "page size must stay in range")
	return out
}

// pageOutput returns the structured content of one search page.
func pageOutput(page service.Page) map[string]any {
	assert.That(len(page.Issues) <= 1000, "page must stay bounded")
	out := map[string]any{"issues": toIssueViews(page.Issues), "is_last": page.Last}
	if page.Next != "" {
		out["next_page_token"] = page.Next
	}
	assert.That(out["is_last"] == page.Last, "output must keep the last flag")
	return out
}

func (h *handlers) searchJQL(ctx context.Context, _ *mcp.CallToolRequest, in searchInput) (*mcp.CallToolResult, any, error) {
	assert.That(h != nil && h.svc != nil, "handlers and service must not be nil")
	assert.That(ctx != nil, "context must not be nil")
	if strings.TrimSpace(in.JQL) == "" {
		return nil, nil, fmt.Errorf("%w: jql is required", errBadInput)
	}
	page, err := h.svc.Search(ctx, in.JQL, in.PageToken, pageSize(in.MaxResults))
	if err != nil {
		return nil, nil, err
	}
	return nil, pageOutput(page), nil
}

// parseView maps a view name to a service view.
func parseView(name string) (service.View, error) {
	assert.That(len(name) < 1<<10, "view name must stay short")
	views := map[string]service.View{
		"": service.ViewSearch, "search": service.ViewSearch, "my-work": service.ViewMyWork,
		"sprint": service.ViewSprint, "backlog": service.ViewBacklog, "epics": service.ViewEpics,
	}
	v, ok := views[strings.ToLower(strings.TrimSpace(name))]
	if !ok {
		return 0, fmt.Errorf("%w: view %q must be search, my-work, sprint, backlog, or epics", errBadInput, name)
	}
	assert.That(v >= 0 && v < service.ViewCount, "view must be valid")
	return v, nil
}

func (h *handlers) searchIssues(ctx context.Context, _ *mcp.CallToolRequest, in searchIssuesInput) (*mcp.CallToolResult, any, error) {
	assert.That(h != nil && h.svc != nil, "handlers and service must not be nil")
	assert.That(ctx != nil, "context must not be nil")
	view, err := parseView(in.View)
	if err != nil {
		return nil, nil, err
	}
	f := jiraclient.IssueFilter{
		Project: in.Project, Assignee: in.Assignee, Statuses: in.Statuses, Sprint: in.Sprint,
		Types: in.Types, Labels: in.Labels, Epic: in.Epic, Text: in.Text,
	}
	page, err := h.svc.SearchView(ctx, view, f, in.PageToken, pageSize(in.MaxResults))
	if err != nil {
		return nil, nil, err
	}
	return nil, pageOutput(page), nil
}

func (h *handlers) searchUsers(ctx context.Context, _ *mcp.CallToolRequest, in searchUsersInput) (*mcp.CallToolResult, any, error) {
	assert.That(h != nil && h.svc != nil, "handlers and service must not be nil")
	assert.That(ctx != nil, "context must not be nil")
	var users []jiraclient.User
	var err error
	if p := strings.TrimSpace(in.ProjectKey); p != "" {
		users, err = h.client.SearchAssignableUsers(ctx, p, in.Query, 50)
	} else {
		users, err = h.svc.Users(ctx, in.Query)
	}
	if err != nil {
		return nil, nil, err
	}
	return nil, map[string]any{"users": users}, nil
}
