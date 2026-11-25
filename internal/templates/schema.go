package templates

import (
	"encoding/json"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"cuelang.org/go/cue"

	"github.com/infrashift/mcp-jira/internal/assert"
)

// FieldKind names the form widget class of one template field.
type FieldKind string

// Field kinds that a template Schema can hold.
const (
	// FieldLine is a short single-line string.
	FieldLine FieldKind = "line"
	// FieldArea is a long multi-line string.
	FieldArea FieldKind = "area"
	// FieldNumber is a number.
	FieldNumber FieldKind = "number"
	// FieldBool is a boolean value.
	FieldBool FieldKind = "bool"
	// FieldEnum is one string from a fixed set of options.
	FieldEnum FieldKind = "enum"
	// FieldList is a list of strings.
	FieldList FieldKind = "list"
	// FieldItems is a list of structs. The struct fields cannot hold items.
	FieldItems FieldKind = "items"
)

// Schema kinds.
const (
	// SchemaIssue is a template that creates a Jira issue.
	SchemaIssue = "issue"
	// SchemaComment is a template that creates a Jira comment.
	SchemaComment = "comment"
)

// Limits and names for the schema walk.
const (
	maxSchemaFields = 128
	maxExprSteps    = 256
	maxMinItems     = 16
	maxAttrArgs     = 8
	maxLineRunes    = 255
	attrForm        = "form"
	fieldMarkdown   = "markdown"
	fieldIssueType  = "issue_type"
)

// FieldSpec describes one input field of a template.
type FieldSpec struct {
	Name     string      `json:"name"`
	Label    string      `json:"label"`
	Help     string      `json:"help,omitempty"`
	Kind     FieldKind   `json:"kind"`
	Required bool        `json:"required"`
	Default  any         `json:"default,omitempty"`
	Options  []string    `json:"options,omitempty"`
	Item     []FieldSpec `json:"item,omitempty"`
	MinItems int         `json:"min_items,omitempty"`
}

// Schema describes the input fields of one template in source order.
type Schema struct {
	Name       string      `json:"name"`
	Definition string      `json:"definition"`
	Source     string      `json:"source"`
	Kind       string      `json:"kind"`
	IssueType  string      `json:"issue_type,omitempty"`
	Fields     []FieldSpec `json:"fields"`
}

// formAttr holds the arguments of one @form attribute.
type formAttr struct {
	label  string
	widget string
	help   string
}

// Schema returns the machine-readable input schema of template name.
func (e *Engine) Schema(name string) (Schema, error) {
	assert.That(e != nil, "engine must not be nil")
	key, item, err := e.lookup(name)
	if err != nil {
		return Schema{}, err
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	def, err := e.definition(key, item)
	if err != nil {
		return Schema{}, err
	}
	kind, issueType, err := readIssueType(def, item.info.Definition)
	if err != nil {
		return Schema{}, err
	}
	fields, err := e.topFields(def)
	if err != nil {
		return Schema{}, fmt.Errorf("%w: %s: %w", errBadTemplate, key, err)
	}
	out := Schema{
		Name: key, Definition: item.info.Definition, Source: item.info.Source,
		Kind: kind, IssueType: issueType, Fields: fields,
	}
	assert.That(out.Kind == SchemaIssue || out.Kind == SchemaComment, "schema kind must be known")
	return out, nil
}

// readIssueType derives the schema kind from the issue_type field.
func readIssueType(def cue.Value, defName string) (string, string, error) {
	assert.That(def.Exists(), "definition must exist")
	v := def.LookupPath(cue.MakePath(cue.Str(fieldIssueType)))
	if !v.Exists() {
		return "", "", fmt.Errorf("%w: %s has no %s field", errBadTemplate, defName, fieldIssueType)
	}
	s, err := v.String()
	if err != nil || !v.IsConcrete() {
		return "", "", fmt.Errorf("%w: %s.%s must be a concrete string", errBadTemplate, defName, fieldIssueType)
	}
	assert.That(v.Kind() == cue.StringKind, "issue_type must hold a string")
	if s == "" {
		return SchemaComment, "", nil
	}
	return SchemaIssue, s, nil
}

// fieldRef is one input field of a CUE struct.
type fieldRef struct {
	sel   cue.Selector
	value cue.Value
}

// inputFields returns the regular and optional input fields of a struct in source order.
func inputFields(v cue.Value) ([]fieldRef, error) {
	assert.That(v.Exists(), "struct value must exist")
	it, err := v.Fields(cue.Optional(true))
	if err != nil {
		return nil, err
	}
	out := make([]fieldRef, 0, 16)
	i := 0
	for ; i < maxSchemaFields && it.Next(); i++ {
		if !skipField(it.Selector()) {
			out = append(out, fieldRef{sel: it.Selector(), value: it.Value()})
		}
	}
	if i >= maxSchemaFields {
		return nil, fmt.Errorf("struct holds more than %d fields", maxSchemaFields)
	}
	assert.That(len(out) <= i, "field count must not exceed the walked count")
	return out, nil
}

// topFields builds the field specs of a template definition. The caller must hold e.mu.
func (e *Engine) topFields(def cue.Value) ([]FieldSpec, error) {
	refs, err := inputFields(def)
	if err != nil {
		return nil, err
	}
	out := make([]FieldSpec, 0, len(refs))
	for _, ref := range refs {
		spec, elem, err := e.fieldSpec(ref.sel, ref.value)
		if err != nil {
			return nil, err
		}
		if spec.Kind == FieldItems {
			if spec.Item, err = e.itemFields(spec.Name, elem); err != nil {
				return nil, err
			}
		}
		out = append(out, spec)
	}
	assert.That(len(out) == len(refs), "each input field must get a spec")
	assert.That(len(out) <= maxSchemaFields, "field count must stay bounded")
	return out, nil
}

// itemFields builds the field specs of one items element. The caller must hold e.mu.
func (e *Engine) itemFields(parent string, elem cue.Value) ([]FieldSpec, error) {
	assert.That(parent != "", "items field name must not be empty")
	refs, err := inputFields(elem)
	if err != nil {
		return nil, err
	}
	out := make([]FieldSpec, 0, len(refs))
	for _, ref := range refs {
		spec, _, err := e.fieldSpec(ref.sel, ref.value)
		if err != nil {
			return nil, fmt.Errorf("field %s: %w", parent, err)
		}
		if spec.Kind == FieldItems {
			return nil, fmt.Errorf("field %s.%s: items cannot hold items", parent, spec.Name)
		}
		out = append(out, spec)
	}
	assert.That(len(out) == len(refs), "each item field must get a spec")
	return out, nil
}

// skipField reports true for hidden, definition, pattern, and computed fields.
func skipField(sel cue.Selector) bool {
	assert.That(sel.Type() != cue.InvalidSelectorType, "selector must be valid")
	if sel.LabelType() != cue.StringLabel || sel.IsDefinition() {
		return true
	}
	name := sel.Unquoted()
	assert.That(name != "" || sel.String() != "", "field name must be readable")
	return strings.HasPrefix(name, "_") || name == fieldMarkdown || name == fieldIssueType
}

// fieldSpec builds the FieldSpec of one field. For an items field, it also
// returns the element struct, but it does not fill Item. The caller must hold e.mu.
func (e *Engine) fieldSpec(sel cue.Selector, v cue.Value) (FieldSpec, cue.Value, error) {
	name := sel.Unquoted()
	assert.That(name != "", "field name must not be empty")
	attr, err := readFormAttr(v)
	if err != nil {
		return FieldSpec{}, cue.Value{}, fmt.Errorf("field %s: %w", name, err)
	}
	spec := FieldSpec{Name: name, Label: attr.label, Help: attr.help}
	if spec.Label == "" {
		spec.Label = humanize(name)
	}
	elem, err := e.fillKind(&spec, v, attr.widget)
	if err != nil {
		return FieldSpec{}, cue.Value{}, fmt.Errorf("field %s: %w", name, err)
	}
	def, hasDefault := concreteDefault(v)
	spec.Default = def
	spec.Required = sel.ConstraintType() != cue.OptionalConstraint && !hasDefault
	assert.That(spec.Kind != "", "field kind must be set")
	return spec, elem, nil
}

// fillKind sets Kind, Options, and MinItems of spec. For an items field, it
// returns the element struct. The caller must hold e.mu.
func (e *Engine) fillKind(spec *FieldSpec, v cue.Value, widget string) (cue.Value, error) {
	assert.That(spec != nil, "field spec must not be nil")
	k := v.IncompleteKind()
	switch {
	case k == cue.StringKind:
		return cue.Value{}, fillStringKind(spec, v, widget)
	case k == cue.BoolKind:
		spec.Kind = FieldBool
	case k != cue.BottomKind && k&^cue.NumberKind == 0:
		spec.Kind = FieldNumber
	case k == cue.ListKind && widget == "":
		return e.fillListKind(spec, v)
	default:
		return cue.Value{}, fmt.Errorf("kind %v with widget %q is not supported", k, widget)
	}
	if widget != "" {
		return cue.Value{}, fmt.Errorf("widget %q needs a string field", widget)
	}
	assert.That(spec.Kind != "", "field kind must be set")
	return cue.Value{}, nil
}

// fillStringKind sets the enum, line, or area kind of a string field.
func fillStringKind(spec *FieldSpec, v cue.Value, widget string) error {
	assert.That(spec != nil, "field spec must not be nil")
	if opts := enumOptions(v); len(opts) > 0 {
		spec.Kind = FieldEnum
		spec.Options = opts
		if widget != "" {
			return fmt.Errorf("widget %q is not valid for an enum", widget)
		}
		return nil
	}
	switch widget {
	case string(FieldLine), string(FieldArea):
		spec.Kind = FieldKind(widget)
	case "":
		spec.Kind = FieldArea
		if n := maxRunes(v); n > 0 && n <= maxLineRunes {
			spec.Kind = FieldLine
		}
	default:
		return fmt.Errorf("widget %q is not line or area", widget)
	}
	assert.That(spec.Kind == FieldLine || spec.Kind == FieldArea, "string kind must be line or area")
	return nil
}

// fillListKind sets the list or items kind of a list field. For items, it
// returns the element struct. The caller must hold e.mu.
func (e *Engine) fillListKind(spec *FieldSpec, v cue.Value) (cue.Value, error) {
	assert.That(spec != nil, "field spec must not be nil")
	minItems, err := e.minItems(v)
	if err != nil {
		return cue.Value{}, err
	}
	spec.MinItems = minItems
	probe := v.Unify(e.topList(max(minItems, 1)))
	elem := probe.LookupPath(cue.MakePath(cue.Index(0)))
	switch ek := elem.IncompleteKind(); ek {
	case cue.StringKind:
		spec.Kind = FieldList
		return cue.Value{}, nil
	case cue.StructKind:
		spec.Kind = FieldItems
	default:
		return cue.Value{}, fmt.Errorf("list element kind %v is not supported", ek)
	}
	assert.That(spec.Kind == FieldItems, "struct list must be items")
	return elem, nil
}

// minItems finds the smallest list length that v accepts. The caller must hold e.mu.
func (e *Engine) minItems(v cue.Value) (int, error) {
	assert.That(v.Exists(), "list value must exist")
	for n := 0; n <= maxMinItems; n++ {
		if v.Unify(e.topList(n)).Err() == nil {
			return n, nil
		}
	}
	assert.That(maxMinItems > 0, "maxMinItems must stay positive")
	return 0, fmt.Errorf("list needs more than %d items", maxMinItems)
}

// topList returns a closed list of n top values. The caller must hold e.mu.
func (e *Engine) topList(n int) cue.Value {
	assert.That(n >= 0 && n <= maxMinItems, "probe list length must stay bounded")
	elems := make([]string, n)
	for i := range elems {
		elems[i] = "_"
	}
	v := e.ctx.CompileString("[" + strings.Join(elems, ", ") + "]")
	assert.That(v.Err() == nil, "probe list must compile")
	return v
}

// enumOptions returns the concrete string options of a CUE or-expression in source order.
// It returns nil when one option is not a concrete string.
func enumOptions(v cue.Value) []string {
	assert.That(v.Exists(), "enum value must exist")
	stack := []cue.Value{v}
	var opts []string
	seen := map[string]bool{}
	steps := 0
	for ; steps < maxExprSteps && len(stack) > 0; steps++ {
		x := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		next, leaf, ok := enumStep(x)
		if !ok {
			return nil
		}
		stack = append(stack, next...)
		if leaf != nil && !seen[*leaf] {
			seen[*leaf] = true
			opts = append(opts, *leaf)
		}
	}
	if len(stack) > 0 {
		return nil
	}
	assert.That(steps <= maxExprSteps, "enum walk must stay bounded")
	return opts
}

// enumStep expands one value of the enum walk. It returns the values to
// visit next in reverse order, or one string leaf. It reports false when x
// is not a concrete string and not an or-expression.
func enumStep(x cue.Value) ([]cue.Value, *string, bool) {
	assert.That(x.Exists(), "enum walk value must exist")
	if op, args := x.Expr(); op == cue.OrOp {
		return reversed(args), nil, true
	}
	if x.IsConcrete() && x.Kind() == cue.StringKind {
		s, err := x.String()
		return nil, &s, err == nil
	}
	op, args := x.Eval().Expr()
	if op == cue.OrOp {
		return reversed(args), nil, true
	}
	assert.That(op != cue.OrOp, "non-disjunction must not expand")
	return nil, nil, false
}

// reversed returns a reversed copy of vals.
func reversed(vals []cue.Value) []cue.Value {
	out := make([]cue.Value, len(vals))
	for i := range vals {
		out[len(vals)-1-i] = vals[i]
	}
	assert.That(len(out) == len(vals), "reversed copy must keep the length")
	assert.That(cap(out) >= len(vals), "copy must hold every value")
	return out
}

// maxRunes returns the smallest strings.MaxRunes limit on v, or 0.
func maxRunes(v cue.Value) int64 {
	assert.That(v.Exists(), "string value must exist")
	stack := []cue.Value{v}
	var limit int64
	for steps := 0; steps < maxExprSteps && len(stack) > 0; steps++ {
		x := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		op, args := x.Expr()
		switch {
		case op == cue.AndOp:
			stack = append(stack, args...)
		case op == cue.CallOp && len(args) == 2 && fmt.Sprint(args[0]) == "strings.MaxRunes":
			n, err := args[1].Int64()
			if err == nil && n > 0 && (limit == 0 || n < limit) {
				limit = n
			}
		}
	}
	assert.That(limit >= 0, "rune limit must not be negative")
	return limit
}

// readFormAttr finds and parses the @form attribute of a field.
func readFormAttr(v cue.Value) (formAttr, error) {
	assert.That(v.Exists(), "field value must exist")
	attrs := v.Attributes(cue.FieldAttr)
	for i := 0; i < len(attrs) && i < maxExprSteps; i++ {
		if attrs[i].Name() == attrForm {
			return parseFormAttr(attrs[i])
		}
	}
	assert.That(attrForm != "", "form attribute name must not be empty")
	return formAttr{}, nil
}

// parseFormAttr parses the label, widget, and help keys of one @form attribute.
func parseFormAttr(a cue.Attribute) (formAttr, error) {
	assert.That(a.Name() == attrForm, "attribute must be @form")
	if err := a.Err(); err != nil {
		return formAttr{}, err
	}
	if a.NumArgs() > maxAttrArgs {
		return formAttr{}, fmt.Errorf("@form holds more than %d arguments", maxAttrArgs)
	}
	var out formAttr
	for i := 0; i < a.NumArgs(); i++ {
		key, val := a.Arg(i)
		switch key {
		case "label":
			out.label = val
		case "widget":
			out.widget = val
		case "help":
			out.help = val
		default:
			return formAttr{}, fmt.Errorf("@form key %q is not label, widget, or help", key)
		}
	}
	assert.That(a.NumArgs() <= maxAttrArgs, "attribute walk must stay bounded")
	return out, nil
}

// concreteDefault returns the JSON form of the concrete default of v.
func concreteDefault(v cue.Value) (any, bool) {
	assert.That(v.Exists(), "field value must exist")
	d, ok := v.Default()
	if !ok || d.Validate(cue.Concrete(true)) != nil {
		return nil, false
	}
	b, err := d.MarshalJSON()
	if err != nil {
		return nil, false
	}
	var out any
	if err := json.Unmarshal(b, &out); err != nil {
		return nil, false
	}
	assert.That(len(b) > 0, "default JSON must not be empty")
	return out, true
}

// humanize turns a field name like acceptance_criteria into "Acceptance criteria".
func humanize(name string) string {
	assert.That(name != "", "field name must not be empty")
	text := strings.TrimSpace(strings.ReplaceAll(name, "_", " "))
	r, size := utf8.DecodeRuneInString(text)
	if size == 0 {
		return name
	}
	out := string(unicode.ToUpper(r)) + text[size:]
	assert.That(out != "", "label must not be empty")
	return out
}
