package tui

import (
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/infrashift/gojira/internal/assert"
	"github.com/infrashift/gojira/internal/contentcheck"
	"github.com/infrashift/gojira/internal/service"
	"github.com/infrashift/gojira/jiraclient"
)

type (
	preparedMsg struct {
		me     jiraclient.User
		sprint jiraclient.Sprint
		err    error
	}
	pageMsg struct {
		tab, seq int
		more     bool
		page     service.Page
		err      error
	}
	progressMsg struct {
		seq  int
		prog map[string]service.Progress
		err  error
	}
	viewMsg struct {
		key  string
		view service.IssueView
		err  error
	}
	// doneMsg reports a finished write. Reload asks for fresh lists and detail.
	doneMsg struct {
		text   string
		err    error
		reload bool
		report contentcheck.Report
	}
)

// cmdPrepare discovers fields, reads the caller and the active sprint, then loads every tab.
func (m Model) cmdPrepare() tea.Cmd {
	assert.That(m.be != nil && m.ctx != nil, "backend and context must be set")
	assert.That(m.busy >= 0, "busy count must not be negative")
	ctx, be := m.ctx, m.be
	return func() tea.Msg {
		if err := be.Prepare(ctx); err != nil {
			return preparedMsg{err: err}
		}
		me, err := be.Myself(ctx)
		if err != nil {
			return preparedMsg{err: err}
		}
		sp, spErr := be.ActiveSprint(ctx)
		if spErr != nil {
			sp = jiraclient.Sprint{}
		}
		return preparedMsg{me: me, sprint: sp}
	}
}

// loadTab starts a read of one tab. With more set it appends the next page.
func (m *Model) loadTab(tab int, more bool) tea.Cmd {
	assert.That(m != nil && tab >= 0 && tab < tabCount, "tab must stay in bounds")
	l := &m.lists[tab]
	l.seq++
	l.loading = true
	m.busy++
	ctx, be, seq, cursor := m.ctx, m.be, l.seq, ""
	if more {
		cursor = l.next
	}
	filter, jql, view := l.filter, m.searchJQL, service.View(tab)
	assert.That(seq > 0, "sequence must grow")
	return func() tea.Msg {
		var page service.Page
		var err error
		if view == service.ViewSearch && jql != "" {
			page, err = be.Search(ctx, jql, cursor, pageSize)
		} else {
			page, err = be.SearchView(ctx, view, filter, cursor, pageSize)
		}
		return pageMsg{tab: tab, seq: seq, more: more, page: page, err: err}
	}
}

// loadAll reloads every tab and the open detail screen.
func (m *Model) loadAll() tea.Cmd {
	assert.That(m != nil, "model must not be nil")
	cmds := make([]tea.Cmd, 0, tabCount+1)
	for i := 0; i < tabCount; i++ {
		if service.View(i) == service.ViewSearch && m.searchJQL == "" && !m.lists[i].filter.Active() {
			continue
		}
		cmds = append(cmds, m.loadTab(i, false))
	}
	if d := m.top(); d != nil {
		cmds = append(cmds, m.loadDetail(d.key))
	}
	assert.That(len(cmds) <= tabCount+1, "reload must stay bounded")
	return tea.Batch(cmds...)
}

func (m *Model) loadProgress(keys []string) tea.Cmd {
	assert.That(m != nil, "model must not be nil")
	if len(keys) == 0 {
		return nil
	}
	l := &m.lists[service.ViewEpics]
	m.busy++
	ctx, be, seq := m.ctx, m.be, l.seq
	assert.That(len(keys) <= maxRows, "epic keys must stay bounded")
	return func() tea.Msg {
		prog, err := be.EpicProgress(ctx, keys)
		return progressMsg{seq: seq, prog: prog, err: err}
	}
}

func (m *Model) loadDetail(key string) tea.Cmd {
	assert.That(m != nil && key != "", "model and key must be set")
	m.busy++
	ctx, be := m.ctx, m.be
	assert.That(ctx != nil, "context must be set")
	return func() tea.Msg {
		v, err := be.IssueView(ctx, key)
		return viewMsg{key: key, view: v, err: err}
	}
}

// onResult routes async results.
func (m Model) onResult(msg tea.Msg) (tea.Model, tea.Cmd) {
	assert.That(m.be != nil, "backend must be set")
	assert.That(m.tab >= 0 && m.tab < tabCount, "tab must stay in bounds")
	switch msg := msg.(type) {
	case preparedMsg:
		return m.onPrepared(msg)
	case pageMsg:
		return m.onPage(msg)
	case progressMsg:
		return m.onProgress(msg)
	case viewMsg:
		return m.onView(msg)
	case doneMsg:
		return m.onDone(msg)
	case lagReloadMsg:
		return m, m.loadAll()
	case refreshMsg:
		cmd := m.loadAll()
		return m, tea.Batch(cmd, refreshTick(m.be.Config().TUI.RefreshSeconds))
	default:
		return m.onOther(msg)
	}
}

func (m Model) onPrepared(msg preparedMsg) (tea.Model, tea.Cmd) {
	assert.That(m.be != nil, "backend must be set")
	if msg.err != nil {
		m.setErr("connect", msg.err)
		return m, nil
	}
	m.me, m.sprint = msg.me, msg.sprint
	cmd := m.loadAll()
	assert.That(m.busy >= 0, "busy count must not be negative")
	return m, cmd
}

func (m Model) onPage(msg pageMsg) (tea.Model, tea.Cmd) {
	assert.That(msg.tab >= 0 && msg.tab < tabCount, "tab must stay in bounds")
	m.busy = max(0, m.busy-1)
	l := &m.lists[msg.tab]
	if msg.seq != l.seq {
		return m, nil
	}
	l.loading = false
	if msg.err != nil {
		m.setErr(service.View(msg.tab).Name(), msg.err)
		return m, nil
	}
	if !msg.more {
		l.issues = l.issues[:0]
	}
	room := maxRows - len(l.issues)
	l.issues = append(l.issues, msg.page.Issues[:min(len(msg.page.Issues), room)]...)
	l.next, l.last, l.at = msg.page.Next, msg.page.Last, m.clock.Now()
	m.rebuild(msg.tab)
	assert.That(len(l.issues) <= maxRows, "list must stay bounded")
	if service.View(msg.tab) == service.ViewEpics {
		keys := make([]string, 0, len(l.issues))
		for _, iss := range l.issues {
			keys = append(keys, iss.Key)
		}
		return m, m.loadProgress(keys)
	}
	return m, nil
}

func (m Model) onProgress(msg progressMsg) (tea.Model, tea.Cmd) {
	assert.That(tabCount > int(service.ViewEpics), "epics tab must exist")
	m.busy = max(0, m.busy-1)
	l := &m.lists[service.ViewEpics]
	if msg.seq != l.seq {
		return m, nil
	}
	if msg.err != nil {
		m.setErr("epic progress", msg.err)
		return m, nil
	}
	l.progress = msg.prog
	m.rebuild(int(service.ViewEpics))
	assert.That(l.progress != nil, "progress map must be set")
	return m, nil
}

func (m Model) onDone(msg doneMsg) (tea.Model, tea.Cmd) {
	assert.That(m.be != nil, "backend must be set")
	m.busy = max(0, m.busy-1)
	if msg.err != nil {
		if contentcheck.IsBlocked(msg.err) {
			m.showFindings(msg.err)
			return m, nil
		}
		m.setErr("write", msg.err)
		return m, nil
	}
	cmd := m.setStatus(msg.text+checkNote(msg.report), false)
	if !msg.reload {
		return m, cmd
	}
	assert.That(msg.reload, "reload must be requested")
	return m, tea.Batch(cmd, m.loadAll(), tea.Tick(searchLag, func(time.Time) tea.Msg { return lagReloadMsg{} }))
}

// searchLag is the time that Jira search needs to show a new write.
const searchLag = 2 * time.Second

// lagReloadMsg asks for a second list reload after a write.
type lagReloadMsg struct{}

// checkNote summarizes style warnings of a write that went through.
func checkNote(rep contentcheck.Report) string {
	assert.That(len(rep.Style) < 1<<16, "finding list must stay bounded")
	n := len(rep.Style) + len(rep.Secrets)
	if n == 0 {
		return ""
	}
	assert.That(n > 0, "note needs findings")
	return " · " + itoa(n) + " content check warning(s)"
}
