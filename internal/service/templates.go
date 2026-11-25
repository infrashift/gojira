package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/infrashift/mcp-jira/internal/assert"
	"github.com/infrashift/mcp-jira/internal/contentcheck"
	"github.com/infrashift/mcp-jira/internal/jira"
	"github.com/infrashift/mcp-jira/internal/templates"
)

const (
	errNoTemplates  Error = "service: no template engine"
	maxSetPairs           = 128
	maxTemplateData       = 1 << 20
)

// TemplateRequest asks for one template write.
type TemplateRequest struct {
	Name string `json:"name"`
	// Data is JSON or YAML. It may be empty when Set gives every field.
	Data []byte `json:"-"`
	// Set holds "field=value" and "list+=item" pairs that override Data.
	Set []string `json:"set,omitempty"`
	// IssueKey is the target issue of a comment template.
	IssueKey string `json:"issue_key,omitempty"`
	Extras   Extras `json:"extras"`
	DryRun   bool   `json:"dry_run,omitempty"`
}

// TemplateError holds the errors of each template field.
type TemplateError struct {
	Template string                 `json:"template"`
	Errors   []templates.FieldError `json:"errors"`
	Err      error                  `json:"-"`
}

// Error returns the text of the field errors.
func (e *TemplateError) Error() string {
	assert.That(e != nil, "template error must not be nil")
	parts := make([]string, 0, len(e.Errors))
	for _, fe := range e.Errors {
		parts = append(parts, strings.TrimSpace(fe.Field+": "+fe.Message))
	}
	assert.That(len(parts) == len(e.Errors), "every field error needs text")
	if len(parts) == 0 && e.Err != nil {
		return "template " + e.Template + ": " + e.Err.Error()
	}
	return "template " + e.Template + ": " + strings.Join(parts, "; ")
}

// Unwrap returns the CUE error.
func (e *TemplateError) Unwrap() error {
	assert.That(e != nil, "template error must not be nil")
	assert.That(e.Template != "" || e.Err != nil, "template error must hold data")
	return e.Err
}

// TemplateResult is a WriteResult plus the rendered template.
type TemplateResult struct {
	WriteResult
	Kind     string             `json:"kind"`
	Rendered templates.Rendered `json:"rendered"`
}

// RenderTemplate merges data, Set pairs, and context defaults, then renders.
func (s *Service) RenderTemplate(req TemplateRequest) (templates.Schema, templates.Rendered, error) {
	assert.That(s != nil, "service must not be nil")
	if s.eng == nil {
		return templates.Schema{}, templates.Rendered{}, errNoTemplates
	}
	sch, err := s.eng.Schema(req.Name)
	if err != nil {
		return sch, templates.Rendered{}, err
	}
	data, err := s.templateData(sch, req)
	if err != nil {
		return sch, templates.Rendered{}, err
	}
	r, err := s.eng.Render(req.Name, data)
	if err != nil {
		return sch, r, &TemplateError{Template: sch.Name, Errors: templates.FieldErrors(err), Err: err}
	}
	assert.That(r.Markdown != "" || r.Summary != "", "a rendered template must hold text")
	return sch, r, nil
}

// templateData decodes JSON or YAML data, applies Set pairs and defaults,
// and returns JSON. CUE text passes through when there is nothing to merge.
func (s *Service) templateData(sch templates.Schema, req TemplateRequest) ([]byte, error) {
	assert.That(s != nil, "service must not be nil")
	if len(req.Data) > maxTemplateData || len(req.Set) > maxSetPairs {
		return nil, fmt.Errorf("%w: template data is larger than %d bytes or %d set pairs", errBadInput, maxTemplateData, maxSetPairs)
	}
	m := map[string]any{}
	if len(bytes.TrimSpace(req.Data)) > 0 {
		if err := yaml.Unmarshal(req.Data, &m); err != nil {
			if len(req.Set) == 0 && req.Extras.Parent == "" {
				return req.Data, nil
			}
			return nil, fmt.Errorf("%w: --set needs JSON or YAML data: %w", errBadInput, err)
		}
	}
	for _, pair := range req.Set {
		if err := applySet(m, sch, pair); err != nil {
			return nil, err
		}
	}
	s.applyDefaults(m, sch, req.Extras)
	out, err := json.Marshal(m)
	assert.That(err != nil || len(out) > 1, "encoded data must hold an object")
	return out, err
}

func fieldByName(sch templates.Schema, name string) (templates.FieldSpec, bool) {
	assert.That(len(sch.Fields) < 1<<12, "field list must stay bounded")
	for _, f := range sch.Fields {
		if f.Name == name {
			return f, true
		}
	}
	assert.That(len(name) < 1<<10, "field name must stay short")
	return templates.FieldSpec{}, false
}

// applySet applies one "field=value" or "list+=item" pair.
func applySet(m map[string]any, sch templates.Schema, pair string) error {
	assert.That(m != nil, "data map must not be nil")
	key, val, ok := strings.Cut(pair, "=")
	appendItem := strings.HasSuffix(key, "+")
	key = strings.TrimSpace(strings.TrimSuffix(key, "+"))
	f, known := fieldByName(sch, key)
	if !ok || !known {
		return fmt.Errorf("%w: --set %q must name a field of template %s", errBadInput, pair, sch.Name)
	}
	v, err := setValue(f, val)
	if err != nil {
		return err
	}
	if f.Kind != templates.FieldList && f.Kind != templates.FieldItems {
		m[key] = v
		return nil
	}
	if !appendItem {
		m[key] = []any{v}
		return nil
	}
	list, _ := m[key].([]any)
	m[key] = append(list, v)
	assert.That(m[key] != nil, "list must be set")
	return nil
}

func setValue(f templates.FieldSpec, val string) (any, error) {
	assert.That(f.Name != "", "field name must not be empty")
	switch f.Kind {
	case templates.FieldNumber:
		n, err := strconv.ParseFloat(strings.TrimSpace(val), 64)
		if err != nil {
			return nil, fmt.Errorf("%w: %s needs a number", errBadInput, f.Name)
		}
		return n, nil
	case templates.FieldBool:
		b, err := strconv.ParseBool(strings.TrimSpace(val))
		if err != nil {
			return nil, fmt.Errorf("%w: %s needs true or false", errBadInput, f.Name)
		}
		return b, nil
	case templates.FieldItems:
		var obj map[string]any
		if err := json.Unmarshal([]byte(val), &obj); err != nil {
			return nil, fmt.Errorf("%w: %s items need a JSON object", errBadInput, f.Name)
		}
		return obj, nil
	default:
		assert.That(f.Kind != templates.FieldNumber, "numbers have their own case")
		return val, nil
	}
}

// applyDefaults fills project and parent fields that the data leaves empty.
func (s *Service) applyDefaults(m map[string]any, sch templates.Schema, ex Extras) {
	assert.That(s != nil && m != nil, "service and data must not be nil")
	if _, ok := fieldByName(sch, "project"); ok && isBlank(m["project"]) && s.Project() != "" {
		m["project"] = s.Project()
	}
	parent := strings.TrimSpace(ex.Parent)
	if parent == "" {
		return
	}
	for _, name := range []string{"parent_key", "epic_key"} {
		if _, ok := fieldByName(sch, name); ok && isBlank(m[name]) {
			m[name] = parent
			return
		}
	}
	assert.That(parent != "", "parent must stay set")
}

func isBlank(v any) bool {
	assert.That(maxTemplateData > 0, "data limit must stay positive")
	if v == nil {
		return true
	}
	str, ok := v.(string)
	assert.That(!ok || len(str) < 1<<20, "string must stay bounded")
	return ok && strings.TrimSpace(str) == ""
}

// ApplyTemplate renders a template, checks it, and creates an issue or a comment.
func (s *Service) ApplyTemplate(ctx context.Context, req TemplateRequest) (TemplateResult, error) {
	assert.That(s != nil && ctx != nil, "service and context must not be nil")
	sch, r, err := s.RenderTemplate(req)
	res := TemplateResult{Kind: sch.Kind, Rendered: r}
	if err != nil {
		return res, err
	}
	if sch.Kind == templates.SchemaComment {
		wr, err := s.AddComment(ctx, req.IssueKey, r.Markdown, req.DryRun)
		res.WriteResult = wr
		return res, err
	}
	in := jira.CreateIssueInput{
		ProjectKey: r.Project, IssueType: r.IssueType, Summary: r.Summary, DescriptionMarkdown: r.Markdown,
		Priority: r.Priority, ParentKey: firstNonBlank(r.ParentKey, r.EpicKey), Labels: r.Labels, StoryPoints: r.StoryPoints,
	}
	wr, err := s.CreateIssue(ctx, in, req.Extras, req.DryRun)
	res.WriteResult = wr
	assert.That(sch.Kind == templates.SchemaIssue, "non-comment templates must create issues")
	return res, err
}

func firstNonBlank(vals ...string) string {
	assert.That(len(vals) > 0, "values must not be empty")
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	assert.That(len(vals) < 1<<10, "value list must stay bounded")
	return ""
}

// RequirePlain returns an error when config requires a template for kind.
// Kind is an issue type name such as "Story", or "comment".
func (s *Service) RequirePlain(kind string) error {
	assert.That(s != nil, "service must not be nil")
	for _, k := range s.cfg.Templates.Require {
		if strings.EqualFold(strings.TrimSpace(k), strings.TrimSpace(kind)) {
			return fmt.Errorf("%w: config requires a template for %s; use a template write or --no-template", errBadInput, kind)
		}
	}
	assert.That(len(s.cfg.Templates.Require) < 1<<10, "require list must stay bounded")
	return nil
}

// CheckTemplate renders a template and runs the content checks without a write.
func (s *Service) CheckTemplate(ctx context.Context, req TemplateRequest) (TemplateResult, error) {
	assert.That(s != nil && ctx != nil, "service and context must not be nil")
	assert.That(s.eng != nil || s.client != nil, "service must hold a client")
	sch, r, err := s.RenderTemplate(req)
	res := TemplateResult{Kind: sch.Kind, Rendered: r}
	if err != nil {
		return res, err
	}
	kind := contentcheck.KindIssue
	if sch.Kind == templates.SchemaComment {
		kind = contentcheck.KindComment
	}
	rep, err := s.Check(ctx, CheckInput{Kind: kind, Target: "jira:draft/" + kind, Summary: r.Summary, Markdown: r.Markdown})
	res.Report, res.DryRun, res.Markdown = rep, true, r.Markdown
	return res, err
}
