package tui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/infrashift/mcp-jira/internal/assert"
	"github.com/infrashift/mcp-jira/internal/config"
	"github.com/infrashift/mcp-jira/internal/sanitize"
	"github.com/infrashift/mcp-jira/internal/theme"
)

const maxPickerRows = 14

type pickerState struct {
	cursor int
	before theme.Theme
}

func (m Model) openPicker() (tea.Model, tea.Cmd) {
	assert.That(m.set.Len() > 0, "theme set must not be empty")
	m.picker = pickerState{
		cursor: max(0, m.set.Index(m.st.Theme.Name)),
		before: m.st.Theme,
	}
	m.overlay = overlayTheme
	assert.That(m.overlay == overlayTheme, "overlay must switch to theme picker")
	return m, loadThemesCmd(m.opts.Paths.Themes)
}

func (m Model) onThemes(msg themesMsg) (tea.Model, tea.Cmd) {
	assert.That(maxPickerRows > 0, "maxPickerRows must stay positive")
	m.set = theme.NewSet(msg.themes)
	if i := m.set.Index(m.st.Theme.Name); i >= 0 {
		m.picker.cursor = i
	}
	if len(msg.errs) > 0 {
		m.setErr("themes", fmt.Errorf("%d theme file(s) failed: %s", len(msg.errs), sanitize.SingleLine(msg.errs[0].Error())))
	}
	assert.That(m.set.Len() >= 10, "reloaded theme set must include built-ins")
	return m, nil
}

func (m Model) pickerKey(k tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	assert.That(m.overlay == overlayTheme, "pickerKey requires theme overlay")
	switch k.String() {
	case "esc":
		m.applyTheme(m.picker.before)
		m.overlay = overlayNone
		return m, nil
	case "enter":
		m.overlay = overlayNone
		m.pinned = true
		return m, saveThemeCmd(m.opts.Paths.File, m.st.Theme.Name)
	case "up", "k":
		n := max(1, m.set.Len())
		m.picker.cursor = (m.picker.cursor - 1 + n) % n
	case "down", "j":
		n := max(1, m.set.Len())
		m.picker.cursor = (m.picker.cursor + 1) % n
	default:
		return m, nil
	}
	m.applyTheme(m.set.At(m.picker.cursor))
	assert.That(theme.ValidName(m.st.Theme.Name), "previewed theme must be valid")
	return m, nil
}

func (m Model) cycleTheme() (tea.Model, tea.Cmd) {
	assert.That(m.set.Len() > 0, "theme set must not be empty")
	next := m.set.At(m.set.Index(m.st.Theme.Name) + 1)
	m.applyTheme(next)
	m.pinned = true
	assert.That(m.st.Theme.Name == next.Name, "cycled theme must become active")
	return m, saveThemeCmd(m.opts.Paths.File, next.Name)
}

func (m Model) onThemeSaved(msg themeSavedMsg) (tea.Model, tea.Cmd) {
	assert.That(msg.name != "" || msg.err != nil, "theme save result must have name or error")
	if msg.err != nil {
		m.setErr("save theme", msg.err)
		return m, nil
	}
	cmd := m.setStatus("Saved theme "+sanitize.SingleLine(msg.name)+" to "+sanitize.SingleLine(m.opts.Paths.File), false)
	assert.That(!m.status.err, "successful save clears the error")
	return m, cmd
}

func (m Model) pickerView() string {
	assert.That(m.set.Len() > 0, "theme set must not be empty")
	n := m.set.Len()
	first := max(0, min(m.picker.cursor-maxPickerRows/2, n-maxPickerRows))
	var b strings.Builder
	b.WriteString(m.st.Title.Render("Theme Picker") + "\n\n")
	for j := 0; j < maxPickerRows; j++ {
		i := first + j
		if i >= n {
			break
		}
		t := m.set.At(i)
		src := "file"
		if t.Source == theme.SourceBuiltin {
			src = "built-in"
		}
		if i == m.picker.cursor {
			b.WriteString(m.st.Selected.Render("> "+t.Name) + " " + m.st.Muted.Render(src) + "\n")
			continue
		}
		fmt.Fprintf(&b, "  %-18s %s\n", t.Name, m.st.Muted.Render(src))
	}
	swatch := strings.Join([]string{
		m.st.Accent.Render("accent"), m.st.OK.Render("ok"), m.st.Warn.Render("warn"),
		m.st.Danger.Render("danger"), m.st.Info.Render("info"), m.st.Muted.Render("muted"),
	}, " ")
	b.WriteString("\n" + swatch + "\n\n")
	b.WriteString(m.st.Muted.Render("j/k preview | enter save | esc cancel") + "\n")
	b.WriteString(m.st.Muted.Render("dir: " + sanitize.SingleLine(m.opts.Paths.Themes)))
	assert.That(b.Len() > 0, "picker view text must not be empty")
	return m.st.Dialog.Render(b.String())
}

func loadThemesCmd(dir string) tea.Cmd {
	assert.That(theme.MaxFiles > 0, "theme MaxFiles must stay positive")
	assert.That(theme.MaxFileSize > 0, "theme MaxFileSize must stay positive")
	return func() tea.Msg {
		ts, errs := theme.LoadDir(dir)
		return themesMsg{themes: ts, errs: errs}
	}
}

func saveThemeCmd(path, name string) tea.Cmd {
	assert.That(name != "", "saved theme name must not be empty")
	assert.That(path != "", "saved config path must not be empty")
	return func() tea.Msg {
		return themeSavedMsg{name: name, err: config.SaveTheme(path, name)}
	}
}

type (
	themesMsg struct {
		themes []theme.Theme
		errs   []error
	}
	themeSavedMsg struct {
		name string
		err  error
	}
)
