package templates

import (
	"bytes"
	"encoding/json"
	"fmt"

	"cuelang.org/go/cue"

	"github.com/infrashift/mcp-jira/internal/assert"
)

// jsonSchemaDialect is the URI of JSON Schema draft 2020-12.
const jsonSchemaDialect = "https://json-schema.org/draft/2020-12/schema"

// exampleProject is the project key placeholder. It agrees with the project key pattern.
const exampleProject = "PROJ"

// JSONSchema returns s as a JSON Schema draft 2020-12 object.
// The result is safe to encode with encoding/json.
func (s Schema) JSONSchema() map[string]any {
	assert.That(s.Name != "", "schema name must not be empty")
	props, required := objectProperties(s.Fields)
	props[fieldIssueType] = map[string]any{
		"const":       s.IssueType,
		"description": "Jira issue type. The template sets it.",
	}
	out := map[string]any{
		"$schema":              jsonSchemaDialect,
		"title":                s.Name,
		"description":          fmt.Sprintf("Input for the %s template (%s).", s.Name, s.Kind),
		"type":                 "object",
		"properties":           props,
		"required":             required,
		"additionalProperties": false,
	}
	assert.That(len(props) == len(s.Fields)+1, "each field must get a property")
	return out
}

// objectProperties returns the properties and the required names of fields.
func objectProperties(fields []FieldSpec) (map[string]any, []string) {
	assert.That(len(fields) <= maxSchemaFields, "field count must stay bounded")
	props := make(map[string]any, len(fields)+1)
	required := make([]string, 0, len(fields))
	for _, f := range fields {
		props[f.Name] = topProperty(f)
		if f.Required {
			required = append(required, f.Name)
		}
	}
	assert.That(len(required) <= len(fields), "required names must be fields")
	return props, required
}

// topProperty returns the JSON Schema of one top-level field.
func topProperty(f FieldSpec) map[string]any {
	assert.That(f.Name != "", "field name must not be empty")
	if f.Kind != FieldItems {
		return leafProperty(f)
	}
	props := make(map[string]any, len(f.Item))
	required := make([]string, 0, len(f.Item))
	for _, sub := range f.Item {
		props[sub.Name] = leafProperty(sub)
		if sub.Required {
			required = append(required, sub.Name)
		}
	}
	p := baseProperty(f)
	p["type"] = "array"
	p["items"] = map[string]any{
		"type":                 "object",
		"properties":           props,
		"required":             required,
		"additionalProperties": false,
	}
	assert.That(len(props) == len(f.Item), "each item field must get a property")
	return p
}

// leafProperty returns the JSON Schema of one field that is not items.
func leafProperty(f FieldSpec) map[string]any {
	assert.That(f.Kind != FieldItems, "leaf property must not be items")
	p := baseProperty(f)
	switch f.Kind {
	case FieldNumber:
		p["type"] = "number"
	case FieldBool:
		p["type"] = "boolean"
	case FieldEnum:
		p["type"] = "string"
		p["enum"] = f.Options
	case FieldList:
		p["type"] = "array"
		p["items"] = map[string]any{"type": "string"}
	default:
		p["type"] = "string"
	}
	assert.That(p["type"] != nil, "property must have a type")
	return p
}

// baseProperty returns the title, description, default, and minItems of f.
func baseProperty(f FieldSpec) map[string]any {
	assert.That(f.Label != "", "field label must not be empty")
	p := map[string]any{"title": f.Label}
	if f.Help != "" {
		p["description"] = f.Help
	}
	if f.Default != nil {
		p["default"] = f.Default
	}
	if f.MinItems > 0 {
		p["minItems"] = f.MinItems
	}
	assert.That(len(p) <= 4, "base property must hold at most 4 keys")
	return p
}

// exampleField is one top-level key and value of an example payload.
type exampleField struct {
	name  string
	value any
}

// Example returns a JSON example payload for template name.
// The payload holds the defaults and placeholders for the required fields.
// The payload passes Verify.
func (e *Engine) Example(name string) ([]byte, error) {
	assert.That(e != nil, "engine must not be nil")
	s, err := e.Schema(name)
	if err != nil {
		return nil, err
	}
	values, err := e.exampleValues(s)
	if err != nil {
		return nil, err
	}
	out, err := orderedJSON(values)
	if err != nil {
		return nil, err
	}
	if err := e.Verify(s.Name, out); err != nil {
		return nil, fmt.Errorf("%w: example for %s fails: %w", errBadTemplate, s.Name, err)
	}
	assert.That(json.Valid(out), "example must be valid JSON")
	return out, nil
}

// exampleValues returns the example value of each field in source order.
func (e *Engine) exampleValues(s Schema) ([]exampleField, error) {
	key, item, err := e.lookup(s.Name)
	if err != nil {
		return nil, err
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	def, err := e.definition(key, item)
	if err != nil {
		return nil, err
	}
	out := make([]exampleField, 0, len(s.Fields))
	for _, f := range s.Fields {
		if v, ok := e.exampleValue(def, f); ok {
			out = append(out, exampleField{name: f.Name, value: v})
		}
	}
	assert.That(len(out) <= len(s.Fields), "example must hold only known fields")
	assert.That(len(s.Fields) <= maxSchemaFields, "schema fields must stay bounded")
	return out, nil
}

// exampleValue returns the example value of one top-level field. It reports
// false for an optional field without a default. The caller must hold e.mu.
func (e *Engine) exampleValue(def cue.Value, f FieldSpec) (any, bool) {
	assert.That(def.Exists(), "definition must exist")
	if f.Default != nil {
		return f.Default, true
	}
	if !f.Required {
		return nil, false
	}
	fv := def.LookupPath(cue.MakePath(cue.Str(f.Name)))
	assert.That(fv.Exists(), "required field must exist")
	switch f.Kind {
	case FieldLine, FieldArea:
		return e.pick(fv, []any{"<" + f.Name + ">", exampleProject, "example"}), true
	case FieldNumber:
		return e.pick(fv, []any{0, 1}), true
	case FieldItems:
		return itemsPlaceholder(f), true
	}
	return placeholder(f), true
}

// pick returns the first candidate that v accepts, or the first candidate.
// The caller must hold e.mu.
func (e *Engine) pick(v cue.Value, candidates []any) any {
	assert.That(len(candidates) > 0, "candidates must not be empty")
	for _, c := range candidates {
		if v.Unify(e.ctx.Encode(c)).Validate(cue.Concrete(true)) == nil {
			return c
		}
	}
	assert.That(v.Exists(), "field value must exist")
	return candidates[0]
}

// placeholder returns the example value of a field that is not items.
func placeholder(f FieldSpec) any {
	assert.That(f.Kind != FieldItems, "placeholder must not be items")
	switch f.Kind {
	case FieldNumber:
		return 0
	case FieldBool:
		return false
	case FieldEnum:
		if len(f.Options) > 0 {
			return f.Options[0]
		}
	case FieldList:
		out := make([]string, f.MinItems)
		for i := range out {
			out[i] = fmt.Sprintf("<%s %d>", f.Name, i+1)
		}
		return out
	}
	assert.That(f.Name != "", "field name must not be empty")
	return "<" + f.Name + ">"
}

// itemsPlaceholder returns MinItems example structs for an items field.
func itemsPlaceholder(f FieldSpec) []map[string]any {
	assert.That(f.Kind == FieldItems, "field must be items")
	out := make([]map[string]any, f.MinItems)
	for i := range out {
		elem := make(map[string]any, len(f.Item))
		for _, sub := range f.Item {
			switch {
			case sub.Default != nil:
				elem[sub.Name] = sub.Default
			case sub.Required:
				elem[sub.Name] = placeholder(sub)
			}
		}
		out[i] = elem
	}
	assert.That(len(out) == f.MinItems, "items placeholder must hold MinItems entries")
	return out
}

// orderedJSON encodes fields as one indented JSON object in field order.
// It does not escape the < and > characters of the placeholders.
func orderedJSON(fields []exampleField) ([]byte, error) {
	assert.That(len(fields) <= maxSchemaFields, "field count must stay bounded")
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	buf.WriteByte('{')
	for i, f := range fields {
		if i > 0 {
			buf.WriteByte(',')
		}
		if err := enc.Encode(f.name); err != nil {
			return nil, err
		}
		buf.WriteByte(':')
		if err := enc.Encode(f.value); err != nil {
			return nil, err
		}
	}
	buf.WriteByte('}')
	var out bytes.Buffer
	if err := json.Indent(&out, buf.Bytes(), "", "  "); err != nil {
		return nil, err
	}
	out.WriteByte('\n')
	assert.That(out.Len() >= 3, "example JSON must hold an object")
	return out.Bytes(), nil
}
