package templates

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBuiltinsListAndRenderAllFour(t *testing.T) {
	eng, err := New("")
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}
	list := eng.List()
	if len(list) != 4 {
		t.Fatalf("len(List) = %d, want 4", len(list))
	}

	cases := []struct {
		name     string
		input    string
		wantType string
		wantMD   []string
	}{
		{
			name: "epic",
			input: `
project: ENG
summary: Migrate auth to OIDC
business_goal: Unify sign-in across services.
problem_statement: Legacy tokens expire without refresh.
in_scope:
  - Token exchange service
  - CLI sign-in
milestones:
  - name: Beta
    target_date: "2026-12-15"
    criteria: Staging traffic passes.
acceptance_criteria:
  - Zero downtime cutover
`,
			wantType: "Epic",
			wantMD:   []string{"## Business Goal", "## Milestones", "| Beta | 2026-12-15 |", "- [ ] Zero downtime cutover"},
		},
		{
			name: "story",
			input: `{
				"project": "ENG",
				"summary": "Show sprint progress bar",
				"as_a": "team lead",
				"i_want": "a sprint progress summary in the TUI",
				"so_that": "I can spot blocked tickets early",
				"acceptance_criteria": ["Shows done vs total points"],
				"story_points": 3,
				"priority": "High"
			}`,
			wantType: "Story",
			wantMD:   []string{"## User Story", "**As a** team lead", "- [ ] Shows done vs total points"},
		},
		{
			name: "task",
			input: `
project: ENG
summary: Add 429 retry tests
objective: Verify bounded Retry-After backoff in internal/jira.
implementation_steps:
  - Add mock 429 HTTP handler
verification_steps:
  - Run go test -race ./internal/jira/...
`,
			wantType: "Task",
			wantMD:   []string{"## Objective", "## Steps", "## Verification"},
		},
		{
			name: "comment",
			input: `
kind: blocker
summary: Waiting on staging credentials
details: API token needs project admin scope.
action_items:
  - owner: Ops
    item: Issue scoped token
    done: false
references:
  - ENG-101
`,
			wantType: "",
			wantMD:   []string{"> [!WARNING]", "**Blocker:** Waiting on staging credentials", "- [ ] **Ops:** Issue scoped token"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := eng.Render(tc.name, []byte(tc.input))
			if err != nil {
				t.Fatalf("Render(%s) failed: %v", tc.name, err)
			}
			if got.IssueType != tc.wantType {
				t.Fatalf("IssueType = %q, want %q", got.IssueType, tc.wantType)
			}
			if got.ADF.Type != "doc" || got.ADF.Version != 1 {
				t.Fatalf("invalid ADF envelope: %+v", got.ADF)
			}
			if strings.TrimSpace(got.Wiki) == "" {
				t.Fatal("Wiki output is empty")
			}
			for _, sub := range tc.wantMD {
				if !strings.Contains(got.Markdown, sub) {
					t.Fatalf("Markdown missing %q:\n%s", sub, got.Markdown)
				}
			}
		})
	}
}

func TestVerifyRejectsBadInputs(t *testing.T) {
	eng, err := New("")
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}
	if err := eng.Verify("story", []byte(`{"project":"ENG","summary":"No AC"}`)); err == nil {
		t.Fatal("expected error for missing acceptance_criteria")
	}
	if err := eng.Verify("epic", []byte(`{"project":"bad_key","summary":"X"}`)); err == nil {
		t.Fatal("expected error for invalid project key")
	}
	if err := eng.Verify("comment", []byte(`{"kind":"invalid","summary":"X","details":"Y"}`)); err == nil {
		t.Fatal("expected error for invalid comment kind")
	}
	if err := eng.Verify("nope", []byte(`{}`)); err == nil {
		t.Fatal("expected error for unknown template")
	}
}

func TestUserTemplateOverride(t *testing.T) {
	dir := t.TempDir()
	custom := `package schemas
#Template: {
	issue_type: "Bug"
	project:    string
	summary:    string
	repro:      string
	markdown:   "## Repro\n\n\(repro)"
}
`
	if err := os.WriteFile(filepath.Join(dir, "bug.cue"), []byte(custom), 0o600); err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}
	eng, err := New(dir)
	if err != nil {
		t.Fatalf("New(userDir) failed: %v", err)
	}
	got, err := eng.Render("bug", []byte(`{"project":"ENG","summary":"Crash","repro":"Click save"}`))
	if err != nil {
		t.Fatalf("Render(bug) failed: %v", err)
	}
	if got.IssueType != "Bug" || !strings.Contains(got.Markdown, "Click save") {
		t.Fatalf("unexpected custom template output: %+v", got)
	}
}

func TestBuiltinSchemasMatchDisk(t *testing.T) {
	eng, err := New("")
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}
	names := []string{"epic", "story", "task", "comment"}
	for _, name := range names {
		disk, err := os.ReadFile(filepath.Join("schemas", name+".cue"))
		if err != nil {
			t.Fatalf("ReadFile(%s.cue) failed: %v", name, err)
		}
		src, err := eng.Source(name)
		if err != nil {
			t.Fatalf("Source(%s) failed: %v", name, err)
		}
		if src != string(disk) {
			t.Fatalf("built-in schema %s differs from schemas/%s.cue", name, name)
		}
	}
}
