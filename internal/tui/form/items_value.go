package form

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/infrashift/mcp-jira/internal/assert"
	"github.com/infrashift/mcp-jira/internal/templates"
)

// convertItem converts the raw text of one item field to its JSON value.
// It returns nil for empty text.
func convertItem(spec templates.FieldSpec, raw string) (any, string) {
	assert.That(spec.Name != "", "item field name must not be empty")
	if raw == "" {
		return nil, ""
	}
	switch spec.Kind {
	case templates.FieldBool:
		return parseBool(spec.Name, raw)
	case templates.FieldNumber:
		f, err := strconv.ParseFloat(raw, 64)
		if err != nil {
			return nil, fmt.Sprintf("%s needs a number", spec.Name)
		}
		return f, ""
	case templates.FieldList:
		return listItemsOf(raw), ""
	case templates.FieldEnum:
		for _, o := range spec.Options {
			if o == raw {
				return raw, ""
			}
		}
		return nil, fmt.Sprintf("%s needs one of: %s", spec.Name, strings.Join(spec.Options, ", "))
	}
	assert.That(raw != "", "string item text must not be empty")
	return raw, ""
}

// parseBool converts true, yes, y, x, or 1 to true and false, no, n, or 0 to false.
func parseBool(name, raw string) (any, string) {
	assert.That(name != "", "item field name must not be empty")
	assert.That(raw != "", "bool text must not be empty")
	switch strings.ToLower(raw) {
	case "true", "yes", "y", "x", "1":
		return true, ""
	case "false", "no", "n", "0":
		return false, ""
	}
	return nil, fmt.Sprintf("%s needs true or false", name)
}

// listItemsOf splits raw at commas and drops empty strings.
func listItemsOf(raw string) []string {
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	assert.That(len(parts) >= 1, "split must give one part or more")
	assert.That(len(out) <= len(parts), "item count must not exceed the part count")
	return out
}

// SetValue sets the items. It accepts a []map[string]any, a []any of maps, a string, or nil.
func (it *Items) SetValue(v any) error {
	assert.That(it != nil, "items must not be nil")
	if s, ok := v.(string); ok {
		it.SetText(s)
		return nil
	}
	items, err := itemMaps(v)
	if err != nil {
		return err
	}
	lines := make([]string, 0, len(items))
	for _, m := range items {
		ln, err := it.formatItem(m)
		if err != nil {
			return err
		}
		lines = append(lines, ln)
	}
	it.SetText(strings.Join(lines, "\n"))
	assert.That(len(lines) == len(items), "each item must give one line")
	return nil
}

// itemMaps converts a []map[string]any, a []any of maps, or nil to a []map[string]any.
func itemMaps(v any) ([]map[string]any, error) {
	switch x := v.(type) {
	case nil:
		return nil, nil
	case []map[string]any:
		return x, nil
	case []any:
		out := make([]map[string]any, 0, len(x))
		for _, e := range x {
			m, ok := e.(map[string]any)
			if !ok {
				return nil, fmt.Errorf("item %T is not an object", e)
			}
			out = append(out, m)
		}
		assert.That(len(out) == len(x), "each element must convert")
		return out, nil
	default:
		assert.That(x != nil, "unknown value must not be nil")
		return nil, fmt.Errorf("value %T is not a list of objects", v)
	}
}

// formatItem converts one item to one line of text.
func (it *Items) formatItem(m map[string]any) (string, error) {
	assert.That(len(it.specs) > 0, "items must have item fields")
	for k := range m {
		if _, found := it.spec(k); !found {
			return "", fmt.Errorf("%q is not an item field", k)
		}
	}
	if it.short {
		return formatShort(m), nil
	}
	parts := make([]string, 0, len(it.specs))
	for _, s := range it.specs {
		if v, ok := m[s.Name]; ok && v != nil {
			parts = append(parts, s.Name+"="+strings.ReplaceAll(itemText(v), ";", `\;`))
		}
	}
	assert.That(len(parts) <= len(it.specs), "pair count must not exceed the field count")
	return strings.Join(parts, "; "), nil
}

// formatShort converts one item to a short form line.
func formatShort(m map[string]any) string {
	assert.That(m != nil, "item must not be nil")
	box := "[ ]"
	if done, ok := m[shortDone].(bool); ok && done {
		box = "[x]"
	}
	text := itemText(m[shortItem])
	owner, ok := m[shortOwner].(string)
	if !ok || owner == "" {
		return "- " + box + " " + text
	}
	if strings.ContainsAny(owner, " \t") {
		return "- " + box + " **" + owner + ":** " + text
	}
	assert.That(owner != "", "owner must not be empty")
	return "- " + box + " " + owner + ": " + text
}

// itemText converts one item field value to text.
func itemText(v any) string {
	switch x := v.(type) {
	case nil:
		return ""
	case string:
		return strings.ReplaceAll(x, "\n", " ")
	case bool:
		return strconv.FormatBool(x)
	case float64:
		return strconv.FormatFloat(x, 'f', -1, 64)
	case []string:
		return strings.Join(x, ", ")
	case []any:
		parts := make([]string, 0, len(x))
		for _, e := range x {
			parts = append(parts, fmt.Sprint(e))
		}
		assert.That(len(parts) == len(x), "each element must convert")
		return strings.Join(parts, ", ")
	default:
		assert.That(x != nil, "unknown value must not be nil")
		return fmt.Sprint(x)
	}
}
