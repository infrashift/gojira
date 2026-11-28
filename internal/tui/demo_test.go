package tui

import (
	"context"
	"path/filepath"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/infrashift/gojira/internal/assert"
	"github.com/infrashift/gojira/internal/config"
	"github.com/infrashift/gojira/internal/service"
	"github.com/infrashift/gojira/internal/templates"
	"github.com/infrashift/gojira/internal/theme"
	"github.com/infrashift/gojira/jiraclient"
)

// Docs demo screens. TestDocsDemoScreens drives the TUI with sample data
// and compares the text with the files in docs/src/demo. The home page
// and the TUI guide of the docs site show these files. Run make docs-demo
// to write the files again after a layout change.

// demoBackend gives the fake backend sample data that looks like a real team.
type demoBackend struct{ *fakeBackend }

func demoIssue(key, typ, status, cat, prio, who string, pts float64, summary string) jiraclient.Issue {
	iss := jiraclient.Issue{Key: key, Fields: jiraclient.IssueFields{
		Summary: summary, IssueType: jiraclient.IssueType{Name: typ},
		Status:   jiraclient.Status{Name: status, StatusCategory: jiraclient.StatusCategory{Key: cat}},
		Priority: &jiraclient.Priority{Name: prio}, StoryPoints: pts,
	}}
	if who != "" {
		iss.Fields.Assignee = &jiraclient.User{DisplayName: who}
	}
	return iss
}

func demoSprint() []jiraclient.Issue {
	return []jiraclient.Issue{
		demoIssue("OPS-41", "Story", "In Progress", "indeterminate", "High", "Ada Lovelace", 5, "Page the on-call engineer when a backup fails"),
		demoIssue("OPS-44", "Bug", "In Review", "indeterminate", "High", "Linus", 2, "Retry the upload after a network timeout"),
		demoIssue("OPS-42", "Task", "To Do", "new", "Medium", "Ada Lovelace", 3, "Rotate the backup bucket keys"),
		demoIssue("OPS-45", "Subtask", "To Do", "new", "Medium", "Grace", 1, "Add the pager webhook"),
		demoIssue("OPS-43", "Task", "Done", "done", "Medium", "Grace", 3, "Write the restore runbook"),
	}
}

func (d demoBackend) Myself(context.Context) (jiraclient.User, error) {
	assert.That(d.fakeBackend != nil, "demo backend needs the fake")
	return jiraclient.User{AccountID: "me", DisplayName: "Ada Lovelace"}, nil
}

func (d demoBackend) Project() string {
	assert.That(d.fakeBackend != nil, "demo backend needs the fake")
	return "OPS"
}

func (d demoBackend) ActiveSprint(context.Context) (jiraclient.Sprint, error) {
	assert.That(d.fakeBackend != nil, "demo backend needs the fake")
	return jiraclient.Sprint{ID: 12, Name: "Sprint 12", Goal: "Safe restores", State: "active"}, nil
}

func (d demoBackend) SearchView(_ context.Context, v service.View, _ jiraclient.IssueFilter, _ string, _ int) (service.Page, error) {
	assert.That(d.fakeBackend != nil, "demo backend needs the fake")
	all := demoSprint()
	switch v {
	case service.ViewMyWork:
		return service.Page{Issues: []jiraclient.Issue{all[0], all[2]}, Last: true}, nil
	case service.ViewBacklog:
		return service.Page{Issues: []jiraclient.Issue{
			demoIssue("OPS-46", "Story", "To Do", "new", "Medium", "", 0, "Show the backup age on the ops dashboard"),
			demoIssue("OPS-47", "Task", "To Do", "new", "Low", "", 0, "Remove the old alert rules"),
		}, Last: true}, nil
	case service.ViewEpics:
		return service.Page{Issues: []jiraclient.Issue{
			demoIssue("OPS-40", "Epic", "In Progress", "indeterminate", "High", "Ada Lovelace", 0, "Harden the backup service"),
			demoIssue("OPS-30", "Epic", "In Progress", "indeterminate", "Medium", "Linus", 0, "Move the alerts to the new pager"),
		}, Last: true}, nil
	}
	return service.Page{Issues: all, Last: true}, nil
}

func (d demoBackend) EpicProgress(context.Context, []string) (map[string]service.Progress, error) {
	assert.That(d.fakeBackend != nil, "demo backend needs the fake")
	return map[string]service.Progress{"OPS-40": {Done: 3, Total: 8}, "OPS-30": {Done: 5, Total: 6}}, nil
}

func (d demoBackend) IssueView(_ context.Context, key string) (service.IssueView, error) {
	assert.That(d.fakeBackend != nil, "demo backend needs the fake")
	iss := demoSprint()[0]
	iss.Key = key
	iss.Fields.Parent = &jiraclient.IssueRef{Key: "OPS-40"}
	iss.Fields.Labels = []string{"backup"}
	desc := "As the on-call engineer, I want a page when a backup fails, so that I can start a restore check.\n\n" +
		"## Acceptance criteria\n\n- [x] A failed backup sends one page\n- [ ] The page links to the runbook\n"
	return service.IssueView{Issue: iss, Description: desc, Comments: []service.CommentView{
		{Comment: jiraclient.Comment{ID: "c1", Author: &jiraclient.User{DisplayName: "Grace"}, Created: "2026-11-25T09:00:00.000+0000"}, Markdown: "The pager webhook is in **OPS-45**."},
		{Comment: jiraclient.Comment{ID: "c2", Author: &jiraclient.User{DisplayName: "Linus"}, Created: "2026-11-25T11:00:00.000+0000"}, Markdown: "Test it on the staging bucket first."},
	}, Children: []jiraclient.Issue{demoSprint()[3]}}, nil
}

func newDemoModel(t *testing.T) Model {
	t.Helper()
	eng, err := templates.New("")
	if err != nil {
		t.Fatal(err)
	}
	be := demoBackend{&fakeBackend{eng: eng}}
	m, err := New(context.Background(), Options{Backend: be, Paths: config.PathsIn(t.TempDir()), Choice: theme.Choice{Dark: true}, Clock: fixedClock{}})
	if err != nil {
		t.Fatal(err)
	}
	next, _ := m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	m = next.(Model)
	return drain(t, m, m.cmdPrepare())
}

func TestDocsDemoScreens(t *testing.T) {
	scenarios := []struct {
		name string
		keys []tea.KeyPressMsg
	}{
		{"tui-sprint", []tea.KeyPressMsg{ch('2')}},
		{"tui-detail", []tea.KeyPressMsg{ch('2'), enter}},
		{"tui-epics", []tea.KeyPressMsg{ch('4')}},
		{"tui-resolve", []tea.KeyPressMsg{ch('2'), ch('s'), down, enter}},
		{"tui-boards", []tea.KeyPressMsg{ch('b')}},
	}
	for _, sc := range scenarios {
		t.Run(sc.name, func(t *testing.T) {
			m := press(t, newDemoModel(t), sc.keys...)
			path := filepath.Join("..", "..", "docs", "src", "demo", sc.name+".txt")
			checkFile(t, path, screenText(m), "make docs-demo")
		})
	}
}
