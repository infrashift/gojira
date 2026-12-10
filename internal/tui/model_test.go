package tui

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"

	"github.com/infrashift/gojira/internal/assert"
	"github.com/infrashift/gojira/internal/config"
	"github.com/infrashift/gojira/internal/contentcheck"
	"github.com/infrashift/gojira/internal/service"
	"github.com/infrashift/gojira/internal/templates"
	"github.com/infrashift/gojira/internal/theme"
	"github.com/infrashift/gojira/jiraclient"
)

type fixedClock struct{}

func (fixedClock) Now() time.Time {
	assert.That(maxRows > 0, "limits must stay positive")
	return time.Date(2026, 11, 25, 12, 0, 0, 0, time.UTC)
}

type fakeBackend struct {
	mu       sync.Mutex
	calls    []string
	filters  []jiraclient.IssueFilter
	eng      *templates.Engine
	lastEdit jiraclient.UpdateIssueInput
	project  string
	boardID  int
}

func (f *fakeBackend) log(s string) {
	assert.That(f != nil, "fake backend must be set")
	f.mu.Lock()
	f.calls = append(f.calls, s)
	f.mu.Unlock()
}

func (f *fakeBackend) called(prefix string) bool {
	assert.That(f != nil, "fake backend must be set")
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, c := range f.calls {
		if strings.HasPrefix(c, prefix) {
			return true
		}
	}
	return false
}

func issue(key, typ, status, cat string) jiraclient.Issue {
	return jiraclient.Issue{Key: key, Fields: jiraclient.IssueFields{
		Summary: "Summary of " + key, IssueType: jiraclient.IssueType{Name: typ},
		Status:   jiraclient.Status{Name: status, StatusCategory: jiraclient.StatusCategory{Key: cat}},
		Priority: &jiraclient.Priority{Name: "High"}, Assignee: &jiraclient.User{DisplayName: "Ada"}, StoryPoints: 3,
	}}
}

func (f *fakeBackend) Prepare(context.Context) error {
	assert.That(f != nil, "fake backend must be set")
	return nil
}
func (f *fakeBackend) Myself(context.Context) (jiraclient.User, error) {
	assert.That(f != nil, "fake backend must be set")
	return jiraclient.User{AccountID: "me", DisplayName: "Ada Lovelace"}, nil
}
func (f *fakeBackend) Project() string {
	assert.That(f != nil, "fake backend must be set")
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.project != "" {
		return f.project
	}
	return "ENG"
}
func (f *fakeBackend) Board(context.Context) (int, error) {
	assert.That(f != nil, "fake backend must be set")
	f.mu.Lock()
	defer f.mu.Unlock()
	return max(f.boardID, 1), nil
}
func (f *fakeBackend) Boards(context.Context) ([]jiraclient.Board, error) {
	assert.That(f != nil, "fake backend must be set")
	return []jiraclient.Board{
		{ID: 1, Name: "ENG board", Type: "scrum", Location: &jiraclient.BoardLocation{ProjectKey: "ENG"}},
		{ID: 2, Name: "OPS board", Type: "kanban", Location: &jiraclient.BoardLocation{ProjectKey: "OPS"}},
	}, nil
}
func (f *fakeBackend) SwitchBoard(_ context.Context, id int) (jiraclient.Board, error) {
	assert.That(f != nil, "fake backend must be set")
	boards, _ := f.Boards(context.Background())
	for _, b := range boards {
		if b.ID == id {
			f.mu.Lock()
			f.project, f.boardID = b.ProjectKey(), b.ID
			f.mu.Unlock()
			f.log("switch-board " + b.Name)
			return b, nil
		}
	}
	return jiraclient.Board{}, os.ErrNotExist
}
func (f *fakeBackend) URL(key string) string {
	assert.That(f != nil, "fake backend must be set")
	return "https://jira.test/browse/" + key
}
func (f *fakeBackend) Config() config.Resolved {
	assert.That(f != nil, "fake backend must be set")
	return config.Resolved{DefaultProject: "ENG"}
}
func (f *fakeBackend) Templates() *templates.Engine {
	assert.That(f != nil, "fake backend must be set")
	return f.eng
}
func (f *fakeBackend) RequirePlain(string) error {
	assert.That(f != nil, "fake backend must be set")
	return nil
}
func (f *fakeBackend) SearchView(_ context.Context, v service.View, fl jiraclient.IssueFilter, _ string, _ int) (service.Page, error) {
	assert.That(f != nil, "fake backend must be set")
	f.mu.Lock()
	f.filters = append(f.filters, fl)
	f.mu.Unlock()
	if v == service.ViewEpics {
		return service.Page{Issues: []jiraclient.Issue{issue("ENG-1", "Epic", "To Do", "new")}, Last: true}, nil
	}
	return service.Page{Issues: []jiraclient.Issue{issue("ENG-2", "Story", "In Progress", "indeterminate"), issue("ENG-3", "Task", "Done", "done")}, Last: true}, nil
}
func (f *fakeBackend) Search(context.Context, string, string, int) (service.Page, error) {
	assert.That(f != nil, "fake backend must be set")
	return service.Page{Issues: []jiraclient.Issue{issue("ENG-9", "Bug", "To Do", "new")}, Last: true}, nil
}
func (f *fakeBackend) EpicProgress(context.Context, []string) (map[string]service.Progress, error) {
	assert.That(f != nil, "fake backend must be set")
	return map[string]service.Progress{"ENG-1": {Done: 1, Total: 4}}, nil
}
func (f *fakeBackend) IssueView(_ context.Context, key string) (service.IssueView, error) {
	assert.That(f != nil, "fake backend must be set")
	iss := issue(key, "Story", "In Progress", "indeterminate")
	iss.Fields.Parent = &jiraclient.IssueRef{Key: "ENG-1"}
	return service.IssueView{Issue: iss, Description: "## Goal\n\nShip **fast**.", Comments: []service.CommentView{
		{Comment: jiraclient.Comment{ID: "c1", Author: &jiraclient.User{DisplayName: "Grace"}, Created: "2026-11-25T10:00:00.000+0000"}, Markdown: "First note"},
		{Comment: jiraclient.Comment{ID: "c2", Author: &jiraclient.User{DisplayName: "Linus"}, Created: "2026-11-25T11:00:00.000+0000"}, Markdown: "> [!WARNING]\n> Blocked"},
	}, Children: []jiraclient.Issue{issue("ENG-5", "Subtask", "To Do", "new")}}, nil
}
func (f *fakeBackend) ActiveSprint(context.Context) (jiraclient.Sprint, error) {
	assert.That(f != nil, "fake backend must be set")
	return jiraclient.Sprint{ID: 7, Name: "Sprint 7", Goal: "Ship filters", State: "active"}, nil
}
func (f *fakeBackend) Sprints(context.Context) ([]jiraclient.Sprint, error) {
	assert.That(f != nil, "fake backend must be set")
	return []jiraclient.Sprint{{ID: 7, Name: "Sprint 7", State: "active"}, {ID: 8, Name: "Sprint 8", State: "future"}}, nil
}
func (f *fakeBackend) Users(context.Context, string) ([]jiraclient.User, error) {
	assert.That(f != nil, "fake backend must be set")
	return []jiraclient.User{{AccountID: "u1", DisplayName: "Grace"}}, nil
}
func (f *fakeBackend) Statuses(context.Context) ([]string, error) {
	assert.That(f != nil, "fake backend must be set")
	return []string{"Done", "In Progress", "In Review", "To Do"}, nil
}
func (f *fakeBackend) Epics(context.Context) ([]jiraclient.Issue, error) {
	assert.That(f != nil, "fake backend must be set")
	return []jiraclient.Issue{issue("ENG-1", "Epic", "To Do", "new")}, nil
}
func (f *fakeBackend) Filters(context.Context) ([]jiraclient.Filter, error) {
	assert.That(f != nil, "fake backend must be set")
	return []jiraclient.Filter{{ID: "1", Name: "Mine", JQL: "assignee = currentUser()"}}, nil
}
func (f *fakeBackend) Presets() []service.Preset {
	assert.That(f != nil, "fake backend must be set")
	return []service.Preset{{Name: "review", JQL: "status = \"In Review\""}}
}
func (f *fakeBackend) Transitions(context.Context, string) ([]jiraclient.Transition, error) {
	assert.That(f != nil, "fake backend must be set")
	return []jiraclient.Transition{
		{ID: "31", Name: "Start", To: jiraclient.Status{Name: "In Progress"}},
		{ID: "41", Name: "Close", To: jiraclient.Status{Name: "Done"}, Fields: map[string]jiraclient.TransitionField{
			"resolution": {Required: true, Name: "Resolution", AllowedValues: []jiraclient.NamedObject{{ID: "1", Name: "Fixed"}, {ID: "2", Name: "Won't Do"}}},
		}},
	}, nil
}
func (f *fakeBackend) Transition(_ context.Context, key, id string, o jiraclient.TransitionOptions) (service.WriteResult, error) {
	assert.That(f != nil, "fake backend must be set")
	f.log("transition " + key + " " + id + " " + o.Resolution + " " + o.CommentMarkdown)
	return service.WriteResult{}, nil
}
func (f *fakeBackend) Assign(_ context.Context, key, who string) error {
	assert.That(f != nil, "fake backend must be set")
	f.log("assign " + key + " " + who)
	return nil
}
func (f *fakeBackend) MoveToSprint(_ context.Context, keys []string, target string) error {
	assert.That(f != nil, "fake backend must be set")
	f.log("move " + strings.Join(keys, ",") + " " + target)
	return nil
}
func (f *fakeBackend) EditIssue(_ context.Context, key string, in jiraclient.UpdateIssueInput, _ string) (service.WriteResult, error) {
	assert.That(f != nil, "fake backend must be set")
	f.mu.Lock()
	f.lastEdit = in
	f.mu.Unlock()
	f.log("edit " + key)
	return service.WriteResult{}, nil
}
func (f *fakeBackend) AddComment(_ context.Context, key, md string, dry bool) (service.WriteResult, error) {
	assert.That(f != nil, "fake backend must be set")
	f.log("comment " + key + " " + md)
	return service.WriteResult{DryRun: dry}, nil
}
func (f *fakeBackend) UpdateComment(_ context.Context, key, id, md string, _ bool) (service.WriteResult, error) {
	assert.That(f != nil, "fake backend must be set")
	f.log("update-comment " + key + " " + id + " " + md)
	return service.WriteResult{}, nil
}
func (f *fakeBackend) DeleteComment(_ context.Context, key, id string) error {
	assert.That(f != nil, "fake backend must be set")
	f.log("delete-comment " + key + " " + id)
	return nil
}
func (f *fakeBackend) AddWorklog(_ context.Context, key, spent, _ string) (service.WriteResult, error) {
	assert.That(f != nil, "fake backend must be set")
	f.log("worklog " + key + " " + spent)
	return service.WriteResult{}, nil
}
func (f *fakeBackend) CreateIssue(_ context.Context, in jiraclient.CreateIssueInput, _ service.Extras, _ bool) (service.WriteResult, error) {
	assert.That(f != nil, "fake backend must be set")
	f.log("create " + in.IssueType + " " + in.Summary)
	return service.WriteResult{Issue: jiraclient.Issue{Key: "ENG-99"}}, nil
}
func (f *fakeBackend) ApplyTemplate(_ context.Context, req service.TemplateRequest) (service.TemplateResult, error) {
	assert.That(f != nil, "fake backend must be set")
	f.log("template " + req.Name + " " + req.IssueKey)
	return service.TemplateResult{WriteResult: service.WriteResult{Issue: jiraclient.Issue{Key: "ENG-98"}}}, nil
}
func (f *fakeBackend) CheckTemplate(_ context.Context, req service.TemplateRequest) (service.TemplateResult, error) {
	assert.That(f != nil, "fake backend must be set")
	f.log("check-template " + req.Name)
	return service.TemplateResult{Rendered: templates.Rendered{Markdown: "## Preview"}}, nil
}
func (f *fakeBackend) Check(_ context.Context, in service.CheckInput) (contentcheck.Report, error) {
	assert.That(f != nil, "fake backend must be set")
	if strings.Contains(in.Markdown, "SECRET") {
		rep := contentcheck.Report{Blocked: true, Secrets: []contentcheck.Finding{{Tool: "whac", RuleID: "generic-key", Line: 1}}}
		return rep, &contentcheck.BlockedError{Reason: "secret", Report: rep}
	}
	return contentcheck.Report{Tools: []string{contentcheck.ToolWhac, contentcheck.ToolLexiscope}, Decision: contentcheck.DecisionClean}, nil
}
func (f *fakeBackend) DeleteIssue(_ context.Context, key string) error {
	assert.That(f != nil, "fake backend must be set")
	f.log("delete " + key)
	return nil
}

// drain runs cmd and feeds every result message back into the model. It
// drops commands that do not finish fast, such as ticks.
func drain(t *testing.T, m Model, cmd tea.Cmd) Model {
	t.Helper()
	queue := []tea.Cmd{cmd}
	for i := 0; i < 300 && len(queue) > 0; i++ {
		c := queue[0]
		queue = queue[1:]
		if c == nil {
			continue
		}
		done := make(chan tea.Msg, 1)
		go func() { done <- c() }()
		var msg tea.Msg
		select {
		case msg = <-done:
		case <-time.After(150 * time.Millisecond):
			continue
		}
		switch v := msg.(type) {
		case tea.BatchMsg:
			queue = append(queue, v...)
			continue
		case spinner.TickMsg, nil:
			continue
		}
		next, c2 := m.Update(msg)
		m = next.(Model)
		queue = append(queue, c2)
	}
	return m
}

func press(t *testing.T, m Model, keys ...tea.KeyPressMsg) Model {
	t.Helper()
	for _, k := range keys {
		next, cmd := m.Update(k)
		m = drain(t, next.(Model), cmd)
	}
	return m
}

func ch(r rune) tea.KeyPressMsg { return tea.KeyPressMsg{Code: r, Text: string(r)} }

var (
	enter = tea.KeyPressMsg{Code: tea.KeyEnter}
	esc   = tea.KeyPressMsg{Code: tea.KeyEscape}
	down  = tea.KeyPressMsg{Code: tea.KeyDown}
)

func typed(s string) []tea.KeyPressMsg {
	out := make([]tea.KeyPressMsg, 0, len(s))
	for _, r := range s {
		out = append(out, ch(r))
	}
	return out
}

func newModel(t *testing.T, readOnly bool) (Model, *fakeBackend) {
	t.Helper()
	eng, err := templates.New("")
	if err != nil {
		t.Fatal(err)
	}
	be := &fakeBackend{eng: eng}
	paths := config.PathsIn(t.TempDir())
	m, err := New(context.Background(), Options{Backend: be, Paths: paths, Choice: theme.Choice{Dark: true}, ReadOnly: readOnly, Clock: fixedClock{}})
	if err != nil {
		t.Fatal(err)
	}
	next, _ := m.Update(tea.WindowSizeMsg{Width: 130, Height: 36})
	m = next.(Model)
	return drain(t, m, m.cmdPrepare()), be
}

func content(m Model) string { return m.View().Content }

func TestLoadAndRenderTabs(t *testing.T) {
	m, _ := newModel(t, false)
	out := content(m)
	for _, want := range []string{"Ada Lovelace", "ENG", "Sprint 7", "1 My Work (2)", "ENG-2", "In Progress"} {
		if !strings.Contains(out, want) {
			t.Fatalf("view lacks %q:\n%s", want, out)
		}
	}
	m = press(t, m, ch('2'))
	if !strings.Contains(content(m), "Sprint 7") || !strings.Contains(content(m), "goal: Ship filters") {
		t.Fatalf("sprint tab:\n%s", content(m))
	}
	m = press(t, m, ch('4'))
	if !strings.Contains(content(m), "1/4") {
		t.Fatalf("epics tab lacks progress:\n%s", content(m))
	}
	next, _ := m.Update(tea.WindowSizeMsg{Width: 50, Height: 10})
	if !strings.Contains(content(next.(Model)), "needs a terminal") {
		t.Fatal("small terminal must show a size message")
	}
}

func TestDetailCommentsAndGoto(t *testing.T) {
	m, _ := newModel(t, false)
	m = press(t, m, enter)
	if len(m.stack) != 1 || !strings.Contains(content(m), "Description") || !strings.Contains(content(m), "◂ ENG-2") {
		t.Fatalf("detail did not open:\n%s", content(m))
	}
	m = press(t, m, ch(']'), ch(']'))
	if c, ok := m.selectedComment(); !ok || c.ID != "c2" {
		t.Fatalf("selected comment = %+v %v", c, ok)
	}
	if !strings.Contains(m.top().vp.GetContent(), "Warning") {
		t.Fatal("callout must render as a warning label")
	}
	m = press(t, m, enter)
	if m.overlay != overlayChooser || len(m.chooser.items) != 2 {
		t.Fatalf("goto chooser = %d items", len(m.chooser.items))
	}
	m = press(t, m, down, enter)
	if len(m.stack) != 2 || m.top().key != "ENG-5" {
		t.Fatalf("goto child: stack %d", len(m.stack))
	}
	m = press(t, m, esc, esc)
	if len(m.stack) != 0 {
		t.Fatal("esc must close the detail screens")
	}
}

func TestFilterAssignTransitionAndMove(t *testing.T) {
	m, be := newModel(t, false)
	m = press(t, m, ch('f'), down, enter)
	if m.overlay != overlayChooser || m.chooser.purpose != chooseFilterStatus {
		t.Fatalf("status chooser not open: overlay %d purpose %d", m.overlay, m.chooser.purpose)
	}
	m = press(t, m, typed("review")...)
	m = press(t, m, enter, esc)
	if got := m.lists[m.tab].filter.Statuses; len(got) != 1 || got[0] != "In Review" {
		t.Fatalf("status filter = %v", got)
	}
	if !strings.Contains(content(m), "status:In Review") {
		t.Fatalf("filter chip missing:\n%s", content(m))
	}
	m = press(t, m, ch('m'))
	m = press(t, m, ch('s'), enter)
	m = press(t, m, ch('p'), down, enter)
	for _, want := range []string{"assign ENG-2 me", "transition ENG-2 31", "move ENG-2 7"} {
		if !be.called(want) {
			t.Fatalf("backend lacks %q: %v", want, be.calls)
		}
	}
	m = press(t, m, ch('F'))
	if m.lists[m.tab].filter.Active() {
		t.Fatal("F must clear the filter")
	}
}

func TestDeleteNeedsTypedKeyAndReadOnly(t *testing.T) {
	m, be := newModel(t, false)
	m = press(t, m, ch('D'))
	m = press(t, m, typed("nope")...)
	m = press(t, m, enter)
	if be.called("delete ") || m.overlay != overlayConfirm {
		t.Fatal("a wrong phrase must not delete")
	}
	m = press(t, m, esc, ch('D'))
	m = press(t, m, typed("ENG-2")...)
	m = press(t, m, enter)
	if !be.called("delete ENG-2") {
		t.Fatalf("delete missing: %v", be.calls)
	}
	ro, rbe := newModel(t, true)
	ro = press(t, ro, ch('m'), ch('D'))
	if rbe.called("assign") || ro.overlay != overlayNone || !strings.Contains(content(ro), "READ-ONLY") {
		t.Fatal("read-only mode must ignore write keys")
	}
}

func TestBlockedWriteShowsFindingsAndSearch(t *testing.T) {
	m, _ := newModel(t, false)
	blocked := &contentcheck.BlockedError{Reason: "whac found 1 possible secret(s)", Report: contentcheck.Report{
		Blocked: true, Secrets: []contentcheck.Finding{{Tool: "whac", RuleID: "aws-key", Line: 3, Message: "AKIA****"}}}}
	next, _ := m.Update(doneMsg{err: blocked})
	m = next.(Model)
	if m.overlay != overlayConfirm || !strings.Contains(content(m), "aws-key") {
		t.Fatalf("findings box missing:\n%s", content(m))
	}
	m = press(t, m, enter, ch(':'))
	m = press(t, m, typed("project = ENG")...)
	m = press(t, m, enter)
	if m.tab != int(service.ViewSearch) || !strings.Contains(content(m), "ENG-9") {
		t.Fatalf("JQL search:\n%s", content(m))
	}
	m = press(t, m, ch('S'), enter)
	if m.searchJQL != "status = \"In Review\"" {
		t.Fatalf("saved query = %q", m.searchJQL)
	}
}

func TestThemePickerAndCycle(t *testing.T) {
	m, _ := newModel(t, false)
	customTOML := "name = \"cobalt-live\"\ndark = true\naccent = \"#3b82f6\"\n"
	if err := os.MkdirAll(m.opts.Paths.Themes, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(m.opts.Paths.Themes, "cobalt-live.toml"), []byte(customTOML), 0o600); err != nil {
		t.Fatal(err)
	}
	m = press(t, m, ch('T'))
	if _, ok := m.set.Get("cobalt-live"); !ok || m.overlay != overlayTheme {
		t.Fatal("picker must load the new theme file")
	}
	m = press(t, m, esc, ch('t'))
	saved, err := config.Load(m.opts.Paths.File)
	if err != nil || saved.Theme != m.ActiveTheme() {
		t.Fatalf("saved theme = %q, %v; want %q", saved.Theme, err, m.ActiveTheme())
	}
}

func TestFormatHelpers(t *testing.T) {
	if slug := BranchSlug("ENG-10", "Build Jira TUI"); slug != "feature/ENG-10-build-jira-tui" {
		t.Fatalf("BranchSlug = %q", slug)
	}
	if progressBar(1, 4, 8) != "██░░░░░░" || short("abcdef", 4) != "abc…" {
		t.Fatal("progressBar or short is wrong")
	}
	now := fixedClock{}.Now()
	if ago(now, now.Add(-90*time.Minute)) != "1h ago" || ago(now, time.Time{}) != "never" {
		t.Fatal("ago is wrong")
	}
	if fit("a\nb\nc", 10, 2) != "a\nb" {
		t.Fatal("fit must cut lines")
	}
}
