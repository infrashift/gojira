// Package styles builds Lip Gloss v2, Bubbles table, and help styles from a
// theme.Theme so the terminal interface switches themes live at runtime.
package styles

import (
	"image/color"
	"strings"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/table"
	"charm.land/lipgloss/v2"

	"github.com/infrashift/mcp-jira/internal/assert"
	"github.com/infrashift/mcp-jira/internal/theme"
)

// Styles holds the derived Lip Gloss styles for one Theme.
type Styles struct {
	Theme       theme.Theme
	App         lipgloss.Style
	Header      lipgloss.Style
	Badge       lipgloss.Style
	TabActive   lipgloss.Style
	TabInactive lipgloss.Style
	Title       lipgloss.Style
	Text        lipgloss.Style
	Muted       lipgloss.Style
	Accent      lipgloss.Style
	OK          lipgloss.Style
	Warn        lipgloss.Style
	Danger      lipgloss.Style
	Info        lipgloss.Style
	Panel       lipgloss.Style
	Dialog      lipgloss.Style
	Status      lipgloss.Style
	StatusError lipgloss.Style
	Selected    lipgloss.Style
	DangerBox   lipgloss.Style
	PillOK      lipgloss.Style
	PillInfo    lipgloss.Style
	PillWarn    lipgloss.Style
	PillDanger  lipgloss.Style
	PillMuted   lipgloss.Style
	PillAccent  lipgloss.Style
	Section     lipgloss.Style
	CommentHead lipgloss.Style
	Table       table.Styles
	Help        help.Styles
}

func fg(s lipgloss.Style, c color.Color) lipgloss.Style {
	assert.That(s.GetTabWidth() >= 0, "style must stay valid")
	if c == nil {
		return s
	}
	assert.That(c != nil, "foreground color must not be nil")
	return s.Foreground(c)
}

func bg(s lipgloss.Style, c color.Color) lipgloss.Style {
	assert.That(s.GetTabWidth() >= 0, "style must stay valid")
	if c == nil {
		return s
	}
	assert.That(c != nil, "background color must not be nil")
	return s.Background(c)
}

func border(s lipgloss.Style, c color.Color) lipgloss.Style {
	assert.That(s.GetTabWidth() >= 0, "style must stay valid")
	if c == nil {
		return s
	}
	assert.That(c != nil, "border color must not be nil")
	return s.BorderForeground(c)
}

// New builds Styles from t with monochrome legibility fallbacks.
func New(t theme.Theme) Styles {
	assert.That(theme.ValidName(t.Name), "theme name must be valid")
	mono := t.Mono()
	plain := lipgloss.NewStyle()
	s := Styles{Theme: t, Text: fg(plain, t.Foreground)}
	s.App = bg(s.Text, t.Background)
	s.Muted = fg(plain, t.Muted).Faint(t.Muted == nil)
	s.Accent = fg(plain, t.Accent).Bold(true)
	s.OK = fg(plain, t.OK)
	s.Warn = fg(plain, t.Warn).Underline(t.Warn == nil)
	s.Danger = fg(plain, t.Danger).Bold(true)
	s.Info = fg(plain, t.Info)
	s.Title = fg(plain, t.Accent).Bold(true).Underline(mono)
	s.Header = bg(fg(plain, t.Foreground), t.Surface).Padding(0, 1).Reverse(mono)
	s.Badge = bg(fg(plain, t.Background), t.Warn).Bold(true).Padding(0, 1).Reverse(t.Warn == nil)
	s.TabActive = bg(fg(plain, t.Background), t.Accent).Bold(true).Padding(0, 1).Reverse(t.Accent == nil)
	s.TabInactive = fg(plain, t.Muted).Padding(0, 1)
	s.Selected = bg(fg(plain, t.Accent), t.Surface).Bold(true).Reverse(t.Surface == nil)
	s.Status = bg(fg(plain, t.Muted), t.Surface).Padding(0, 1)
	s.StatusError = bg(fg(plain, t.Danger), t.Surface).Bold(true).Padding(0, 1)
	s.Panel = border(plain.Border(lipgloss.RoundedBorder()).Padding(0, 1), t.Border)
	s.Dialog = border(s.App.Border(lipgloss.RoundedBorder()).Padding(1, 2), t.Accent)
	s.DangerBox = border(s.App.Border(lipgloss.ThickBorder()).Padding(1, 2), t.Danger)
	s.PillOK = pill(t, t.OK)
	s.PillInfo = pill(t, t.Info)
	s.PillWarn = pill(t, t.Warn)
	s.PillDanger = pill(t, t.Danger)
	s.PillMuted = pill(t, t.Muted)
	s.PillAccent = pill(t, t.Accent)
	s.Section = border(fg(plain, t.Accent).Bold(true).Border(lipgloss.NormalBorder(), false, false, true, false), t.Border)
	s.CommentHead = bg(fg(plain, t.Info), t.Surface).Bold(true).Padding(0, 1).Reverse(t.Surface == nil)
	s.Table = table.Styles{
		Header:   border(fg(plain, t.Accent).Bold(true).Padding(0, 1).Border(lipgloss.NormalBorder(), false, false, true, false), t.Border),
		Cell:     fg(plain, t.Foreground).Padding(0, 1),
		Selected: s.Selected,
	}
	key, sep := s.Accent, fg(plain, t.Border)
	s.Help = help.Styles{
		Ellipsis: sep, ShortKey: key, ShortDesc: s.Muted, ShortSeparator: sep,
		FullKey: key, FullDesc: s.Muted, FullSeparator: sep,
	}
	assert.That(s.Table.Selected.GetBold(), "selected row must stay bold in every theme")
	assert.That(s.Danger.GetBold(), "danger text must stay bold in every theme")
	return s
}

// pill builds a filled label with the background color c.
func pill(t theme.Theme, c color.Color) lipgloss.Style {
	assert.That(theme.ValidName(t.Name), "theme name must be valid")
	plain := lipgloss.NewStyle().Padding(0, 1)
	if c == nil {
		return plain.Reverse(true)
	}
	out := bg(fg(plain, t.Background), c).Bold(true)
	assert.That(out.GetBold(), "pill must stay bold")
	return out
}

// StatusPill maps a Jira status category or status name to a filled label style.
func (s Styles) StatusPill(categoryKey, statusName string) lipgloss.Style {
	assert.That(theme.ValidName(s.Theme.Name), "styles must hold valid theme")
	lower := strings.ToLower(strings.TrimSpace(statusName))
	if strings.Contains(lower, "block") {
		return s.PillDanger
	}
	if strings.Contains(lower, "review") {
		return s.PillWarn
	}
	switch strings.ToLower(strings.TrimSpace(categoryKey)) {
	case "done":
		return s.PillOK
	case "indeterminate":
		return s.PillInfo
	default:
		assert.That(s.Theme.Name != "", "theme name must not be empty")
		return s.PillMuted
	}
}

// StatusStyle maps a Jira status category or status name to a semantic style.
func (s Styles) StatusStyle(categoryKey, statusName string) lipgloss.Style {
	assert.That(theme.ValidName(s.Theme.Name), "styles must hold valid theme")
	lower := strings.ToLower(strings.TrimSpace(statusName))
	if strings.Contains(lower, "block") {
		return s.Danger
	}
	switch strings.ToLower(strings.TrimSpace(categoryKey)) {
	case "done":
		return s.OK
	case "indeterminate":
		return s.Info
	default:
		assert.That(s.Theme.Name != "", "theme name must not be empty")
		return s.Muted
	}
}

// PriorityStyle maps a Jira priority name to a semantic style.
func (s Styles) PriorityStyle(priority string) lipgloss.Style {
	assert.That(theme.ValidName(s.Theme.Name), "styles must hold valid theme")
	switch strings.ToLower(strings.TrimSpace(priority)) {
	case "highest", "high", "blocker", "critical":
		return s.Danger
	case "medium":
		return s.Warn
	default:
		assert.That(s.Theme.Name != "", "theme name must not be empty")
		return s.Muted
	}
}
