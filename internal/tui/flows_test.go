package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/infrashift/mcp-jira/internal/jira"
	"github.com/infrashift/mcp-jira/internal/service"
)

var save = tea.KeyPressMsg{Code: 's', Mod: tea.ModCtrl}

func setValues(t *testing.T, m Model, vals map[string]any) Model {
	t.Helper()
	if m.overlay != overlayForm {
		t.Fatalf("no form open (overlay %d); status %q", m.overlay, m.status.text)
	}
	for k, v := range vals {
		if err := m.form.SetValue(k, v); err != nil {
			t.Fatalf("SetValue(%s): %v", k, err)
		}
	}
	return m
}

func TestNewStoryFromTemplate(t *testing.T) {
	m, be := newModel(t, false)
	m = press(t, m, ch('4'), ch('n'))
	if m.overlay != overlayChooser || m.chooser.key != "ENG-1" {
		t.Fatalf("new chooser must use the selected epic as parent: %+v", m.chooser.key)
	}
	m = press(t, m, typed("from template story")...)
	m = press(t, m, enter)
	if m.form.Field("epic_key") == nil || m.form.Field("epic_key").Value() != "ENG-1" || m.form.Field("project").Value() != "ENG" {
		t.Fatal("template form must prefill project and epic_key")
	}
	m = setValues(t, m, map[string]any{"summary": "Filter by sprint", "as_a": "lead", "i_want": "filters", "so_that": "I triage",
		"acceptance_criteria": []string{"Sprint filter works"}})
	m = press(t, m, save)
	m = setValues(t, m, map[string]any{"assignee": "me", "sprint": "7"})
	m = press(t, m, save)
	if m.overlay != overlayPreview || !strings.Contains(content(m), "Preview") {
		t.Fatalf("preview must open:\n%s", content(m))
	}
	m = press(t, m, enter)
	if !be.called("template story") || !strings.Contains(m.status.text, "ENG-98") {
		t.Fatalf("template apply missing: %v status %q", be.calls, m.status.text)
	}
}

func TestEditIssueSendsOnlyChanges(t *testing.T) {
	m, be := newModel(t, false)
	m = press(t, m, enter, ch('e'))
	m = setValues(t, m, map[string]any{"summary": "New title"})
	m = press(t, m, save, enter)
	if !be.called("edit ENG-2") || m.overlay != overlayNone {
		t.Fatalf("edit missing: %v", be.calls)
	}
	in := be.lastEdit
	if in.Summary == nil || *in.Summary != "New title" || in.DescriptionMarkdown != nil || in.AssigneeAccountID != nil || in.Labels != nil {
		t.Fatalf("edit must send only the summary: %+v", in)
	}
}

func TestCommentFlowsAndBlockedPreview(t *testing.T) {
	m, be := newModel(t, false)
	m = press(t, m, enter, ch('c'), enter)
	m = setValues(t, m, map[string]any{"body": "Looks **good**"})
	m = press(t, m, save, enter)
	if !be.called("comment ENG-2 Looks **good**") {
		t.Fatalf("comment missing: %v", be.calls)
	}
	m = press(t, m, ch(']'), ch('E'))
	if m.form.Field("body").Value() != "First note" {
		t.Fatalf("edit comment must prefill: %v", m.form.Field("body").Value())
	}
	m = setValues(t, m, map[string]any{"body": "Edited"})
	m = press(t, m, save, enter)
	if !be.called("update-comment ENG-2 c1 Edited") {
		t.Fatalf("comment edit missing: %v", be.calls)
	}
	m = press(t, m, ch('c'), enter)
	m = setValues(t, m, map[string]any{"body": "token SECRET"})
	m = press(t, m, save)
	if m.overlay != overlayPreview || !m.flow.blocked || !strings.Contains(content(m), "generic-key") {
		t.Fatalf("blocked preview missing:\n%s", content(m))
	}
	m = press(t, m, enter)
	if be.called("comment ENG-2 token") || m.overlay != overlayPreview {
		t.Fatal("a blocked preview must not write")
	}
	m = press(t, m, ch('e'))
	if m.overlay != overlayForm || m.form.Field("body").Value() != "token SECRET" {
		t.Fatal("e must return to the form with the text")
	}
	next, _ := m.Update(editorDoneMsg{field: formComment + "/body", text: "From the editor"})
	m = next.(Model)
	if m.form.Field("body").Value() != "From the editor" {
		t.Fatalf("editor text missing: %v", m.form.Field("body").Value())
	}
}

func TestWorklogAndBlankIssue(t *testing.T) {
	m, be := newModel(t, false)
	m = press(t, m, ch('w'))
	m = setValues(t, m, map[string]any{"spent": "1h 30m"})
	m = press(t, m, save)
	if !be.called("worklog ENG-2 1h 30m") {
		t.Fatalf("worklog missing: %v", be.calls)
	}
	m = press(t, m, ch('n'))
	m = press(t, m, typed("blank task")...)
	m = press(t, m, enter)
	m = setValues(t, m, map[string]any{"summary": "Write docs", "labels": "docs, ste 100"})
	m = press(t, m, save, enter)
	if !be.called("create Task Write docs") || m.flow.kind != flowNone {
		t.Fatalf("blank create missing: %v", be.calls)
	}
}

func TestUpdateFromFormClears(t *testing.T) {
	orig := service.IssueView{Issue: issue("ENG-2", "Story", "To Do", "new"), Description: "old"}
	orig.Issue.Fields.Labels = []string{"a"}
	orig.Issue.Fields.Assignee = &jira.User{AccountID: "u9"}
	values := map[string]any{"summary": orig.Issue.Fields.Summary, "description": "old", "priority": "High",
		"assignee": "", "labels": "", "due": ""}
	in, sprint := updateFromForm(flowState{kind: flowEdit, values: values, original: orig})
	if sprint != "" || in.Summary != nil || in.Priority != nil || !in.ClearStoryPoints || in.Labels == nil || len(in.Labels) != 0 {
		t.Fatalf("update = %+v", in)
	}
	if in.AssigneeAccountID == nil || *in.AssigneeAccountID != "" {
		t.Fatal("an empty assignee must clear the assignee")
	}
}
