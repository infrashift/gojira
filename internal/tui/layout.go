package tui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/infrashift/gojira/internal/assert"
	"github.com/infrashift/gojira/internal/service"
	"github.com/infrashift/gojira/internal/styles"
	"github.com/infrashift/gojira/internal/theme"
)

// chromeLines is the height of the header, the tab line, the status bar, and the help line.
const chromeLines = 4

// View draws the screen with the alternate screen and the theme background.
func (m Model) View() tea.View {
	assert.That(m.w >= 0 && m.h >= 0, "size must not be negative")
	v := tea.NewView(m.render())
	v.AltScreen = true
	if m.mouse {
		v.MouseMode = tea.MouseModeCellMotion
	}
	v.WindowTitle = "gojira"
	if bg := m.st.Theme.Background; bg != nil {
		v.BackgroundColor = bg
	}
	assert.That(v.AltScreen, "the TUI must use the alternate screen")
	return v
}

func (m Model) render() string {
	assert.That(m.tab >= 0 && m.tab < tabCount, "tab must stay in bounds")
	if m.w < minWidth || m.h < minHeight {
		msg := fmt.Sprintf("gojira needs a terminal of at least %dx%d (now %dx%d).", minWidth, minHeight, m.w, m.h)
		return lipgloss.NewStyle().Width(max(1, m.w)).Render(msg)
	}
	parts := []string{oneLine(m.headerLine(), m.w), oneLine(m.tabLine(), m.w), m.body(), oneLine(m.statusBar(), m.w), oneLine(m.helpLine(), m.w)}
	out := m.st.App.Width(m.w).Render(lipgloss.JoinVertical(lipgloss.Left, parts...))
	assert.That(len(parts) == 5, "the screen must hold 5 rows")
	return out
}

// oneLine keeps the first line of s and cuts it to w cells. A chrome line
// that wraps pushes the screen past the terminal height.
func oneLine(s string, w int) string {
	assert.That(w > 0, "width must be positive")
	first := s
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		first = s[:i]
	}
	out := ansi.Truncate(first, w, "…")
	assert.That(ansi.StringWidth(out) <= w, "a chrome line must fit the width")
	return out
}

// bodyHeight is the height of the area under the tab line.
func (m Model) bodyHeight() int {
	assert.That(chromeLines == 4, "chrome height must stay 4")
	out := max(1, m.h-chromeLines)
	assert.That(out >= 1, "body height must be positive")
	return out
}

func (m Model) headerLine() string {
	assert.That(m.w > 0, "width must be positive")
	assert.That(m.be != nil, "backend must be set")
	user := san(m.me.DisplayName)
	if user == "" {
		user = "connecting…"
	}
	left := "gojira · " + user
	if p := m.be.Project(); p != "" {
		left += " · " + san(p)
	}
	if m.board.Name != "" {
		left += " · " + san(m.board.Name)
	}
	if m.sprint.Name != "" {
		left += " · " + san(m.sprint.Name)
	}
	right := m.st.Theme.Name
	if m.opts.ReadOnly {
		right = m.st.Badge.Render("READ-ONLY") + " " + right
	}
	gap := max(1, m.w-2-lipgloss.Width(left)-lipgloss.Width(right))
	line := short(left, max(10, m.w-4-lipgloss.Width(right))) + strings.Repeat(" ", gap) + right
	return m.st.Header.Width(m.w).MaxWidth(m.w).Render(line)
}

func (m Model) tabLine() string {
	assert.That(m.w > 0, "width must be positive")
	tabs := m.tabCells()
	assert.That(len(tabs) >= tabCount, "every tab must render")
	return lipgloss.NewStyle().MaxWidth(m.w).Render(lipgloss.JoinHorizontal(lipgloss.Top, tabs...))
}

// tabCells returns one styled cell for each tab, and a last cell for an open issue.
// The mouse code reads the cell widths to find the tab under a click.
func (m Model) tabCells() []string {
	assert.That(m.tab >= 0 && m.tab < tabCount, "tab must stay in bounds")
	tabs := make([]string, 0, tabCount+1)
	for i := 0; i < tabCount; i++ {
		label := fmt.Sprintf("%d %s", i+1, service.View(i).Name())
		if n := len(m.lists[i].issues); n > 0 {
			label += fmt.Sprintf(" (%d)", n)
		}
		if i == m.tab && len(m.stack) == 0 {
			tabs = append(tabs, m.st.TabActive.Render(label))
			continue
		}
		tabs = append(tabs, m.st.TabInactive.Render(label))
	}
	if d := m.top(); d != nil {
		tabs = append(tabs, m.st.TabActive.Render("◂ "+san(d.key)))
	}
	assert.That(len(tabs) >= tabCount, "every tab must render")
	return tabs
}

func (m Model) statusBar() string {
	assert.That(m.w > 0, "width must be positive")
	text := m.status.text
	if text == "" {
		text = m.idleStatus()
	}
	if m.busy > 0 {
		text = m.spin.View() + " " + text
	}
	if m.status.err {
		return m.st.StatusError.Width(m.w).MaxWidth(m.w).Render(short(text, m.w-2))
	}
	assert.That(!m.status.err, "error status uses its own style")
	return m.st.Status.Width(m.w).MaxWidth(m.w).Render(short(text, m.w-2))
}

// idleStatus tells what the TUI shows when no message is active.
func (m Model) idleStatus() string {
	assert.That(m.clock != nil, "clock must be set")
	if m.busy > 0 {
		return "loading…"
	}
	l := m.lists[m.tab]
	out := "synced " + ago(m.clock.Now(), l.at)
	if chips := l.filter.Chips(); len(chips) > 0 {
		out += " · filter " + strings.Join(chips, " ")
	}
	if l.quick != "" {
		out += " · find /" + l.quick
	}
	assert.That(out != "", "idle status must not be empty")
	return out
}

func (m Model) helpLine() string {
	assert.That(m.w > 0, "width must be positive")
	h := m.help
	h.SetWidth(m.w)
	if len(m.stack) > 0 {
		return h.View(m.keys.detailHelp())
	}
	assert.That(len(m.stack) == 0, "list help needs no detail screen")
	return h.View(m.keys.listHelp())
}

// body draws the overlay, the detail screen, or the list tab.
func (m Model) body() string {
	h := m.bodyHeight()
	assert.That(h >= 1, "body height must be positive")
	assert.That(len(m.stack) <= maxStack, "stack must stay bounded")
	if m.overlay != overlayNone {
		return lipgloss.Place(m.w, h, lipgloss.Center, lipgloss.Center, m.overlayView())
	}
	if d := m.top(); d != nil {
		return fit(m.detailBody(d), m.w, h)
	}
	return fit(m.listBody(m.tab), m.w, h)
}

// fit cuts s to h lines of at most w cells, and pads it to h lines.
func fit(s string, w, h int) string {
	assert.That(w <= maxSide && h <= maxSide, "size must stay bounded")
	if w <= 0 || h <= 0 {
		return ""
	}
	lines := strings.Split(s, "\n")
	if len(lines) > h {
		lines = lines[:h]
	}
	out := make([]string, 0, h)
	clip := lipgloss.NewStyle().MaxWidth(w)
	for _, l := range lines {
		out = append(out, clip.Render(l))
	}
	for i := len(out); i < h && i < maxSide; i++ {
		out = append(out, "")
	}
	assert.That(len(out) == h, "fit must return h lines")
	return strings.Join(out, "\n")
}

// resize sets the size of the screen, the tables, and the detail viewports.
func (m *Model) resize(w, h int) {
	assert.That(m != nil, "model must not be nil")
	m.w, m.h = min(max(w, 0), maxSide), min(max(h, 0), maxSide)
	bh := m.bodyHeight()
	for i := range m.lists {
		m.lists[i].table.SetWidth(m.w)
		m.lists[i].table.SetHeight(max(3, bh-2))
		m.rebuild(i)
	}
	for i := range m.stack {
		m.stack[i].vp.SetWidth(m.w)
		m.stack[i].vp.SetHeight(max(3, bh-detailHeadLines))
		m.renderDetail(&m.stack[i])
	}
	assert.That(m.w <= maxSide && m.h <= maxSide, "size must stay bounded")
}

// applyTheme makes t the theme of the TUI and redraws themed content.
func (m *Model) applyTheme(t theme.Theme) {
	assert.That(m != nil, "model must not be nil")
	assert.That(theme.ValidName(t.Name), "applied theme name must be valid")
	m.st = styles.New(t)
	m.help.Styles = m.st.Help
	m.spin.Style = m.st.Accent
	for i := range m.lists {
		m.lists[i].table.SetStyles(m.st.Table)
		m.rebuild(i)
	}
	for i := range m.stack {
		m.renderDetail(&m.stack[i])
	}
}
