package tui

import (
	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"

	"github.com/infrashift/mcp-jira/internal/assert"
)

func (m Model) formView() string {
	assert.That(m.overlay == overlayForm, "form view needs a form")
	assert.That(m.w > 0, "width must be positive")
	return ""
}

func (m Model) formKey(k tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	assert.That(m.overlay == overlayForm, "form key needs a form")
	assert.That(k.String() != "", "key must not be empty")
	m.overlay = overlayNone
	return m, nil
}

func (m Model) formActionKey(k tea.KeyPressMsg, key0 string) (tea.Model, tea.Cmd, bool) {
	assert.That(m.overlay == overlayNone, "form actions need no overlay")
	assert.That(key0 != "", "action needs an issue")
	if key.Matches(k, m.keys.DeleteComment) {
		c, ok := m.selectedComment()
		if !ok {
			return m, m.setStatus("Select a comment with ] first", false), true
		}
		m.openConfirm(confirmDeleteComment, "Delete comment on "+key0, short(san(c.Markdown), 200), "delete", key0, c.ID)
		return m, nil, true
	}
	return m, nil, false
}

func (m *Model) openNew(parent string) tea.Cmd {
	assert.That(m != nil, "model must not be nil")
	assert.That(len(parent) < maxLabel, "parent must stay short")
	return nil
}

func (m Model) onFormChoice(purpose int, key0 string, c choice) (tea.Model, tea.Cmd) {
	assert.That(purpose > 0, "purpose must be set")
	assert.That(len(key0) < maxLabel && len(c.value) < 1<<20, "choice must stay bounded")
	return m, nil
}

func (m Model) onFormMsg(msg tea.Msg) (tea.Model, tea.Cmd) {
	assert.That(m.be != nil, "backend must be set")
	assert.That(m.overlay >= overlayNone, "overlay must be valid")
	return m, nil
}
