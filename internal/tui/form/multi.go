package form

import (
	"fmt"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/infrashift/mcp-jira/internal/assert"
)

// Multi is a check box list. Value() returns a []string of the checked option values.
// Up and down move the cursor. Space or enter changes the check box at the cursor.
type Multi struct {
	base
	options []Option
	checked []bool
	clean   []bool
	cursor  int
	rows    int
}

// NewMulti makes a Multi field from spec. It reads Options and Rows.
// It keeps at most MaxOptions options. All check boxes start clear.
func NewMulti(spec Spec) *Multi {
	m := &Multi{base: newBase(spec), options: optionList(spec.Options)}
	m.checked = make([]bool, len(m.options))
	m.clean = make([]bool, len(m.options))
	m.rows = rowsOf(spec, defaultRows)
	assert.That(len(m.checked) == len(m.options), "check list must match the options")
	assert.That(m.rows > 0, "multi rows must be positive")
	return m
}

// Focus gives the input focus to the field.
func (m *Multi) Focus() tea.Cmd {
	assert.That(m != nil, "multi must not be nil")
	m.focused = true
	assert.That(m.cursor >= 0, "multi cursor must not be negative")
	return nil
}

// Blur removes the input focus from the field.
func (m *Multi) Blur() {
	assert.That(m != nil, "multi must not be nil")
	m.focused = false
	assert.That(!m.focused, "multi must not have focus")
}

// SetWidth sets the width of the widget in cells.
func (m *Multi) SetWidth(w int) {
	assert.That(m != nil, "multi must not be nil")
	m.setWidth(w)
	assert.That(m.width >= 1, "multi width must be positive")
}

// Update moves the cursor or changes the check box at the cursor.
func (m *Multi) Update(msg tea.Msg) tea.Cmd {
	assert.That(m != nil, "multi must not be nil")
	if !m.focused || len(m.options) == 0 {
		return nil
	}
	switch keyText(msg) {
	case keyUp:
		m.cursor = max(m.cursor-1, 0)
	case keyDown:
		m.cursor = min(m.cursor+1, len(m.options)-1)
	case keySpace, keyEnter:
		m.checked[m.cursor] = !m.checked[m.cursor]
	}
	assert.That(m.cursor >= 0 && m.cursor < len(m.options), "multi cursor must stay in bounds")
	return nil
}

// View returns the checked labels, or a window of check boxes when focused.
func (m *Multi) View() string {
	assert.That(m != nil, "multi must not be nil")
	if !m.focused {
		return m.summaryView()
	}
	if len(m.options) == 0 {
		return m.styles.Muted.Render("(no options)")
	}
	start, end := window(m.cursor, len(m.options), m.rows)
	rows := make([]string, 0, end-start)
	for i := start; i < end; i++ {
		rows = append(rows, m.row(i))
	}
	assert.That(len(rows) <= m.rows, "multi view must stay bounded")
	return strings.Join(rows, "\n")
}

// summaryView returns the checked labels on one row.
func (m *Multi) summaryView() string {
	assert.That(m != nil, "multi must not be nil")
	labels := make([]string, 0, len(m.options))
	for i, o := range m.options {
		if m.checked[i] {
			labels = append(labels, o.Label)
		}
	}
	assert.That(len(labels) <= len(m.options), "label count must stay bounded")
	if len(labels) == 0 {
		return m.styles.Muted.Render("(none)")
	}
	return m.styles.Blurred.Render(strings.Join(labels, ", "))
}

// row returns one check box row of the focused view.
func (m *Multi) row(i int) string {
	assert.That(i >= 0 && i < len(m.options), "row index must stay in bounds")
	box := "[ ] "
	if m.checked[i] {
		box = "[x] "
	}
	text := box + m.options[i].Label
	assert.That(text != "", "row text must not be empty")
	switch {
	case i == m.cursor:
		return m.styles.Focused.Render("› " + text)
	case m.checked[i]:
		return m.styles.Selected.Render("  " + text)
	default:
		return m.styles.Blurred.Render("  " + text)
	}
}

// Value returns the values of the checked options in option order.
func (m *Multi) Value() any {
	assert.That(m != nil, "multi must not be nil")
	out := make([]string, 0, len(m.options))
	for i, o := range m.options {
		if m.checked[i] {
			out = append(out, o.Value)
		}
	}
	assert.That(len(out) <= len(m.options), "value count must stay bounded")
	return out
}

// SetValue checks the options with the given values. It accepts a []string, a []any of strings, or nil.
func (m *Multi) SetValue(v any) error {
	assert.That(m != nil, "multi must not be nil")
	want, err := stringList(v)
	if err != nil {
		return err
	}
	next := make([]bool, len(m.options))
	for _, w := range want {
		idx := optionIndex(m.options, w)
		if idx < 0 {
			return fmt.Errorf("%q is not an option", w)
		}
		next[idx] = true
	}
	m.checked = next
	assert.That(len(m.checked) == len(m.options), "check list must match the options")
	return nil
}

// optionIndex returns the index of the option with value v, or -1.
func optionIndex(opts []Option, v string) int {
	assert.That(len(opts) <= MaxOptions, "option count must stay bounded")
	for i, o := range opts {
		if o.Value == v {
			return i
		}
	}
	assert.That(MaxOptions > 0, "MaxOptions must stay positive")
	return -1
}

// Dirty reports true when the check boxes differ from the clean check boxes.
func (m *Multi) Dirty() bool {
	assert.That(m != nil, "multi must not be nil")
	assert.That(len(m.clean) == len(m.checked), "clean list must match the check list")
	return !slices.Equal(m.checked, m.clean)
}

// MarkClean makes the current check boxes the clean check boxes.
func (m *Multi) MarkClean() {
	assert.That(m != nil, "multi must not be nil")
	m.clean = slices.Clone(m.checked)
	assert.That(!m.Dirty(), "multi must be clean")
}

// Verify returns an error text when a required Multi has no checked option.
func (m *Multi) Verify() string {
	assert.That(m != nil, "multi must not be nil")
	assert.That(len(m.checked) == len(m.options), "check list must match the options")
	if m.required && !slices.Contains(m.checked, true) {
		return "Choose one option or more."
	}
	return ""
}

// Captures reports true for up, down, and enter.
func (m *Multi) Captures(key string) bool {
	assert.That(m != nil, "multi must not be nil")
	assert.That(m.name != "", "multi name must not be empty")
	return key == keyUp || key == keyDown || key == keyEnter
}
