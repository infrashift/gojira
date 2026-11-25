package form

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/infrashift/mcp-jira/internal/assert"
	"github.com/infrashift/mcp-jira/internal/templates"
)

// Form is a dialog with a list of fields.
//
// Keys: tab and shift+tab move the focus. Up, down, and enter also move the
// focus when the focused widget does not use them. Ctrl+s checks all fields
// and sends SubmitMsg. Esc sends CancelMsg. When the form has changes, the
// first esc shows a note and the second esc sends CancelMsg. Ctrl+e sends
// EditRequestMsg for a multi-line field. Ctrl+p shows or hides the preview
// pane of an Area field. In a prompt form, enter also saves.
//
// The fields use pointer receivers, so copies of a Form share their fields.
type Form struct {
	id      string
	title   string
	fields  []Field
	styles  Styles
	focus   int
	width   int
	height  int
	formErr string
	confirm bool
	started bool
	prompt  bool
}

// NewForm makes a Form with the given fields. The id goes into each message of the form.
// The fields must have different names. A form holds 1 to MaxFields fields.
func NewForm(id, title string, fields []Field, styles Styles) Form {
	assert.That(id != "", "form id must not be empty")
	assert.That(len(fields) > 0 && len(fields) <= MaxFields, "field count must stay in bounds")
	seen := make(map[string]bool, len(fields))
	for _, fld := range fields {
		assert.That(fld != nil, "field must not be nil")
		assert.That(!seen[fld.Name()], "field names must be different")
		seen[fld.Name()] = true
		if s, ok := fld.(styled); ok {
			s.SetStyles(styles)
		}
	}
	f := Form{id: id, title: title, fields: append([]Field(nil), fields...), styles: styles}
	f.SetSize(defaultWidth, 0)
	return f
}

// NewPrompt makes a Form with one field. Enter saves the form when the field does not use enter.
func NewPrompt(id, title string, field Field, styles Styles) Form {
	assert.That(field != nil, "prompt field must not be nil")
	f := NewForm(id, title, []Field{field}, styles)
	f.prompt = true
	assert.That(len(f.fields) == 1, "a prompt must hold one field")
	return f
}

// FromSchema makes a Form from a template Schema. The form ID is the schema name.
// Each field gets the label, help, required flag, and default of its FieldSpec.
func FromSchema(s templates.Schema, styles Styles) (Form, error) {
	assert.That(s.Name != "", "schema name must not be empty")
	if len(s.Fields) == 0 || len(s.Fields) > MaxFields {
		return Form{}, fmt.Errorf("schema %s: field count %d is not 1 to %d", s.Name, len(s.Fields), MaxFields)
	}
	fields := make([]Field, 0, len(s.Fields))
	for _, spec := range s.Fields {
		fld, err := fieldFromSpec(spec)
		if err != nil {
			return Form{}, fmt.Errorf("schema %s: field %s: %w", s.Name, spec.Name, err)
		}
		fields = append(fields, fld)
	}
	assert.That(len(fields) == len(s.Fields), "each spec must give one field")
	return NewForm(s.Name, schemaTitle(s), fields, styles), nil
}

// schemaTitle returns the default title of a schema form.
func schemaTitle(s templates.Schema) string {
	assert.That(s.Name != "", "schema name must not be empty")
	if s.Kind == templates.SchemaComment || s.IssueType == "" {
		return "New comment (" + s.Name + ")"
	}
	assert.That(s.IssueType != "", "issue type must not be empty")
	return "New " + s.IssueType + " (" + s.Name + ")"
}

// fieldFromSpec makes one widget from a FieldSpec and applies its default.
func fieldFromSpec(spec templates.FieldSpec) (Field, error) {
	assert.That(spec.Name != "", "field name must not be empty")
	sp := Spec{
		Name: spec.Name, Label: spec.Label, Help: spec.Help, Required: spec.Required,
		MinItems: spec.MinItems, Item: spec.Item,
	}
	fld, err := newKind(spec.Kind, sp, spec.Options)
	if err != nil {
		return nil, err
	}
	if spec.Default != nil {
		if err := fld.SetValue(spec.Default); err != nil {
			return nil, fmt.Errorf("default: %w", err)
		}
	}
	fld.MarkClean()
	assert.That(!fld.Dirty(), "a new field must be clean")
	return fld, nil
}

// newKind makes the widget for one field kind.
func newKind(kind templates.FieldKind, sp Spec, opts []string) (Field, error) {
	assert.That(sp.Name != "", "field name must not be empty")
	switch kind {
	case templates.FieldLine:
		sp.CharLimit = LineLimit
		return NewLine(sp), nil
	case templates.FieldArea:
		return NewArea(sp), nil
	case templates.FieldNumber:
		return NewNumber(sp), nil
	case templates.FieldBool:
		return NewBool(sp), nil
	case templates.FieldEnum:
		if len(opts) == 0 || len(opts) > MaxOptions {
			return nil, fmt.Errorf("option count %d is not 1 to %d", len(opts), MaxOptions)
		}
		sp.Options = make([]Option, 0, len(opts))
		for _, o := range opts {
			sp.Options = append(sp.Options, Option{Value: o, Label: o})
		}
		return NewSelect(sp), nil
	case templates.FieldList:
		return NewList(sp), nil
	case templates.FieldItems:
		if len(sp.Item) == 0 || len(sp.Item) > MaxFields {
			return nil, fmt.Errorf("item field count %d is not 1 to %d", len(sp.Item), MaxFields)
		}
		return NewItems(sp), nil
	}
	assert.That(kind != templates.FieldLine, "line kind must have a widget")
	return nil, fmt.Errorf("field kind %q is not supported", kind)
}

// ID returns the form ID.
func (f Form) ID() string {
	assert.That(f.id != "", "form id must not be empty")
	assert.That(len(f.fields) > 0, "form must hold fields")
	return f.id
}

// Title returns the form title.
func (f Form) Title() string {
	assert.That(f.id != "", "form id must not be empty")
	assert.That(len(f.fields) > 0, "form must hold fields")
	return f.title
}

// SetTitle sets the form title.
func (f *Form) SetTitle(title string) {
	assert.That(f != nil, "form must not be nil")
	f.title = title
	assert.That(f.id != "", "form id must not be empty")
}

// SetSize sets the outer size of the dialog. A zero height shows all rows.
func (f *Form) SetSize(w, h int) {
	assert.That(f != nil, "form must not be nil")
	f.width = max(w, 1)
	f.height = max(h, 0)
	inner := f.innerWidth()
	for _, fld := range f.fields {
		fld.SetWidth(inner)
	}
	assert.That(inner >= minInnerWidth, "inner width must stay positive")
}

// innerWidth returns the content width inside the dialog frame.
func (f Form) innerWidth() int {
	assert.That(f.width > 0, "form width must be positive")
	w := max(f.width-f.styles.Dialog.GetHorizontalFrameSize(), minInnerWidth)
	assert.That(w >= minInnerWidth, "inner width must stay positive")
	return w
}

// SetPreviewer sets the Markdown renderer of each Area preview pane.
func (f *Form) SetPreviewer(p Previewer) {
	assert.That(f != nil, "form must not be nil")
	for _, fld := range f.fields {
		if pv, ok := fld.(previewable); ok {
			pv.SetPreviewer(p)
		}
	}
	assert.That(len(f.fields) > 0, "form must hold fields")
}

// Init gives the focus to the focused field and returns its command.
func (f Form) Init() tea.Cmd {
	assert.That(len(f.fields) > 0, "form must hold fields")
	assert.That(f.focus >= 0 && f.focus < len(f.fields), "focus must stay in bounds")
	return f.fields[f.focus].Focus()
}

// Field returns the field with the given name, or nil.
func (f Form) Field(name string) Field {
	assert.That(len(f.fields) <= MaxFields, "field count must stay bounded")
	for _, fld := range f.fields {
		if fld.Name() == name {
			return fld
		}
	}
	assert.That(len(f.fields) > 0, "form must hold fields")
	return nil
}

// SetValue sets the value of the field with the given name.
func (f *Form) SetValue(name string, v any) error {
	assert.That(f != nil, "form must not be nil")
	fld := f.Field(name)
	if fld == nil {
		return fmt.Errorf("form %s has no field %q", f.id, name)
	}
	assert.That(fld.Name() == name, "field name must match")
	return fld.SetValue(v)
}

// Focused returns the name of the focused field.
func (f Form) Focused() string {
	assert.That(f.focus >= 0 && f.focus < len(f.fields), "focus must stay in bounds")
	assert.That(len(f.fields) > 0, "form must hold fields")
	return f.fields[f.focus].Name()
}

// Focus gives the focus to the field with the given name. It returns nil when the name is unknown.
func (f *Form) Focus(name string) tea.Cmd {
	assert.That(f != nil, "form must not be nil")
	for i, fld := range f.fields {
		if fld.Name() == name {
			return f.focusIndex(i)
		}
	}
	assert.That(len(f.fields) > 0, "form must hold fields")
	return nil
}

// focusIndex moves the focus to field i.
func (f *Form) focusIndex(i int) tea.Cmd {
	assert.That(i >= 0 && i < len(f.fields), "focus target must stay in bounds")
	f.fields[f.focus].Blur()
	f.focus = i
	f.started = true
	assert.That(f.focus == i, "focus must move")
	return f.fields[i].Focus()
}

// Err returns the form-level error text.
func (f Form) Err() string {
	assert.That(f.id != "", "form id must not be empty")
	assert.That(len(f.fields) > 0, "form must hold fields")
	return f.formErr
}

// Dirty reports true when one field or more has changes.
func (f Form) Dirty() bool {
	assert.That(len(f.fields) > 0, "form must hold fields")
	for _, fld := range f.fields {
		if fld.Dirty() {
			return true
		}
	}
	assert.That(len(f.fields) <= MaxFields, "field count must stay bounded")
	return false
}

// MarkClean makes the current values the clean values.
func (f *Form) MarkClean() {
	assert.That(f != nil, "form must not be nil")
	for _, fld := range f.fields {
		fld.MarkClean()
	}
	f.confirm = false
	assert.That(!f.Dirty(), "form must be clean")
}

// Values returns the field values by name. It omits empty optional values, so
// that CUE defaults apply. The map holds only JSON types.
func (f Form) Values() map[string]any {
	assert.That(len(f.fields) > 0, "form must hold fields")
	out := make(map[string]any, len(f.fields))
	for _, fld := range f.fields {
		v := fld.Value()
		if isEmpty(v) && !fld.Required() {
			continue
		}
		out[fld.Name()] = v
	}
	assert.That(len(out) <= len(f.fields), "value count must not exceed the field count")
	return out
}

// isEmpty reports true for nil, "", and empty lists.
func isEmpty(v any) bool {
	switch x := v.(type) {
	case nil:
		return true
	case string:
		return strings.TrimSpace(x) == ""
	case []string:
		return len(x) == 0
	case []map[string]any:
		return len(x) == 0
	}
	assert.That(v != nil, "value must not be nil here")
	assert.That(MaxFields > 0, "MaxFields must stay positive")
	return false
}

// SetErrors shows errors next to their fields. It removes all old errors first.
// An error with an unknown or empty field name goes to the form-level error.
// It returns the command that moves the focus to the first field with an error.
func (f *Form) SetErrors(errs []templates.FieldError) tea.Cmd {
	assert.That(f != nil, "form must not be nil")
	for _, fld := range f.fields {
		fld.SetError("")
	}
	general := make([]string, 0, 4)
	for i, e := range errs {
		if i >= MaxErrors {
			break
		}
		fld := f.Field(e.Field)
		switch {
		case fld == nil && e.Field != "":
			general = append(general, e.Field+": "+e.Message)
		case fld == nil:
			general = append(general, e.Message)
		case fld.Err() == "":
			fld.SetError(e.Message)
		}
	}
	f.formErr = strings.Join(general, "; ")
	assert.That(len(general) <= MaxErrors, "error count must stay bounded")
	return f.focusFirstError()
}

// focusFirstError moves the focus to the first field with an error.
func (f *Form) focusFirstError() tea.Cmd {
	assert.That(f != nil, "form must not be nil")
	for i, fld := range f.fields {
		if fld.Err() != "" {
			return f.focusIndex(i)
		}
	}
	assert.That(len(f.fields) > 0, "form must hold fields")
	return nil
}
