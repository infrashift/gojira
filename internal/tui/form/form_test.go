package form

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"charm.land/lipgloss/v2"

	"github.com/infrashift/mcp-jira/internal/templates"
)

func priorityOptions() []Option {
	names := []string{"Highest", "High", "Medium", "Low", "Lowest"}
	out := make([]Option, 0, len(names))
	for _, n := range names {
		out = append(out, Option{Value: n})
	}
	return out
}

func TestSelectFilter(t *testing.T) {
	s := NewSelect(Spec{Name: "priority", Options: priorityOptions(), Required: true})
	if msg := s.Verify(); msg == "" {
		t.Fatal("a required Select without a choice must fail")
	}
	if s.Focus() != nil {
		t.Fatal("Select focus must not need a command")
	}
	for _, r := range "ME" {
		s.Update(press(string(r)))
	}
	if vis := s.visible(); len(vis) != 1 || s.options[vis[0]].Value != "Medium" {
		t.Fatalf("filter ME: %v", vis)
	}
	s.Update(press("backspace"))
	s.Update(press("backspace"))
	s.Update(press("l"))
	s.Update(press("o"))
	s.Update(press("down"))
	s.Update(press("enter"))
	if s.Value() != "Lowest" || !s.Dirty() {
		t.Fatalf("value %v, dirty %v", s.Value(), s.Dirty())
	}
	if !strings.Contains(s.View(), "type to filter") {
		t.Fatalf("filter must clear after a choice: %q", s.View())
	}
	s.Update(press("z"))
	if !strings.Contains(s.View(), "(no match)") {
		t.Fatalf("view: %q", s.View())
	}
	if err := s.SetValue("Nope"); err == nil {
		t.Fatal("SetValue must reject an unknown option")
	}
	s.Blur()
	if !strings.Contains(s.View(), "Lowest") {
		t.Fatalf("blurred view: %q", s.View())
	}
}

func TestSelectWindow(t *testing.T) {
	opts := make([]Option, 0, 20)
	for _, r := range "abcdefghijklmnopqrst" {
		opts = append(opts, Option{Value: string(r)})
	}
	s := NewSelect(Spec{Name: "x", Options: opts, Rows: 3})
	if s.Focus() != nil {
		t.Fatal("Select focus must not need a command")
	}
	for range 10 {
		s.Update(press("down"))
	}
	rows := strings.Split(s.View(), "\n")
	if len(rows) != 4 || !strings.Contains(s.View(), "› ○ k") {
		t.Fatalf("window rows: %q", rows)
	}
}

func TestMultiToggle(t *testing.T) {
	m := NewMulti(Spec{Name: "tags", Required: true, Options: []Option{{Value: "a"}, {Value: "b"}, {Value: "c"}}})
	if m.Verify() == "" {
		t.Fatal("a required Multi without a check must fail")
	}
	if m.Focus() != nil {
		t.Fatal("Multi focus must not need a command")
	}
	m.Update(press("space"))
	m.Update(press("down"))
	m.Update(press("down"))
	m.Update(press("enter"))
	m.Update(press("up"))
	m.Update(press("space"))
	m.Update(press("space"))
	if got := m.Value(); !reflect.DeepEqual(got, []string{"a", "c"}) {
		t.Fatalf("value: %#v", got)
	}
	if !m.Dirty() || m.Verify() != "" {
		t.Fatal("Multi must be dirty and correct")
	}
	if err := m.SetValue([]any{"b"}); err != nil || !reflect.DeepEqual(m.Value(), []string{"b"}) {
		t.Fatalf("SetValue: %v %#v", err, m.Value())
	}
	if err := m.SetValue([]string{"zz"}); err == nil {
		t.Fatal("SetValue must reject an unknown option")
	}
	m.Blur()
	if !strings.Contains(m.View(), "b") {
		t.Fatalf("blurred view: %q", m.View())
	}
}

func TestBoolAndNumber(t *testing.T) {
	b := NewBool(Spec{Name: "done"})
	f := NewForm("t", "T", []Field{b, NewNumber(Spec{Name: "points"})}, DefaultStyles())
	f, _ = send(f, "space")
	f, _ = send(f, "enter")
	f, _ = send(f, "y")
	if b.Value() != true || f.Focused() != "done" {
		t.Fatalf("bool %v, focus %s", b.Value(), f.Focused())
	}
	f, _ = send(f, "down")
	f = typeText(f, "2x")
	if f.Field("points").Verify() != msgNumber {
		t.Fatal("2x must fail")
	}
	f, _ = send(f, "backspace")
	if v := f.Values(); v["points"] != 2.0 || v["done"] != true {
		t.Fatalf("values: %#v", v)
	}
	f, _ = send(f, "backspace")
	if _, ok := f.Values()["points"]; ok {
		t.Fatal("an empty optional number must not be in Values")
	}
}

func TestListParse(t *testing.T) {
	l := NewList(Spec{Name: "steps", MinItems: 2})
	if err := l.SetValue("- one\n\n* two\n   three  \n"); err != nil {
		t.Fatal(err)
	}
	if got := l.Value(); !reflect.DeepEqual(got, []string{"one", "two", "three"}) {
		t.Fatalf("value: %#v", got)
	}
	if err := l.SetValue([]any{"only"}); err != nil {
		t.Fatal(err)
	}
	if l.Verify() != "Add 2 items or more." {
		t.Fatalf("verify: %q", l.Verify())
	}
	if err := l.SetValue(42); err == nil {
		t.Fatal("SetValue must reject a number")
	}
}

func milestoneSpec() []templates.FieldSpec {
	return []templates.FieldSpec{
		{Name: "name", Kind: templates.FieldLine, Required: true},
		{Name: "target_date", Kind: templates.FieldLine},
		{Name: "criteria", Kind: templates.FieldArea, Required: true},
		{Name: "weight", Kind: templates.FieldNumber},
		{Name: "tags", Kind: templates.FieldList},
	}
}

func TestItemsGeneric(t *testing.T) {
	it := NewItems(Spec{Name: "milestones", Item: milestoneSpec(), MinItems: 1})
	if it.short {
		t.Fatal("milestones must use the general form")
	}
	text := `name=M1; criteria=done\; really; weight=2; tags=a, b` + "\n" + "name = M2 ; target_date=2026-01-01; criteria=ship"
	if err := it.SetValue(text); err != nil {
		t.Fatal(err)
	}
	want := []map[string]any{
		{"name": "M1", "criteria": "done; really", "weight": 2.0, "tags": []string{"a", "b"}},
		{"name": "M2", "target_date": "2026-01-01", "criteria": "ship"},
	}
	if got := it.Value(); !reflect.DeepEqual(got, want) || it.Verify() != "" {
		t.Fatalf("value: %#v (%s)", got, it.Verify())
	}
	if err := it.SetValue(want); err != nil {
		t.Fatal(err)
	}
	if got := it.Value(); !reflect.DeepEqual(got, want) {
		t.Fatalf("round trip: %#v\n%s", got, it.EditText())
	}
	cases := map[string]string{
		"name=M1":                       "Line 1: add criteria",
		"name=M1; criteria=x; color=re": `Line 1: "color" is not an item field`,
		"name=M1; criteria=x; weight=w": "Line 1: weight needs a number",
		"\nname M1":                     `Line 2: "name M1" is not in key=value form`,
		"":                              "Add one item or more.",
	}
	for in, msg := range cases {
		it.SetText(in)
		if got := it.Verify(); got != msg {
			t.Errorf("Verify(%q) = %q, want %q", in, got, msg)
		}
	}
}

func TestItemsShortForm(t *testing.T) {
	eng := engine(t)
	f := schemaForm(t, eng, "comment")
	it, ok := f.Field("action_items").(*Items)
	if !ok || !it.short {
		t.Fatal("action_items must use the short form")
	}
	it.SetText("- [x] alice: write docs\n[ ] fix: the bug in X\n* [X] **ops team:** page\n- [ ]")
	want := []map[string]any{
		{"item": "write docs", "owner": "alice", "done": true},
		{"item": "the bug in X", "owner": "fix:", "done": false},
		{"item": "page", "owner": "ops team", "done": true},
	}
	got, msg := it.parse()
	if msg != "Line 4: add item" {
		t.Fatalf("parse error: %q", msg)
	}
	if !reflect.DeepEqual(got[0], want[0]) || !reflect.DeepEqual(got[2], want[2]) {
		t.Fatalf("items: %#v", got)
	}
	if err := it.SetValue([]any{want[0], map[string]any{"item": "solo", "done": false}}); err != nil {
		t.Fatal(err)
	}
	if it.EditText() != "- [x] alice: write docs\n- [ ] solo" {
		t.Fatalf("format: %q", it.EditText())
	}
}

func TestSubmitMissingRequired(t *testing.T) {
	eng := engine(t)
	f := schemaForm(t, eng, "story")
	if f.Focus("priority") == nil && f.Focused() != "priority" {
		t.Fatal("focus failed")
	}
	f, msgs := send(f, "ctrl+s")
	if _, ok := submitOf(msgs); ok {
		t.Fatal("a form with empty required fields must not submit")
	}
	if f.Focused() != "project" || f.Field("project").Err() == "" || f.Field("summary").Err() == "" {
		t.Fatalf("focus %s, project error %q", f.Focused(), f.Field("project").Err())
	}
	if f.Field("priority").Err() != "" || !strings.Contains(f.Err(), "Correct") {
		t.Fatalf("form error %q", f.Err())
	}
	if !strings.Contains(f.View(), msgRequired) {
		t.Fatal("view must show the field error")
	}
}

func TestEscDirtyConfirm(t *testing.T) {
	f := NewForm("f", "F", []Field{NewLine(Spec{Name: "a"}), NewLine(Spec{Name: "b"})}, DefaultStyles())
	_, msgs := send(f, "esc")
	if !hasCancel(msgs) {
		t.Fatal("esc on a clean form must cancel")
	}
	f = typeText(f, "x")
	f, msgs = send(f, "esc")
	if hasCancel(msgs) || !strings.Contains(f.View(), NoteDiscard) {
		t.Fatal("first esc on a dirty form must show the note")
	}
	f, _ = send(f, "tab")
	if strings.Contains(f.View(), NoteDiscard) {
		t.Fatal("another key must clear the note")
	}
	f, _ = send(f, "esc")
	_, msgs = send(f, "esc")
	if !hasCancel(msgs) {
		t.Fatal("second esc must cancel")
	}
	f.MarkClean()
	if f.Dirty() {
		t.Fatal("MarkClean must clear the changes")
	}
}

func TestEditorRoundTrip(t *testing.T) {
	eng := engine(t)
	f := schemaForm(t, eng, "comment")
	f = fill(t, f, "details", "draft")
	f, msgs := send(f, "ctrl+e")
	if len(msgs) != 1 {
		t.Fatalf("messages: %#v", msgs)
	}
	req, ok := msgs[0].(EditRequestMsg)
	if !ok || req.Form != "comment" || req.Field != "details" || req.Text != "draft" {
		t.Fatalf("request: %#v", msgs[0])
	}
	f, _ = f.Update(EditResultMsg{Form: "other", Field: "details", Text: "nope"})
	f, _ = f.Update(EditResultMsg{Form: "comment", Field: "details", Text: "line 1\nline 2"})
	if f.Field("details").Value() != "line 1\nline 2" || !f.Dirty() {
		t.Fatalf("value: %q", f.Field("details").Value())
	}
	f, _ = f.Update(EditResultMsg{Form: "comment", Field: "details", Err: errors.New("exit 1")})
	if !strings.Contains(f.Field("details").Err(), "exit 1") || f.Field("details").Value() != "line 1\nline 2" {
		t.Fatal("an editor error must show and keep the text")
	}
	f = fill(t, f, "summary", "s")
	if _, msgs = send(f, "ctrl+e"); len(msgs) != 0 {
		t.Fatalf("ctrl+e on a line must not ask for an editor: %#v", msgs)
	}
}

type upper struct{}

func (upper) Render(md string, width int) string {
	return strings.ToUpper(md)
}

func TestPreview(t *testing.T) {
	a := NewArea(Spec{Name: "body"})
	f := NewForm("p", "P", []Field{a}, DefaultStyles())
	f = typeText(f, "hello *world*")
	f, _ = send(f, "ctrl+p")
	if !a.PreviewOn() || !strings.Contains(f.View(), "hello *world*") {
		t.Fatalf("plain preview: %q", f.View())
	}
	f = typeText(f, "zz")
	if a.Value() != "hello *world*" {
		t.Fatal("the preview pane must ignore typed keys")
	}
	f.SetPreviewer(upper{})
	if !strings.Contains(f.View(), "HELLO *WORLD*") {
		t.Fatalf("rendered preview: %q", f.View())
	}
	f, _ = send(f, "ctrl+p")
	if a.PreviewOn() {
		t.Fatal("ctrl+p must hide the preview")
	}
}

func TestSetErrors(t *testing.T) {
	eng := engine(t)
	f := schemaForm(t, eng, "story")
	cmd := f.SetErrors([]templates.FieldError{
		{Field: "summary", Message: "too long"},
		{Field: "summary", Message: "second"},
		{Field: "", Message: "input is bad"},
		{Field: "ghost", Message: "no such field"},
	})
	if cmd == nil {
		t.Fatal("SetErrors must return the focus command")
	}
	if f.Focused() != "summary" || f.Field("summary").Err() != "too long" {
		t.Fatalf("focus %s, error %q", f.Focused(), f.Field("summary").Err())
	}
	if f.Err() != "input is bad; ghost: no such field" {
		t.Fatalf("form error %q", f.Err())
	}
	if f.SetErrors(nil) != nil && f.Err() != "" {
		t.Fatal("SetErrors(nil) must clear the errors")
	}
	if f.Err() != "" || f.Field("summary").Err() != "" {
		t.Fatal("SetErrors(nil) must clear the errors")
	}
}

func TestNavigation(t *testing.T) {
	f := NewForm("n", "N", []Field{
		NewLine(Spec{Name: "a"}), NewArea(Spec{Name: "b"}), NewLine(Spec{Name: "c"}),
	}, DefaultStyles())
	steps := []struct{ key, want string }{
		{"tab", "b"}, {"down", "b"}, {"tab", "c"}, {"tab", "a"}, {"down", "b"},
		{"shift+tab", "a"}, {"shift+tab", "c"}, {"up", "b"}, {"enter", "b"},
	}
	for i, s := range steps {
		f, _ = send(f, s.key)
		if f.Focused() != s.want {
			t.Fatalf("step %d (%s): focus %s, want %s", i, s.key, f.Focused(), s.want)
		}
	}
	if f.Field("b").Value() != "\n" {
		t.Fatalf("enter in an area must add a newline: %q", f.Field("b").Value())
	}
}

func TestPrompt(t *testing.T) {
	f := NewPrompt("jql", "Search", NewLine(Spec{Name: "q", Required: true}), DefaultStyles())
	f, msgs := send(f, "enter")
	if _, ok := submitOf(msgs); ok {
		t.Fatal("an empty required prompt must not submit")
	}
	f = typeText(f, "project = ENG")
	f, msgs = send(f, "enter")
	sub, ok := submitOf(msgs)
	if !ok || sub.Form != "jql" || sub.Values["q"] != "project = ENG" {
		t.Fatalf("submit: %#v", msgs)
	}
	if !strings.Contains(f.View(), HintPrompt) {
		t.Fatal("prompt must show the prompt hint")
	}
}

func TestViewFits(t *testing.T) {
	eng := engine(t)
	f := schemaForm(t, eng, "story")
	f.SetSize(60, 20)
	f, _ = send(f, "shift+tab")
	view := f.View()
	if lipgloss.Width(view) > 60 || lipgloss.Height(view) > 20 {
		t.Fatalf("view size %dx%d", lipgloss.Width(view), lipgloss.Height(view))
	}
	for _, want := range []string{"New Story (story)", "Priority", "ctrl+s save"} {
		if !strings.Contains(view, want) {
			t.Errorf("view has no %q:\n%s", want, view)
		}
	}
	if strings.Contains(view, "Project") {
		t.Error("the first field must scroll out of the view")
	}
	f.SetSize(200, 0)
	if lipgloss.Width(f.View()) > 200 || !strings.Contains(f.View(), "Project") {
		t.Fatal("a zero height must show all fields")
	}
}

func TestSetValueErrors(t *testing.T) {
	f := NewForm("v", "V", []Field{NewLine(Spec{Name: "a"}), NewBool(Spec{Name: "b"})}, DefaultStyles())
	if err := f.SetValue("missing", "x"); err == nil {
		t.Fatal("SetValue must reject an unknown field")
	}
	if err := f.SetValue("a", 1); err == nil {
		t.Fatal("a Line must reject a number")
	}
	if err := f.SetValue("b", "yes"); err == nil {
		t.Fatal("a Bool must reject a string")
	}
	if f.Field("nope") != nil {
		t.Fatal("Field must return nil for an unknown name")
	}
}
