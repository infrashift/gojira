package tui

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/infrashift/mcp-jira/internal/config"
	"github.com/infrashift/mcp-jira/internal/jira"
	"github.com/infrashift/mcp-jira/internal/markup"
	"github.com/infrashift/mcp-jira/internal/templates"
	"github.com/infrashift/mcp-jira/internal/theme"
)

type fakeJira struct {
	transitioned string
	commented    string
	loggedTime   string
}

func (f *fakeJira) GetMyself(context.Context) (jira.User, error) {
	return jira.User{DisplayName: "Ada Lovelace"}, nil
}
func (f *fakeJira) SearchJQL(context.Context, string, int, int) (jira.SearchResult, error) {
	adf, _ := markup.EncodeADF(markup.MarkdownToADF("## Acceptance\n\nShip TUI."))
	return jira.SearchResult{
		Issues: []jira.Issue{{
			Key: "ENG-10",
			Fields: jira.IssueFields{
				Summary:     "Build Jira TUI",
				Description: adf,
				Status:      jira.Status{Name: "In Progress", StatusCategory: jira.StatusCategory{Key: "indeterminate"}},
				Priority:    &jira.Priority{Name: "High"},
				StoryPoints: 5,
			},
		}},
	}, nil
}
func (f *fakeJira) GetIssue(ctx context.Context, _ string) (jira.Issue, error) {
	sr, _ := f.SearchJQL(ctx, "", 0, 1)
	return sr.Issues[0], nil
}
func (f *fakeJira) ListTransitions(context.Context, string) ([]jira.Transition, error) {
	return []jira.Transition{{ID: "41", Name: "Done", To: jira.Status{Name: "Done"}}}, nil
}
func (f *fakeJira) TransitionIssue(_ context.Context, key, id string) error {
	f.transitioned = key + ":" + id
	return nil
}
func (f *fakeJira) AddComment(_ context.Context, key, md string) (jira.Comment, error) {
	f.commented = key + ":" + md
	return jira.Comment{ID: "c-1"}, nil
}
func (f *fakeJira) AddWorklog(_ context.Context, key, ts, _ string) (jira.Worklog, error) {
	f.loggedTime = key + ":" + ts
	return jira.Worklog{ID: "w-1"}, nil
}
func (f *fakeJira) ListBoards(context.Context, string, int, int) (jira.BoardList, error) {
	return jira.BoardList{Values: []jira.Board{{ID: 1, Name: "Core", Type: "scrum"}}}, nil
}
func (f *fakeJira) ListBoardSprints(context.Context, int, string) (jira.SprintList, error) {
	return jira.SprintList{Values: []jira.Sprint{{ID: 2, Name: "Sprint 2", State: "active", Goal: "Ship v1"}}}, nil
}
func (f *fakeJira) ListSprintIssues(ctx context.Context, _ int, _, _ int) (jira.SearchResult, error) {
	return f.SearchJQL(ctx, "", 0, 10)
}
func (f *fakeJira) ListBoardBacklog(ctx context.Context, _ int, _, _ int) (jira.SearchResult, error) {
	return f.SearchJQL(ctx, "", 0, 10)
}
func (f *fakeJira) ListBoardEpics(context.Context, int, int, int) (jira.EpicList, error) {
	return jira.EpicList{Values: []jira.Epic{{ID: 9, Key: "ENG-1", Name: "Platform"}}}, nil
}
func (f *fakeJira) ListFilters(context.Context) ([]jira.Filter, error) { return nil, nil }

func TestTUIWorkflowsAndDynamicThemeHotReload(t *testing.T) {
	dir := t.TempDir()
	paths := config.PathsIn(dir)
	if err := os.MkdirAll(paths.Themes, 0o700); err != nil {
		t.Fatalf("MkdirAll failed: %v", err)
	}
	eng, err := templates.New("")
	if err != nil {
		t.Fatalf("templates.New failed: %v", err)
	}
	svc := &fakeJira{}
	m, err := New(context.Background(), Options{
		Service:   svc,
		Templates: eng,
		Paths:     paths,
		Choice:    theme.Choice{Dark: true},
	})
	if err != nil {
		t.Fatalf("tui.New failed: %v", err)
	}

	// Load initial My Work data.
	updated, _ := m.Update(m.cmdMyWork()())
	m = updated.(Model)
	if len(m.myIssues) != 1 {
		t.Fatalf("myIssues = %d, want 1", len(m.myIssues))
	}

	// Switch tabs and render narrow resize without panic.
	updated, _ = m.Update(tea.WindowSizeMsg{Width: 60, Height: 20})
	m = updated.(Model)
	updated, _ = m.Update(tea.KeyPressMsg{Code: '2', Text: "2"})
	m = updated.(Model)
	if m.tab != tabSprint {
		t.Fatalf("tab = %d, want tabSprint", m.tab)
	}
	view := m.View()
	if view.Content == "" {
		t.Fatal("rendered view is empty")
	}

	// Drop a brand-new TOML theme on disk while the TUI runs, then press T.
	customTOML := "name = \"cobalt-live\"\ndark = true\naccent = \"#3b82f6\"\n"
	if err := os.WriteFile(filepath.Join(paths.Themes, "cobalt-live.toml"), []byte(customTOML), 0o600); err != nil {
		t.Fatalf("WriteFile theme failed: %v", err)
	}
	updated, cmd := m.Update(tea.KeyPressMsg{Code: 'T', Text: "T"})
	m = updated.(Model)
	if cmd == nil {
		t.Fatal("opening theme picker must trigger LoadDir cmd")
	}
	updated, _ = m.Update(cmd())
	m = updated.(Model)
	if _, ok := m.set.Get("cobalt-live"); !ok {
		t.Fatal("hot-reloaded theme cobalt-live missing from theme set")
	}

	// Cycle theme and verify atomic config save.
	updated, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEsc})
	m = updated.(Model)
	updated, saveCmd := m.Update(tea.KeyPressMsg{Code: 't', Text: "t"})
	m = updated.(Model)
	if saveCmd == nil {
		t.Fatal("cycleTheme must return save cmd")
	}
	updated, _ = m.Update(saveCmd())
	m = updated.(Model)
	savedCfg, err := config.Load(paths.File)
	if err != nil || savedCfg.Theme != m.ActiveTheme() {
		t.Fatalf("saved theme = %q (err=%v), want %q", savedCfg.Theme, err, m.ActiveTheme())
	}

	if slug := BranchSlug("ENG-10", "Build Jira TUI"); !strings.HasPrefix(slug, "feature/ENG-10-") {
		t.Fatalf("BranchSlug = %q", slug)
	}
}
