package form

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/infrashift/mcp-jira/internal/assert"
	"github.com/infrashift/mcp-jira/internal/templates"
)

// Field names of the short item form.
const (
	shortItem  = "item"
	shortOwner = "owner"
	shortDone  = "done"
)

// maxPairs is the maximum number of key=value pairs on one item line.
const maxPairs = 32

// Items is a multi-line field with one struct on each line. Value() returns a []map[string]any.
//
// The general line form is "key=value; key=value". A "\;" puts a semicolon in a value.
// A list value uses commas between its strings. A bool value is true, false, yes, no, or x.
//
// When the item fields are item, owner, and done, a line can also use the short form
// "- [x] owner: text" or "- [ ] text". The owner is one word before ": ", or "**owner:**".
type Items struct {
	textBox
	specs    []templates.FieldSpec
	minItems int
	short    bool
}

// NewItems makes an Items field from spec. It reads Item, MinItems, Placeholder, and Rows.
func NewItems(spec Spec) *Items {
	assert.That(len(spec.Item) > 0 && len(spec.Item) <= MaxFields, "item field count must stay in bounds")
	it := &Items{
		textBox:  newTextBox(spec, rowsOf(spec, defaultListRows)),
		specs:    append([]templates.FieldSpec(nil), spec.Item...),
		minItems: max(spec.MinItems, 0),
	}
	it.short = hasShortForm(it.specs)
	assert.That(len(it.specs) == len(spec.Item), "item specs must be copied")
	return it
}

// hasShortForm reports true when specs hold the item, owner, and done fields.
func hasShortForm(specs []templates.FieldSpec) bool {
	assert.That(len(specs) <= MaxFields, "item field count must stay bounded")
	found := 0
	for _, s := range specs {
		switch {
		case s.Name == shortItem && (s.Kind == templates.FieldLine || s.Kind == templates.FieldArea):
			found++
		case s.Name == shortOwner && (s.Kind == templates.FieldLine || s.Kind == templates.FieldArea):
			found++
		case s.Name == shortDone && s.Kind == templates.FieldBool:
			found++
		}
	}
	assert.That(found <= len(specs), "match count must not exceed the field count")
	return found == 3
}

// View returns a format hint and the text area.
func (it *Items) View() string {
	assert.That(it != nil, "items must not be nil")
	hint := "one item on each line: " + it.formHint()
	assert.That(hint != "", "items hint must not be empty")
	return it.styles.Muted.Render(hint) + "\n" + it.textBox.View()
}

// formHint returns an example line for the item fields.
func (it *Items) formHint() string {
	assert.That(len(it.specs) > 0, "items must have item fields")
	if it.short {
		return "- [ ] owner: text  or  - [x] text"
	}
	parts := make([]string, 0, len(it.specs))
	for _, s := range it.specs {
		parts = append(parts, s.Name+"=…")
	}
	assert.That(len(parts) == len(it.specs), "each field must have a hint")
	return strings.Join(parts, "; ")
}

// Update applies one message to the text area.
func (it *Items) Update(msg tea.Msg) tea.Cmd {
	assert.That(it != nil, "items must not be nil")
	assert.That(len(it.specs) > 0, "items must have item fields")
	return it.textBox.Update(msg)
}

// Value returns the items that parse without error.
func (it *Items) Value() any {
	assert.That(it != nil, "items must not be nil")
	items, msg := it.parse()
	assert.That(msg == "" || len(items) < MaxLines, "item count must stay bounded")
	return items
}

// Verify returns the first parse error, or an error text when the list holds fewer items than MinItems.
func (it *Items) Verify() string {
	assert.That(it != nil, "items must not be nil")
	items, msg := it.parse()
	if msg != "" {
		return msg
	}
	assert.That(len(items) <= MaxLines, "item count must stay bounded")
	return minItemsText(len(items), it.minItems)
}

// parse converts each non-empty line to one item. It returns the first error text.
func (it *Items) parse() ([]map[string]any, string) {
	assert.That(it != nil, "items must not be nil")
	lines := strings.Split(limitLines(it.area.Value()), "\n")
	out := make([]map[string]any, 0, len(lines))
	first := ""
	for i, ln := range lines {
		ln = strings.TrimSpace(ln)
		if ln == "" {
			continue
		}
		item, msg := it.parseLine(ln)
		if msg != "" {
			if first == "" {
				first = fmt.Sprintf("Line %d: %s", i+1, msg)
			}
			continue
		}
		out = append(out, item)
	}
	assert.That(len(out) <= len(lines), "item count must not exceed the line count")
	return out, first
}

// parseLine converts one line to one item.
func (it *Items) parseLine(ln string) (map[string]any, string) {
	assert.That(ln != "", "item line must not be empty")
	if it.short && isShortLine(ln) {
		item := shortItemOf(ln)
		return item, it.absent(item)
	}
	item, msg := it.pairItem(ln)
	if msg != "" {
		return nil, msg
	}
	assert.That(item != nil, "a parsed item must not be nil")
	return item, it.absent(item)
}

// isShortLine reports true when ln starts with a bullet or a check box.
func isShortLine(ln string) bool {
	assert.That(ln != "", "item line must not be empty")
	ok := strings.HasPrefix(ln, "- ") || strings.HasPrefix(ln, "* ") || strings.HasPrefix(ln, "[")
	assert.That(len(ln) > 0, "item line must hold text")
	return ok
}

// shortItemOf converts a short form line to an item.
func shortItemOf(ln string) map[string]any {
	assert.That(ln != "", "item line must not be empty")
	rest := strings.TrimPrefix(strings.TrimPrefix(ln, "- "), "* ")
	rest = strings.TrimSpace(rest)
	done := false
	switch {
	case strings.HasPrefix(rest, "[x]") || strings.HasPrefix(rest, "[X]"):
		done = true
		rest = rest[3:]
	case strings.HasPrefix(rest, "[ ]"):
		rest = rest[3:]
	case strings.HasPrefix(rest, "[]"):
		rest = rest[2:]
	}
	owner, text := splitOwner(strings.TrimSpace(rest))
	item := map[string]any{shortDone: done}
	if text != "" {
		item[shortItem] = text
	}
	if owner != "" {
		item[shortOwner] = owner
	}
	assert.That(len(item) >= 1 && len(item) <= 3, "short item must hold one to three fields")
	return item
}

// splitOwner splits "owner: text" or "**owner:** text" into owner and text.
// The plain owner form needs one word before ": ".
func splitOwner(rest string) (string, string) {
	if strings.HasPrefix(rest, "**") {
		if idx := strings.Index(rest, ":**"); idx > 2 {
			return strings.TrimSpace(rest[2:idx]), strings.TrimSpace(rest[idx+3:])
		}
	}
	idx := strings.Index(rest, ": ")
	if idx <= 0 || strings.ContainsAny(rest[:idx], " \t") {
		return "", rest
	}
	assert.That(idx < len(rest), "owner split must stay in bounds")
	assert.That(rest[:idx] != "", "owner must not be empty")
	return rest[:idx], strings.TrimSpace(rest[idx+2:])
}

// pairItem converts a "key=value; key=value" line to an item.
func (it *Items) pairItem(ln string) (map[string]any, string) {
	assert.That(ln != "", "item line must not be empty")
	pairs := splitPairs(ln)
	if len(pairs) > maxPairs {
		return nil, fmt.Sprintf("a line can hold at most %d pairs", maxPairs)
	}
	item := make(map[string]any, len(pairs))
	for _, pair := range pairs {
		if strings.TrimSpace(pair) == "" {
			continue
		}
		k, raw, ok := strings.Cut(pair, "=")
		if !ok {
			return nil, fmt.Sprintf("%q is not in key=value form", strings.TrimSpace(pair))
		}
		k = strings.TrimSpace(k)
		spec, found := it.spec(k)
		if !found {
			return nil, fmt.Sprintf("%q is not an item field", k)
		}
		val, msg := convertItem(spec, strings.TrimSpace(raw))
		if msg != "" {
			return nil, msg
		}
		if val != nil {
			item[k] = val
		}
	}
	assert.That(len(item) <= len(pairs), "field count must not exceed the pair count")
	return item, ""
}

// splitPairs splits ln at each ";" that has no "\" before it.
func splitPairs(ln string) []string {
	assert.That(ln != "", "item line must not be empty")
	parts := make([]string, 0, 8)
	var cur strings.Builder
	esc := false
	for _, r := range ln {
		switch {
		case esc:
			if r != ';' {
				cur.WriteRune('\\')
			}
			cur.WriteRune(r)
			esc = false
		case r == '\\':
			esc = true
		case r == ';':
			parts = append(parts, cur.String())
			cur.Reset()
		default:
			cur.WriteRune(r)
		}
	}
	if esc {
		cur.WriteRune('\\')
	}
	parts = append(parts, cur.String())
	assert.That(len(parts) >= 1, "split must give one part or more")
	return parts
}

// spec returns the item field spec with the given name.
func (it *Items) spec(name string) (templates.FieldSpec, bool) {
	assert.That(len(it.specs) <= MaxFields, "item field count must stay bounded")
	for _, s := range it.specs {
		if s.Name == name {
			return s, true
		}
	}
	assert.That(len(it.specs) > 0, "items must have item fields")
	return templates.FieldSpec{}, false
}

// absent returns an error text for the first required item field that item does not hold.
func (it *Items) absent(item map[string]any) string {
	assert.That(item != nil, "item must not be nil")
	assert.That(len(it.specs) <= MaxFields, "item field count must stay bounded")
	for _, s := range it.specs {
		if _, ok := item[s.Name]; s.Required && !ok {
			return fmt.Sprintf("add %s", s.Name)
		}
	}
	return ""
}
