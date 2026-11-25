package form

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/infrashift/mcp-jira/internal/assert"
)

// base holds the data that all widgets share.
type base struct {
	name     string
	label    string
	help     string
	required bool
	err      string
	width    int
	focused  bool
	styles   Styles
}

// newBase makes the shared data of a widget from spec.
func newBase(spec Spec) base {
	assert.That(spec.Name != "", "field name must not be empty")
	b := base{
		name: spec.Name, label: spec.Label, help: spec.Help,
		required: spec.Required, width: defaultWidth, styles: DefaultStyles(),
	}
	if b.label == "" {
		b.label = spec.Name
	}
	assert.That(b.label != "", "field label must not be empty")
	return b
}

// Name returns the key of the field in Values().
func (b *base) Name() string {
	assert.That(b != nil, "field must not be nil")
	assert.That(b.name != "", "field name must not be empty")
	return b.name
}

// Label returns the title of the field.
func (b *base) Label() string {
	assert.That(b != nil, "field must not be nil")
	assert.That(b.label != "", "field label must not be empty")
	return b.label
}

// Help returns the help text of the field.
func (b *base) Help() string {
	assert.That(b != nil, "field must not be nil")
	assert.That(b.name != "", "field name must not be empty")
	return b.help
}

// Required reports true when the field is necessary.
func (b *base) Required() bool {
	assert.That(b != nil, "field must not be nil")
	assert.That(b.name != "", "field name must not be empty")
	return b.required
}

// SetError sets the error text of the field.
func (b *base) SetError(msg string) {
	assert.That(b != nil, "field must not be nil")
	b.err = strings.TrimSpace(msg)
	assert.That(len(b.err) <= len(msg), "error text must not grow")
}

// Err returns the error text of the field.
func (b *base) Err() string {
	assert.That(b != nil, "field must not be nil")
	assert.That(b.name != "", "field name must not be empty")
	return b.err
}

// SetStyles sets the styles that the widget uses for its rows.
func (b *base) SetStyles(s Styles) {
	assert.That(b != nil, "field must not be nil")
	b.styles = s
	assert.That(b.name != "", "field name must not be empty")
}

// setWidth stores a widget width of one cell or more.
func (b *base) setWidth(w int) {
	assert.That(b != nil, "field must not be nil")
	b.width = max(w, 1)
	assert.That(b.width >= 1, "field width must be positive")
}

// styled is a widget that takes the Form styles.
type styled interface {
	SetStyles(s Styles)
}

// requiredText returns the error text for an empty required field.
func requiredText(required bool, empty bool) string {
	assert.That(msgRequired != "", "required message must not be empty")
	if required && empty {
		return msgRequired
	}
	assert.That(!required || !empty, "a required field must not be empty here")
	return ""
}

// msgRequired is the error text for an empty required field.
const msgRequired = "Enter a value."

// stringValue converts a string or nil value to a string.
func stringValue(v any) (string, error) {
	switch x := v.(type) {
	case nil:
		return "", nil
	case string:
		assert.That(v != nil, "string value must not be nil")
		return x, nil
	default:
		assert.That(x != nil, "unknown value must not be nil")
		return "", fmt.Errorf("value %T is not a string", v)
	}
}

// stringList converts a []string, a []any of strings, or nil to a []string.
func stringList(v any) ([]string, error) {
	switch x := v.(type) {
	case nil:
		return []string{}, nil
	case []string:
		out := make([]string, len(x))
		copy(out, x)
		return out, nil
	case []any:
		out := make([]string, 0, len(x))
		for _, e := range x {
			s, ok := e.(string)
			if !ok {
				return nil, fmt.Errorf("list element %T is not a string", e)
			}
			out = append(out, s)
		}
		assert.That(len(out) == len(x), "each element must convert")
		return out, nil
	default:
		assert.That(x != nil, "unknown value must not be nil")
		return nil, fmt.Errorf("value %T is not a list of strings", v)
	}
}

// keyText returns the key name of msg, or "" when msg is not a key press.
func keyText(msg tea.Msg) string {
	assert.That(keyEnter != "" && keySpace != "", "key names must not be empty")
	k, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return ""
	}
	s := k.String()
	assert.That(s != "" || k.Code == 0, "a key press must have a name")
	return s
}

// typedText returns the printable text of a key press without ctrl or alt.
func typedText(msg tea.Msg) string {
	assert.That(MaxFilter > 0, "MaxFilter must stay positive")
	k, ok := msg.(tea.KeyPressMsg)
	if !ok || k.Text == "" || k.Text == " " {
		return ""
	}
	if k.Mod.Contains(tea.ModCtrl) || k.Mod.Contains(tea.ModAlt) {
		return ""
	}
	assert.That(k.Text != "", "typed text must not be empty")
	return k.Text
}

// window returns the first and the end index of a visible row window.
// The window holds the cursor row.
func window(cursor, total, rows int) (int, int) {
	assert.That(rows > 0, "window rows must be positive")
	assert.That(total >= 0, "window total must not be negative")
	start := min(max(cursor-rows/2, 0), max(total-rows, 0))
	end := min(total, start+rows)
	return start, end
}

// optionList copies at most MaxOptions options.
func optionList(opts []Option) []Option {
	assert.That(MaxOptions > 0, "MaxOptions must stay positive")
	n := min(len(opts), MaxOptions)
	out := make([]Option, n)
	copy(out, opts[:n])
	for i := range out {
		if out[i].Label == "" {
			out[i].Label = out[i].Value
		}
	}
	assert.That(len(out) <= MaxOptions, "option count must stay bounded")
	return out
}

// rowsOf returns the visible row count of spec, or def when spec has none.
func rowsOf(spec Spec, def int) int {
	assert.That(def > 0, "default row count must be positive")
	rows := spec.Rows
	if rows <= 0 {
		rows = def
	}
	rows = min(rows, MaxLines)
	assert.That(rows > 0, "row count must be positive")
	return rows
}
