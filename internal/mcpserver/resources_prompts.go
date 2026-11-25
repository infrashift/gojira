package mcpserver

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/infrashift/mcp-jira/internal/assert"
	"github.com/infrashift/mcp-jira/internal/jira"
	"github.com/infrashift/mcp-jira/internal/service"
)

func registerResources(srv *mcp.Server, h *handlers) {
	assert.That(srv != nil && h != nil, "server and handlers must not be nil")
	assert.That(h.eng != nil, "template engine must not be nil")
	srv.AddResourceTemplate(&mcp.ResourceTemplate{
		URITemplate: "jira://issue/{key}",
		Name:        "Jira Issue (Markdown)",
		Description: "Read a Jira issue with its comments and child issues as Markdown.",
		MIMEType:    "text/markdown",
	}, h.readIssue)
	srv.AddResourceTemplate(&mcp.ResourceTemplate{
		URITemplate: "jira://project/{key}",
		Name:        "Jira Project",
		Description: "Read Jira project metadata as JSON.",
		MIMEType:    "application/json",
	}, h.readProject)
	srv.AddResourceTemplate(&mcp.ResourceTemplate{
		URITemplate: "jira://sprint/{id}",
		Name:        "Jira Sprint Issues",
		Description: "Read issues in an agile sprint as Markdown.",
		MIMEType:    "text/markdown",
	}, h.readSprint)
	srv.AddResourceTemplate(&mcp.ResourceTemplate{
		URITemplate: "jira://templates/{name}",
		Name:        "CUE Jira Template Schema",
		Description: "Read the raw CUElang schema of a template, such as epic, story, task, or comment.",
		MIMEType:    "text/plain",
	}, h.readTemplate)
}

// uriPart returns the URL-decoded part of uri after prefix.
func uriPart(uri, prefix string) (string, error) {
	assert.That(prefix != "", "prefix must not be empty")
	raw := strings.TrimPrefix(uri, prefix)
	out, err := url.PathUnescape(raw)
	if err != nil || strings.TrimSpace(out) == "" || strings.Contains(out, "/") {
		return "", mcp.ResourceNotFoundError(uri)
	}
	assert.That(out != "", "decoded part must not be empty")
	return out, nil
}

// notFound maps a Jira 404 to the MCP resource-not-found error.
func notFound(err error, uri string) error {
	assert.That(err != nil, "error must not be nil")
	var apiErr *jira.APIError
	if errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusNotFound {
		return mcp.ResourceNotFoundError(uri)
	}
	assert.That(uri != "", "URI must not be empty")
	return err
}

// textResource returns a resource result with one text content.
func textResource(uri, mime, text string) *mcp.ReadResourceResult {
	assert.That(uri != "" && mime != "", "URI and MIME type must not be empty")
	out := &mcp.ReadResourceResult{Contents: []*mcp.ResourceContents{{URI: uri, MIMEType: mime, Text: text}}}
	assert.That(len(out.Contents) == 1, "resource must hold one content")
	return out
}

func (h *handlers) readIssue(ctx context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
	assert.That(h != nil && h.svc != nil, "handlers and service must not be nil")
	assert.That(req != nil && req.Params != nil, "request must not be nil")
	key, err := uriPart(req.Params.URI, "jira://issue/")
	if err != nil {
		return nil, err
	}
	view, err := h.svc.IssueView(ctx, key)
	if err != nil {
		return nil, notFound(err, req.Params.URI)
	}
	return textResource(req.Params.URI, "text/markdown", service.IssueMarkdown(view)), nil
}

func (h *handlers) readProject(ctx context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
	assert.That(h != nil && h.client != nil, "handlers and client must not be nil")
	assert.That(req != nil && req.Params != nil, "request must not be nil")
	key, err := uriPart(req.Params.URI, "jira://project/")
	if err != nil {
		return nil, err
	}
	p, err := h.client.GetProject(ctx, key)
	if err != nil {
		return nil, notFound(err, req.Params.URI)
	}
	b, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return nil, err
	}
	return textResource(req.Params.URI, "application/json", string(b)), nil
}

func (h *handlers) readSprint(ctx context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
	assert.That(h != nil && h.client != nil, "handlers and client must not be nil")
	assert.That(req != nil && req.Params != nil, "request must not be nil")
	rawID, err := uriPart(req.Params.URI, "jira://sprint/")
	if err != nil {
		return nil, err
	}
	id, err := strconv.Atoi(rawID)
	if err != nil || id <= 0 {
		return nil, mcp.ResourceNotFoundError(req.Params.URI)
	}
	res, err := h.client.ListSprintIssues(ctx, id, 0, 50)
	if err != nil {
		return nil, notFound(err, req.Params.URI)
	}
	var b strings.Builder
	fmt.Fprintf(&b, "# Sprint %d\n\n", id)
	for _, iss := range res.Issues {
		fmt.Fprintf(&b, "- **%s** [%s] %s\n", iss.Key, iss.Fields.Status.Name, iss.Fields.Summary)
	}
	return textResource(req.Params.URI, "text/markdown", b.String()), nil
}

func (h *handlers) readTemplate(_ context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
	assert.That(h != nil && h.eng != nil, "handlers and engine must not be nil")
	assert.That(req != nil && req.Params != nil, "request must not be nil")
	name, err := uriPart(req.Params.URI, "jira://templates/")
	if err != nil {
		return nil, err
	}
	src, err := h.eng.Source(name)
	if err != nil {
		return nil, mcp.ResourceNotFoundError(req.Params.URI)
	}
	return textResource(req.Params.URI, "text/plain", src), nil
}

// authorLoop is the content loop at the end of each draft prompt.
const authorLoop = "Then follow the author_jira_content loop: call jira_check_content with the template and data, " +
	"rewrite each flagged sentence, check again until the decision is clean, and call jira_create_from_template."

// promptSpecs returns the name, the description, and the text of each prompt.
func promptSpecs() [][3]string {
	assert.That(authorLoop != "", "author loop text must not be empty")
	out := [][3]string{
		{"author_jira_content", "Write Jira content that passes the whac and lexiscope checks on the first write.",
			"1. Call jira_get_template_schema for the template (epic, story, task, or comment) and read the fields and the example. " +
				"2. Draft the data. Write in ASD-STE100 style: one idea in each sentence, at most 20 words in a step and 25 in a sentence, " +
				"active voice, approved words, and present tense. " +
				"3. Never put secrets, tokens, passwords, or keys in the content. Refer to the vault path, such as vault:kv/team/service, instead. " +
				"4. Call jira_check_content with the template and data. " +
				"5. When the decision is not clean, rewrite only the flagged sentences (see the SARIF results and line numbers) and go to step 4. " +
				"6. When the decision is clean, call jira_create_from_template (or jira_update_issue for an edit). " +
				"A field error returns {\"errors\": [...]}; fix those fields and call again."},
		{"draft_epic", "Draft a Jira Epic with the epic CUE schema.",
			"Call jira_get_template_schema with name epic. Gather the business goal, the scope, the milestones, and the acceptance criteria. " +
				"Call jira_render_template with name epic to see the result. " + authorLoop},
		{"draft_user_story", "Draft a Jira User Story with the story CUE schema.",
			"Call jira_get_template_schema with name story. Gather the persona, the capability, the benefit, and the acceptance criteria. " +
				"Call jira_render_template with name story to see the result. " + authorLoop},
		{"draft_task", "Draft a Jira Task with the task CUE schema.",
			"Call jira_get_template_schema with name task. Gather the objective, the steps, and the check steps. " +
				"Call jira_render_template with name task to see the result. " + authorLoop},
		{"draft_comment", "Draft a Jira comment with the comment CUE schema.",
			"Call jira_get_template_schema with name comment. Read the issue with jira_get_issue and the jira://issue/{key} resource. " +
				"Draft the comment data, then call jira_create_from_template with name comment and issue_key. " + authorLoop},
		{"sprint_standup_summary", "Summarize active sprint progress, blockers, and completed points.",
			"Call jira_list_boards, jira_list_sprints with state active, and jira_get_sprint_issues, then summarize progress, blockers, and next actions."},
		{"triage_backlog", "Identify unassigned, unestimated, and high-priority backlog tickets.",
			"Call jira_search_issues with view backlog and assignee none. Group the results by priority, missing estimates, and a recommended sprint."},
	}
	assert.That(len(out) == 7, "there must be 7 prompts")
	return out
}

func registerPrompts(srv *mcp.Server) {
	assert.That(srv != nil, "server must not be nil")
	specs := promptSpecs()
	for _, sp := range specs {
		promptDesc, promptText := sp[1], sp[2]
		srv.AddPrompt(&mcp.Prompt{Name: sp[0], Description: promptDesc},
			func(_ context.Context, _ *mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
				return &mcp.GetPromptResult{
					Description: promptDesc,
					Messages:    []*mcp.PromptMessage{{Role: "user", Content: &mcp.TextContent{Text: promptText}}},
				}, nil
			})
	}
	assert.That(len(specs) > 0, "prompts must register")
}
