package form

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"

	"github.com/infrashift/mcp-jira/internal/assert"
)

// msgNumber is the error text for a value that is not a number.
const msgNumber = "Enter a number."

// Line is a single-line text field. Value() returns a string.
type Line struct {
	base
	input textinput.Model
	clean string
}

// NewLine makes a Line field from spec. It reads Placeholder and CharLimit.
func NewLine(spec Spec) *Line {
	l := &Line{base: newBase(spec), input: newInput(spec)}
	assert.That(l.input.Value() == "", "a new line must be empty")
	assert.That(l.name == spec.Name, "line name must match the spec")
	return l
}

// newInput makes a textinput model without a prompt.
func newInput(spec Spec) textinput.Model {
	assert.That(spec.CharLimit >= 0, "char limit must not be negative")
	in := textinput.New()
	in.Prompt = ""
	in.Placeholder = spec.Placeholder
	in.CharLimit = spec.CharLimit
	in.SetWidth(defaultWidth)
	assert.That(in.Prompt == "", "input prompt must be empty")
	return in
}

// Focus gives the input focus to the field.
func (l *Line) Focus() tea.Cmd {
	assert.That(l != nil, "line must not be nil")
	l.focused = true
	cmd := l.input.Focus()
	assert.That(l.input.Focused(), "input must have focus")
	return cmd
}

// Blur removes the input focus from the field.
func (l *Line) Blur() {
	assert.That(l != nil, "line must not be nil")
	l.focused = false
	l.input.Blur()
	assert.That(!l.input.Focused(), "input must not have focus")
}

// SetWidth sets the width of the widget in cells.
func (l *Line) SetWidth(w int) {
	assert.That(l != nil, "line must not be nil")
	l.setWidth(w)
	l.input.SetWidth(max(l.width-1, 1))
	assert.That(l.input.Width() >= 1, "input width must be positive")
}

// Update applies one message to the text input.
func (l *Line) Update(msg tea.Msg) tea.Cmd {
	assert.That(l != nil, "line must not be nil")
	var cmd tea.Cmd
	l.input, cmd = l.input.Update(msg)
	assert.That(l.input.CharLimit >= 0, "char limit must not be negative")
	return cmd
}

// View returns the text input view.
func (l *Line) View() string {
	assert.That(l != nil, "line must not be nil")
	out := l.input.View()
	assert.That(!strings.Contains(out, "\n"), "line view must be one row")
	return out
}

// Value returns the text as a string.
func (l *Line) Value() any {
	assert.That(l != nil, "line must not be nil")
	v := l.input.Value()
	assert.That(l.input.CharLimit <= 0 || len([]rune(v)) <= l.input.CharLimit, "text must obey the char limit")
	return v
}

// SetValue sets the text. It accepts a string or nil.
func (l *Line) SetValue(v any) error {
	assert.That(l != nil, "line must not be nil")
	s, err := stringValue(v)
	if err != nil {
		return err
	}
	l.input.SetValue(strings.ReplaceAll(s, "\n", " "))
	assert.That(!strings.Contains(l.input.Value(), "\n"), "line text must be one row")
	return nil
}

// Dirty reports true when the text differs from the clean text.
func (l *Line) Dirty() bool {
	assert.That(l != nil, "line must not be nil")
	assert.That(l.name != "", "line name must not be empty")
	return l.input.Value() != l.clean
}

// MarkClean makes the current text the clean text.
func (l *Line) MarkClean() {
	assert.That(l != nil, "line must not be nil")
	l.clean = l.input.Value()
	assert.That(!l.Dirty(), "line must be clean")
}

// Verify returns an error text when a required line is empty.
func (l *Line) Verify() string {
	assert.That(l != nil, "line must not be nil")
	assert.That(l.name != "", "line name must not be empty")
	return requiredText(l.required, strings.TrimSpace(l.input.Value()) == "")
}

// Captures reports false. A Line does not use up, down, or enter.
func (l *Line) Captures(key string) bool {
	assert.That(l != nil, "line must not be nil")
	assert.That(l.name != "", "line name must not be empty")
	return false
}

// Number is a numeric text field. Value() returns a float64, or nil when empty.
type Number struct {
	Line
}

// NewNumber makes a Number field from spec. It reads Placeholder and CharLimit.
func NewNumber(spec Spec) *Number {
	n := &Number{Line: *NewLine(spec)}
	assert.That(n.input.Value() == "", "a new number must be empty")
	assert.That(n.name == spec.Name, "number name must match the spec")
	return n
}

// Value returns the number as a float64, or nil when the text is empty or not a number.
func (n *Number) Value() any {
	assert.That(n != nil, "number must not be nil")
	text := strings.TrimSpace(n.input.Value())
	if text == "" {
		return nil
	}
	f, err := strconv.ParseFloat(text, 64)
	if err != nil {
		return nil
	}
	assert.That(text != "", "parsed text must not be empty")
	return f
}

// SetValue sets the number. It accepts a float64, an int, a json.Number, a string, or nil.
func (n *Number) SetValue(v any) error {
	assert.That(n != nil, "number must not be nil")
	text, err := numberText(v)
	if err != nil {
		return err
	}
	n.input.SetValue(text)
	assert.That(n.input.Value() == text || n.input.CharLimit > 0, "number text must be stored")
	return nil
}

// numberText converts a number value to text.
func numberText(v any) (string, error) {
	switch x := v.(type) {
	case nil:
		return "", nil
	case float64:
		return strconv.FormatFloat(x, 'f', -1, 64), nil
	case int:
		return strconv.Itoa(x), nil
	case json.Number:
		return x.String(), nil
	case string:
		assert.That(v != nil, "string value must not be nil")
		return strings.TrimSpace(x), nil
	default:
		assert.That(x != nil, "unknown value must not be nil")
		return "", fmt.Errorf("value %T is not a number", v)
	}
}

// Verify returns an error text when the text is not a number or a required number is empty.
func (n *Number) Verify() string {
	assert.That(n != nil, "number must not be nil")
	text := strings.TrimSpace(n.input.Value())
	if text == "" {
		return requiredText(n.required, true)
	}
	if _, err := strconv.ParseFloat(text, 64); err != nil {
		return msgNumber
	}
	assert.That(n.Value() != nil, "a correct number must have a value")
	return ""
}
