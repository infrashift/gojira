package templates

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
)

func newEngine(t *testing.T, files map[string]string) *Engine {
	t.Helper()
	dir := ""
	if len(files) > 0 {
		dir = t.TempDir()
		for name, src := range files {
			if err := os.WriteFile(filepath.Join(dir, name), []byte(src), 0o600); err != nil {
				t.Fatalf("WriteFile(%s) failed: %v", name, err)
			}
		}
	}
	eng, err := New(dir)
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}
	return eng
}

func fieldNames(fields []FieldSpec) []string {
	out := make([]string, 0, len(fields))
	for _, f := range fields {
		out = append(out, f.Name)
	}
	return out
}

func findField(t *testing.T, fields []FieldSpec, name string) FieldSpec {
	t.Helper()
	for _, f := range fields {
		if f.Name == name {
			return f
		}
	}
	t.Fatalf("field %q not found in %v", name, fieldNames(fields))
	return FieldSpec{}
}

type wantField struct {
	name     string
	label    string
	kind     FieldKind
	required bool
	def      any
	options  []string
	minItems int
}

func checkField(t *testing.T, got FieldSpec, want wantField) {
	t.Helper()
	if got.Label != want.label || got.Kind != want.kind || got.Required != want.required {
		t.Errorf("%s = {label %q kind %q required %v}, want {%q %q %v}",
			want.name, got.Label, got.Kind, got.Required, want.label, want.kind, want.required)
	}
	if !reflect.DeepEqual(got.Default, want.def) {
		t.Errorf("%s default = %#v, want %#v", want.name, got.Default, want.def)
	}
	if !reflect.DeepEqual(got.Options, want.options) {
		t.Errorf("%s options = %v, want %v", want.name, got.Options, want.options)
	}
	if got.MinItems != want.minItems {
		t.Errorf("%s min items = %d, want %d", want.name, got.MinItems, want.minItems)
	}
}

var priorities = []string{"Highest", "High", "Medium", "Low", "Lowest"}

func TestSchemaBuiltins(t *testing.T) {
	eng := newEngine(t, nil)
	cases := []struct {
		name      string
		kind      string
		issueType string
		fields    []string
		checks    []wantField
	}{
		{
			name: "epic", kind: SchemaIssue, issueType: "Epic",
			fields: []string{"project", "summary", "business_goal", "problem_statement", "in_scope", "out_of_scope",
				"milestones", "acceptance_criteria", "dependencies", "labels", "priority", "markdown_notes"},
			checks: []wantField{
				{name: "project", label: "Project", kind: FieldLine, required: true},
				{name: "business_goal", label: "Business goal", kind: FieldArea, required: true},
				{name: "in_scope", label: "In scope", kind: FieldList, required: true, minItems: 1},
				{name: "out_of_scope", label: "Out of scope", kind: FieldList, def: []any{}},
				{name: "milestones", label: "Milestones", kind: FieldItems, def: []any{}},
				{name: "acceptance_criteria", label: "Acceptance criteria", kind: FieldList, required: true, minItems: 1},
				{name: "priority", label: "Priority", kind: FieldEnum, def: "Medium", options: priorities},
				{name: "markdown_notes", label: "Notes", kind: FieldArea, def: ""},
			},
		},
		{
			name: "story", kind: SchemaIssue, issueType: "Story",
			fields: []string{"project", "summary", "as_a", "i_want", "so_that", "context", "acceptance_criteria",
				"technical_notes", "epic_key", "story_points", "labels", "priority"},
			checks: []wantField{
				{name: "summary", label: "Summary", kind: FieldLine, required: true},
				{name: "as_a", label: "As a", kind: FieldLine, required: true},
				{name: "i_want", label: "I want", kind: FieldArea, required: true},
				{name: "epic_key", label: "Epic key", kind: FieldLine, def: ""},
				{name: "story_points", label: "Story points", kind: FieldNumber, def: float64(0)},
				{name: "labels", label: "Labels", kind: FieldList, def: []any{}},
				{name: "priority", label: "Priority", kind: FieldEnum, def: "Medium", options: priorities},
			},
		},
		{
			name: "task", kind: SchemaIssue, issueType: "Task",
			fields: []string{"project", "summary", "objective", "implementation_steps", "verification_steps",
				"parent_key", "dependencies", "labels", "priority", "markdown_notes"},
			checks: []wantField{
				{name: "objective", label: "Objective", kind: FieldArea, required: true},
				{name: "implementation_steps", label: "Implementation steps", kind: FieldList, required: true, minItems: 1},
				{name: "verification_steps", label: "Verification steps", kind: FieldList, required: true, minItems: 1},
				{name: "parent_key", label: "Parent key", kind: FieldLine, def: ""},
			},
		},
		{
			name: "comment", kind: SchemaComment, issueType: "",
			fields: []string{"kind", "summary", "details", "action_items", "references"},
			checks: []wantField{
				{name: "kind", label: "Kind", kind: FieldEnum, def: "general",
					options: []string{"status-update", "review-feedback", "blocker", "resolution", "general"}},
				{name: "summary", label: "Summary", kind: FieldLine, required: true},
				{name: "details", label: "Details", kind: FieldArea, required: true},
				{name: "action_items", label: "Action items", kind: FieldItems, def: []any{}},
				{name: "references", label: "References", kind: FieldList, def: []any{}},
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s, err := eng.Schema(tc.name)
			if err != nil {
				t.Fatalf("Schema(%s) failed: %v", tc.name, err)
			}
			if s.Kind != tc.kind || s.IssueType != tc.issueType || s.Source != SourceBuiltin {
				t.Fatalf("schema = {%q %q %q}, want {%q %q built-in}", s.Kind, s.IssueType, s.Source, tc.kind, tc.issueType)
			}
			if got := fieldNames(s.Fields); !reflect.DeepEqual(got, tc.fields) {
				t.Fatalf("fields = %v, want %v", got, tc.fields)
			}
			for _, f := range s.Fields {
				if f.Help == "" {
					t.Errorf("field %s has no help text from @form", f.Name)
				}
			}
			for _, want := range tc.checks {
				checkField(t, findField(t, s.Fields, want.name), want)
			}
		})
	}
}

func TestSchemaBuiltinItems(t *testing.T) {
	eng := newEngine(t, nil)
	epic, err := eng.Schema("epic")
	if err != nil {
		t.Fatalf("Schema(epic) failed: %v", err)
	}
	ms := findField(t, epic.Fields, "milestones").Item
	if got := fieldNames(ms); !reflect.DeepEqual(got, []string{"name", "target_date", "criteria"}) {
		t.Fatalf("milestone fields = %v", got)
	}
	checkField(t, ms[1], wantField{name: "target_date", label: "Target date", kind: FieldLine})
	checkField(t, ms[2], wantField{name: "criteria", label: "Exit criteria", kind: FieldArea, required: true})

	comment, err := eng.Schema("comment")
	if err != nil {
		t.Fatalf("Schema(comment) failed: %v", err)
	}
	items := findField(t, comment.Fields, "action_items").Item
	checkField(t, items[0], wantField{name: "owner", label: "Owner", kind: FieldLine})
	checkField(t, items[1], wantField{name: "item", label: "Item", kind: FieldLine, required: true})
	checkField(t, items[2], wantField{name: "done", label: "Done", kind: FieldBool, def: false})
}

const userBugTemplate = `package schemas

import "strings"

#Severity: "critical" | "major" | "minor"

#Step: {
	action:    string & strings.MinRunes(1) @form(label="Action", help="What to do.")
	expected?: string
	order:     int | *1
}

#Template: {
	issue_type:  "Bug"
	project:     string & =~"^[A-Z][A-Z0-9_]{1,15}$"
	title:       string & strings.MaxRunes(80)
	description: string @form(widget=line, label="Short description")
	notes:       string & strings.MaxRunes(255) @form(widget=area)
	severity:    #Severity | *"major" @form(label="Severity", help="How bad the bug is.")
	steps:       [#Step, #Step, ...#Step] @form(label="Repro steps")
	tags:        [...string]
	flaky?:      bool
	count:       int & >=1
	markdown:    "## Bug\n\n\(description)"
	_hidden:     "x"
}
`

func TestSchemaUserTemplate(t *testing.T) {
	eng := newEngine(t, map[string]string{"bug.cue": userBugTemplate})
	s, err := eng.Schema("bug")
	if err != nil {
		t.Fatalf("Schema(bug) failed: %v", err)
	}
	if s.Kind != SchemaIssue || s.IssueType != "Bug" || s.Definition != "#Template" {
		t.Fatalf("schema header = %+v", s)
	}
	want := []string{"project", "title", "description", "notes", "severity", "steps", "tags", "flaky", "count"}
	if got := fieldNames(s.Fields); !reflect.DeepEqual(got, want) {
		t.Fatalf("fields = %v, want %v", got, want)
	}
	checks := []wantField{
		{name: "project", label: "Project", kind: FieldArea, required: true},
		{name: "title", label: "Title", kind: FieldLine, required: true},
		{name: "description", label: "Short description", kind: FieldLine, required: true},
		{name: "notes", label: "Notes", kind: FieldArea, required: true},
		{name: "severity", label: "Severity", kind: FieldEnum, def: "major", options: []string{"critical", "major", "minor"}},
		{name: "steps", label: "Repro steps", kind: FieldItems, required: true, minItems: 2},
		{name: "tags", label: "Tags", kind: FieldList, def: []any{}},
		{name: "flaky", label: "Flaky", kind: FieldBool},
		{name: "count", label: "Count", kind: FieldNumber, required: true},
	}
	for _, w := range checks {
		checkField(t, findField(t, s.Fields, w.name), w)
	}
	steps := findField(t, s.Fields, "steps").Item
	checkField(t, steps[0], wantField{name: "action", label: "Action", kind: FieldArea, required: true})
	checkField(t, steps[1], wantField{name: "expected", label: "Expected", kind: FieldArea})
	checkField(t, steps[2], wantField{name: "order", label: "Order", kind: FieldNumber, def: float64(1)})
	if steps[0].Help != "What to do." {
		t.Fatalf("action help = %q", steps[0].Help)
	}

	ex, err := eng.Example("bug")
	if err != nil {
		t.Fatalf("Example(bug) failed: %v", err)
	}
	if !strings.Contains(string(ex), `"<action>"`) {
		t.Fatalf("example misses item placeholders:\n%s", ex)
	}
}

func TestSchemaInvalidTemplates(t *testing.T) {
	files := map[string]string{
		"noissue.cue":  "#Template: {\n\tsummary: string\n\tmarkdown: \"x\"\n}\n",
		"opentype.cue": "#Template: {\n\tissue_type: string\n\tmarkdown: \"x\"\n}\n",
		"widget.cue":   "#Template: {\n\tissue_type: \"Bug\"\n\tn: int @form(widget=area)\n\tmarkdown: \"x\"\n}\n",
		"badkey.cue":   "#Template: {\n\tissue_type: \"Bug\"\n\ts: string @form(color=red)\n\tmarkdown: \"x\"\n}\n",
		"nested.cue": "#Template: {\n\tissue_type: \"Bug\"\n\tl: [...{inner: [...{x: string}]}]\n" +
			"\tmarkdown: \"x\"\n}\n",
	}
	eng := newEngine(t, files)
	for file := range files {
		name := strings.TrimSuffix(file, ".cue")
		t.Run(name, func(t *testing.T) {
			_, err := eng.Schema(name)
			if !errors.Is(err, errBadTemplate) {
				t.Fatalf("Schema(%s) error = %v, want errBadTemplate", name, err)
			}
		})
	}
	for _, info := range eng.List() {
		_, invalid := files[info.Name+".cue"]
		if invalid && (info.Kind != "" || info.IssueType != "") {
			t.Errorf("List() info for %s = %+v, want empty kind", info.Name, info)
		}
		if !invalid && info.Kind == "" {
			t.Errorf("List() info for %s has no kind", info.Name)
		}
	}
	if _, err := eng.Schema("missing"); !errors.Is(err, errUnknownTemplate) {
		t.Fatalf("Schema(missing) error = %v", err)
	}
}

func TestListKinds(t *testing.T) {
	eng := newEngine(t, nil)
	want := map[string][2]string{
		"comment": {SchemaComment, ""},
		"epic":    {SchemaIssue, "Epic"},
		"story":   {SchemaIssue, "Story"},
		"task":    {SchemaIssue, "Task"},
	}
	for _, info := range eng.List() {
		if got := [2]string{info.Kind, info.IssueType}; got != want[info.Name] {
			t.Errorf("List() %s = %v, want %v", info.Name, got, want[info.Name])
		}
	}
}

func TestJSONSchema(t *testing.T) {
	eng := newEngine(t, nil)
	s, err := eng.Schema("story")
	if err != nil {
		t.Fatalf("Schema(story) failed: %v", err)
	}
	js := s.JSONSchema()
	if js["$schema"] != "https://json-schema.org/draft/2020-12/schema" || js["type"] != "object" ||
		js["additionalProperties"] != false || js["title"] != "story" {
		t.Fatalf("bad JSON Schema header: %v", js)
	}
	wantReq := []string{"project", "summary", "as_a", "i_want", "so_that", "acceptance_criteria"}
	if !reflect.DeepEqual(js["required"], wantReq) {
		t.Fatalf("required = %v, want %v", js["required"], wantReq)
	}
	props := js["properties"].(map[string]any)
	prio := props["priority"].(map[string]any)
	if prio["type"] != "string" || prio["default"] != "Medium" || !reflect.DeepEqual(prio["enum"], priorities) {
		t.Fatalf("priority property = %v", prio)
	}
	ac := props["acceptance_criteria"].(map[string]any)
	if ac["type"] != "array" || ac["minItems"] != 1 || ac["title"] != "Acceptance criteria" || ac["description"] == nil {
		t.Fatalf("acceptance_criteria property = %v", ac)
	}
	if sp := props["story_points"].(map[string]any); sp["type"] != "number" {
		t.Fatalf("story_points property = %v", sp)
	}
	if it := props["issue_type"].(map[string]any); it["const"] != "Story" {
		t.Fatalf("issue_type property = %v", it)
	}
	if _, err := json.Marshal(js); err != nil {
		t.Fatalf("json.Marshal(JSONSchema) failed: %v", err)
	}
}

func TestJSONSchemaItems(t *testing.T) {
	eng := newEngine(t, nil)
	s, err := eng.Schema("comment")
	if err != nil {
		t.Fatalf("Schema(comment) failed: %v", err)
	}
	props := s.JSONSchema()["properties"].(map[string]any)
	ai := props["action_items"].(map[string]any)
	items := ai["items"].(map[string]any)
	if ai["type"] != "array" || items["type"] != "object" || items["additionalProperties"] != false {
		t.Fatalf("action_items property = %v", ai)
	}
	if !reflect.DeepEqual(items["required"], []string{"item"}) {
		t.Fatalf("action_items required = %v", items["required"])
	}
	done := items["properties"].(map[string]any)["done"].(map[string]any)
	if done["type"] != "boolean" || done["default"] != false {
		t.Fatalf("done property = %v", done)
	}
}

func TestExamplePassesVerify(t *testing.T) {
	eng := newEngine(t, nil)
	for _, info := range eng.List() {
		t.Run(info.Name, func(t *testing.T) {
			ex, err := eng.Example(info.Name)
			if err != nil {
				t.Fatalf("Example(%s) failed: %v", info.Name, err)
			}
			if err := eng.Verify(info.Name, ex); err != nil {
				t.Fatalf("Verify(Example(%s)) failed: %v\n%s", info.Name, err, ex)
			}
			var payload map[string]any
			if err := json.Unmarshal(ex, &payload); err != nil {
				t.Fatalf("example is not a JSON object: %v", err)
			}
			if info.Kind == SchemaIssue && payload["project"] != "PROJ" {
				t.Fatalf("project placeholder = %v", payload["project"])
			}
		})
	}
}

func TestFieldErrors(t *testing.T) {
	eng := newEngine(t, nil)
	missing := eng.Verify("story", []byte(`{"project":"ENG","summary":"S","as_a":"a","i_want":"b",`+
		`"acceptance_criteria":["x"]}`))
	if !errors.Is(missing, errBadInput) {
		t.Fatalf("missing field error = %v, want errBadInput", missing)
	}
	got := FieldErrors(missing)
	if !reflect.DeepEqual(got, []FieldError{{Field: "so_that", Message: msgRequired}}) {
		t.Fatalf("FieldErrors(missing) = %+v", got)
	}

	badEnum := eng.Verify("comment", []byte(`{"kind":"nope","summary":"S","details":"D"}`))
	got = FieldErrors(badEnum)
	if !reflect.DeepEqual(got, []FieldError{{Field: "kind", Message: msgNoOption}}) {
		t.Fatalf("FieldErrors(badEnum) = %+v", got)
	}

	task := `"summary":"S","objective":"O","implementation_steps":["a"],"verification_steps":["b"]`
	badKey := FieldErrors(eng.Verify("task", []byte(`{"project":"bad",`+task+`}`)))
	if len(badKey) != 1 || badKey[0].Field != "project" || !strings.Contains(badKey[0].Message, "out of bound") {
		t.Fatalf("FieldErrors(badKey) = %+v", badKey)
	}
	extra := FieldErrors(eng.Verify("task", []byte(`{"project":"ENG","extra":1,`+task+`}`)))
	if len(extra) != 1 || extra[0].Field != "extra" {
		t.Fatalf("FieldErrors(extra) = %+v", extra)
	}

	if FieldErrors(nil) != nil {
		t.Fatal("FieldErrors(nil) must be nil")
	}
	other := FieldErrors(eng.Verify("story", []byte(`{"project":`)))
	if len(other) != 1 || other[0].Field != "" || other[0].Message == "" {
		t.Fatalf("FieldErrors(syntax) = %+v", other)
	}
}

func TestRenderOutputStable(t *testing.T) {
	eng := newEngine(t, nil)
	input := []byte(`{"project":"ENG","summary":"S","as_a":"lead","i_want":"a bar","so_that":"I see",` +
		`"acceptance_criteria":["one","two"],"context":"ctx"}`)
	want := "## User Story\n\n**As a** lead, **I want** a bar, **so that** I see.\n\n## Context\n\nctx\n\n" +
		"## Acceptance Criteria\n\n- [ ] one\n- [ ] two"
	for i := 0; i < 2; i++ {
		got, err := eng.Render("story", input)
		if err != nil {
			t.Fatalf("Render #%d failed: %v", i, err)
		}
		if got.Markdown != want || got.Priority != "Medium" || got.Project != "ENG" {
			t.Fatalf("Render #%d = %q (%s), want %q", i, got.Markdown, got.Priority, want)
		}
	}
	if len(eng.cache) != 1 {
		t.Fatalf("cache holds %d entries, want 1", len(eng.cache))
	}
}

func TestRenderConcurrent(t *testing.T) {
	eng := newEngine(t, nil)
	inputs := map[string]string{
		"story":   `{"project":"ENG","summary":"S","as_a":"a","i_want":"b","so_that":"c","acceptance_criteria":["x"]}`,
		"comment": `{"summary":"S","details":"D","kind":"blocker"}`,
	}
	var wg sync.WaitGroup
	errs := make(chan error, 64)
	for i := 0; i < 16; i++ {
		for name, in := range inputs {
			wg.Add(1)
			go func(name, in string) {
				defer wg.Done()
				if _, err := eng.Render(name, []byte(in)); err != nil {
					errs <- err
				}
				if _, err := eng.Schema(name); err != nil {
					errs <- err
				}
			}(name, in)
		}
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Errorf("concurrent call failed: %v", err)
	}
}
