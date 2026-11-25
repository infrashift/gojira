package tui

import (
	"context"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/infrashift/gojira/internal/config"
	"github.com/infrashift/gojira/internal/templates"
	"github.com/infrashift/gojira/internal/theme"
)

func click(t *testing.T, m Model, x, y int) Model {
	t.Helper()
	next, cmd := m.Update(tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseLeft})
	return drain(t, next.(Model), cmd)
}

func wheel(t *testing.T, m Model, b tea.MouseButton) Model {
	t.Helper()
	next, cmd := m.Update(tea.MouseWheelMsg{Button: b})
	return drain(t, next.(Model), cmd)
}

// rowOf returns the first screen row that holds text, or fails the test.
func rowOf(t *testing.T, m Model, text string) int {
	t.Helper()
	for i, l := range m.screenLines() {
		if i >= bodyTop && strings.Contains(l, text) {
			return i
		}
	}
	t.Fatalf("no screen row holds %q:\n%s", text, content(m))
	return -1
}

// tabX returns a column inside the cell of tab i.
func tabX(m Model, i int) int {
	x := 0
	for _, c := range m.tabCells()[:i] {
		x += lipgloss.Width(c)
	}
	return x + 1
}

func TestClickTabSwitchesTab(t *testing.T) {
	m, _ := newModel(t, false)
	m = click(t, m, tabX(m, 3), tabLineRow)
	if m.tab != 3 {
		t.Fatalf("a click on the Epics tab must select it, got tab %d", m.tab)
	}
	m = press(t, m, ch('1'), enter)
	if len(m.stack) != 1 {
		t.Fatal("enter must open the issue screen")
	}
	m = click(t, m, tabX(m, 1), tabLineRow)
	if m.tab != 1 || len(m.stack) != 0 {
		t.Fatalf("a tab click must close the issue screen: tab %d stack %d", m.tab, len(m.stack))
	}
	m = click(t, m, 0, 0)
	if m.tab != 1 {
		t.Fatal("a click on the header must do nothing")
	}
}

func TestClickRowSelectsThenOpens(t *testing.T) {
	m, _ := newModel(t, false)
	y := rowOf(t, m, "ENG-3")
	m = click(t, m, 3, y)
	if m.lists[m.tab].table.Cursor() != 1 || len(m.stack) != 0 {
		t.Fatalf("the first click must select ENG-3: cursor %d", m.lists[m.tab].table.Cursor())
	}
	m = click(t, m, 3, y)
	if d := m.top(); d == nil || d.key != "ENG-3" {
		t.Fatal("a click on the selected row must open it")
	}
}

func TestClickDetailOpensChild(t *testing.T) {
	m, _ := newModel(t, false)
	m = press(t, m, enter)
	m = click(t, m, 4, rowOf(t, m, "ENG-5"))
	if d := m.top(); d == nil || d.key != "ENG-5" || len(m.stack) != 2 {
		t.Fatalf("a click on a child issue must open it: stack %d", len(m.stack))
	}
}

func TestClickChooserPicksItem(t *testing.T) {
	m, be := newModel(t, false)
	m = press(t, m, ch('b'))
	m = click(t, m, 20, rowOf(t, m, "OPS board"))
	if m.overlay != overlayNone || !be.called("switch-board OPS board") {
		t.Fatalf("a click on a board must pick it: overlay %d calls %v", m.overlay, be.calls)
	}
}

func TestClickChooserOutsideItemsDoesNothing(t *testing.T) {
	m, be := newModel(t, false)
	m = press(t, m, ch('b'))
	m = click(t, m, 20, rowOf(t, m, "Switch board"))
	if m.overlay != overlayChooser || be.called("switch-board") {
		t.Fatal("a click on the chooser title must not pick an item")
	}
}

func TestWheelMovesChooserCursor(t *testing.T) {
	m, _ := newModel(t, false)
	m = press(t, m, ch('b'))
	m = wheel(t, m, tea.MouseWheelDown)
	if m.chooser.cursor != 1 {
		t.Fatalf("the wheel must move the chooser cursor, got %d", m.chooser.cursor)
	}
	m = wheel(t, m, tea.MouseWheelUp)
	if m.chooser.cursor != 0 {
		t.Fatalf("the wheel must move the chooser cursor back, got %d", m.chooser.cursor)
	}
}

func TestNoMouseIgnoresClicksAndWheel(t *testing.T) {
	eng, err := templates.New("")
	if err != nil {
		t.Fatal(err)
	}
	be := &fakeBackend{eng: eng}
	m, err := New(context.Background(), Options{Backend: be, Paths: config.PathsIn(t.TempDir()), Choice: theme.Choice{Dark: true}, Clock: fixedClock{}, NoMouse: true})
	if err != nil {
		t.Fatal(err)
	}
	m = resizeTo(t, m, goldenSize{120, 40})
	m = drain(t, m, m.cmdPrepare())
	if m.View().MouseMode != tea.MouseModeNone {
		t.Fatal("NoMouse must turn mouse reports off")
	}
	m = click(t, m, tabX(m, 2), tabLineRow)
	m = wheel(t, m, tea.MouseWheelDown)
	if m.tab != 0 || m.lists[0].table.Cursor() != 0 {
		t.Fatal("with NoMouse, clicks and the wheel must do nothing")
	}
}

func TestMouseOnByDefault(t *testing.T) {
	m, _ := newModel(t, false)
	if m.View().MouseMode != tea.MouseModeCellMotion {
		t.Fatal("the mouse must be on by default")
	}
}
