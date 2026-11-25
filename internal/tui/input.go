package tui

import (
	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"

	"github.com/infrashift/mcp-jira/internal/assert"
	"github.com/infrashift/mcp-jira/internal/jira"
	"github.com/infrashift/mcp-jira/internal/service"
)

// onKey routes a key to the overlay, the detail screen, or the list.
func (m Model) onKey(k tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	assert.That(m.tab >= 0 && m.tab < tabCount, "tab must stay in bounds")
	if k.String() == "ctrl+c" {
		return m, tea.Quit
	}
	switch m.overlay {
	case overlayHelp:
		m.overlay = overlayNone
		return m, nil
	case overlayTheme:
		return m.pickerKey(k)
	case overlayChooser:
		return m.chooserKey(k)
	case overlayConfirm:
		return m.confirmKey(k)
	case overlayPrompt:
		return m.promptKey(k)
	case overlayForm:
		return m.formKey(k)
	case overlayPreview:
		return m.previewKey(k)
	}
	if len(m.stack) > 0 {
		if next, cmd, done := m.detailKey(k); done {
			return next, cmd
		}
	}
	if next, cmd, done := m.globalKey(k); done {
		return next, cmd
	}
	if next, cmd, done := m.actionKey(k); done {
		return next, cmd
	}
	assert.That(m.overlay == overlayNone, "list keys need no overlay")
	return m.listKey(k)
}

// globalKey handles keys that work on every screen.
func (m Model) globalKey(k tea.KeyPressMsg) (tea.Model, tea.Cmd, bool) {
	assert.That(m.overlay == overlayNone, "global keys need no overlay")
	switch {
	case key.Matches(k, m.keys.Quit):
		return m, tea.Quit, true
	case key.Matches(k, m.keys.Help):
		m.overlay = overlayHelp
		return m, nil, true
	case key.Matches(k, m.keys.Theme):
		next, cmd := m.openPicker()
		return next, cmd, true
	case key.Matches(k, m.keys.CycleTheme):
		next, cmd := m.cycleTheme()
		return next, cmd, true
	case key.Matches(k, m.keys.Board):
		return m, m.cmdBoards(), true
	case key.Matches(k, m.keys.Tabs):
		m.stack = m.stack[:0]
		m.tab = int(k.String()[0] - '1')
		return m, nil, true
	case key.Matches(k, m.keys.Next), key.Matches(k, m.keys.Prev):
		step := 1
		if key.Matches(k, m.keys.Prev) {
			step = tabCount - 1
		}
		m.stack = m.stack[:0]
		m.tab = (m.tab + step) % tabCount
		return m, nil, true
	}
	assert.That(m.tab >= 0, "tab must not be negative")
	return m, nil, false
}

// listKey handles keys of the list tabs.
func (m Model) listKey(k tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	assert.That(len(m.stack) == 0, "list keys need no detail screen")
	l := &m.lists[m.tab]
	switch {
	case key.Matches(k, m.keys.Open):
		iss, ok := m.selected()
		if !ok {
			return m, nil
		}
		return m, m.openDetail(iss.Key)
	case key.Matches(k, m.keys.Refresh):
		return m, m.loadAll()
	case key.Matches(k, m.keys.More):
		if l.last || l.next == "" {
			return m, m.setStatus("No more pages", false)
		}
		return m, m.loadTab(m.tab, true)
	case key.Matches(k, m.keys.Top):
		l.table.GotoTop()
		return m, nil
	case key.Matches(k, m.keys.Bottom):
		l.table.GotoBottom()
		return m, m.maybeMore()
	case key.Matches(k, m.keys.Quick):
		return m, m.openPrompt(promptQuick, "Find in "+service.View(m.tab).Name(), "", l.quick)
	case key.Matches(k, m.keys.JQL):
		return m, m.openPrompt(promptJQL, "JQL search", "", m.searchJQL)
	case key.Matches(k, m.keys.Saved):
		return m, m.cmdSavedQueries()
	case key.Matches(k, m.keys.Filter):
		return m, m.openFilterMenu()
	case key.Matches(k, m.keys.ClearFilter):
		l.filter, l.quick = jira.IssueFilter{}, ""
		m.rebuild(m.tab)
		return m, m.loadTab(m.tab, false)
	}
	var cmd tea.Cmd
	l.table, cmd = l.table.Update(k)
	assert.That(l.table.Cursor() >= 0, "cursor must not be negative")
	return m, tea.Batch(cmd, m.maybeMore())
}

// actionKey handles issue actions that work on the list and the detail screen.
func (m Model) actionKey(k tea.KeyPressMsg) (tea.Model, tea.Cmd, bool) {
	assert.That(m.overlay == overlayNone, "action keys need no overlay")
	assert.That(m.tab >= 0 && m.tab < tabCount, "tab must stay in bounds")
	key0, summary, ok := m.target()
	switch {
	case key.Matches(k, m.keys.New):
		return m, m.openNew(key0), true
	case !ok:
		return m, nil, false
	case key.Matches(k, m.keys.Transition):
		return m, m.cmdTransitions(key0), true
	case key.Matches(k, m.keys.Assign):
		return m, m.openPrompt(promptUserSearch, "Assign "+key0+": search users (empty lists all)", key0, ""), true
	case key.Matches(k, m.keys.AssignMe):
		return m, m.cmdAssign(key0, "me"), true
	case key.Matches(k, m.keys.Sprint):
		return m, m.cmdSprintChoices(key0), true
	case key.Matches(k, m.keys.Parent):
		return m, m.cmdParentChoices(key0), true
	case key.Matches(k, m.keys.Copy):
		m.openCopy(key0, summary)
		return m, nil, true
	case key.Matches(k, m.keys.Browser):
		return m, m.cmdBrowser(m.be.URL(key0)), true
	case key.Matches(k, m.keys.Glow):
		return m, m.cmdGlow(key0), true
	case key.Matches(k, m.keys.Delete):
		m.openConfirm(confirmDeleteIssue, "Delete "+key0, "This deletes the issue and its subtasks in Jira.", key0, key0, "")
		return m, nil, true
	}
	return m.formActionKey(k, key0)
}
