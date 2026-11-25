package service

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/infrashift/mcp-jira/internal/config"
	"github.com/infrashift/mcp-jira/internal/contentcheck"
	"github.com/infrashift/mcp-jira/internal/templates"
)

func templateService(t *testing.T, chk Checker, mutate func(*config.Resolved)) (*Service, *fakeJira) {
	t.Helper()
	s, fj := newService(t, chk, func(r *config.Resolved) {
		r.DefaultProject = "PRJ"
		if mutate != nil {
			mutate(r)
		}
	})
	eng, err := templates.New("")
	if err != nil {
		t.Fatal(err)
	}
	s.eng = eng
	return s, fj
}

func TestApplyTemplateSetDefaultsAndDryRun(t *testing.T) {
	s, fj := templateService(t, fakeChecker{}, nil)
	req := TemplateRequest{
		Name:   "story",
		Data:   []byte("as_a: developer\ni_want: filters\nso_that: I find work\n"),
		Set:    []string{"summary=Filter issues", "acceptance_criteria+=Filter by sprint", "acceptance_criteria+=Filter by status"},
		Extras: Extras{Parent: "PRJ-1"},
		DryRun: true,
	}
	res, err := s.ApplyTemplate(context.Background(), req)
	if err != nil {
		t.Fatalf("dry run: %v", err)
	}
	if res.Rendered.Project != "PRJ" || res.Rendered.EpicKey != "PRJ-1" || !strings.Contains(res.Rendered.Markdown, "- [ ] Filter by status") {
		t.Fatalf("rendered = %+v", res.Rendered)
	}
	if fj.seen("POST /rest/api/3/issue") {
		t.Fatal("dry run must not write")
	}
	req.DryRun = false
	res, err = s.ApplyTemplate(context.Background(), req)
	if err != nil || res.Issue.Key != "P-9" {
		t.Fatalf("create = %+v, %v", res, err)
	}
}

func TestApplyTemplateErrorsAndComments(t *testing.T) {
	s, _ := templateService(t, fakeChecker{block: true}, func(r *config.Resolved) { r.Templates.Require = []string{"Story"} })
	ctx := context.Background()
	_, err := s.ApplyTemplate(ctx, TemplateRequest{Name: "story", Set: []string{"summary=x"}})
	var te *TemplateError
	if !errors.As(err, &te) || len(te.Errors) == 0 {
		t.Fatalf("err = %v, want TemplateError", err)
	}
	if _, err := s.ApplyTemplate(ctx, TemplateRequest{Name: "story", Set: []string{"nope=x"}}); err == nil {
		t.Fatal("unknown --set field must fail")
	}
	_, err = s.ApplyTemplate(ctx, TemplateRequest{Name: "comment", IssueKey: "PRJ-1", Set: []string{"summary=Status", "details=Token SECRET"}})
	if !contentcheck.IsBlocked(err) {
		t.Fatalf("comment err = %v, want blocked", err)
	}
	if err := s.RequirePlain("story"); err == nil {
		t.Fatal("story must require a template")
	}
	if err := s.RequirePlain("Task"); err != nil {
		t.Fatal(err)
	}
}
