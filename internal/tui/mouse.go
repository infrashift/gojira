package tui

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/infrashift/gojira/internal/assert"
)

// Mouse support. A click reads the plain text of the clicked screen line.
// Then it acts on what the line shows: a tab, an issue key, or a chooser
// item. So the hit test stays correct when a table scrolls or a layout changes.
// Options.NoMouse and the config key tui.mouse turn the mouse off, so the
// terminal can select text again.

const (
	// tabLineRow is the screen row of the tab line, under the header.
	tabLineRow = 1
	// bodyTop is the first screen row of the body.
	bodyTop = 2
	// chooserItemGap is the number of rows from the chooser filter line to the first item.
	chooserItemGap = 2
	// wheelLines is the number of lines that one wheel step scrolls an issue screen.
	wheelLines = 3
)

// screenLines returns the plain text of each screen row.
func (m Model) screenLines() []string {
	assert.That(m.w > 0 && m.h > 0, "the screen must have a size")
	lines := strings.Split(ansi.Strip(m.render()), "\n")
	assert.That(len(lines) >= 1, "the screen must have a row")
	return lines
}

// onClick routes a left click to the chooser, the tab line, the issue screen, or the list.
func (m Model) onClick(msg tea.MouseClickMsg) (tea.Model, tea.Cmd) {
	assert.That(m.tab >= 0 && m.tab < tabCount, "tab must stay in bounds")
	mo := msg.Mouse()
	if !m.mouse || mo.Button != tea.MouseLeft || m.w < minWidth || m.h < minHeight {
		return m, nil
	}
	lines := m.screenLines()
	if mo.Y < 0 || mo.Y >= len(lines) {
		return m, nil
	}
	assert.That(mo.Y < len(lines), "the click row must be on the screen")
	switch {
	case m.overlay == overlayChooser:
		return m.clickChooser(lines, mo.Y)
	case m.overlay != overlayNone:
		return m, nil
	case mo.Y == tabLineRow:
		return m.clickTab(mo.X)
	case mo.Y < bodyTop:
		return m, nil
	case len(m.stack) > 0:
		return m.clickDetail(lines[mo.Y])
	}
	return m.clickRow(lines[mo.Y])
}

// clickTab switches to the tab under column x. A click on the open issue cell does nothing.
func (m Model) clickTab(x int) (tea.Model, tea.Cmd) {
	assert.That(m.overlay == overlayNone, "a tab click needs no overlay")
	left := 0
	for i, cell := range m.tabCells() {
		right := left + lipgloss.Width(cell)
		if x >= left && x < right {
			if i < tabCount {
				m.stack, m.tab = m.stack[:0], i
			}
			return m, nil
		}
		left = right
	}
	assert.That(left >= 0, "tab cells must have a width")
	return m, nil
}

// clickRow selects the issue on the clicked row. A click on the selected row opens it.
func (m Model) clickRow(line string) (tea.Model, tea.Cmd) {
	assert.That(len(m.stack) == 0, "a row click needs the list")
	fields := strings.Fields(line)
	if len(fields) == 0 {
		return m, nil
	}
	l := &m.lists[m.tab]
	for i, row := range l.table.Rows() {
		if len(row) == 0 || row[0] != fields[0] {
			continue
		}
		if i == l.table.Cursor() {
			return m, m.openDetail(row[0])
		}
		l.table.SetCursor(i)
		return m, m.maybeMore()
	}
	assert.That(l.table.Cursor() >= 0, "cursor must not be negative")
	return m, nil
}

// clickDetail opens a child issue whose key shows on the clicked line of an issue screen.
func (m Model) clickDetail(line string) (tea.Model, tea.Cmd) {
	d := m.top()
	assert.That(d != nil, "a detail click needs an issue screen")
	for _, f := range strings.Fields(line) {
		for _, ch := range d.view.Children {
			if ch.Key != "" && f == ch.Key {
				return m, m.openDetail(ch.Key)
			}
		}
	}
	assert.That(len(m.stack) > 0, "the issue screen must stay open")
	return m, nil
}

// clickChooser picks the chooser item on the clicked row. The items start
// two rows under the filter line of the dialog.
func (m Model) clickChooser(lines []string, y int) (tea.Model, tea.Cmd) {
	assert.That(m.overlay == overlayChooser, "a chooser click needs a chooser")
	filterRow := -1
	for i := bodyTop; i < len(lines) && i < bodyTop+m.bodyHeight(); i++ {
		if strings.Contains(lines[i], m.chooser.filter.Prompt) {
			filterRow = i
			break
		}
	}
	if filterRow < 0 {
		return m, nil
	}
	c := &m.chooser
	first := c.firstShown()
	j := y - filterRow - chooserItemGap
	if j < 0 || j >= maxChooserRows || first+j >= len(c.shown) {
		return m, nil
	}
	c.cursor = first + j
	assert.That(c.cursor < len(c.shown), "the clicked item must be shown")
	return m.pickChoice()
}

// onWheel scrolls the issue screen, moves the list cursor, or moves the
// cursor of a chooser or the theme picker.
func (m Model) onWheel(msg tea.MouseWheelMsg) (tea.Model, tea.Cmd) {
	assert.That(m.tab >= 0 && m.tab < tabCount, "tab must stay in bounds")
	if !m.mouse {
		return m, nil
	}
	down := msg.Button == tea.MouseWheelDown
	switch m.overlay {
	case overlayChooser, overlayTheme:
		code := tea.KeyUp
		if down {
			code = tea.KeyDown
		}
		return m.onKey(tea.KeyPressMsg{Code: code})
	case overlayNone:
	default:
		return m, nil
	}
	if d := m.top(); d != nil {
		if down {
			d.vp.ScrollDown(wheelLines)
		} else {
			d.vp.ScrollUp(wheelLines)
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
