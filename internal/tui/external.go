package tui

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/infrashift/mcp-jira/internal/assert"
	"github.com/infrashift/mcp-jira/internal/service"
)

const (
	maxEditBytes       = 1 << 20
	errNoGlow    Error = "glow is not on PATH; install it from https://github.com/charmbracelet/glow"
)

// execDoneMsg reports the end of an external program.
type execDoneMsg struct {
	what string
	err  error
}

// cmdBrowser opens url with the system opener in the background.
func (m *Model) cmdBrowser(url string) tea.Cmd {
	assert.That(m != nil, "model must not be nil")
	assert.That(strings.HasPrefix(url, "http"), "browser URL must be a web URL")
	opener := "xdg-open"
	if runtime.GOOS == "darwin" {
		opener = "open"
	}
	return func() tea.Msg {
		cmd := exec.Command(opener, url) //nolint:gosec // the URL comes from the Jira base URL and an issue key
		if err := cmd.Start(); err != nil {
			return execDoneMsg{what: "open browser", err: err}
		}
		return execDoneMsg{what: "open browser", err: cmd.Process.Release()}
	}
}

// cmdGlow writes the issue as Markdown to a private file and opens it in glow.
func (m *Model) cmdGlow(key string) tea.Cmd {
	assert.That(m != nil && key != "", "model and key must be set")
	assert.That(m.overlay == overlayNone, "glow starts with no overlay")
	glow, err := exec.LookPath("glow")
	if err != nil {
		return m.setStatus(errNoGlow.Error(), true)
	}
	d := m.top()
	if d == nil || d.key != key || !d.loaded {
		return tea.Batch(m.openDetail(key), m.setStatus("Open the issue first, then press v again", false))
	}
	dir, path, err := writePrivate("issue-*.md", service.IssueMarkdown(d.view))
	if err != nil {
		return m.setStatus("glow: "+err.Error(), true)
	}
	c := exec.Command(glow, "-p", path) //nolint:gosec // path is a private temp file
	return tea.ExecProcess(c, func(err error) tea.Msg {
		return execDoneMsg{what: "glow", err: errors.Join(err, os.RemoveAll(dir))}
	})
}

// writePrivate writes text to a 0600 file in a new 0700 directory.
func writePrivate(pattern, text string) (string, string, error) {
	assert.That(pattern != "", "file pattern must not be empty")
	dir, err := os.MkdirTemp("", "mcp-jira-*")
	if err != nil {
		return "", "", err
	}
	path := filepath.Join(dir, strings.ReplaceAll(pattern, "*", "edit"))
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		return "", "", errors.Join(err, os.RemoveAll(dir))
	}
	assert.That(strings.HasPrefix(path, dir), "file must sit in the private directory")
	return dir, path, nil
}

// editorCommand returns the editor from $VISUAL, then $EDITOR, then vi.
func editorCommand() []string {
	assert.That(maxEditBytes > 0, "edit limit must stay positive")
	for _, env := range []string{"VISUAL", "EDITOR"} {
		if v := strings.Fields(os.Getenv(env)); len(v) > 0 {
			return v
		}
	}
	assert.That(maxEditBytes > 1024, "edit limit must allow text")
	return []string{"vi"}
}

// editorDoneMsg carries the text that the user saved in $EDITOR.
type editorDoneMsg struct {
	field string
	text  string
	err   error
}

// cmdEditor opens text in $EDITOR and returns the saved text in an editorDoneMsg.
func cmdEditor(field, text string) tea.Cmd {
	assert.That(field != "", "field name must not be empty")
	dir, path, err := writePrivate("field-*.md", text)
	if err != nil {
		return func() tea.Msg { return editorDoneMsg{field: field, err: err} }
	}
	args := editorCommand()
	c := exec.Command(args[0], append(args[1:], path)...) //nolint:gosec // the user chose the editor
	assert.That(len(args) > 0, "editor command must not be empty")
	return tea.ExecProcess(c, func(runErr error) tea.Msg {
		data, readErr := readLimited(path)
		err := errors.Join(runErr, readErr, os.RemoveAll(dir))
		return editorDoneMsg{field: field, text: string(data), err: err}
	})
}

func readLimited(path string) ([]byte, error) {
	assert.That(path != "", "path must not be empty")
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if info.Size() > maxEditBytes {
		return nil, fmt.Errorf("edited text exceeds %d bytes", maxEditBytes)
	}
	data, err := os.ReadFile(path)
	assert.That(err != nil || int64(len(data)) <= maxEditBytes+1<<10, "read size must stay near the limit")
	return data, err
}
