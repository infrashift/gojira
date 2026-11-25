package mcpserver

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/infrashift/mcp-jira/internal/assert"
	"github.com/infrashift/mcp-jira/internal/jira"
	"github.com/infrashift/mcp-jira/internal/templates"
)

type searchInput struct {
	JQL        string `json:"jql" jsonschema:"Jira Query Language expression"`
	StartAt    int    `json:"start_at,omitempty" jsonschema:"Pagination start index"`
	MaxResults int    `json:"max_results,omitempty" jsonschema:"Maximum issues to return (1-100)"`
}

type issueKeyInput struct {
	Key string `json:"key" jsonschema:"Jira issue key such as ENG-42"`
}

type boardListInput struct {
	ProjectKey string `json:"project_key,omitempty" jsonschema:"Optional project key filter"`
}

type sprintListInput struct {
	BoardID int    `json:"board_id" jsonschema:"Agile board ID"`
	State   string `json:"state,omitempty" jsonschema:"Optional sprint state: active, future, or closed"`
}

type sprintIssuesInput struct {
	SprintID   int `json:"sprint_id" jsonschema:"Agile sprint ID"`
	MaxResults int `json:"max_results,omitempty" jsonschema:"Maximum issues to return"`
}

type renderTemplateInput struct {
	Name string         `json:"name" jsonschema:"Template name: epic, story, task, or comment"`
	Data map[string]any `json:"data" jsonschema:"Structured fields for the CUE schema"`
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

func toIssueView(iss jira.Issue) issueView {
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

func registerReadTools(srv *mcp.Server, client *jira.Client, eng *templates.Engine) {
	assert.That(srv != nil && client != nil, "server and client must not be nil")
	assert.That(eng != nil, "template engine must not be nil")
	registerCoreReadTools(srv, client)
	registerUserAndTransitionTools(srv, client)
	registerAgileReadTools(srv, client)
	registerTemplateReadTools(srv, client, eng)
}

func registerCoreReadTools(srv *mcp.Server, client *jira.Client) {
	assert.That(srv != nil && client != nil, "server and client must not be nil")
	mcp.AddTool(srv, &mcp.Tool{
		Name:        "jira_search_jql",
		Description: "Search Jira issues with a JQL expression and return Markdown summaries.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in searchInput) (*mcp.CallToolResult, any, error) {
		res, err := client.SearchJQL(ctx, in.JQL, in.StartAt, in.MaxResults)
		if err != nil {
			return nil, nil, err
		}
		views := make([]issueView, 0, len(res.Issues))
		for _, iss := range res.Issues {
			views = append(views, toIssueView(iss))
		}
		return nil, map[string]any{"total": res.Total, "issues": views}, nil
	})
	mcp.AddTool(srv, &mcp.Tool{
		Name:        "jira_get_issue",
		Description: "Fetch one Jira issue with its description converted to Markdown.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in issueKeyInput) (*mcp.CallToolResult, any, error) {
		iss, err := client.GetIssue(ctx, in.Key)
		if err != nil {
			return nil, nil, err
		}
		return nil, toIssueView(iss), nil
	})
	mcp.AddTool(srv, &mcp.Tool{
		Name:        "jira_list_comments",
		Description: "List comments on a Jira issue as Markdown.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in issueKeyInput) (*mcp.CallToolResult, any, error) {
		list, err := client.ListComments(ctx, in.Key, 0, 50)
		if err != nil {
			return nil, nil, err
		}
		items := make([]map[string]string, 0, len(list.Comments))
		for _, c := range list.Comments {
			author := ""
			if c.Author != nil {
				author = c.Author.DisplayName
			}
			items = append(items, map[string]string{"id": c.ID, "author": author, "markdown": c.BodyMarkdown()})
		}
		return nil, map[string]any{"total": list.Total, "comments": items}, nil
	})
	assert.That(srv != nil, "server remains valid after core read tools")
}

func registerUserAndTransitionTools(srv *mcp.Server, client *jira.Client) {
	assert.That(srv != nil && client != nil, "server and client must not be nil")
	mcp.AddTool(srv, &mcp.Tool{
		Name:        "jira_list_transitions",
		Description: "List available workflow transitions for an issue.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in issueKeyInput) (*mcp.CallToolResult, any, error) {
		trs, err := client.ListTransitions(ctx, in.Key)
		if err != nil {
			return nil, nil, err
		}
		return nil, map[string]any{"transitions": trs}, nil
	})
	mcp.AddTool(srv, &mcp.Tool{
		Name:        "jira_get_myself",
		Description: "Fetch the authenticated Jira user profile.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, any, error) {
		me, err := client.GetMyself(ctx)
		if err != nil {
			return nil, nil, err
		}
		return nil, me, nil
	})
	assert.That(srv != nil, "server remains valid after user and transition tools")
}

func registerAgileReadTools(srv *mcp.Server, client *jira.Client) {
	assert.That(srv != nil && client != nil, "server and client must not be nil")
	mcp.AddTool(srv, &mcp.Tool{
		Name:        "jira_list_projects",
		Description: "List visible Jira projects.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, any, error) {
		items, err := client.ListProjects(ctx)
		if err != nil {
			return nil, nil, err
		}
		return nil, map[string]any{"projects": items}, nil
	})
	mcp.AddTool(srv, &mcp.Tool{
		Name:        "jira_list_boards",
		Description: "List Jira Software Scrum and Kanban boards.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in boardListInput) (*mcp.CallToolResult, any, error) {
		boards, err := client.ListBoards(ctx, in.ProjectKey, 0, 50)
		if err != nil {
			return nil, nil, err
		}
		return nil, boards, nil
	})
	mcp.AddTool(srv, &mcp.Tool{
		Name:        "jira_list_sprints",
		Description: "List sprints for an agile board.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in sprintListInput) (*mcp.CallToolResult, any, error) {
		sprints, err := client.ListBoardSprints(ctx, in.BoardID, in.State)
		if err != nil {
			return nil, nil, err
		}
		return nil, sprints, nil
	})
	mcp.AddTool(srv, &mcp.Tool{
		Name:        "jira_get_sprint_issues",
		Description: "List issues assigned to a sprint.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in sprintIssuesInput) (*mcp.CallToolResult, any, error) {
		res, err := client.ListSprintIssues(ctx, in.SprintID, 0, in.MaxResults)
		if err != nil {
			return nil, nil, err
		}
		views := make([]issueView, 0, len(res.Issues))
		for _, iss := range res.Issues {
			views = append(views, toIssueView(iss))
		}
		return nil, map[string]any{"total": res.Total, "issues": views}, nil
	})
	mcp.AddTool(srv, &mcp.Tool{
		Name:        "jira_list_epics",
		Description: "List epics mapped to an agile board.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in sprintListInput) (*mcp.CallToolResult, any, error) {
		epics, err := client.ListBoardEpics(ctx, in.BoardID, 0, 50)
		if err != nil {
			return nil, nil, err
		}
		return nil, epics, nil
	})
	assert.That(srv != nil, "server remains valid after agile read tools")
}

func registerTemplateReadTools(srv *mcp.Server, client *jira.Client, eng *templates.Engine) {
	assert.That(srv != nil && eng != nil, "server and template engine must not be nil")
	mcp.AddTool(srv, &mcp.Tool{
		Name:        "jira_list_templates",
		Description: "List available built-in and custom CUE ticket and comment templates.",
	}, func(_ context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, any, error) {
		return nil, map[string]any{"templates": eng.List()}, nil
	})
	mcp.AddTool(srv, &mcp.Tool{
		Name:        "jira_render_template",
		Description: "Check structured fields against a CUE template and render Markdown, ADF v1, and Wiki Markup.",
	}, func(_ context.Context, _ *mcp.CallToolRequest, in renderTemplateInput) (*mcp.CallToolResult, any, error) {
		raw, err := json.Marshal(in.Data)
		if err != nil {
			return nil, nil, err
		}
		rendered, err := eng.Render(in.Name, raw)
		if err != nil {
			return nil, nil, err
		}
		return nil, rendered, nil
	})
	mcp.AddTool(srv, &mcp.Tool{
		Name:        "jira_api_get",
		Description: "Send an authenticated read-only HTTP GET to any Jira REST endpoint.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in rawGetInput) (*mcp.CallToolResult, any, error) {
		q := url.Values{}
		for k, v := range in.Query {
			q.Set(k, v)
		}
		status, body, err := client.RawRequest(ctx, http.MethodGet, in.Path, q, nil)
		if err != nil {
			return nil, nil, err
		}
		return nil, map[string]any{"status": status, "body": string(body)}, nil
	})
	assert.That(client != nil, "client remains valid after template read tools")
}
