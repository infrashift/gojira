package tui

import (
	"context"
	"fmt"
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"

	"github.com/infrashift/mcp-jira/internal/assert"
	"github.com/infrashift/mcp-jira/internal/config"
	"github.com/infrashift/mcp-jira/internal/jira"
	"github.com/infrashift/mcp-jira/internal/sanitize"
	"github.com/infrashift/mcp-jira/internal/styles"
	"github.com/infrashift/mcp-jira/internal/templates"
	"github.com/infrashift/mcp-jira/internal/theme"
)

const (
	tabMyWork = iota
	tabSprint
	tabBacklog
	tabSearch
	tabCount
)

const (
	overlayNone = iota
	overlayTheme
	overlayDetail
	overlayTransition
	overlayWorklog
	overlayComment
	overlaySearch
	overlayHelp
)

const maxListRows = 200

// Options configures a TUI Model.
type Options struct {
	Service   JiraService
	Templates *templates.Engine
	Resolved  config.Resolved
	Paths     config.Paths
	Themes    []theme.Theme
	ThemeErrs []error
	Choice    theme.Choice
}

// Model holds the state of the Bubble Tea v2 Jira console.
type Model struct {
	ctx     context.Context
	svc     JiraService
	eng     *templates.Engine
	opts    Options
	set     theme.Set
	st      styles.Styles
	pinned  bool
	w, h    int
	tab     int
	overlay int

	me          jira.User
	myIssues    []jira.Issue
	sprintName  string
	sprintGoal  string
	sprintItems []jira.Issue
	backlog     []jira.Issue
	epics       []jira.Epic
	filters     []jira.Filter
	searchItems []jira.Issue
	cursors     [tabCount]int

	detail      jira.Issue
	transitions []jira.Transition
	transCursor int
	picker      pickerState
	input       textinput.Model
	statusText  string
	statusErr   bool
}

type (
	myselfMsg struct {
		user jira.User
		err  error
	}
	myWorkMsg struct {
		issues []jira.Issue
		err    error
	}
	sprintDataMsg struct {
		name, goal string
		issues     []jira.Issue
		err        error
	}
	backlogDataMsg struct {
		backlog []jira.Issue
		epics   []jira.Epic
		err     error
	}
	searchDataMsg struct {
		issues  []jira.Issue
		filters []jira.Filter
		err     error
	}
	detailMsg struct {
		issue jira.Issue
		err   error
	}
	transitionsMsg struct {
		items []jira.Transition
		err   error
	}
	actionDoneMsg struct {
		text string
		err  error
	}
	themesMsg struct {
		themes []theme.Theme
		errs   []error
	}
	themeSavedMsg struct {
		name string
		err  error
	}
)

// New constructs a Model with resolved dynamic themes and initial input widgets.
func New(ctx context.Context, opts Options) (Model, error) {
	assert.That(tabCount == 4, "TUI must expose 4 tabs")
	if ctx == nil || opts.Service == nil {
		return Model{}, errNoService
	}
	set := theme.NewSet(opts.Themes)
	th, warn, err := set.Resolve(opts.Choice)
	if err != nil {
		return Model{}, err
	}
	ti := textinput.New()
	ti.Prompt = "> "
	ti.CharLimit = 256
	m := Model{
		ctx:    ctx,
		svc:    opts.Service,
		eng:    opts.Templates,
		opts:   opts,
		set:    set,
		st:     styles.New(th),
		pinned: opts.Choice.NoColor || opts.Choice.Flag != "" || opts.Choice.Env != "",
		w:      100,
		h:      32,
		input:  ti,
	}
	if warn != "" {
		m.statusText = warn
		m.statusErr = true
	} else if len(opts.ThemeErrs) > 0 {
		m.statusText = fmt.Sprintf("%d bad theme file(s)", len(opts.ThemeErrs))
		m.statusErr = true
	}
	assert.That(theme.ValidName(m.st.Theme.Name), "initial model theme must be valid")
	return m, nil
}

// Init schedules initial Jira fetches and queries the terminal background color.
func (m Model) Init() tea.Cmd {
	assert.That(m.svc != nil, "TUI service must not be nil")
	assert.That(m.ctx != nil, "TUI context must not be nil")
	return tea.Batch(
		tea.RequestBackgroundColor,
		m.cmdMyself(),
		m.cmdMyWork(),
		m.cmdSprint(),
		m.cmdBacklog(),
		m.cmdFilters(),
	)
}

// Update processes Bubble Tea messages and Jira async results.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	assert.That(m.svc != nil, "TUI service must stay valid")
	assert.That(m.tab >= 0 && m.tab < tabCount, "active tab must stay in bounds")
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.w = max(40, msg.Width)
		m.h = max(12, msg.Height)
		return m, nil
	case tea.BackgroundColorMsg:
		return m.onBackground(msg)
	case tea.KeyPressMsg:
		return m.onKey(msg)
	case themesMsg:
		return m.onThemes(msg)
	case themeSavedMsg:
		return m.onThemeSaved(msg)
	default:
		return m.onDataMsg(msg)
	}
}

func (m Model) onBackground(msg tea.BackgroundColorMsg) (tea.Model, tea.Cmd) {
	assert.That(m.set.Len() > 0, "theme set must not be empty")
	if m.pinned {
		return m, nil
	}
	choice := m.opts.Choice
	choice.Dark = msg.IsDark()
	if th, _, err := m.set.Resolve(choice); err == nil {
		m.applyTheme(th)
	}
	assert.That(theme.ValidName(m.st.Theme.Name), "theme must stay valid after background check")
	return m, nil
}

func (m Model) onDataMsg(msg tea.Msg) (tea.Model, tea.Cmd) {
	assert.That(m.tab >= 0 && m.tab < tabCount, "tab index must stay in bounds")
	switch msg := msg.(type) {
	case myselfMsg:
		if msg.err != nil {
			return m.setErr("auth check", msg.err), nil
		}
		m.me = msg.user
	case myWorkMsg:
		if msg.err != nil {
			return m.setErr("my work", msg.err), nil
		}
		m.myIssues = boundIssues(msg.issues)
		m.clampCursor(tabMyWork)
	case sprintDataMsg:
		if msg.err != nil {
			return m.setErr("sprint", msg.err), nil
		}
		m.sprintName = sanitize.SingleLine(msg.name)
		m.sprintGoal = sanitize.SingleLine(msg.goal)
		m.sprintItems = boundIssues(msg.issues)
		m.clampCursor(tabSprint)
	case backlogDataMsg:
		if msg.err != nil {
			return m.setErr("backlog", msg.err), nil
		}
		m.backlog = boundIssues(msg.backlog)
		m.epics = msg.epics
		m.clampCursor(tabBacklog)
	case searchDataMsg:
		if msg.err != nil {
			return m.setErr("search", msg.err), nil
		}
		if msg.issues != nil {
			m.searchItems = boundIssues(msg.issues)
			m.clampCursor(tabSearch)
		}
		if msg.filters != nil {
			m.filters = msg.filters
		}
	default:
		return m.onActionMsg(msg)
	}
	assert.That(len(m.myIssues) <= maxListRows, "myIssues must respect maxListRows")
	return m, nil
}

func (m Model) onActionMsg(msg tea.Msg) (tea.Model, tea.Cmd) {
	assert.That(m.svc != nil, "service must not be nil")
	switch msg := msg.(type) {
	case detailMsg:
		if msg.err != nil {
			return m.setErr("issue detail", msg.err), nil
		}
		m.detail = msg.issue
		m.overlay = overlayDetail
	case transitionsMsg:
		if msg.err != nil {
			return m.setErr("transitions", msg.err), nil
		}
		m.transitions = msg.items
		m.transCursor = 0
		m.overlay = overlayTransition
	case actionDoneMsg:
		if msg.err != nil {
			return m.setErr("action", msg.err), nil
		}
		m.statusText = sanitize.SingleLine(msg.text)
		m.statusErr = false
		return m, tea.Batch(m.cmdMyWork(), m.cmdSprint(), m.cmdBacklog())
	}
	assert.That(m.overlay >= overlayNone && m.overlay <= overlayHelp, "overlay must stay valid")
	return m, nil
}

func (m *Model) applyTheme(t theme.Theme) {
	assert.That(m != nil, "model pointer must not be nil")
	assert.That(theme.ValidName(t.Name), "applied theme name must be valid")
	m.st = styles.New(t)
}

func (m Model) setErr(op string, err error) Model {
	assert.That(op != "", "operation label must not be empty")
	assert.That(err != nil, "error must not be nil")
	m.statusText = op + ": " + sanitize.SingleLine(err.Error())
	m.statusErr = true
	return m
}

func (m *Model) clampCursor(tab int) {
	assert.That(m != nil && tab >= 0 && tab < tabCount, "tab index must stay in bounds")
	n := len(m.issuesForTab(tab))
	if n == 0 {
		m.cursors[tab] = 0
		return
	}
	if m.cursors[tab] >= n {
		m.cursors[tab] = n - 1
	}
	assert.That(m.cursors[tab] >= 0 && m.cursors[tab] < n, "clamped cursor must stay in bounds")
}

func (m Model) issuesForTab(tab int) []jira.Issue {
	assert.That(tab >= 0 && tab < tabCount, "tab must stay in bounds")
	switch tab {
	case tabMyWork:
		return m.myIssues
	case tabSprint:
		return m.sprintItems
	case tabBacklog:
		return m.backlog
	default:
		assert.That(tab == tabSearch, "default tab must equal tabSearch")
		return m.searchItems
	}
}

func (m Model) selectedIssue() (jira.Issue, bool) {
	assert.That(m.tab >= 0 && m.tab < tabCount, "tab must stay in bounds")
	items := m.issuesForTab(m.tab)
	idx := m.cursors[m.tab]
	if idx < 0 || idx >= len(items) {
		return jira.Issue{}, false
	}
	assert.That(items[idx].Key != "", "selected issue must have non-empty key")
	return items[idx], true
}

func boundIssues(in []jira.Issue) []jira.Issue {
	assert.That(maxListRows > 0, "maxListRows must stay positive")
	if len(in) > maxListRows {
		in = in[:maxListRows]
	}
	assert.That(len(in) <= maxListRows, "bounded issues must respect maxListRows")
	return in
}

func (m Model) cmdMyself() tea.Cmd {
	assert.That(m.svc != nil && m.ctx != nil, "service and context must stay valid")
	ctx, svc := m.ctx, m.svc
	return func() tea.Msg {
		u, err := svc.GetMyself(ctx)
		return myselfMsg{user: u, err: err}
	}
}

func (m Model) cmdMyWork() tea.Cmd {
	assert.That(m.svc != nil && m.ctx != nil, "service and context must stay valid")
	ctx, svc := m.ctx, m.svc
	return func() tea.Msg {
		res, err := svc.SearchJQL(ctx, "assignee = currentUser() AND statusCategory != Done ORDER BY priority DESC, updated DESC", 0, 50)
		return myWorkMsg{issues: res.Issues, err: err}
	}
}

func (m Model) cmdSprint() tea.Cmd {
	assert.That(m.svc != nil && m.ctx != nil, "service and context must stay valid")
	ctx, svc, cfg := m.ctx, m.svc, m.opts.Resolved
	return func() tea.Msg {
		boardID, err := resolveBoardID(ctx, svc, cfg)
		if err != nil || boardID == 0 {
			return sprintDataMsg{name: "No active board", err: err}
		}
		sprints, err := svc.ListBoardSprints(ctx, boardID, "active")
		if err != nil || len(sprints.Values) == 0 {
			return sprintDataMsg{name: "No active sprint", err: err}
		}
		sp := sprints.Values[0]
		res, err := svc.ListSprintIssues(ctx, sp.ID, 0, 50)
		return sprintDataMsg{name: sp.Name, goal: sp.Goal, issues: res.Issues, err: err}
	}
}

func (m Model) cmdBacklog() tea.Cmd {
	assert.That(m.svc != nil && m.ctx != nil, "service and context must stay valid")
	ctx, svc, cfg := m.ctx, m.svc, m.opts.Resolved
	return func() tea.Msg {
		boardID, err := resolveBoardID(ctx, svc, cfg)
		if err != nil || boardID == 0 {
			return backlogDataMsg{err: err}
		}
		bl, err := svc.ListBoardBacklog(ctx, boardID, 0, 50)
		if err != nil {
			return backlogDataMsg{err: err}
		}
		ep, err := svc.ListBoardEpics(ctx, boardID, 0, 25)
		return backlogDataMsg{backlog: bl.Issues, epics: ep.Values, err: err}
	}
}

func (m Model) cmdFilters() tea.Cmd {
	assert.That(m.svc != nil && m.ctx != nil, "service and context must stay valid")
	ctx, svc := m.ctx, m.svc
	return func() tea.Msg {
		fs, err := svc.ListFilters(ctx)
		return searchDataMsg{filters: fs, err: err}
	}
}

func resolveBoardID(ctx context.Context, svc JiraService, cfg config.Resolved) (int, error) {
	assert.That(ctx != nil && svc != nil, "context and service must not be nil")
	if cfg.DefaultBoardID > 0 {
		assert.That(cfg.DefaultBoardID > 0, "default board ID must stay positive")
		return cfg.DefaultBoardID, nil
	}
	boards, err := svc.ListBoards(ctx, cfg.DefaultProject, 0, 10)
	if err != nil || len(boards.Values) == 0 {
		return 0, err
	}
	return boards.Values[0].ID, nil
}

// ActiveTheme returns the active theme name for unit tests and status display.
func (m Model) ActiveTheme() string {
	assert.That(theme.ValidName(m.st.Theme.Name), "active theme must have valid name")
	assert.That(m.st.Theme.Name != "", "active theme name must not be empty")
	return m.st.Theme.Name
}

// BranchSlug returns a git-safe branch name derived from an issue key and summary.
func BranchSlug(key, summary string) string {
	assert.That(key != "", "branch slug key must not be empty")
	clean := strings.ToLower(sanitize.SingleLine(summary))
	var b strings.Builder
	b.WriteString("feature/")
	b.WriteString(strings.ToUpper(strings.TrimSpace(key)))
	b.WriteByte('-')
	wrote := 0
	for _, r := range clean {
		if wrote >= 36 {
			break
		}
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			wrote++
		} else if r == ' ' || r == '-' || r == '_' {
			b.WriteByte('-')
			wrote++
		}
	}
	out := strings.TrimRight(b.String(), "-")
	assert.That(strings.HasPrefix(out, "feature/"), "branch slug must start with feature/")
	return out
}
