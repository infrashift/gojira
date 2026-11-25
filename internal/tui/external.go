package tui

import (
	"errors"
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
	errNoGlow Error = "glow is not on PATH; install it from https://github.com/charmbracelet/glow"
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
