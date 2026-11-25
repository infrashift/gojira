package form

import (
	"fmt"

	tea "charm.land/bubbletea/v2"

	"github.com/infrashift/mcp-jira/internal/assert"
)

// Update applies one message to the form and returns the changed form.
func (f Form) Update(msg tea.Msg) (Form, tea.Cmd) {
	assert.That(len(f.fields) > 0, "form must hold fields")
	assert.That(f.focus >= 0 && f.focus < len(f.fields), "focus must stay in bounds")
	var start tea.Cmd
	if !f.started {
		f.started = true
		start = f.fields[f.focus].Focus()
	}
	var cmd tea.Cmd
	switch m := msg.(type) {
	case tea.KeyPressMsg:
		f, cmd = f.onKey(m)
	case EditResultMsg:
		f, cmd = f.applyEdit(m)
	default:
		cmd = f.fields[f.focus].Update(msg)
	}
	return f, tea.Batch(start, cmd)
}

// onKey handles one key press.
func (f Form) onKey(k tea.KeyPressMsg) (Form, tea.Cmd) {
	name := k.String()
	assert.That(f.focus >= 0 && f.focus < len(f.fields), "focus must stay in bounds")
	if name != keyCancel {
		f.confirm = false
	}
	fld := f.fields[f.focus]
	switch name {
	case keySave:
		return f.submit()
	case keyCancel:
		return f.cancel()
	case keyNext:
		return f.move(1)
	case keyPrev:
		return f.move(-1)
	case keyEditor:
		if ed, ok := fld.(editable); ok {
			return f, cmdOf(EditRequestMsg{Form: f.id, Field: fld.Name(), Text: ed.EditText()})
		}
	case keyPreview:
		if pv, ok := fld.(previewable); ok {
			pv.TogglePreview()
			return f, nil
		}
	case keyUp, keyDown, keyEnter:
		if !fld.Captures(name) {
			return f.navKey(name)
		}
	}
	assert.That(fld != nil, "focused field must not be nil")
	return f, fld.Update(k)
}

// navKey handles up, down, and enter for a widget that does not use them.
func (f Form) navKey(name string) (Form, tea.Cmd) {
	assert.That(name == keyUp || name == keyDown || name == keyEnter, "key must be a move key")
	assert.That(len(f.fields) > 0, "form must hold fields")
	switch {
	case name == keyUp:
		return f.move(-1)
	case name == keyEnter && f.prompt:
		return f.submit()
	default:
		return f.move(1)
	}
}

// move moves the focus by step fields and wraps at the ends.
func (f Form) move(step int) (Form, tea.Cmd) {
	assert.That(step == 1 || step == -1, "focus step must be one field")
	n := len(f.fields)
	next := (f.focus + step + n) % n
	cmd := f.focusIndex(next)
	assert.That(f.focus == next, "focus must move")
	return f, cmd
}

// submit checks all fields. It sends SubmitMsg when all fields are correct.
// Otherwise it shows the errors and moves the focus to the first bad field.
func (f Form) submit() (Form, tea.Cmd) {
	assert.That(len(f.fields) > 0, "form must hold fields")
	bad := 0
	for _, fld := range f.fields {
		msg := fld.Verify()
		fld.SetError(msg)
		if msg != "" {
			bad++
		}
	}
	if bad > 0 {
		f.formErr = fmt.Sprintf("Correct %d field(s) to save.", bad)
		cmd := f.focusFirstError()
		return f, cmd
	}
	f.formErr = ""
	assert.That(bad == 0, "all fields must be correct")
	return f, cmdOf(SubmitMsg{Form: f.id, Values: f.Values()})
}

// cancel sends CancelMsg. When the form has changes, the first call shows a note.
func (f Form) cancel() (Form, tea.Cmd) {
	assert.That(f.id != "", "form id must not be empty")
	if f.Dirty() && !f.confirm {
		f.confirm = true
		return f, nil
	}
	f.confirm = false
	assert.That(!f.confirm, "confirm note must clear")
	return f, cmdOf(CancelMsg{Form: f.id})
}

// applyEdit puts the text of an external edit into its field.
// It ignores results for other forms and for unknown fields.
func (f Form) applyEdit(m EditResultMsg) (Form, tea.Cmd) {
	assert.That(f.id != "", "form id must not be empty")
	if m.Form != "" && m.Form != f.id {
		return f, nil
	}
	fld := f.Field(m.Field)
	ed, ok := fld.(editable)
	if fld == nil || !ok {
		return f, nil
	}
	if m.Err != nil {
		fld.SetError("Editor error: " + m.Err.Error())
		return f, nil
	}
	ed.SetText(m.Text)
	fld.SetError("")
	assert.That(fld.Err() == "", "field error must clear")
	return f, nil
}
