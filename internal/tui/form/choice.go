package form

import (
	"fmt"
	"strings"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"

	"github.com/infrashift/mcp-jira/internal/assert"
)

// Bool is a yes or no field. Space and enter change the value. Value() returns a bool.
type Bool struct {
	base
	on    bool
	clean bool
}

// NewBool makes a Bool field from spec. The value starts as false.
func NewBool(spec Spec) *Bool {
	b := &Bool{base: newBase(spec)}
	assert.That(!b.on, "a new bool must be false")
	assert.That(b.name == spec.Name, "bool name must match the spec")
	return b
}

// Focus gives the input focus to the field.
func (b *Bool) Focus() tea.Cmd {
	assert.That(b != nil, "bool must not be nil")
	b.focused = true
	assert.That(b.focused, "bool must have focus")
	return nil
}

// Blur removes the input focus from the field.
func (b *Bool) Blur() {
	assert.That(b != nil, "bool must not be nil")
	b.focused = false
	assert.That(!b.focused, "bool must not have focus")
}

// SetWidth sets the width of the widget in cells.
func (b *Bool) SetWidth(w int) {
	assert.That(b != nil, "bool must not be nil")
	b.setWidth(w)
	assert.That(b.width >= 1, "bool width must be positive")
}

// Update changes the value on space or enter. The y key sets true and the n key sets false.
func (b *Bool) Update(msg tea.Msg) tea.Cmd {
	assert.That(b != nil, "bool must not be nil")
	if !b.focused {
		return nil
	}
	switch keyText(msg) {
	case keySpace, keyEnter:
		b.on = !b.on
	case "y", "Y":
		b.on = true
	case "n", "N":
		b.on = false
	}
	assert.That(b.focused, "bool must keep focus")
	return nil
}

// View returns a check box with yes or no.
func (b *Bool) View() string {
	assert.That(b != nil, "bool must not be nil")
	text := "[ ] no"
	if b.on {
		text = "[x] yes"
	}
	assert.That(text != "", "bool view must not be empty")
	if b.focused {
		return b.styles.Focused.Render(text)
	}
	return b.styles.Blurred.Render(text)
}

// Value returns the value as a bool.
func (b *Bool) Value() any {
	assert.That(b != nil, "bool must not be nil")
	assert.That(b.name != "", "bool name must not be empty")
	return b.on
}

// SetValue sets the value. It accepts a bool or nil. Nil sets false.
func (b *Bool) SetValue(v any) error {
	assert.That(b != nil, "bool must not be nil")
	switch x := v.(type) {
	case nil:
		b.on = false
	case bool:
		b.on = x
	default:
		return fmt.Errorf("value %T is not a bool", v)
	}
	assert.That(b.name != "", "bool name must not be empty")
	return nil
}

// Dirty reports true when the value differs from the clean value.
func (b *Bool) Dirty() bool {
	assert.That(b != nil, "bool must not be nil")
	assert.That(b.name != "", "bool name must not be empty")
	return b.on != b.clean
}

// MarkClean makes the current value the clean value.
func (b *Bool) MarkClean() {
	assert.That(b != nil, "bool must not be nil")
	b.clean = b.on
	assert.That(!b.Dirty(), "bool must be clean")
}

// Verify returns "". A Bool always holds a correct value.
func (b *Bool) Verify() string {
	assert.That(b != nil, "bool must not be nil")
	assert.That(b.name != "", "bool name must not be empty")
	return ""
}

// Captures reports true for enter, because enter changes the value.
func (b *Bool) Captures(key string) bool {
	assert.That(b != nil, "bool must not be nil")
	assert.That(b.name != "", "bool name must not be empty")
	return key == keyEnter
}

// Select is a single-choice field. Value() returns the Value of the chosen Option, or "".
// Typed text filters the options without regard to case. Up and down move the cursor.
// Enter or space chooses the option at the cursor. Backspace removes one filter rune.
type Select struct {
	base
	options []Option
	filter  string
	cursor  int
	chosen  int
	clean   int
	rows    int
}

// NewSelect makes a Select field from spec. It reads Options and Rows.
// It keeps at most MaxOptions options. The Select starts with no choice.
func NewSelect(spec Spec) *Select {
	s := &Select{base: newBase(spec), options: optionList(spec.Options), chosen: -1, clean: -1}
	s.rows = rowsOf(spec, defaultRows)
	assert.That(len(s.options) <= MaxOptions, "option count must stay bounded")
	assert.That(s.rows > 0, "select rows must be positive")
	return s
}

// Focus gives the input focus to the field and puts the cursor on the chosen option.
func (s *Select) Focus() tea.Cmd {
	assert.That(s != nil, "select must not be nil")
	s.focused = true
	s.filter = ""
	s.cursor = max(s.chosen, 0)
	assert.That(s.cursor >= 0, "select cursor must not be negative")
	return nil
}

// Blur removes the input focus from the field and clears the filter.
func (s *Select) Blur() {
	assert.That(s != nil, "select must not be nil")
	s.focused = false
	s.filter = ""
	assert.That(!s.focused, "select must not have focus")
}

// SetWidth sets the width of the widget in cells.
func (s *Select) SetWidth(w int) {
	assert.That(s != nil, "select must not be nil")
	s.setWidth(w)
	assert.That(s.width >= 1, "select width must be positive")
}

// visible returns the option indexes that match the filter.
func (s *Select) visible() []int {
	assert.That(s != nil, "select must not be nil")
	needle := strings.ToLower(s.filter)
	out := make([]int, 0, len(s.options))
	for i, o := range s.options {
		if needle == "" || strings.Contains(strings.ToLower(o.Label), needle) ||
			strings.Contains(strings.ToLower(o.Value), needle) {
			out = append(out, i)
		}
	}
	assert.That(len(out) <= len(s.options), "match count must not exceed the option count")
	return out
}

// Update moves the cursor, changes the filter, or chooses an option.
func (s *Select) Update(msg tea.Msg) tea.Cmd {
	assert.That(s != nil, "select must not be nil")
	if !s.focused {
		return nil
	}
	vis := s.visible()
	switch keyText(msg) {
	case keyUp:
		s.cursor = max(s.cursor-1, 0)
	case keyDown:
		s.cursor = max(min(s.cursor+1, len(vis)-1), 0)
	case keyEnter, keySpace:
		if s.cursor < len(vis) {
			s.chosen = vis[s.cursor]
			s.filter = ""
			s.cursor = s.chosen
		}
	case keyBack:
		s.filter = dropLastRune(s.filter)
		s.cursor = 0
	default:
		if t := typedText(msg); t != "" && utf8.RuneCountInString(s.filter) < MaxFilter {
			s.filter += t
			s.cursor = 0
		}
	}
	assert.That(s.cursor >= 0, "select cursor must not be negative")
	return nil
}

// dropLastRune removes the last rune of text.
func dropLastRune(text string) string {
	assert.That(MaxFilter > 0, "MaxFilter must stay positive")
	_, size := utf8.DecodeLastRuneInString(text)
	out := text[:len(text)-size]
	assert.That(len(out) <= len(text), "text must not grow")
	return out
}

// View returns the chosen option, or the filter and a window of options when focused.
func (s *Select) View() string {
	assert.That(s != nil, "select must not be nil")
	if !s.focused {
		return s.chosenView()
	}
	vis := s.visible()
	filter := s.styles.Muted.Render("type to filter")
	if s.filter != "" {
		filter = "filter: " + s.filter
	}
	rows := []string{filter}
	if len(vis) == 0 {
		rows = append(rows, s.styles.Muted.Render("(no match)"))
	}
	start, end := window(s.cursor, len(vis), s.rows)
	for i := start; i < end; i++ {
		rows = append(rows, s.optionRow(vis[i], i == s.cursor))
	}
	assert.That(len(rows) <= s.rows+2, "select view must stay bounded")
	return strings.Join(rows, "\n")
}

// chosenView returns the label of the chosen option, or a muted note.
func (s *Select) chosenView() string {
	assert.That(s != nil, "select must not be nil")
	if s.chosen < 0 {
		return s.styles.Muted.Render("(none)")
	}
	assert.That(s.chosen < len(s.options), "chosen index must stay in bounds")
	return s.styles.Blurred.Render("● " + s.options[s.chosen].Label)
}

// optionRow returns one option row of the focused view.
func (s *Select) optionRow(idx int, atCursor bool) string {
	assert.That(idx >= 0 && idx < len(s.options), "option index must stay in bounds")
	mark := "○ "
	if idx == s.chosen {
		mark = "● "
	}
	text := mark + s.options[idx].Label
	assert.That(text != "", "option row must not be empty")
	switch {
	case atCursor:
		return s.styles.Focused.Render("› " + text)
	case idx == s.chosen:
		return s.styles.Selected.Render("  " + text)
	default:
		return s.styles.Blurred.Render("  " + text)
	}
}

// Value returns the Value of the chosen option, or "".
func (s *Select) Value() any {
	assert.That(s != nil, "select must not be nil")
	if s.chosen < 0 {
		return ""
	}
	assert.That(s.chosen < len(s.options), "chosen index must stay in bounds")
	return s.options[s.chosen].Value
}

// SetValue chooses the option with the Value v. It accepts a string or nil.
// Nil and "" clear the choice.
func (s *Select) SetValue(v any) error {
	assert.That(s != nil, "select must not be nil")
	text, err := stringValue(v)
	if err != nil {
		return err
	}
	if text == "" {
		s.chosen = -1
		return nil
	}
	for i, o := range s.options {
		if o.Value == text {
			s.chosen = i
			s.cursor = i
			return nil
		}
	}
	assert.That(text != "", "missing option text must not be empty")
	return fmt.Errorf("%q is not an option", text)
}

// Dirty reports true when the choice differs from the clean choice.
func (s *Select) Dirty() bool {
	assert.That(s != nil, "select must not be nil")
	assert.That(s.chosen < len(s.options), "chosen index must stay in bounds")
	return s.chosen != s.clean
}

// MarkClean makes the current choice the clean choice.
func (s *Select) MarkClean() {
	assert.That(s != nil, "select must not be nil")
	s.clean = s.chosen
	assert.That(!s.Dirty(), "select must be clean")
}

// Verify returns an error text when a required Select has no choice.
func (s *Select) Verify() string {
	assert.That(s != nil, "select must not be nil")
	assert.That(s.chosen < len(s.options), "chosen index must stay in bounds")
	if s.required && s.chosen < 0 {
		return "Choose one option."
	}
	return ""
}

// Captures reports true for up, down, and enter.
func (s *Select) Captures(key string) bool {
	assert.That(s != nil, "select must not be nil")
	assert.That(s.name != "", "select name must not be empty")
	return key == keyUp || key == keyDown || key == keyEnter
}
