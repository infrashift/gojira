package tui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/infrashift/gojira/internal/contentcheck"
)

// Golden screen tests. Each scenario drives the model with keys, then
// compares the plain text of View with a file in testdata/golden. The
// files are screenshots without color: a layout change shows as a text
// diff. Run UPDATE_GOLDEN=1 go test ./internal/tui -run TestGolden to
// write the files again, then read the diff before a commit.

type goldenScenario struct {
	name     string
	readOnly bool
	drive    func(t *testing.T, m Model) Model
}

type goldenSize struct{ w, h int }

func goldenScenarios() []goldenScenario {
	keys := func(k ...tea.KeyPressMsg) func(*testing.T, Model) Model {
		return func(t *testing.T, m Model) Model { return press(t, m, k...) }
	}
	return []goldenScenario{
		{name: "list-my-work", drive: keys()},
		{name: "list-sprint", drive: keys(ch('2'))},
		{name: "list-epics", drive: keys(ch('4'))},
		{name: "list-read-only", readOnly: true, drive: keys()},
		{name: "search-jql", drive: func(t *testing.T, m Model) Model {
			m = press(t, m, ch(':'))
			m = press(t, m, typed("project = ENG")...)
			return press(t, m, enter)
		}},
		{name: "detail", drive: keys(enter)},
		{name: "detail-comment", drive: keys(enter, ch(']'), ch(']'))},
		{name: "help", drive: keys(ch('?'))},
		{name: "filter-menu", drive: keys(ch('f'))},
		{name: "new-chooser", drive: keys(ch('4'), ch('n'))},
		{name: "form-story", drive: func(t *testing.T, m Model) Model {
			m = press(t, m, ch('4'), ch('n'))
			m = press(t, m, typed("from template story")...)
			return press(t, m, enter)
		}},
		{name: "preview-comment", drive: func(t *testing.T, m Model) Model {
			m = press(t, m, enter, ch('c'), enter)
			m = setValues(t, m, map[string]any{"body": "Ship the **board** switcher today."})
			return press(t, m, save)
		}},
		{name: "transition-chooser", drive: keys(ch('s'))},
		{name: "transition-form", drive: keys(ch('s'), down, enter)},
		{name: "board-chooser", drive: keys(ch('b'))},
		{name: "board-switched", drive: keys(ch('b'), down, enter)},
		{name: "delete-confirm", drive: keys(ch('D'))},
		{name: "findings-blocked", drive: func(t *testing.T, m Model) Model {
			rep := contentcheck.Report{Blocked: true, Secrets: []contentcheck.Finding{{Tool: "whac", RuleID: "aws-key", Line: 3, Message: "AKIA****"}}}
			next, _ := m.Update(doneMsg{err: &contentcheck.BlockedError{Reason: "whac found 1 possible secret(s)", Report: rep}})
			return next.(Model)
		}},
	}
}

func TestGoldenScreens(t *testing.T) {
	sizes := []goldenSize{{80, 24}, {120, 40}}
	for _, sc := range goldenScenarios() {
		for _, sz := range sizes {
			name := fmt.Sprintf("%s-%dx%d", sc.name, sz.w, sz.h)
			t.Run(name, func(t *testing.T) {
				m, _ := newModel(t, sc.readOnly)
				m = resizeTo(t, m, sz)
				m = sc.drive(t, m)
				checkGolden(t, name, screenText(m))
			})
		}
	}
}

func TestGoldenTooSmall(t *testing.T) {
	m, _ := newModel(t, false)
	m = resizeTo(t, m, goldenSize{50, 10})
	checkGolden(t, "too-small-50x10", screenText(m))
}

func resizeTo(t *testing.T, m Model, sz goldenSize) Model {
	t.Helper()
	next, cmd := m.Update(tea.WindowSizeMsg{Width: sz.w, Height: sz.h})
	return drain(t, next.(Model), cmd)
}

// screenText returns the view without color codes and without spaces at line ends.
func screenText(m Model) string {
	lines := strings.Split(ansi.Strip(m.View().Content), "\n")
	for i, l := range lines {
		lines[i] = strings.TrimRight(l, " ")
	}
	return strings.Join(lines, "\n") + "\n"
}

func checkGolden(t *testing.T, name, got string) {
	t.Helper()
	checkFile(t, filepath.Join("testdata", "golden", name+".golden"), got, "UPDATE_GOLDEN=1 go test ./internal/tui -run TestGolden")
}

// checkFile compares got with the file, or writes the file when UPDATE_GOLDEN=1.
func checkFile(t *testing.T, path, got, fix string) {
	t.Helper()
	if os.Getenv("UPDATE_GOLDEN") == "1" {
		if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(got), 0o600); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v (run %s)", path, err, fix)
	}
	if string(want) != got {
		t.Fatalf("screen %s changed (run %s).\n--- want\n%s\n--- got\n%s", path, fix, want, got)
	}
}
