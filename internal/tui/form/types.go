// Package form gives a form framework for the Bubble Tea TUI.
//
// A Form holds a list of Field widgets. The widgets use Bubbles text
// inputs and text areas. FromSchema makes a Form from a template Schema.
// The Form sends SubmitMsg, CancelMsg, and EditRequestMsg values as
// tea.Msg values. The TUI sends EditResultMsg values back to the Form.
package form

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/infrashift/mcp-jira/internal/assert"
	"github.com/infrashift/mcp-jira/internal/templates"
)

// Limits of the form framework.
const (
	// MaxFields is the maximum number of fields in one Form.
	MaxFields = 64
	// MaxOptions is the maximum number of options in one Select or Multi.
	MaxOptions = 1000
	// MaxLines is the maximum number of text lines in one text field.
	MaxLines = 500
	// MaxErrors is the maximum number of errors that SetErrors reads.
	MaxErrors = 64
	// MaxFilter is the maximum number of runes in a Select filter.
	MaxFilter = 64
	// LineLimit is the rune limit of a Line field from a Schema.
	LineLimit = 255
)

// Default sizes.
const (
	defaultWidth    = 80
	defaultRows     = 5
	defaultTextRows = 5
	defaultListRows = 4
	maxPreviewLines = 40
	minInnerWidth   = 8
)

// Key names that the Form reads.
const (
	keySave    = "ctrl+s"
	keyCancel  = "esc"
	keyNext    = "tab"
	keyPrev    = "shift+tab"
	keyEditor  = "ctrl+e"
	keyPreview = "ctrl+p"
	keyUp      = "up"
	keyDown    = "down"
	keyEnter   = "enter"
	keySpace   = "space"
	keyBack    = "backspace"
)

// SubmitMsg tells the TUI that the user saved the form.
// The Form sends it only when all fields are correct.
type SubmitMsg struct {
	// Form is the ID of the Form.
	Form string
	// Values holds the field values. Values() gives the same map.
	Values map[string]any
}

// CancelMsg tells the TUI that the user closed the form without a save.
type CancelMsg struct {
	// Form is the ID of the Form.
	Form string
}

// EditRequestMsg tells the TUI to open Text in an external editor.
// The TUI sends an EditResultMsg with the same Form and Field values back.
type EditRequestMsg struct {
	// Form is the ID of the Form.
	Form string
	// Field is the name of the field.
	Field string
	// Text is the current text of the field.
	Text string
}

// EditResultMsg gives the result of an external edit to the Form.
// When Err is not nil, the Form shows Err on the field and keeps the text.
type EditResultMsg struct {
	// Form is the ID of the Form.
	Form string
	// Field is the name of the field.
	Field string
	// Text is the new text of the field.
	Text string
	// Err is the editor error, or nil.
	Err error
}

// Previewer converts Markdown text to styled text for the preview pane.
type Previewer interface {
	// Render returns the styled form of md for the given width.
	Render(md string, width int) string
}

// Option is one choice of a Select or a Multi field.
type Option struct {
	// Value is the value that Value() returns.
	Value string
	// Label is the text that the widget shows.
	Label string
}

// Spec holds the settings of one field widget.
// Each constructor reads only the settings that apply to its widget.
type Spec struct {
	// Name is the key of the field in Values(). It must not be empty.
	Name string
	// Label is the title of the field. When empty, the Form shows Name.
	Label string
	// Help is a short text below the label.
	Help string
	// Placeholder is the text that an empty text widget shows.
	Placeholder string
	// Required makes the field necessary.
	Required bool
	// CharLimit is the rune limit of a Line or a Number. Zero means no limit.
	CharLimit int
	// Rows is the visible height of a text widget or of a choice list.
	Rows int
	// MinItems is the minimum number of items of a List or Items field.
	MinItems int
	// Options holds the choices of a Select or a Multi field.
	Options []Option
	// Item holds the item fields of an Items field.
	Item []templates.FieldSpec
}

// Field is one input widget of a Form.
// All widgets in this package use pointer receivers.
type Field interface {
	// Name returns the key of the field in Values().
	Name() string
	// Label returns the title of the field.
	Label() string
	// Help returns the help text of the field.
	Help() string
	// Required reports true when the field is necessary.
	Required() bool
	// Focus gives the input focus to the field.
	Focus() tea.Cmd
	// Blur removes the input focus from the field.
	Blur()
	// SetWidth sets the width of the widget in cells.
	SetWidth(w int)
	// Update applies one message to the field.
	Update(msg tea.Msg) tea.Cmd
	// View returns the widget text.
	View() string
	// Value returns the JSON value of the field. Empty values are nil, "", or empty lists.
	Value() any
	// SetValue replaces the value of the field.
	SetValue(v any) error
	// SetError sets the error text of the field. An empty text removes the error.
	SetError(msg string)
	// Err returns the error text of the field.
	Err() string
	// Dirty reports true when the value differs from the clean value.
	Dirty() bool
	// MarkClean makes the current value the clean value.
	MarkClean()
	// Verify returns an error text, or "" when the value is correct.
	Verify() string
	// Captures reports true when the widget uses the key itself.
	// The Form moves the focus on up, down, and enter only when the widget does not use them.
	Captures(key string) bool
}

// editable is a field that an external editor can change.
type editable interface {
	EditText() string
	SetText(text string)
}

// previewable is a field that can show a preview pane.
type previewable interface {
	TogglePreview()
	SetPreviewer(p Previewer)
}

// Styles holds the lipgloss styles of a Form.
// The TUI copies its theme styles into a Styles value.
type Styles struct {
	// Label is the style of a field label.
	Label lipgloss.Style
	// Help is the style of the help text.
	Help lipgloss.Style
	// Focused is the style of the label and the cursor row of the focused field.
	Focused lipgloss.Style
	// Blurred is the style of a widget without focus.
	Blurred lipgloss.Style
	// Error is the style of an error text.
	Error lipgloss.Style
	// Selected is the style of a chosen option.
	Selected lipgloss.Style
	// Muted is the style of hints and empty values.
	Muted lipgloss.Style
	// Title is the style of the form title.
	Title lipgloss.Style
	// Dialog is the style of the frame around the form.
	Dialog lipgloss.Style
}

// DefaultStyles returns a plain set of styles for a dark terminal.
func DefaultStyles() Styles {
	accent := lipgloss.Color("#7AA2F7")
	muted := lipgloss.Color("#737AA2")
	s := Styles{
		Label:    lipgloss.NewStyle().Bold(true),
		Help:     lipgloss.NewStyle().Foreground(muted),
		Focused:  lipgloss.NewStyle().Bold(true).Foreground(accent),
		Blurred:  lipgloss.NewStyle(),
		Error:    lipgloss.NewStyle().Foreground(lipgloss.Color("#F7768E")),
		Selected: lipgloss.NewStyle().Foreground(lipgloss.Color("#9ECE6A")).Bold(true),
		Muted:    lipgloss.NewStyle().Foreground(muted),
		Title:    lipgloss.NewStyle().Bold(true).Foreground(accent),
		Dialog: lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).
			BorderForeground(accent).Padding(0, 1),
	}
	assert.That(s.Dialog.GetHorizontalFrameSize() > 0, "dialog must have a frame")
	assert.That(s.Dialog.GetVerticalFrameSize() > 0, "dialog must have a vertical frame")
	return s
}

// cmdOf returns a command that sends msg.
func cmdOf(msg tea.Msg) tea.Cmd {
	assert.That(msg != nil, "command message must not be nil")
	cmd := func() tea.Msg {
		assert.That(msg != nil, "command message must not be nil")
		assert.That(MaxFields > 0, "MaxFields must stay positive")
		return msg
	}
	assert.That(cmd != nil, "command must not be nil")
	return cmd
}
