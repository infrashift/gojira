package mcpserver

import (
	"context"
	"net/http"
	"net/url"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/infrashift/gojira/internal/assert"
	"github.com/infrashift/gojira/internal/service"
	"github.com/infrashift/gojira/jiraclient"
)

type issueKeyInput struct {
	Key string `json:"key" jsonschema:"Jira issue key such as ENG-42"`
}

type boardListInput struct {
	ProjectKey string `json:"project_key,omitempty" jsonschema:"Optional project key filter"`
}

type boardInput struct {
	BoardID int `json:"board_id" jsonschema:"Agile board ID"`
}

type sprintListInput struct {
	BoardID int    `json:"board_id" jsonschema:"Agile board ID"`
	State   string `json:"state,omitempty" jsonschema:"Optional sprint state: active, future, or closed"`
}

type sprintIssuesInput struct {
	SprintID   int `json:"sprint_id" jsonschema:"Agile sprint ID"`
	MaxResults int `json:"max_results,omitempty" jsonschema:"Maximum issues to return"`
}

type rawGetInput struct {
	Path  string            `json:"path" jsonschema:"Jira REST path such as /rest/api/3/serverInfo"`
	Query map[string]string `json:"query,omitempty" jsonschema:"Optional URL query parameters"`
}

type issueView struct {
	Key         string   `json:"key"`
	Summary     string   `json:"summary"`
	Status      string   `json:"status"`
	IssueType   string   `json:"issue_type"`
	Priority    string   `json:"priority,omitempty"`
	Assignee    string   `json:"assignee,omitempty"`
	Labels      []string `json:"labels,omitempty"`
	StoryPoints float64  `json:"story_points,omitempty"`
	Description string   `json:"description_markdown"`
}

func toIssueView(iss jiraclient.Issue) issueView {
	assert.That(len(iss.Fields.Labels) < 1<<20, "label list must stay bounded")
	v := issueView{
		Key:         iss.Key,
		Summary:     iss.Fields.Summary,
		Status:      iss.Fields.Status.Name,
		IssueType:   iss.Fields.IssueType.Name,
		Labels:      iss.Fields.Labels,
		StoryPoints: iss.Fields.StoryPoints,
		Description: iss.DescriptionMarkdown(),
	}
	if iss.Fields.Priority != nil {
		v.Priority = iss.Fields.Priority.Name
	}
	if iss.Fields.Assignee != nil {
		v.Assignee = iss.Fields.Assignee.DisplayName
	}
	assert.That(v.Summary == iss.Fields.Summary, "issue view summary must match source")
	return v
}

func toIssueViews(issues []jiraclient.Issue) []issueView {
	assert.That(len(issues) < 1<<16, "issue list must stay bounded")
	views := make([]issueView, 0, len(issues))
	for _, iss := range issues {
		views = append(views, toIssueView(iss))
	}
	assert.That(len(views) == len(issues), "every issue needs a view")
	return views
}

func registerReadTools(srv *mcp.Server, h *handlers) {
	assert.That(srv != nil && h != nil, "server and handlers must not be nil")
	assert.That(h.client != nil && h.eng != nil, "client and template engine must not be nil")
	registerSearchTools(srv, h)
	registerCoreReadTools(srv, h)
	registerAgileReadTools(srv, h)
	registerTemplateReadTools(srv, h)
}

func registerCoreReadTools(srv *mcp.Server, h *handlers) {
	assert.That(srv != nil && h != nil, "server and handlers must not be nil")
	mcp.AddTool(srv, newTool("jira_get_issue", "Fetch one Jira issue with its description converted to Markdown.", readAnn(true)), h.getIssue)
	mcp.AddTool(srv, newTool("jira_list_comments", "List comments on a Jira issue as Markdown, with comment IDs for jira_update_comment.", readAnn(true)), h.listComments)
	mcp.AddTool(srv, newTool("jira_list_transitions", "List available workflow transitions for an issue.", readAnn(true)), h.listTransitions)
	mcp.AddTool(srv, newTool("jira_get_myself", "Fetch the authenticated Jira user profile.", readAnn(true)), h.getMyself)
	mcp.AddTool(srv, newTool("jira_get_edit_meta", "List the fields that the caller can edit on an issue, with allowed values.", readAnn(true)), h.getEditMeta)
	mcp.AddTool(srv, newTool("jira_api_get", "Send an authenticated read-only HTTP GET to any Jira REST endpoint.", readAnn(true)), h.apiGet)
	assert.That(srv != nil, "server remains valid after core read tools")
}

func (h *handlers) getIssue(ctx context.Context, _ *mcp.CallToolRequest, in issueKeyInput) (*mcp.CallToolResult, any, error) {
	assert.That(h != nil && h.client != nil, "handlers and client must not be nil")
	assert.That(ctx != nil, "context must not be nil")
	iss, err := h.client.GetIssue(ctx, in.Key)
	if err != nil {
		return nil, nil, err
	}
	return nil, toIssueView(iss), nil
}

func (h *handlers) listComments(ctx context.Context, _ *mcp.CallToolRequest, in issueKeyInput) (*mcp.CallToolResult, any, error) {
	assert.That(h != nil && h.client != nil, "handlers and client must not be nil")
	assert.That(ctx != nil, "context must not be nil")
	list, err := h.client.ListComments(ctx, in.Key, 0, 50)
	if err != nil {
		return nil, nil, err
	}
	items := make([]map[string]string, 0, len(list.Comments))
	for _, c := range list.Comments {
		who := service.UserName(c.Author)
		items = append(items, map[string]string{"id": c.ID, "author": who, "markdown": c.BodyMarkdown()})
	}
	return nil, map[string]any{"total": list.Total, "comments": items}, nil
}

func (h *handlers) listTransitions(ctx context.Context, _ *mcp.CallToolRequest, in issueKeyInput) (*mcp.CallToolResult, any, error) {
	assert.That(h != nil && h.svc != nil, "handlers and service must not be nil")
	assert.That(ctx != nil, "context must not be nil")
	trs, err := h.svc.Transitions(ctx, in.Key)
	if err != nil {
		return nil, nil, err
	}
	return nil, map[string]any{"transitions": trs}, nil
}

func (h *handlers) getMyself(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, any, error) {
	assert.That(h != nil && h.svc != nil, "handlers and service must not be nil")
	assert.That(ctx != nil, "context must not be nil")
	me, err := h.svc.Myself(ctx)
	if err != nil {
		return nil, nil, err
	}
	return nil, me, nil
}

func (h *handlers) getEditMeta(ctx context.Context, _ *mcp.CallToolRequest, in issueKeyInput) (*mcp.CallToolResult, any, error) {
	assert.That(h != nil && h.client != nil, "handlers and client must not be nil")
	assert.That(ctx != nil, "context must not be nil")
	meta, err := h.client.GetEditMeta(ctx, in.Key)
	if err != nil {
		return nil, nil, err
	}
	return nil, meta, nil
}

func (h *handlers) apiGet(ctx context.Context, _ *mcp.CallToolRequest, in rawGetInput) (*mcp.CallToolResult, any, error) {
	assert.That(h != nil && h.client != nil, "handlers and client must not be nil")
	assert.That(len(in.Query) < 1<<12, "query map must stay bounded")
	q := url.Values{}
	for k, v := range in.Query {
		q.Set(k, v)
	}
	status, body, err := h.client.RawRequest(ctx, http.MethodGet, in.Path, q, nil)
	if err != nil {
		return nil, nil, err
	}
	return nil, map[string]any{"status": status, "body": string(body)}, nil
}

func registerAgileReadTools(srv *mcp.Server, h *handlers) {
	assert.That(srv != nil && h != nil, "server and handlers must not be nil")
	mcp.AddTool(srv, newTool("jira_list_projects", "List visible Jira projects.", readAnn(true)), h.listProjects)
	mcp.AddTool(srv, newTool("jira_list_boards", "List Jira Software Scrum and Kanban boards.", readAnn(true)), h.listBoards)
	mcp.AddTool(srv, newTool("jira_list_sprints", "List sprints for an agile board.", readAnn(true)), h.listSprints)
	mcp.AddTool(srv, newTool("jira_get_sprint_issues", "List issues assigned to a sprint.", readAnn(true)), h.sprintIssues)
	mcp.AddTool(srv, newTool("jira_list_epics", "List epics mapped to an agile board.", readAnn(true)), h.listEpics)
	assert.That(srv != nil, "server remains valid after agile read tools")
}

func (h *handlers) listProjects(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, any, error) {
	assert.That(h != nil && h.client != nil, "handlers and client must not be nil")
	assert.That(ctx != nil, "context must not be nil")
	items, err := h.client.ListProjects(ctx)
	if err != nil {
		return nil, nil, err
	}
	return nil, map[string]any{"projects": items}, nil
}

func (h *handlers) listBoards(ctx context.Context, _ *mcp.CallToolRequest, in boardListInput) (*mcp.CallToolResult, any, error) {
	assert.That(h != nil && h.client != nil, "handlers and client must not be nil")
	assert.That(ctx != nil, "context must not be nil")
	boards, err := h.client.ListBoards(ctx, in.ProjectKey, 0, 50)
	if err != nil {
		return nil, nil, err
	}
	return nil, boards, nil
}

func (h *handlers) listSprints(ctx context.Context, _ *mcp.CallToolRequest, in sprintListInput) (*mcp.CallToolResult, any, error) {
	assert.That(h != nil && h.client != nil, "handlers and client must not be nil")
	assert.That(ctx != nil, "context must not be nil")
	sprints, err := h.client.ListBoardSprints(ctx, in.BoardID, in.State)
	if err != nil {
		return nil, nil, err
	}
	return nil, sprints, nil
}

func (h *handlers) sprintIssues(ctx context.Context, _ *mcp.CallToolRequest, in sprintIssuesInput) (*mcp.CallToolResult, any, error) {
	assert.That(h != nil && h.client != nil, "handlers and client must not be nil")
	assert.That(ctx != nil, "context must not be nil")
	res, err := h.client.ListSprintIssues(ctx, in.SprintID, 0, in.MaxResults)
	if err != nil {
		return nil, nil, err
	}
	return nil, map[string]any{"issues": toIssueViews(res.Issues), "is_last": res.IsLast}, nil
}

func (h *handlers) listEpics(ctx context.Context, _ *mcp.CallToolRequest, in boardInput) (*mcp.CallToolResult, any, error) {
	assert.That(h != nil && h.client != nil, "handlers and client must not be nil")
	assert.That(ctx != nil, "context must not be nil")
	epics, err := h.client.ListBoardEpics(ctx, in.BoardID, 0, 50)
	if err != nil {
		return nil, nil, err
	}
	return nil, epics, nil
}
