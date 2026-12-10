package mcpserver

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/infrashift/gojira/internal/assert"
	"github.com/infrashift/gojira/internal/contentcheck"
	"github.com/infrashift/gojira/internal/service"
	"github.com/infrashift/gojira/internal/templates"
)

type renderTemplateInput struct {
	Name string         `json:"name" jsonschema:"Template name, such as epic, story, task, or comment"`
	Data map[string]any `json:"data" jsonschema:"Structured fields for the CUE schema"`
}

type templateNameInput struct {
	Name string `json:"name" jsonschema:"Template name, such as epic, story, task, or comment"`
}

type checkContentInput struct {
	Kind     string         `json:"kind,omitempty" jsonschema:"Content kind: issue (default) or comment"`
	Summary  string         `json:"summary,omitempty" jsonschema:"Issue summary to check"`
	Markdown string         `json:"markdown,omitempty" jsonschema:"Markdown body to check"`
	Template string         `json:"template,omitempty" jsonschema:"Template name; the tool renders data and checks the result"`
	Data     map[string]any `json:"data,omitempty" jsonschema:"Template fields when template is set"`
}

type createFromTemplateInput struct {
	Name        string         `json:"name" jsonschema:"Template name, such as epic, story, task, or comment"`
	Data        map[string]any `json:"data" jsonschema:"Structured fields for the CUE schema"`
	IssueKey    string         `json:"issue_key,omitempty" jsonschema:"Target issue key of a comment template"`
	DryRun      bool           `json:"dry_run,omitempty" jsonschema:"Render and check, but do not write to Jira"`
	Assignee    string         `json:"assignee,omitempty" jsonschema:"Assignee: me, none, an account ID, or an email address"`
	Sprint      string         `json:"sprint,omitempty" jsonschema:"Sprint: active, backlog, or a sprint ID"`
	StoryPoints *float64       `json:"story_points,omitempty" jsonschema:"Story point estimate"`
	Labels      []string       `json:"labels,omitempty" jsonschema:"Extra labels"`
	Parent      string         `json:"parent,omitempty" jsonschema:"Parent or epic key"`
}

func registerTemplateReadTools(srv *mcp.Server, h *handlers) {
	assert.That(srv != nil && h != nil, "server and handlers must not be nil")
	assert.That(h.eng != nil, "template engine must not be nil")
	mcp.AddTool(srv, newTool("jira_list_templates",
		"List the CUE ticket and comment templates with their kind and issue type.", readAnn(false)), h.listTemplates)
	mcp.AddTool(srv, newTool("jira_get_template_schema",
		"Get the JSON Schema, the field list, and example data of a template. Read it before you draft content.", readAnn(false)), h.templateSchema)
	mcp.AddTool(srv, newTool("jira_render_template",
		"Check fields against a CUE template and render Markdown, ADF v1, and Wiki Markup, with no write.", readAnn(false)), h.renderTemplate)
	mcp.AddTool(srv, newTool("jira_check_content",
		"Run the enabled content checks (the whac secret scan and the lexiscope ASD-STE100 check) on Markdown or a rendered template, with no write. Returns the merged SARIF log.",
		readAnn(false)), h.checkContent)
}

func (h *handlers) listTemplates(_ context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, any, error) {
	assert.That(h != nil && h.eng != nil, "handlers and engine must not be nil")
	items := h.eng.List()
	assert.That(len(items) > 0, "the built-in templates must be listed")
	return nil, map[string]any{"templates": items}, nil
}

func (h *handlers) templateSchema(_ context.Context, _ *mcp.CallToolRequest, in templateNameInput) (*mcp.CallToolResult, any, error) {
	assert.That(h != nil && h.eng != nil, "handlers and engine must not be nil")
	assert.That(len(in.Name) < 1<<12, "template name must stay bounded")
	sch, err := h.eng.Schema(in.Name)
	if err != nil {
		return nil, nil, err
	}
	out := map[string]any{
		"name": sch.Name, "kind": sch.Kind, "issue_type": sch.IssueType,
		"json_schema": sch.JSONSchema(), "fields": sch.Fields,
	}
	example, err := h.eng.Example(in.Name)
	if err != nil {
		return nil, nil, err
	}
	out["example"] = json.RawMessage(example)
	return nil, out, nil
}

// marshalData encodes tool data as JSON, or returns nil for no data.
func marshalData(data map[string]any) ([]byte, error) {
	assert.That(len(data) < 1<<12, "data map must stay bounded")
	if len(data) == 0 {
		return nil, nil
	}
	out, err := json.Marshal(data)
	assert.That(err != nil || len(out) > 1, "encoded data must hold an object")
	return out, err
}

func (h *handlers) renderTemplate(_ context.Context, _ *mcp.CallToolRequest, in renderTemplateInput) (*mcp.CallToolResult, any, error) {
	assert.That(h != nil && h.svc != nil, "handlers and service must not be nil")
	assert.That(h.eng != nil, "template engine must not be nil")
	raw, err := marshalData(in.Data)
	if err != nil {
		return nil, nil, err
	}
	_, rendered, err := h.svc.RenderTemplate(service.TemplateRequest{Name: in.Name, Data: raw})
	if err != nil {
		return writeOutcome(err, nil)
	}
	return nil, rendered, nil
}

func (h *handlers) checkContent(ctx context.Context, _ *mcp.CallToolRequest, in checkContentInput) (*mcp.CallToolResult, any, error) {
	assert.That(h != nil && h.svc != nil, "handlers and service must not be nil")
	assert.That(ctx != nil, "context must not be nil")
	rep, err := h.runCheck(ctx, in)
	if err != nil && !contentcheck.IsBlocked(err) {
		return writeOutcome(err, nil)
	}
	if be := blockedReport(err); be != nil {
		rep = *be
	}
	text := fmt.Sprintf("decision: %s; %d secret finding(s), %d style finding(s), %d tool error(s), %d warning(s).",
		rep.Decision, len(rep.Secrets), len(rep.Style), len(rep.Errors), len(rep.Warnings))
	switch {
	case len(rep.Errors) > 0:
		text += " " + toolFailureAdvice
	case rep.Blocked || err != nil:
		text += " A write with this content would be blocked. Rewrite the flagged lines and check again."
	case rep.Decision == contentcheck.DecisionUnchecked:
		text += " No content check integration is enabled, so no tool checked the content."
	}
	res := &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: text}}}
	return res, rep, nil
}

// blockedReport returns the report of a blocked error, or nil.
func blockedReport(err error) *contentcheck.Report {
	assert.That(err == nil || err.Error() != "", "error must have text")
	var be *contentcheck.BlockedError
	if !errors.As(err, &be) {
		return nil
	}
	assert.That(be != nil, "blocked error must not be nil")
	return &be.Report
}

// runCheck checks a rendered template or plain Markdown.
func (h *handlers) runCheck(ctx context.Context, in checkContentInput) (contentcheck.Report, error) {
	assert.That(h != nil && h.svc != nil, "handlers and service must not be nil")
	assert.That(ctx != nil, "context must not be nil")
	if name := strings.TrimSpace(in.Template); name != "" {
		raw, err := marshalData(in.Data)
		if err != nil {
			return contentcheck.Report{}, err
		}
		res, err := h.svc.CheckTemplate(ctx, service.TemplateRequest{Name: name, Data: raw})
		return res.Report, err
	}
	kind := strings.ToLower(strings.TrimSpace(in.Kind))
	if kind == "" {
		kind = contentcheck.KindIssue
	}
	if kind != contentcheck.KindIssue && kind != contentcheck.KindComment {
		return contentcheck.Report{}, fmt.Errorf("%w: kind must be issue or comment", errBadInput)
	}
	if strings.TrimSpace(in.Markdown) == "" && strings.TrimSpace(in.Summary) == "" {
		return contentcheck.Report{}, fmt.Errorf("%w: give markdown, summary, or template", errBadInput)
	}
	return h.svc.Check(ctx, service.CheckInput{Kind: kind, Target: "jira:draft/" + kind, Summary: in.Summary, Markdown: in.Markdown})
}

func (h *handlers) createFromTemplate(ctx context.Context, _ *mcp.CallToolRequest, in createFromTemplateInput) (*mcp.CallToolResult, any, error) {
	assert.That(h != nil && h.svc != nil, "handlers and service must not be nil")
	assert.That(ctx != nil, "context must not be nil")
	raw, err := marshalData(in.Data)
	if err != nil {
		return nil, nil, err
	}
	ex := service.Extras{Assignee: in.Assignee, Sprint: in.Sprint, Points: in.StoryPoints, Labels: in.Labels, Parent: in.Parent}
	_, hasPoints := in.Data["story_points"]
	if err := h.prepare(ctx, (in.StoryPoints != nil || hasPoints) && !in.DryRun); err != nil {
		return nil, nil, err
	}
	res, err := h.svc.ApplyTemplate(ctx, service.TemplateRequest{
		Name: in.Name, Data: raw, IssueKey: in.IssueKey, Extras: ex, DryRun: in.DryRun,
	})
	if err != nil {
		return writeOutcome(err, nil)
	}
	return nil, templateOutput(res, in.IssueKey), nil
}

// templateOutput returns the structured content of a template write.
func templateOutput(res service.TemplateResult, issueKey string) map[string]any {
	assert.That(res.Kind != "", "template result must have a kind")
	out := map[string]any{
		"kind": res.Kind, "url": res.URL, "rendered_markdown": res.Rendered.Markdown,
		"checks": checkSummary(res.Report), "dry_run": res.DryRun,
	}
	if res.Issue.Key != "" {
		out["key"] = res.Issue.Key
	}
	if res.Comment != nil {
		out["key"], out["comment_id"] = issueKey, res.Comment.ID
	}
	if res.Kind == templates.SchemaIssue {
		out["summary"] = res.Rendered.Summary
	}
	assert.That(out["kind"] == res.Kind, "output must keep the kind")
	return out
}
