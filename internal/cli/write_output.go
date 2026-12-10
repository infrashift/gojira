package cli

import (
	"context"
	"strings"

	"github.com/infrashift/gojira/internal/assert"
	"github.com/infrashift/gojira/internal/contentcheck"
	"github.com/infrashift/gojira/internal/service"
	"github.com/infrashift/gojira/internal/templates"
)

// templateOutput is the JSON output of a template write.
type templateOutput struct {
	Key              string              `json:"key,omitempty"`
	URL              string              `json:"url,omitempty"`
	CommentID        string              `json:"comment_id,omitempty"`
	Kind             string              `json:"kind"`
	RenderedMarkdown string              `json:"rendered_markdown"`
	Checks           contentcheck.Report `json:"checks"`
	DryRun           bool                `json:"dry_run,omitempty"`
	Payload          map[string]any      `json:"payload,omitempty"`
}

// runTemplateWrite renders, checks, and applies a template, then prints the result.
func (a *App) runTemplateWrite(ctx context.Context, svc *service.Service, tf templateFlags, ex service.Extras) error {
	assert.That(a != nil && svc != nil, "app and service must not be nil")
	assert.That(ctx != nil, "context must not be nil")
	data, err := a.readSource(tf.data, "data")
	if err != nil {
		return err
	}
	if ex.Points != nil {
		if err := svc.Prepare(ctx); err != nil {
			return err
		}
	}
	req := service.TemplateRequest{
		Name: strings.TrimSpace(tf.name), Data: data, Set: tf.set,
		IssueKey: strings.TrimSpace(tf.issue), Extras: ex, DryRun: tf.dryRun,
	}
	res, err := svc.ApplyTemplate(ctx, req)
	if err != nil {
		return a.writeFailure(err)
	}
	return a.writeTemplateResult(res, req)
}

// writeTemplateResult prints a template write as JSON, SARIF, or text.
func (a *App) writeTemplateResult(res service.TemplateResult, req service.TemplateRequest) error {
	assert.That(a != nil, "app must not be nil")
	assert.That(res.Kind != "", "template result must have a kind")
	out := templateOutput{
		Key: res.Issue.Key, URL: res.URL, Kind: res.Kind, RenderedMarkdown: res.Rendered.Markdown,
		Checks: res.Report, DryRun: res.DryRun,
	}
	if res.Comment != nil {
		out.CommentID, out.Key = res.Comment.ID, req.IssueKey
	}
	if res.DryRun {
		out.Payload = templatePayload(res.Kind, res.Rendered, req)
	}
	switch a.Output {
	case outJSON:
		return a.writeJSON(out)
	case outSARIF:
		return a.writeJSON(res.Report.SARIF)
	}
	if err := a.writeWarnings(res.Report); err != nil {
		return err
	}
	if res.DryRun {
		if err := a.writeLine(res.Rendered.Markdown); err != nil {
			return err
		}
		if err := a.writeLine("Dry run: checks " + decisionText(res.Report) + "; no write. Payload:"); err != nil {
			return err
		}
		return a.writeJSON(out.Payload)
	}
	return a.writeTable([]string{"KEY", "COMMENT", "SUMMARY", "URL"}, [][]string{{out.Key, out.CommentID, res.Rendered.Summary, out.URL}})
}

// templatePayload returns the fields that a template write sends to Jira.
func templatePayload(kind string, r templates.Rendered, req service.TemplateRequest) map[string]any {
	assert.That(kind != "", "kind must not be empty")
	if kind == templates.SchemaComment {
		return map[string]any{"issue_key": req.IssueKey, "body_markdown": r.Markdown}
	}
	parent := r.ParentKey
	if parent == "" {
		parent = r.EpicKey
	}
	if req.Extras.Parent != "" {
		parent = req.Extras.Parent
	}
	points := r.StoryPoints
	if req.Extras.Points != nil {
		points = *req.Extras.Points
	}
	out := map[string]any{
		"project": r.Project, "issue_type": r.IssueType, "summary": r.Summary, "priority": r.Priority,
		"parent": parent, "labels": append(append([]string{}, r.Labels...), req.Extras.Labels...),
		"story_points": points, "assignee": req.Extras.Assignee, "sprint": req.Extras.Sprint,
		"description_markdown": r.Markdown,
	}
	assert.That(len(out) == 10, "issue payload must hold 10 fields")
	return out
}

// writeResult prints a checked write as JSON, SARIF, or a table row.
func (a *App) writeResult(res service.WriteResult, key, summary string) error {
	assert.That(a != nil, "app must not be nil")
	assert.That(len(a.Output) < 64, "output mode must stay short")
	switch a.Output {
	case outJSON:
		return a.writeJSON(res)
	case outSARIF:
		return a.writeJSON(res.Report.SARIF)
	}
	if err := a.writeWarnings(res.Report); err != nil {
		return err
	}
	if res.DryRun {
		if err := a.writeLine(res.Markdown); err != nil {
			return err
		}
		return a.writeLine("Dry run: checks " + decisionText(res.Report) + "; no write.")
	}
	if res.Issue.Key != "" {
		key = res.Issue.Key
	}
	comment := ""
	if res.Comment != nil {
		comment = res.Comment.ID
	}
	return a.writeTable([]string{"KEY", "COMMENT", "SUMMARY", "URL"}, [][]string{{key, comment, summary, res.URL}})
}

// writeWarnings prints findings of a check that did not block on stderr.
func (a *App) writeWarnings(rep contentcheck.Report) error {
	assert.That(a != nil && a.Stderr != nil, "app and stderr must not be nil")
	rows := findingRows(rep)
	if len(rows) == 0 {
		return nil
	}
	assert.That(len(rows) > 0, "rows must not be empty here")
	return a.writeTableTo(a.Stderr, []string{"TOOL", "RULE", "LEVEL", "LINE", "MESSAGE"}, rows)
}
