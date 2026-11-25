package mcpserver

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/infrashift/mcp-jira/internal/assert"
	"github.com/infrashift/mcp-jira/internal/jira"
	"github.com/infrashift/mcp-jira/internal/templates"
)

func registerResources(srv *mcp.Server, client *jira.Client, eng *templates.Engine) {
	assert.That(srv != nil && client != nil, "server and client must not be nil")
	assert.That(eng != nil, "template engine must not be nil")
	registerIssueResource(srv, client)
	registerProjectAndSprintResources(srv, client)
	registerTemplateResource(srv, eng)
}

func registerIssueResource(srv *mcp.Server, client *jira.Client) {
	assert.That(srv != nil && client != nil, "server and client must not be nil")
	srv.AddResourceTemplate(&mcp.ResourceTemplate{
		URITemplate: "jira://issue/{key}",
		Name:        "Jira Issue (Markdown)",
		Description: "Read a Jira issue rendered as Markdown.",
		MIMEType:    "text/markdown",
	}, func(ctx context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
		key := strings.TrimPrefix(req.Params.URI, "jira://issue/")
		iss, err := client.GetIssue(ctx, key)
		if err != nil {
			return nil, err
		}
		text := fmt.Sprintf("# %s: %s\n\n- **Status:** %s\n- **Type:** %s\n\n%s\n",
			iss.Key, iss.Fields.Summary, iss.Fields.Status.Name, iss.Fields.IssueType.Name, iss.DescriptionMarkdown())
		return &mcp.ReadResourceResult{
			Contents: []*mcp.ResourceContents{{URI: req.Params.URI, MIMEType: "text/markdown", Text: text}},
		}, nil
	})
	assert.That(srv != nil, "issue resource template registered")
}

func registerProjectAndSprintResources(srv *mcp.Server, client *jira.Client) {
	assert.That(srv != nil && client != nil, "server and client must not be nil")
	srv.AddResourceTemplate(&mcp.ResourceTemplate{
		URITemplate: "jira://project/{key}",
		Name:        "Jira Project",
		Description: "Read Jira project metadata as JSON.",
		MIMEType:    "application/json",
	}, func(ctx context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
		key := strings.TrimPrefix(req.Params.URI, "jira://project/")
		p, err := client.GetProject(ctx, key)
		if err != nil {
			return nil, err
		}
		b, err := json.MarshalIndent(p, "", "  ")
		if err != nil {
			return nil, err
		}
		return &mcp.ReadResourceResult{
			Contents: []*mcp.ResourceContents{{URI: req.Params.URI, MIMEType: "application/json", Text: string(b)}},
		}, nil
	})
	srv.AddResourceTemplate(&mcp.ResourceTemplate{
		URITemplate: "jira://sprint/{id}",
		Name:        "Jira Sprint Issues",
		Description: "Read issues in an agile sprint as Markdown.",
		MIMEType:    "text/markdown",
	}, func(ctx context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
		rawID := strings.TrimPrefix(req.Params.URI, "jira://sprint/")
		id, err := strconv.Atoi(rawID)
		if err != nil {
			return nil, mcp.ResourceNotFoundError(req.Params.URI)
		}
		res, err := client.ListSprintIssues(ctx, id, 0, 50)
		if err != nil {
			return nil, err
		}
		var b strings.Builder
		fmt.Fprintf(&b, "# Sprint %d\n\n", id)
		for _, iss := range res.Issues {
			fmt.Fprintf(&b, "- **%s** [%s] %s\n", iss.Key, iss.Fields.Status.Name, iss.Fields.Summary)
		}
		return &mcp.ReadResourceResult{
			Contents: []*mcp.ResourceContents{{URI: req.Params.URI, MIMEType: "text/markdown", Text: b.String()}},
		}, nil
	})
	assert.That(srv != nil, "project and sprint resources registered")
}

func registerTemplateResource(srv *mcp.Server, eng *templates.Engine) {
	assert.That(srv != nil && eng != nil, "server and template engine must not be nil")
	srv.AddResourceTemplate(&mcp.ResourceTemplate{
		URITemplate: "jira://templates/{name}",
		Name:        "CUE Jira Template Schema",
		Description: "Read the raw CUElang schema for epic, story, task, or comment.",
		MIMEType:    "text/plain",
	}, func(_ context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
		name := strings.TrimPrefix(req.Params.URI, "jira://templates/")
		src, err := eng.Source(name)
		if err != nil {
			return nil, mcp.ResourceNotFoundError(req.Params.URI)
		}
		return &mcp.ReadResourceResult{
			Contents: []*mcp.ResourceContents{{URI: req.Params.URI, MIMEType: "text/plain", Text: src}},
		}, nil
	})
	assert.That(eng != nil, "template resource registered")
}

func registerPrompts(srv *mcp.Server) {
	assert.That(srv != nil, "server must not be nil")
	specs := []struct {
		name string
		desc string
		text string
	}{
		{"draft_epic", "Guide an agent to draft a Jira Epic using the epic CUE schema.", "Read jira://templates/epic, gather business goal, scope, milestones, and acceptance criteria, then call jira_render_template with name epic."},
		{"draft_user_story", "Guide an agent to draft a Jira User Story using the story CUE schema.", "Read jira://templates/story, gather persona, capability, benefit, and acceptance criteria, then call jira_render_template with name story."},
		{"draft_task", "Guide an agent to draft a Jira Task using the task CUE schema.", "Read jira://templates/task, gather objective, steps, and check steps, then call jira_render_template with name task."},
		{"sprint_standup_summary", "Summarize active sprint progress, blockers, and completed points.", "Call jira_list_boards, jira_list_sprints with state active, and jira_get_sprint_issues, then summarize progress, blockers, and next actions."},
		{"triage_backlog", "Identify unassigned, unestimated, and high-priority backlog tickets.", "Call jira_search_jql for unassigned active tickets and group findings by priority, missing estimates, and recommended sprint assignment."},
	}
	for _, sp := range specs {
		promptText := sp.text
		promptDesc := sp.desc
		srv.AddPrompt(&mcp.Prompt{Name: sp.name, Description: promptDesc},
			func(_ context.Context, _ *mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
				return &mcp.GetPromptResult{
					Description: promptDesc,
					Messages: []*mcp.PromptMessage{{
						Role:    "user",
						Content: &mcp.TextContent{Text: promptText},
					}},
				}, nil
			})
	}
	assert.That(len(specs) == 5, "all 5 workflow prompts must register")
}
