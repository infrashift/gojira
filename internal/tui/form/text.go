package form

import (
	"fmt"
	"strings"

	"charm.land/bubbles/v2/textarea"
	tea "charm.land/bubbletea/v2"

	"github.com/infrashift/mcp-jira/internal/assert"
)

// textBox holds the data that the multi-line widgets share.
type textBox struct {
	base
	area  textarea.Model
	clean string
}

// newTextBox makes the shared data of a multi-line widget.
func newTextBox(spec Spec, rows int) textBox {
	assert.That(rows > 0 && rows <= MaxLines, "text rows must stay in bounds")
	ta := textarea.New()
	ta.ShowLineNumbers = false
	ta.Placeholder = spec.Placeholder
	ta.CharLimit = 0
	ta.MaxHeight = MaxLines
	ta.SetHeight(rows)
	ta.SetWidth(defaultWidth)
	t := textBox{base: newBase(spec), area: ta}
	assert.That(t.area.Value() == "", "a new text box must be empty")
	return t
}

// Focus gives the input focus to the field.
func (t *textBox) Focus() tea.Cmd {
	assert.That(t != nil, "text box must not be nil")
	t.focused = true
	cmd := t.area.Focus()
	assert.That(t.area.Focused(), "text area must have focus")
	return cmd
}

// Blur removes the input focus from the field.
func (t *textBox) Blur() {
	assert.That(t != nil, "text box must not be nil")
	t.focused = false
	t.area.Blur()
	assert.That(!t.area.Focused(), "text area must not have focus")
}

// SetWidth sets the width of the widget in cells.
func (t *textBox) SetWidth(w int) {
	assert.That(t != nil, "text box must not be nil")
	t.setWidth(w)
	t.area.SetWidth(t.width)
	assert.That(t.width >= 1, "text box width must be positive")
}

// Update applies one message to the text area.
func (t *textBox) Update(msg tea.Msg) tea.Cmd {
	assert.That(t != nil, "text box must not be nil")
	var cmd tea.Cmd
	t.area, cmd = t.area.Update(msg)
	assert.That(t.area.MaxHeight == MaxLines, "line limit must not change")
	return cmd
}

// View returns the text area view.
func (t *textBox) View() string {
	assert.That(t != nil, "text box must not be nil")
	out := t.area.View()
	assert.That(t.area.Height() > 0, "text area height must be positive")
	return out
}

// EditText returns the text for an external editor.
func (t *textBox) EditText() string {
	assert.That(t != nil, "text box must not be nil")
	assert.That(t.name != "", "text box name must not be empty")
	return t.area.Value()
}

// SetText replaces the text. It keeps at most MaxLines lines.
func (t *textBox) SetText(text string) {
	assert.That(t != nil, "text box must not be nil")
	t.area.SetValue(limitLines(text))
	assert.That(t.area.LineCount() <= MaxLines, "line count must stay bounded")
}

// Dirty reports true when the text differs from the clean text.
func (t *textBox) Dirty() bool {
	assert.That(t != nil, "text box must not be nil")
	assert.That(t.name != "", "text box name must not be empty")
	return t.area.Value() != t.clean
}

// MarkClean makes the current text the clean text.
func (t *textBox) MarkClean() {
	assert.That(t != nil, "text box must not be nil")
	t.clean = t.area.Value()
	assert.That(!t.Dirty(), "text box must be clean")
}

// Captures reports true for up, down, and enter.
func (t *textBox) Captures(key string) bool {
	assert.That(t != nil, "text box must not be nil")
	assert.That(t.name != "", "text box name must not be empty")
	return key == keyUp || key == keyDown || key == keyEnter
}

// limitLines removes CR runes and keeps at most MaxLines lines of text.
func limitLines(text string) string {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	lines := strings.SplitN(text, "\n", MaxLines+1)
	if len(lines) > MaxLines {
		lines = lines[:MaxLines]
	}
	out := strings.Join(lines, "\n")
	assert.That(len(lines) <= MaxLines, "line count must stay bounded")
	assert.That(len(out) <= len(text), "text must not grow")
	return out
}

// Area is a multi-line Markdown field. Value() returns a string.
// Ctrl+e asks the TUI to open the text in an external editor.
// Ctrl+p shows or hides a preview pane.
type Area struct {
	textBox
	preview   bool
	previewer Previewer
}

// NewArea makes an Area field from spec. It reads Placeholder and Rows.
func NewArea(spec Spec) *Area {
	a := &Area{textBox: newTextBox(spec, rowsOf(spec, defaultTextRows))}
	assert.That(!a.preview, "a new area must show the editor")
	assert.That(a.name == spec.Name, "area name must match the spec")
	return a
}

// SetPreviewer sets the Markdown renderer of the preview pane. Nil shows plain text.
func (a *Area) SetPreviewer(p Previewer) {
	assert.That(a != nil, "area must not be nil")
	a.previewer = p
	assert.That(a.name != "", "area name must not be empty")
}

// TogglePreview shows or hides the preview pane.
func (a *Area) TogglePreview() {
	assert.That(a != nil, "area must not be nil")
	a.preview = !a.preview
	assert.That(a.name != "", "area name must not be empty")
}

// PreviewOn reports true when the preview pane shows.
func (a *Area) PreviewOn() bool {
	assert.That(a != nil, "area must not be nil")
	assert.That(a.name != "", "area name must not be empty")
	return a.preview
}

// Update applies one message to the text area. The preview pane ignores key presses.
func (a *Area) Update(msg tea.Msg) tea.Cmd {
	assert.That(a != nil, "area must not be nil")
	if _, isKey := msg.(tea.KeyPressMsg); isKey && a.preview {
		return nil
	}
	assert.That(a.name != "", "area name must not be empty")
	return a.textBox.Update(msg)
}

// View returns the text area, or the preview pane when it shows.
func (a *Area) View() string {
	assert.That(a != nil, "area must not be nil")
	if !a.preview {
		return a.textBox.View()
	}
	text := a.area.Value()
	head := a.styles.Muted.Render("preview · ctrl+p to edit")
	if strings.TrimSpace(text) == "" {
		return head + "\n" + a.styles.Muted.Render("(empty)")
	}
	body := a.styles.Blurred.Width(a.width).Render(text)
	if a.previewer != nil {
		body = a.previewer.Render(text, a.width)
	}
	lines := strings.Split(strings.Trim(body, "\n"), "\n")
	lines = lines[:min(len(lines), maxPreviewLines)]
	assert.That(len(lines) <= maxPreviewLines, "preview must stay bounded")
	return head + "\n" + strings.Join(lines, "\n")
}

// Value returns the text as a string.
func (a *Area) Value() any {
	assert.That(a != nil, "area must not be nil")
	assert.That(a.name != "", "area name must not be empty")
	return a.area.Value()
}

// SetValue sets the text. It accepts a string or nil.
func (a *Area) SetValue(v any) error {
	assert.That(a != nil, "area must not be nil")
	s, err := stringValue(v)
	if err != nil {
		return err
	}
	a.SetText(s)
	assert.That(a.area.LineCount() <= MaxLines, "line count must stay bounded")
	return nil
}

// Verify returns an error text when a required area is empty.
func (a *Area) Verify() string {
	assert.That(a != nil, "area must not be nil")
	assert.That(a.name != "", "area name must not be empty")
	return requiredText(a.required, strings.TrimSpace(a.area.Value()) == "")
}

// List is a multi-line field with one item on each line. Value() returns a []string.
// The field drops empty lines and a first "- " or "* " bullet.
type List struct {
	textBox
	minItems int
}

// NewList makes a List field from spec. It reads Placeholder, Rows, and MinItems.
func NewList(spec Spec) *List {
	l := &List{textBox: newTextBox(spec, rowsOf(spec, defaultListRows)), minItems: max(spec.MinItems, 0)}
	assert.That(l.minItems >= 0, "minimum item count must not be negative")
	assert.That(l.name == spec.Name, "list name must match the spec")
	return l
}

// Value returns the items as a []string.
func (l *List) Value() any {
	assert.That(l != nil, "list must not be nil")
	out := listItems(l.area.Value())
	assert.That(len(out) <= MaxLines, "item count must stay bounded")
	return out
}

// listItems returns the non-empty lines of text without bullets.
func listItems(text string) []string {
	lines := strings.Split(limitLines(text), "\n")
	out := make([]string, 0, len(lines))
	for _, ln := range lines {
		ln = strings.TrimSpace(ln)
		ln = strings.TrimPrefix(ln, "- ")
		ln = strings.TrimSpace(strings.TrimPrefix(ln, "* "))
		if ln != "" {
			out = append(out, ln)
		}
	}
	assert.That(len(lines) <= MaxLines, "line count must stay bounded")
	assert.That(len(out) <= len(lines), "item count must not exceed the line count")
	return out
}

// SetValue sets the items. It accepts a []string, a []any of strings, a string, or nil.
func (l *List) SetValue(v any) error {
	assert.That(l != nil, "list must not be nil")
	if s, ok := v.(string); ok {
		l.SetText(s)
		return nil
	}
	items, err := stringList(v)
	if err != nil {
		return err
	}
	l.SetText(strings.Join(items, "\n"))
	assert.That(l.area.LineCount() <= MaxLines, "line count must stay bounded")
	return nil
}

// Verify returns an error text when the list holds fewer items than MinItems.
func (l *List) Verify() string {
	assert.That(l != nil, "list must not be nil")
	n := len(listItems(l.area.Value()))
	assert.That(n >= 0, "item count must not be negative")
	return minItemsText(n, l.minItems)
}

// minItemsText returns an error text when n is less than minItems.
func minItemsText(n, minItems int) string {
	assert.That(n >= 0, "item count must not be negative")
	assert.That(minItems >= 0, "minimum item count must not be negative")
	if n >= minItems {
		return ""
	}
	if minItems == 1 {
		return "Add one item or more."
	}
	return fmt.Sprintf("Add %d items or more.", minItems)
}
