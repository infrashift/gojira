package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/infrashift/mcp-jira/internal/service"
)

func TestTransitionWithResolutionOpensForm(t *testing.T) {
	m, be := newModel(t, false)
	m = press(t, m, ch('s'))
	if m.overlay != overlayChooser || !strings.Contains(content(m), "asks for a resolution") {
		t.Fatalf("transition chooser must mark the resolution:\n%s", content(m))
	}
	m = press(t, m, down, enter)
	if m.overlay != overlayForm || m.flow.kind != flowTransition || m.form.Field("resolution") == nil {
		t.Fatalf("resolution form must open: overlay %d flow %d", m.overlay, m.flow.kind)
	}
	m = press(t, m, save)
	if be.called("transition ENG-2 41") || m.form.Field("resolution").Err() == "" {
		t.Fatal("a required resolution must block the submit")
	}
	m = setValues(t, m, map[string]any{"resolution": "Won't Do", "comment": "Out of scope."})
	m = press(t, m, save)
	if !be.called("transition ENG-2 41 Won't Do Out of scope.") {
		t.Fatalf("transition options missing: %v", be.calls)
	}
	if m.overlay != overlayNone || m.flow.kind != flowNone || !strings.Contains(m.status.text, "Won't Do") {
		t.Fatalf("flow must end with a status: overlay %d status %q", m.overlay, m.status.text)
	}
}

func TestTransitionFormCancel(t *testing.T) {
	m, be := newModel(t, false)
	m = press(t, m, enter, ch('s'), down, enter)
	if m.overlay != overlayForm {
		t.Fatalf("form must open on the detail screen: overlay %d", m.overlay)
	}
	m = press(t, m, esc)
	if m.overlay == overlayConfirm {
		m = press(t, m, ch('y'))
	}
	if be.called("transition ENG-2 41") || m.flow.kind != flowNone {
		t.Fatalf("cancel must not move the issue: %v", be.calls)
	}
}

func TestBoardSwitcher(t *testing.T) {
	m, be := newModel(t, false)
	m = press(t, m, ch('f'), enter)
	m = press(t, m, typed("me")...)
	m = press(t, m, enter)
	if !m.lists[m.tab].filter.Active() {
		t.Fatal("assignee filter must be set before the switch")
	}
	m = press(t, m, enter)
	m = press(t, m, ch('b'))
	if m.overlay != overlayChooser || m.chooser.purpose != chooseBoard || len(m.chooser.items) != 2 {
		t.Fatalf("board chooser must list 2 boards:\n%s", content(m))
	}
	if !strings.Contains(content(m), "OPS · #2 kanban") || !strings.Contains(content(m), "● ENG board") {
		t.Fatalf("board hint or current-board dot missing:\n%s", content(m))
	}
	m = press(t, m, typed("ops")...)
	m = press(t, m, enter)
	if !be.called("switch-board OPS board") {
		t.Fatalf("switch missing: %v", be.calls)
	}
	if len(m.stack) != 0 || m.lists[m.tab].filter.Active() || m.board.ID != 2 {
		t.Fatalf("switch must close detail and clear filters: stack %d board %d", len(m.stack), m.board.ID)
	}
	head := strings.SplitN(content(m), "\n", 2)[0]
	if !strings.Contains(head, "OPS") || !strings.Contains(head, "OPS board") {
		t.Fatalf("header must name the new project and board: %q", head)
	}
	if len(m.lists[int(service.ViewMyWork)].issues) == 0 {
		t.Fatal("lists must load again after the switch")
	}
	m = press(t, m, ch('b'))
	if !strings.Contains(content(m), "● OPS board") || strings.Contains(content(m), "● ENG board") {
		t.Fatalf("the dot must move to the new board:\n%s", content(m))
	}
}

func TestBoardKeyWorksReadOnly(t *testing.T) {
	m, _ := newModel(t, true)
	m = press(t, m, ch('b'))
	if m.overlay != overlayChooser || m.chooser.purpose != chooseBoard {
		t.Fatal("the board switcher must work in read-only mode")
	}
}

func TestNewJQLClearsOldRows(t *testing.T) {
	m, _ := newModel(t, false)
	m = press(t, m, ch(':'))
	m = press(t, m, typed("project = ENG")...)
	m = press(t, m, enter)
	search := int(service.ViewSearch)
	if len(m.lists[search].issues) == 0 {
		t.Fatal("the first search must load rows")
	}
	m = press(t, m, ch(':'), tea.KeyPressMsg{Code: 'u', Mod: tea.ModCtrl})
	m = press(t, m, typed("key = ENG-9")...)
	next, cmd := m.Update(enter)
	m = next.(Model)
	if cmd == nil || len(m.lists[search].issues) != 0 {
		t.Fatalf("a new JQL must clear the old rows before the load: %d rows", len(m.lists[search].issues))
	}
}
