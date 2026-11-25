package form

import (
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/infrashift/mcp-jira/internal/templates"
)

// press returns the key press message for a key name.
func press(name string) tea.KeyPressMsg {
	switch name {
	case "tab":
		return tea.KeyPressMsg{Code: tea.KeyTab}
	case "shift+tab":
		return tea.KeyPressMsg{Code: tea.KeyTab, Mod: tea.ModShift}
	case "enter":
		return tea.KeyPressMsg{Code: tea.KeyEnter}
	case "esc":
		return tea.KeyPressMsg{Code: tea.KeyEscape}
	case "up":
		return tea.KeyPressMsg{Code: tea.KeyUp}
	case "down":
		return tea.KeyPressMsg{Code: tea.KeyDown}
	case "space":
		return tea.KeyPressMsg{Code: tea.KeySpace, Text: " "}
	case "backspace":
		return tea.KeyPressMsg{Code: tea.KeyBackspace}
	case "ctrl+s":
		return tea.KeyPressMsg{Code: 's', Mod: tea.ModCtrl}
	case "ctrl+e":
		return tea.KeyPressMsg{Code: 'e', Mod: tea.ModCtrl}
	case "ctrl+p":
		return tea.KeyPressMsg{Code: 'p', Mod: tea.ModCtrl}
	}
	r := []rune(name)[0]
	return tea.KeyPressMsg{Code: r, Text: name}
}

// typeText sends each rune of text to the form. A newline sends enter.
func typeText(f Form, text string) Form {
	for _, r := range text {
		if r == '\n' {
			f, _ = f.Update(press("enter"))
			continue
		}
		f, _ = f.Update(tea.KeyPressMsg{Code: r, Text: string(r)})
	}
	return f
}

// send sends key presses by name and returns the messages of the last command.
func send(f Form, names ...string) (Form, []tea.Msg) {
	var cmd tea.Cmd
	for _, n := range names {
		f, cmd = f.Update(press(n))
	}
	return f, collect(cmd)
}

// runCmd runs cmd and gives up after a short time, so cursor blink ticks do not block.
func runCmd(cmd tea.Cmd) tea.Msg {
	ch := make(chan tea.Msg, 1)
	go func() { ch <- cmd() }()
	select {
	case m := <-ch:
		return m
	case <-time.After(20 * time.Millisecond):
		return nil
	}
}

// collect runs cmd and the commands of one batch level.
func collect(cmd tea.Cmd) []tea.Msg {
	if cmd == nil {
		return nil
	}
	first := runCmd(cmd)
	batch, ok := first.(tea.BatchMsg)
	if !ok {
		if first == nil {
			return nil
		}
		return []tea.Msg{first}
	}
	var out []tea.Msg
	for _, c := range batch {
		if c == nil {
			continue
		}
		if m := runCmd(c); m != nil {
			out = append(out, m)
		}
	}
	return out
}

// submitOf returns the SubmitMsg in msgs.
func submitOf(msgs []tea.Msg) (SubmitMsg, bool) {
	for _, m := range msgs {
		if s, ok := m.(SubmitMsg); ok {
			return s, true
		}
	}
	return SubmitMsg{}, false
}

// hasCancel reports true when msgs hold a CancelMsg.
func hasCancel(msgs []tea.Msg) bool {
	for _, m := range msgs {
		if _, ok := m.(CancelMsg); ok {
			return true
		}
	}
	return false
}

// engine returns a template engine with the built-in templates.
func engine(t *testing.T) *templates.Engine {
	t.Helper()
	eng, err := templates.New("")
	if err != nil {
		t.Fatalf("templates.New: %v", err)
	}
	return eng
}

// schemaForm builds a started form from a built-in template.
func schemaForm(t *testing.T, eng *templates.Engine, name string) Form {
	t.Helper()
	s, err := eng.Schema(name)
	if err != nil {
		t.Fatalf("Schema(%s): %v", name, err)
	}
	f, err := FromSchema(s, DefaultStyles())
	if err != nil {
		t.Fatalf("FromSchema(%s): %v", name, err)
	}
	if f.Init() == nil && f.Focused() == "" {
		t.Fatal("form has no focused field")
	}
	f.started = true
	return f
}

// fill moves the focus to field name and types text into it.
func fill(t *testing.T, f Form, name, text string) Form {
	t.Helper()
	if f.Focus(name) == nil && f.Focused() != name {
		t.Fatalf("Focus(%s) failed", name)
	}
	return typeText(f, text)
}
