package form

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/infrashift/mcp-jira/internal/templates"
)

func TestFromSchemaBuiltins(t *testing.T) {
	eng := engine(t)
	want := map[templates.FieldKind]string{
		templates.FieldLine: "*form.Line", templates.FieldArea: "*form.Area",
		templates.FieldNumber: "*form.Number", templates.FieldBool: "*form.Bool",
		templates.FieldEnum: "*form.Select", templates.FieldList: "*form.List",
		templates.FieldItems: "*form.Items",
	}
	for _, name := range []string{"epic", "story", "task", "comment"} {
		s, err := eng.Schema(name)
		if err != nil {
			t.Fatalf("Schema(%s): %v", name, err)
		}
		f, err := FromSchema(s, DefaultStyles())
		if err != nil {
			t.Fatalf("FromSchema(%s): %v", name, err)
		}
		if f.ID() != name || len(f.fields) != len(s.Fields) {
			t.Fatalf("%s: id %q, %d fields", name, f.ID(), len(f.fields))
		}
		for _, spec := range s.Fields {
			fld := f.Field(spec.Name)
			if got := reflect.TypeOf(fld).String(); got != want[spec.Kind] {
				t.Errorf("%s.%s: widget %s, want %s", name, spec.Name, got, want[spec.Kind])
			}
			if fld.Label() != spec.Label || fld.Help() != spec.Help || fld.Required() != spec.Required {
				t.Errorf("%s.%s: label, help, or required flag differs", name, spec.Name)
			}
		}
		if f.Dirty() {
			t.Errorf("%s: a new form must be clean", name)
		}
		f.SetSize(100, 0)
		view := f.View()
		for _, spec := range s.Fields {
			if !strings.Contains(view, spec.Label) {
				t.Errorf("%s: view has no label %q", name, spec.Label)
			}
		}
	}
}

func TestFromSchemaDefaults(t *testing.T) {
	eng := engine(t)
	f := schemaForm(t, eng, "story")
	vals := f.Values()
	if vals["priority"] != "Medium" || vals["story_points"] != 0.0 {
		t.Fatalf("defaults: %#v", vals)
	}
	for _, k := range []string{"context", "technical_notes", "epic_key", "labels"} {
		if _, ok := vals[k]; ok {
			t.Errorf("empty optional field %s must not be in Values", k)
		}
	}
	if _, ok := vals["acceptance_criteria"]; !ok {
		t.Error("required list must be in Values")
	}
}

func TestStoryRoundTrip(t *testing.T) {
	eng := engine(t)
	f := schemaForm(t, eng, "story")
	f = fill(t, f, "project", "ENG")
	f = fill(t, f, "summary", "Export reports")
	f = fill(t, f, "as_a", "analyst")
	f = fill(t, f, "i_want", "to export reports\nas CSV")
	f = fill(t, f, "so_that", "I can share them")
	f = fill(t, f, "acceptance_criteria", "- CSV downloads\n- Headers match")
	f = fill(t, f, "labels", "reports\nexport")
	f = fill(t, f, "priority", "high")
	f, _ = send(f, "down", "enter")
	if err := f.SetValue("story_points", 3); err != nil {
		t.Fatal(err)
	}
	f, msgs := send(f, "ctrl+s")
	sub, ok := submitOf(msgs)
	if !ok {
		t.Fatalf("no SubmitMsg; form error %q", f.Err())
	}
	if sub.Form != "story" || sub.Values["priority"] != "High" || sub.Values["story_points"] != 3.0 {
		t.Fatalf("values: %#v", sub.Values)
	}
	if got := sub.Values["acceptance_criteria"]; !reflect.DeepEqual(got, []string{"CSV downloads", "Headers match"}) {
		t.Fatalf("acceptance_criteria: %#v", got)
	}
	data, err := json.Marshal(sub.Values)
	if err != nil {
		t.Fatal(err)
	}
	out, err := eng.Render("story", data)
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	if !strings.Contains(out.Markdown, "to export reports\nas CSV") || out.Priority != "High" {
		t.Fatalf("markdown: %s", out.Markdown)
	}
}

func TestCommentRoundTrip(t *testing.T) {
	eng := engine(t)
	f := schemaForm(t, eng, "comment")
	f = fill(t, f, "kind", "BLOCK")
	f, _ = send(f, "enter")
	f = fill(t, f, "summary", "Build fails")
	f = fill(t, f, "details", "The **CI** job fails.")
	f = fill(t, f, "action_items", "- [x] alice: fix the job\n- [ ] add a test\nitem=tell QA; owner=bob smith; done=no")
	f = fill(t, f, "references", "ENG-1\nENG-2")
	_, msgs := send(f, "ctrl+s")
	sub, ok := submitOf(msgs)
	if !ok {
		t.Fatalf("no SubmitMsg: %#v", f.Field("action_items").Verify())
	}
	items, _ := sub.Values["action_items"].([]map[string]any)
	if len(items) != 3 || items[0]["owner"] != "alice" || items[0]["done"] != true ||
		items[1]["item"] != "add a test" || items[2]["owner"] != "bob smith" {
		t.Fatalf("action_items: %#v", sub.Values["action_items"])
	}
	data, err := json.Marshal(sub.Values)
	if err != nil {
		t.Fatal(err)
	}
	out, err := eng.Render("comment", data)
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	for _, want := range []string{"**Blocker:** Build fails", "- [x] **alice:** fix the job", "- [ ] add a test", "- ENG-2"} {
		if !strings.Contains(out.Markdown, want) {
			t.Errorf("markdown has no %q:\n%s", want, out.Markdown)
		}
	}
}

func TestEveryTemplateRendersFromExample(t *testing.T) {
	eng := engine(t)
	for _, name := range []string{"epic", "story", "task", "comment"} {
		f := schemaForm(t, eng, name)
		raw, err := eng.Example(name)
		if err != nil {
			t.Fatal(err)
		}
		var ex map[string]any
		if err := json.Unmarshal(raw, &ex); err != nil {
			t.Fatal(err)
		}
		for k, v := range ex {
			if err := f.SetValue(k, v); err != nil {
				t.Fatalf("%s.%s: SetValue(%#v): %v", name, k, v, err)
			}
		}
		_, msgs := send(f, "ctrl+s")
		sub, ok := submitOf(msgs)
		if !ok {
			t.Fatalf("%s: no SubmitMsg: %s", name, f.Err())
		}
		data, err := json.Marshal(sub.Values)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := eng.Render(name, data); err != nil {
			t.Errorf("%s: Render: %v", name, err)
		}
	}
}
