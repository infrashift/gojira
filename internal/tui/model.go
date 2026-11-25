package tui

import (
	"context"
	"fmt"
	"time"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/spinner"
	"charm.land/bubbles/v2/table"
	tea "charm.land/bubbletea/v2"

	"github.com/infrashift/mcp-jira/internal/assert"
	"github.com/infrashift/mcp-jira/internal/config"
	"github.com/infrashift/mcp-jira/internal/jira"
	"github.com/infrashift/mcp-jira/internal/service"
	"github.com/infrashift/mcp-jira/internal/styles"
	"github.com/infrashift/mcp-jira/internal/theme"
	"github.com/infrashift/mcp-jira/internal/tui/form"
)

// Bounds of the screen, the lists, and the detail stack.
const (
	minWidth    = 60
	minHeight   = 12
	maxSide     = 1000
	maxRows     = 500
	pageSize    = 50
	maxStack    = 8
	statusAfter = 6 * time.Second
	tabCount    = int(service.ViewCount)
)

// Overlays that take every key while they show.
const (
	overlayNone = iota
	overlayHelp
	overlayTheme
	overlayChooser
	overlayConfirm
	overlayPrompt
	overlayForm
	overlayPreview
)

// Options configures a TUI Model.
type Options struct {
	Backend   Backend
	Paths     config.Paths
	Themes    []theme.Theme
	ThemeErrs []error
	Choice    theme.Choice
	ReadOnly  bool
	// Clock returns the time. Tests set it. Nil uses time.Now.
	Clock Clock
}

// Clock returns the current time.
type Clock interface {
	Now() time.Time
}

type wallClock struct{}

// Now returns the wall clock time.
func (wallClock) Now() time.Time {
	t := time.Now()
	assert.That(!t.IsZero(), "wall clock must not be zero")
	assert.That(t.Year() > 2000, "wall clock must be recent")
	return t
}

// listState holds one list tab.
type listState struct {
	table    table.Model
	issues   []jira.Issue
	shown    []int
	next     string
	last     bool
	loading  bool
	seq      int
	at       time.Time
	filter   jira.IssueFilter
	quick    string
	progress map[string]service.Progress
}

type statusState struct {
	text string
	err  bool
	seq  int
}

// Model holds the state of the Bubble Tea v2 Jira console.
type Model struct {
	ctx     context.Context
	be      Backend
	opts    Options
	clock   Clock
	set     theme.Set
	st      styles.Styles
	md      *mdRenderer
	keys    KeyMap
	help    help.Model
	spin    spinner.Model
	pinned  bool
	w, h    int
	tab     int
	overlay int
	busy    int

	me        jira.User
	board     jira.Board
	sprint    jira.Sprint
	trans     []jira.Transition
	searchJQL string
	lists     [tabCount]listState
	stack     []detailState
	status    statusState

	picker  pickerState
	chooser chooserState
	confirm confirmState
	prompt  promptState
	form    form.Form
	flow    flowState
}

// New constructs a Model with resolved themes and empty lists.
func New(ctx context.Context, opts Options) (Model, error) {
	assert.That(tabCount == 5, "TUI must expose 5 tabs")
	if ctx == nil || opts.Backend == nil {
		return Model{}, errNoBackend
	}
	set := theme.NewSet(opts.Themes)
	th, warn, err := set.Resolve(opts.Choice)
	if err != nil {
		return Model{}, err
	}
	m := Model{
		ctx: ctx, be: opts.Backend, opts: opts, clock: opts.Clock, set: set,
		keys: newKeyMap(opts.ReadOnly), help: help.New(),
		spin:   spinner.New(spinner.WithSpinner(spinner.MiniDot)),
		pinned: opts.Choice.NoColor || opts.Choice.Flag != "" || opts.Choice.Env != "",
		w:      100, h: 32, md: newMDRenderer(),
	}
	if m.clock == nil {
		m.clock = wallClock{}
	}
	for i := range m.lists {
		m.lists[i].table = newIssueTable()
	}
	m.applyTheme(th)
	m.resize(m.w, m.h)
	if warn != "" {
		m.status = statusState{text: warn, err: true}
	} else if len(opts.ThemeErrs) > 0 {
		m.status = statusState{text: fmt.Sprintf("%d bad theme file(s)", len(opts.ThemeErrs)), err: true}
	}
	assert.That(theme.ValidName(m.st.Theme.Name), "initial model theme must be valid")
	return m, nil
}

// Init schedules the first Jira reads and queries the terminal background color.
func (m Model) Init() tea.Cmd {
	assert.That(m.be != nil, "TUI backend must not be nil")
	assert.That(m.ctx != nil, "TUI context must not be nil")
	cmds := []tea.Cmd{tea.RequestBackgroundColor, m.cmdPrepare(), m.spin.Tick}
	if sec := m.be.Config().TUI.RefreshSeconds; sec > 0 {
		cmds = append(cmds, refreshTick(sec))
	}
	return tea.Batch(cmds...)
}

// Update processes Bubble Tea messages and Jira results.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	assert.That(m.be != nil, "TUI backend must stay valid")
	assert.That(m.tab >= 0 && m.tab < tabCount, "active tab must stay in bounds")
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.resize(msg.Width, msg.Height)
		return m, nil
	case tea.BackgroundColorMsg:
		return m.onBackground(msg)
	case tea.KeyPressMsg:
		return m.onKey(msg)
	case tea.MouseWheelMsg:
		return m.onWheel(msg)
	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spin, cmd = m.spin.Update(msg)
		return m, cmd
	case clearStatusMsg:
		if msg.seq == m.status.seq {
			m.status = statusState{seq: m.status.seq}
		}
		return m, nil
	case themesMsg:
		return m.onThemes(msg)
	case themeSavedMsg:
		return m.onThemeSaved(msg)
	default:
		return m.onResult(msg)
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

func (m Model) onWheel(msg tea.MouseWheelMsg) (tea.Model, tea.Cmd) {
	assert.That(m.tab >= 0 && m.tab < tabCount, "tab must stay in bounds")
	if m.overlay != overlayNone {
		return m, nil
	}
	down := msg.Button == tea.MouseWheelDown
	if d := m.top(); d != nil {
		if down {
			d.vp.ScrollDown(3)
		} else {
			d.vp.ScrollUp(3)
		}
		return m, nil
	}
	l := &m.lists[m.tab]
	if down {
		l.table.MoveDown(1)
	} else {
		l.table.MoveUp(1)
	}
	assert.That(l.table.Cursor() >= 0, "cursor must not be negative")
	return m, m.maybeMore()
}

// ActiveTheme returns the active theme name for unit tests and status display.
func (m Model) ActiveTheme() string {
	assert.That(theme.ValidName(m.st.Theme.Name), "active theme must have valid name")
	assert.That(m.st.Theme.Name != "", "active theme name must not be empty")
	return m.st.Theme.Name
}

// setStatus shows a message that clears itself after a few seconds.
func (m *Model) setStatus(text string, isErr bool) tea.Cmd {
	assert.That(m != nil, "model must not be nil")
	m.status = statusState{text: san(text), err: isErr, seq: m.status.seq + 1}
	seq := m.status.seq
	assert.That(seq > 0, "status sequence must grow")
	return tea.Tick(statusAfter, func(time.Time) tea.Msg { return clearStatusMsg{seq: seq} })
}

// setErr shows an error that stays until the next message.
func (m *Model) setErr(op string, err error) {
	assert.That(m != nil && op != "", "model and operation must be set")
	assert.That(err != nil, "error must not be nil")
	m.status = statusState{text: san(op + ": " + err.Error()), err: true, seq: m.status.seq + 1}
}

type clearStatusMsg struct{ seq int }

type refreshMsg struct{}

func refreshTick(sec int) tea.Cmd {
	assert.That(sec > 0, "refresh interval must be positive")
	d := time.Duration(min(sec, 3600)) * time.Second
	assert.That(d > 0, "refresh duration must be positive")
	return tea.Tick(d, func(time.Time) tea.Msg { return refreshMsg{} })
}
