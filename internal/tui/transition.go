package tui

import (
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/infrashift/gojira/internal/assert"
	"github.com/infrashift/gojira/internal/tui/form"
	"github.com/infrashift/gojira/jiraclient"
)

const (
	formTransition    = "transition"
	maxTransitions    = 256
	fieldResolution   = "resolution"
	fieldTransComment = "comment"
)

func (m *Model) cmdTransitions(key string) tea.Cmd {
	assert.That(m != nil && key != "", "model and key must be set")
	assert.That(m.busy >= 0, "busy count must not be negative")
	m.busy++
	ctx, be := m.ctx, m.be
	return func() tea.Msg {
		trs, err := be.Transitions(ctx, key)
		if len(trs) > maxTransitions {
			trs = trs[:maxTransitions]
		}
		items := make([]choice, 0, len(trs))
		for _, tr := range trs {
			hint := "→ " + san(tr.To.Name)
			if needsResolution(tr) {
				hint += " · asks for a resolution"
			} else if hasResolution(tr) {
				hint += " · resolution"
			}
			items = append(items, choice{label: san(tr.Name), hint: hint, value: tr.ID})
		}
		return choicesMsg{purpose: chooseTransition, title: "Move " + key, key: key, items: items, trs: trs, err: err}
	}
}

// needsResolution reports whether the transition screen requires a resolution.
func needsResolution(tr jiraclient.Transition) bool {
	assert.That(len(tr.Fields) < 1<<10, "transition fields must stay bounded")
	f, ok := tr.Fields[fieldResolution]
	assert.That(maxLabel > 0, "limits must stay positive")
	return ok && f.Required
}

// hasResolution reports whether the transition screen shows a resolution field.
func hasResolution(tr jiraclient.Transition) bool {
	assert.That(len(tr.Fields) < 1<<10, "transition fields must stay bounded")
	_, ok := tr.Fields[fieldResolution]
	assert.That(tr.Fields != nil || !ok, "a found field needs a field map")
	return ok
}

// findTransition returns the transition with the ID from the last chooser.
func (m Model) findTransition(id string) (jiraclient.Transition, bool) {
	assert.That(len(m.trans) <= maxTransitions, "transitions must stay bounded")
	for _, tr := range m.trans {
		if tr.ID == id {
			return tr, true
		}
	}
	return jiraclient.Transition{}, false
}

// onTransitionChoice moves the issue, or opens the form when the transition
// screen shows a resolution field.
func (m Model) onTransitionChoice(key string, c choice) (tea.Model, tea.Cmd) {
	assert.That(key != "" && c.value != "", "transition choice needs a key and an ID")
	tr, ok := m.findTransition(c.value)
	if !ok || !hasResolution(tr) {
		return m, m.cmdTransition(key, c.value, c.label, jiraclient.TransitionOptions{})
	}
	m.flow = flowState{kind: flowTransition, key: key, trID: tr.ID, trName: c.label}
	f := form.NewForm(formTransition, "Move "+key+" → "+san(tr.To.Name), transitionFields(tr), m.formStyles())
	assert.That(m.flow.trID != "", "the flow must hold the transition")
	return m, m.showForm(f)
}

// transitionFields builds the resolution select and the comment area.
func transitionFields(tr jiraclient.Transition) []form.Field {
	assert.That(hasResolution(tr), "the form needs a resolution field")
	rf := tr.Fields[fieldResolution]
	opts := make([]form.Option, 0, len(rf.AllowedValues)+1)
	if !rf.Required {
		opts = append(opts, form.Option{Value: "", Label: "No resolution"})
	}
	seen := map[string]bool{}
	for _, v := range rf.AllowedValues {
		name := strings.TrimSpace(v.Name)
		if name != "" && !seen[name] && len(opts) < form.MaxOptions {
			seen[name] = true
			opts = append(opts, form.Option{Value: name, Label: san(name)})
		}
	}
	label := "Resolution"
	if n := strings.TrimSpace(rf.Name); n != "" {
		label = san(n)
	}
	var res form.Field
	if len(opts) > 0 {
		res = form.NewSelect(form.Spec{Name: fieldResolution, Label: label, Required: rf.Required, Options: opts})
	} else {
		res = form.NewLine(form.Spec{Name: fieldResolution, Label: label, Help: "Jira gave no values. Type the resolution name.", Required: rf.Required, CharLimit: 64})
	}
	note := form.NewArea(form.Spec{Name: fieldTransComment, Label: "Comment", Help: "Optional Markdown. The content checks run on it.", Rows: 4})
	assert.That(res != nil && note != nil, "both fields must exist")
	return []form.Field{res, note}
}

// onTransitionSubmit runs the transition with the form values.
func (m Model) onTransitionSubmit(v map[string]any) (tea.Model, tea.Cmd) {
	assert.That(m.flow.kind == flowTransition, "submit needs a transition flow")
	assert.That(v != nil, "values must not be nil")
	key, id, name := m.flow.key, m.flow.trID, m.flow.trName
	m.flow, m.overlay = flowState{}, overlayNone
	opts := jiraclient.TransitionOptions{Resolution: str(v[fieldResolution]), CommentMarkdown: str(v[fieldTransComment])}
	return m, m.cmdTransition(key, id, name, opts)
}

func (m *Model) cmdTransition(key, id, name string, opts jiraclient.TransitionOptions) tea.Cmd {
	assert.That(m != nil && key != "" && id != "", "transition needs a key and an ID")
	assert.That(name != "", "transition name must not be empty")
	m.busy++
	ctx, be := m.ctx, m.be
	text := "Moved " + key + " → " + name
	if opts.Resolution != "" {
		text += " (" + san(opts.Resolution) + ")"
	}
	return func() tea.Msg {
		res, err := be.Transition(ctx, key, id, opts)
		return doneMsg{text: text, err: err, reload: true, report: res.Report}
	}
}
