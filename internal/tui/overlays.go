package tui

import (
	"errors"
	"fmt"
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"

	"github.com/infrashift/gojira/internal/assert"
	"github.com/infrashift/gojira/internal/contentcheck"
)

// Purposes of the verify box.
const (
	confirmInfo = iota + 1
	confirmDeleteIssue
	confirmDeleteComment
)

// Prompt purposes.
const (
	promptJQL = iota + 1
	promptQuick
	promptUserSearch
	promptFilterText
)

const maxFindingLines = 12

// confirmState is a DangerBox that asks the user to type a phrase.
type confirmState struct {
	purpose int
	title   string
	body    string
	want    string
	key, id string
	input   textinput.Model
}

// promptState is a one-line text prompt.
type promptState struct {
	purpose int
	title   string
	key     string
	input   textinput.Model
}

func (m *Model) openConfirm(purpose int, title, body, want, key, id string) {
	assert.That(m != nil && purpose > 0, "model and purpose must be valid")
	ti := textinput.New()
	ti.Prompt = "> "
	ti.CharLimit = 64
	ti.Focus()
	m.confirm = confirmState{purpose: purpose, title: title, body: body, want: want, key: key, id: id, input: ti}
	m.overlay = overlayConfirm
	assert.That(m.overlay == overlayConfirm, "confirm must open")
}

// showFindings opens an info box with the findings of a blocked write.
func (m *Model) showFindings(err error) {
	assert.That(m != nil && err != nil, "model and error must be set")
	var be *contentcheck.BlockedError
	if !errors.As(err, &be) {
		m.setErr("content check", err)
		return
	}
	var b strings.Builder
	b.WriteString(san(be.Reason) + "\n\n")
	all := append(append([]contentcheck.Finding{}, be.Report.Secrets...), be.Report.Style...)
	for i, f := range all {
		if i >= maxFindingLines {
			fmt.Fprintf(&b, "… %d more\n", len(all)-i)
			break
		}
		fmt.Fprintf(&b, "%s %s line %d: %s\n", san(f.Tool), san(f.RuleID), f.Line, short(san(f.Message), 90))
	}
	for _, e := range be.Report.Errors {
		b.WriteString("error: " + san(e) + "\n")
	}
	for _, w := range be.Report.Warnings {
		b.WriteString("note: " + san(w) + "\n")
	}
	m.openConfirm(confirmInfo, "Write blocked by content checks", b.String(), "", "", "")
	assert.That(m.overlay == overlayConfirm, "info box must open")
}

func (m Model) confirmKey(k tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	assert.That(m.overlay == overlayConfirm, "confirm key needs a confirm box")
	c := &m.confirm
	if k.String() == "esc" || (c.purpose == confirmInfo && (k.String() == "enter" || k.String() == "q")) {
		m.overlay = overlayNone
		return m, nil
	}
	if k.String() == "enter" {
		if strings.TrimSpace(c.input.Value()) != c.want {
			return m, m.setStatus("Type "+c.want+" to confirm", true)
		}
		m.overlay = overlayNone
		return m.onConfirmed(*c)
	}
	var cmd tea.Cmd
	c.input, cmd = c.input.Update(k)
	assert.That(c.purpose > 0, "confirm purpose must be set")
	return m, cmd
}

func (m Model) confirmView() string {
	assert.That(m.overlay == overlayConfirm, "confirm view needs a confirm box")
	c := m.confirm
	width := min(max(44, m.w-12), 96)
	body := m.st.Danger.Render(c.title) + "\n\n" + c.body
	if c.purpose == confirmInfo {
		body += "\n" + m.st.Muted.Render("enter or esc close")
		return m.st.DangerBox.Width(width).Render(body)
	}
	body += "\n\nType " + m.st.Accent.Render(c.want) + " to confirm.\n\n" + c.input.View() + "\n\n" + m.st.Muted.Render("enter confirm · esc cancel")
	assert.That(c.want != "", "a confirm phrase must be set")
	return m.st.DangerBox.Width(width).Render(body)
}

func (m *Model) openPrompt(purpose int, title, key, value string) tea.Cmd {
	assert.That(m != nil && purpose > 0, "model and purpose must be valid")
	ti := textinput.New()
	ti.Prompt = "> "
	ti.CharLimit = 1024
	ti.SetWidth(min(max(30, m.w-20), 100))
	ti.SetValue(value)
	m.prompt = promptState{purpose: purpose, title: title, key: key, input: ti}
	m.overlay = overlayPrompt
	assert.That(m.overlay == overlayPrompt, "prompt must open")
	return m.prompt.input.Focus()
}

func (m Model) promptKey(k tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	assert.That(m.overlay == overlayPrompt, "prompt key needs a prompt")
	p := &m.prompt
	switch k.String() {
	case "esc":
		m.overlay = overlayNone
		return m, nil
	case "enter":
		m.overlay = overlayNone
		return m.onPrompt(p.purpose, p.key, strings.TrimSpace(p.input.Value()))
	}
	var cmd tea.Cmd
	p.input, cmd = p.input.Update(k)
	assert.That(p.purpose > 0, "prompt purpose must be set")
	return m, cmd
}

func (m Model) promptView() string {
	assert.That(m.overlay == overlayPrompt, "prompt view needs a prompt")
	p := m.prompt
	body := m.st.Title.Render(p.title) + "\n\n" + p.input.View() + "\n\n" + m.st.Muted.Render("enter apply (empty clears) · esc cancel")
	assert.That(body != "", "prompt body must not be empty")
	return m.st.Dialog.Width(min(max(44, m.w-12), 110)).Render(body)
}

func (m Model) helpView() string {
	assert.That(m.overlay == overlayHelp, "help view needs the help overlay")
	h := m.help
	h.ShowAll = true
	h.SetWidth(min(m.w-8, 140))
	keys := m.keys.listHelp()
	title := "Keys"
	if len(m.stack) > 0 {
		keys, title = m.keys.detailHelp(), "Keys on the issue screen"
	}
	body := m.st.Title.Render(title) + "\n\n" + h.View(keys) + "\n\n" + m.st.Muted.Render("any key closes")
	assert.That(body != "", "help body must not be empty")
	return m.st.Dialog.Render(body)
}

// overlayView draws the active overlay.
func (m Model) overlayView() string {
	assert.That(m.overlay != overlayNone, "overlay view needs an overlay")
	switch m.overlay {
	case overlayTheme:
		return m.pickerView()
	case overlayChooser:
		return m.chooserView()
	case overlayConfirm:
		return m.confirmView()
	case overlayPrompt:
		return m.promptView()
	case overlayForm:
		return m.formView()
	case overlayPreview:
		return m.previewView()
	default:
		assert.That(m.overlay == overlayHelp, "the last overlay must be help")
		return m.helpView()
	}
}
