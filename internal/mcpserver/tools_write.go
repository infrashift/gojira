package mcpserver

import (
	"context"
	"encoding/json"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/infrashift/mcp-jira/internal/assert"
	"github.com/infrashift/mcp-jira/internal/jira"
	"github.com/infrashift/mcp-jira/internal/templates"
)

type createIssueToolInput struct {
	ProjectKey          string   `json:"project_key" jsonschema:"Jira project key"`
	IssueType           string   `json:"issue_type,omitempty" jsonschema:"Issue type such as Epic, Story, Task, or Bug"`
	Summary             string   `json:"summary" jsonschema:"Ticket summary"`
	DescriptionMarkdown string   `json:"description_markdown,omitempty" jsonschema:"Ticket description in Markdown"`
	Priority            string   `json:"priority,omitempty" jsonschema:"Priority name"`
	ParentKey           string   `json:"parent_key,omitempty" jsonschema:"Optional parent or epic key"`
	Labels              []string `json:"labels,omitempty" jsonschema:"Optional labels"`
	StoryPoints         float64  `json:"story_points,omitempty" jsonschema:"Optional story point estimate"`
}

type updateIssueToolInput struct {
	Key                 string   `json:"key" jsonschema:"Jira issue key"`
	Summary             string   `json:"summary,omitempty" jsonschema:"Updated summary"`
	DescriptionMarkdown string   `json:"description_markdown,omitempty" jsonschema:"Updated Markdown description"`
	Priority            string   `json:"priority,omitempty" jsonschema:"Updated priority"`
	Labels              []string `json:"labels,omitempty" jsonschema:"Updated labels"`
}

type transitionToolInput struct {
	Key        string `json:"key" jsonschema:"Jira issue key"`
	Transition string `json:"transition" jsonschema:"Transition ID or target status name"`
}

type commentToolInput struct {
	Key          string `json:"key" jsonschema:"Jira issue key"`
	MarkdownBody string `json:"markdown_body" jsonschema:"Comment body in Markdown"`
}

type worklogToolInput struct {
	Key       string `json:"key" jsonschema:"Jira issue key"`
	TimeSpent string `json:"time_spent" jsonschema:"Duration string such as 1h 30m"`
	Comment   string `json:"comment,omitempty" jsonschema:"Optional Markdown comment"`
}

type assignToolInput struct {
	Key       string `json:"key" jsonschema:"Jira issue key"`
	AccountID string `json:"account_id,omitempty" jsonschema:"Assignee account ID, or empty to unassign"`
}

type moveSprintToolInput struct {
	SprintID  int      `json:"sprint_id" jsonschema:"Target sprint ID"`
	IssueKeys []string `json:"issue_keys" jsonschema:"Issue keys to move into the sprint"`
}

type linkToolInput struct {
	LinkType   string `json:"link_type" jsonschema:"Link type name such as Blocks or Relates"`
	InwardKey  string `json:"inward_key" jsonschema:"Inward issue key"`
	OutwardKey string `json:"outward_key" jsonschema:"Outward issue key"`
}

func registerWriteTools(srv *mcp.Server, client *jira.Client, eng *templates.Engine) {
	assert.That(srv != nil && client != nil, "server and client must not be nil")
	assert.That(eng != nil, "template engine must not be nil")
	registerIssueWriteTools(srv, client, eng)
	registerWorkflowWriteTools(srv, client)
}

func registerIssueWriteTools(srv *mcp.Server, client *jira.Client, eng *templates.Engine) {
	assert.That(srv != nil && client != nil, "server and client must not be nil")
	mcp.AddTool(srv, &mcp.Tool{
		Name:        "jira_create_issue",
		Description: "Create a Jira issue from Markdown description and metadata fields.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in createIssueToolInput) (*mcp.CallToolResult, any, error) {
		iss, err := client.CreateIssue(ctx, jira.CreateIssueInput{
			ProjectKey:          in.ProjectKey,
			IssueType:           in.IssueType,
			Summary:             in.Summary,
			DescriptionMarkdown: in.DescriptionMarkdown,
			Priority:            in.Priority,
			ParentKey:           in.ParentKey,
			Labels:              in.Labels,
			StoryPoints:         in.StoryPoints,
		})
		if err != nil {
			return nil, nil, err
		}
		return nil, iss, nil
	})
	mcp.AddTool(srv, &mcp.Tool{
		Name:        "jira_create_from_template",
		Description: "Check structured fields against a CUE schema (epic, story, task) and create the Jira issue.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in renderTemplateInput) (*mcp.CallToolResult, any, error) {
		raw, err := json.Marshal(in.Data)
		if err != nil {
			return nil, nil, err
		}
		rendered, err := eng.Render(in.Name, raw)
		if err != nil {
			return nil, nil, err
		}
		iss, err := client.CreateIssueFromTemplate(ctx, rendered)
		if err != nil {
			return nil, nil, err
		}
		return nil, iss, nil
	})
	mcp.AddTool(srv, &mcp.Tool{
		Name:        "jira_update_issue",
		Description: "Update summary, Markdown description, priority, or labels on a Jira issue.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in updateIssueToolInput) (*mcp.CallToolResult, any, error) {
		err := client.UpdateIssue(ctx, in.Key, jira.UpdateIssueInput{
			Summary:             jira.NonEmpty(in.Summary),
			DescriptionMarkdown: jira.NonEmpty(in.DescriptionMarkdown),
			Priority:            jira.NonEmpty(in.Priority),
			Labels:              in.Labels,
		})
		if err != nil {
			return nil, nil, err
		}
		return nil, map[string]string{"updated": in.Key}, nil
	})
	assert.That(eng != nil, "template engine stays valid")
}

func registerWorkflowWriteTools(srv *mcp.Server, client *jira.Client) {
	assert.That(srv != nil && client != nil, "server and client must not be nil")
	mcp.AddTool(srv, &mcp.Tool{
		Name:        "jira_transition_issue",
		Description: "Move a Jira issue to another workflow status by transition ID or name.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in transitionToolInput) (*mcp.CallToolResult, any, error) {
		if err := client.TransitionIssue(ctx, in.Key, in.Transition); err != nil {
			return nil, nil, err
		}
		return nil, map[string]string{"key": in.Key, "transition": in.Transition}, nil
	})
	mcp.AddTool(srv, &mcp.Tool{
		Name:        "jira_add_comment",
		Description: "Post a Markdown comment on a Jira issue.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in commentToolInput) (*mcp.CallToolResult, any, error) {
		c, err := client.AddComment(ctx, in.Key, in.MarkdownBody)
		if err != nil {
			return nil, nil, err
		}
		return nil, c, nil
	})
	mcp.AddTool(srv, &mcp.Tool{
		Name:        "jira_log_work",
		Description: "Record time spent on a Jira issue.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in worklogToolInput) (*mcp.CallToolResult, any, error) {
		wl, err := client.AddWorklog(ctx, in.Key, in.TimeSpent, in.Comment)
		if err != nil {
			return nil, nil, err
		}
		return nil, wl, nil
	})
	mcp.AddTool(srv, &mcp.Tool{
		Name:        "jira_assign_issue",
		Description: "Assign a Jira issue to an account ID or unassign it.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in assignToolInput) (*mcp.CallToolResult, any, error) {
		if err := client.AssignIssue(ctx, in.Key, in.AccountID); err != nil {
			return nil, nil, err
		}
		return nil, map[string]string{"key": in.Key, "account_id": in.AccountID}, nil
	})
	mcp.AddTool(srv, &mcp.Tool{
		Name:        "jira_move_issues_to_sprint",
		Description: "Move issues into an agile sprint.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in moveSprintToolInput) (*mcp.CallToolResult, any, error) {
		if err := client.MoveIssuesToSprint(ctx, in.SprintID, in.IssueKeys); err != nil {
			return nil, nil, err
		}
		return nil, map[string]any{"sprint_id": in.SprintID, "count": len(in.IssueKeys)}, nil
	})
	mcp.AddTool(srv, &mcp.Tool{
		Name:        "jira_link_issues",
		Description: "Create a typed link between two Jira issues.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in linkToolInput) (*mcp.CallToolResult, any, error) {
		if err := client.LinkIssues(ctx, in.LinkType, in.InwardKey, in.OutwardKey); err != nil {
			return nil, nil, err
		}
		return nil, map[string]string{"inward": in.InwardKey, "outward": in.OutwardKey}, nil
	})
	assert.That(srv != nil, "server remains valid after workflow write tools")
}
