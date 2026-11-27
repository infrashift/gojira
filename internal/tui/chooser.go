package tui

import (
	"fmt"
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"

	"github.com/infrashift/gojira/internal/assert"
	"github.com/infrashift/gojira/jiraclient"
)

// Chooser purposes. The purpose decides what a choice does.
const (
	chooseGoto = iota + 1
	chooseTransition
	chooseAssignee
	chooseSprint
	chooseParent
	chooseCopy
	chooseSaved
	chooseNew
	chooseComment
	chooseBoard
	chooseFilterAssignee
	chooseFilterStatus
	chooseFilterSprint
	chooseFilterType
	chooseFilterMenu
)

const (
	maxChoices     = 1000
	maxChooserRows = 14
)

// choice is one row of a chooser.
type choice struct {
	label string
	hint  string
	value string
}

// chooserState is a filterable list of choices in a dialog.
type chooserState struct {
	purpose int
	title   string
	key     string
	items   []choice
	shown   []int
	cursor  int
	filter  textinput.Model
}

// choicesMsg opens a chooser with choices that a Jira read returned.
type choicesMsg struct {
	purpose int
	title   string
	key     string
	items   []choice
	trs     []jiraclient.Transition
	err     error
}

// openChooser shows a chooser for purpose over the current screen.
func (m *Model) openChooser(purpose int, title, key string, items []choice) {
	assert.That(m != nil && purpose > 0, "model and purpose must be valid")
	if len(items) > maxChoices {
		items = items[:maxChoices]
	}
	ti := textinput.New()
	ti.Prompt = "filter: "
	ti.CharLimit = 64
	ti.Focus()
	m.chooser = chooserState{purpose: purpose, title: title, key: key, items: items, filter: ti}
	m.chooser.refilter()
	m.overlay = overlayChooser
	assert.That(len(m.chooser.items) <= maxChoices, "choices must stay bounded")
}

func (c *chooserState) refilter() {
	assert.That(c != nil, "chooser must not be nil")
	needle := strings.ToLower(strings.TrimSpace(c.filter.Value()))
	c.shown = c.shown[:0]
	for i, it := range c.items {
		if needle == "" || strings.Contains(strings.ToLower(it.label+" "+it.hint), needle) {
			c.shown = append(c.shown, i)
		}
	}
	c.cursor = min(c.cursor, max(len(c.shown)-1, 0))
	assert.That(len(c.shown) <= len(c.items), "shown choices must not exceed choices")
}

// chooserKey handles keys while a chooser shows.
func (m Model) chooserKey(k tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	assert.That(m.overlay == overlayChooser, "chooser key needs a chooser")
	c := &m.chooser
	switch k.String() {
	case "esc":
		m.overlay = overlayNone
		return m, nil
	case "up", "ctrl+p":
		c.cursor = max(0, c.cursor-1)
		return m, nil
	case "down", "ctrl+n":
		c.cursor = min(max(len(c.shown)-1, 0), c.cursor+1)
		return m, nil
	case "enter":
		return m.pickChoice()
	}
	var cmd tea.Cmd
	c.filter, cmd = c.filter.Update(k)
	c.refilter()
	assert.That(c.cursor >= 0, "cursor must not be negative")
	return m, cmd
}

// pickChoice closes the chooser and acts on the choice at the cursor.
func (m Model) pickChoice() (tea.Model, tea.Cmd) {
	assert.That(m.overlay == overlayChooser, "a pick needs a chooser")
	c := m.chooser
	if c.cursor < 0 || c.cursor >= len(c.shown) {
		return m, nil
	}
	picked := c.items[c.shown[c.cursor]]
	m.overlay = overlayNone
	assert.That(picked.value != "" || picked.label != "", "a choice must have a label or a value")
	return m.onChoice(c.purpose, c.key, picked)
}

// firstShown returns the index in shown of the first row that the dialog draws.
func (c chooserState) firstShown() int {
	assert.That(c.cursor >= 0, "cursor must not be negative")
	out := max(0, min(c.cursor-maxChooserRows/2, len(c.shown)-maxChooserRows))
	assert.That(out >= 0 && out <= max(0, len(c.shown)-1), "the first row must stay in bounds")
	return out
}

// chooserView draws the chooser dialog.
func (m Model) chooserView() string {
	assert.That(m.overlay == overlayChooser, "chooser view needs a chooser")
	c := m.chooser
	var b strings.Builder
	b.WriteString(m.st.Title.Render(c.title) + "\n\n" + c.filter.View() + "\n\n")
	first := c.firstShown()
	width := min(max(40, m.w-12), 100)
	for j := 0; j < maxChooserRows && first+j < len(c.shown); j++ {
		it := c.items[c.shown[first+j]]
		line := short(it.label, width-len(it.hint)-4)
		if it.hint != "" {
			line += "  " + m.st.Muted.Render(it.hint)
		}
		if first+j == c.cursor {
			b.WriteString(m.st.Selected.Render("› "+line) + "\n")
			continue
		}
		b.WriteString("  " + line + "\n")
	}
	if len(c.shown) == 0 {
		b.WriteString(m.st.Muted.Render("(no match)") + "\n")
	}
	b.WriteString("\n" + m.st.Muted.Render(fmt.Sprintf("%d/%d · ↑/↓ move · enter pick · esc cancel", len(c.shown), len(c.items))))
	assert.That(b.Len() > 0, "chooser text must not be empty")
	return m.st.Dialog.Width(width + 6).Render(b.String())
}
