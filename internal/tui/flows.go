package tui

import (
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/infrashift/gojira/internal/assert"
	"github.com/infrashift/gojira/internal/contentcheck"
	"github.com/infrashift/gojira/internal/service"
	"github.com/infrashift/gojira/internal/tui/form"
	"github.com/infrashift/gojira/jiraclient"
)

// formDataMsg carries the choices that the Jira fields of a form need.
type formDataMsg struct {
	users   []jiraclient.User
	sprints []jiraclient.Sprint
	epics   []jiraclient.Issue
	view    service.IssueView
	err     error
}

// previewMsg carries the rendered text and the check report of a flow.
type previewMsg struct {
	markdown string
	report   contentcheck.Report
	err      error
}

// loadFormData reads users, sprints, epics, and for an edit the issue view.
func (m *Model) loadFormData() tea.Cmd {
	assert.That(m != nil, "model must not be nil")
	m.busy++
	ctx, be, key, edit := m.ctx, m.be, m.flow.key, m.flow.kind == flowEdit
	assert.That(!edit || key != "", "an edit needs an issue key")
	return func() tea.Msg {
		var out formDataMsg
		out.users, out.err = be.Users(ctx, "")
		if out.err == nil {
			out.sprints, out.err = be.Sprints(ctx)
		}
		if out.err == nil {
			out.epics, out.err = be.Epics(ctx)
		}
		if out.err == nil && edit {
			out.view, out.err = be.IssueView(ctx, key)
		}
		return out
	}
}

// userOptions lists the assignable users. "Me" holds the real ID of the
// caller, because an edit sends account IDs to Jira as they are.
func userOptions(users []jiraclient.User, me jiraclient.User) []form.Option {
	assert.That(len(users) <= form.MaxOptions, "user list must stay bounded")
	out := []form.Option{{Value: "", Label: "Unassigned"}, {Value: firstID(me), Label: "Me (" + userName(&me) + ")"}}
	for _, u := range users {
		if firstID(u) != firstID(me) {
			out = append(out, form.Option{Value: firstID(u), Label: userName(&u)})
		}
	}
	assert.That(len(out) >= 2, "user options must include unassigned and me")
	return out
}

func sprintOptions(sprints []jiraclient.Sprint, keep string) []form.Option {
	assert.That(len(sprints) <= form.MaxOptions, "sprint list must stay bounded")
	out := []form.Option{{Value: keep, Label: "No change"}, {Value: jiraclient.SprintBacklog, Label: "Backlog"}}
	for _, sp := range sprints {
		out = append(out, form.Option{Value: strconv.Itoa(sp.ID), Label: san(sp.Name) + " (" + san(sp.State) + ")"})
	}
	assert.That(len(out) >= 2, "sprint options must include no change and backlog")
	return out
}

func epicOptions(epics []jiraclient.Issue, self string) []form.Option {
	assert.That(len(epics) <= form.MaxOptions, "epic list must stay bounded")
	out := []form.Option{{Value: "", Label: "No parent"}}
	for _, e := range epics {
		if e.Key != self {
			out = append(out, form.Option{Value: e.Key, Label: san(e.Key) + " " + short(san(e.Fields.Summary), 50)})
		}
	}
	assert.That(len(out) >= 1, "epic options must include no parent")
	return out
}

func priorityOptions() []form.Option {
	priorityNames := []string{"Highest", "High", "Medium", "Low", "Lowest"}
	out := make([]form.Option, 0, len(priorityNames)+1)
	out = append(out, form.Option{Value: "", Label: "Default"})
	for _, p := range priorityNames {
		out = append(out, form.Option{Value: p, Label: p})
	}
	assert.That(len(out) == len(priorityNames)+1, "priority options must hold every priority")
	assert.That(out[0].Value == "", "the first option must keep the default")
	return out
}

// jiraFields returns the fields that templates do not cover.
func jiraFields(d formDataMsg, me jiraclient.User, withPoints bool) []form.Field {
	assert.That(len(d.users) <= form.MaxOptions, "user list must stay bounded")
	fields := []form.Field{
		form.NewSelect(form.Spec{Name: "assignee", Label: "Assignee", Options: userOptions(d.users, me)}),
		form.NewSelect(form.Spec{Name: "sprint", Label: "Sprint", Options: sprintOptions(d.sprints, "")}),
		form.NewSelect(form.Spec{Name: "parent", Label: "Parent epic", Options: epicOptions(d.epics, "")}),
		form.NewLine(form.Spec{Name: "labels", Label: "Labels", Help: "Separate labels with commas.", CharLimit: 255}),
	}
	if withPoints {
		fields = append(fields, form.NewNumber(form.Spec{Name: "points", Label: "Story points"}))
	}
	assert.That(len(fields) >= 4, "Jira fields must include assignee, sprint, parent, and labels")
	return fields
}

// onFormMsg handles form messages, editor results, form data, and previews.
func (m Model) onFormMsg(msg tea.Msg) (tea.Model, tea.Cmd) {
	assert.That(m.be != nil, "backend must be set")
	switch msg := msg.(type) {
	case formDataMsg:
		return m.onFormData(msg)
	case form.SubmitMsg:
		return m.onSubmit(msg)
	case form.CancelMsg:
		m.overlay, m.flow = overlayNone, flowState{}
		return m, m.setStatus("Canceled", false)
	case form.EditRequestMsg:
		return m, cmdEditor(msg.Form+"/"+msg.Field, msg.Text)
	case editorDoneMsg:
		formID, field, found := strings.Cut(msg.field, "/")
		if !found {
			return m, m.setStatus("Unknown editor field", true)
		}
		var cmd tea.Cmd
		m.form, cmd = m.form.Update(form.EditResultMsg{Form: formID, Field: field, Text: msg.text, Err: msg.err})
		return m, cmd
	case previewMsg:
		return m.onPreview(msg)
	}
	assert.That(m.overlay >= overlayNone, "overlay must be valid")
	return m, nil
}

func (m Model) onFormData(d formDataMsg) (tea.Model, tea.Cmd) {
	assert.That(m.flow.kind != flowNone, "form data needs a flow")
	m.busy = max(0, m.busy-1)
	if d.err != nil {
		m.setErr("load form data", d.err)
		m.flow = flowState{}
		return m, nil
	}
	switch m.flow.kind {
	case flowBlank:
		return m, m.showForm(m.blankForm(d))
	case flowEdit:
		m.flow.original = d.view
		return m, m.showForm(m.editForm(d))
	}
	assert.That(m.flow.kind == flowExtras, "the last data flow must be the extras form")
	f := form.NewForm(formExtras, "Jira fields for the new "+m.flow.issueType, jiraFields(d, m.me, !hasPoints(m.flow.values)), m.formStyles())
	m.setDefault(&f, "parent", m.flow.parent)
	return m, m.showForm(f)
}

func hasPoints(values map[string]any) bool {
	assert.That(len(values) <= form.MaxFields, "values must stay bounded")
	_, ok := values["story_points"]
	assert.That(!ok || values != nil, "a found key needs a map")
	return ok
}

// blankForm builds the form of an issue with no template.
func (m *Model) blankForm(d formDataMsg) form.Form {
	assert.That(m != nil, "model must not be nil")
	fields := []form.Field{
		form.NewLine(form.Spec{Name: "summary", Label: "Summary", Required: true, CharLimit: 255}),
		form.NewArea(form.Spec{Name: "description", Label: "Description", Help: "Markdown. ctrl+e opens $EDITOR, ctrl+p shows a preview.", Rows: 8}),
		form.NewSelect(form.Spec{Name: "priority", Label: "Priority", Options: priorityOptions()}),
	}
	fields = append(fields, jiraFields(d, m.me, true)...)
	f := form.NewForm(formBlank, "New "+m.flow.issueType+" in "+m.be.Project(), fields, m.formStyles())
	m.setDefault(&f, "parent", m.flow.parent)
	assert.That(f.ID() == formBlank, "blank form must have its ID")
	return f
}

// editForm builds the form of an issue edit with the current values.
func (m *Model) editForm(d formDataMsg) form.Form {
	assert.That(m != nil, "model must not be nil")
	iss := d.view.Issue
	help := "Markdown. ctrl+e opens $EDITOR. The description changes only when you change this text."
	if len(d.view.Lossy) > 0 {
		help = "⚠ This description holds content that Markdown cannot show (" + strings.Join(d.view.Lossy, ", ") + "). A save replaces it. " + help
	}
	fields := []form.Field{
		form.NewLine(form.Spec{Name: "summary", Label: "Summary", Required: true, CharLimit: 255}),
		form.NewArea(form.Spec{Name: "description", Label: "Description", Help: help, Rows: 10}),
		form.NewSelect(form.Spec{Name: "priority", Label: "Priority", Options: priorityOptions()}),
		form.NewSelect(form.Spec{Name: "assignee", Label: "Assignee", Options: userOptions(d.users, m.me)}),
		form.NewSelect(form.Spec{Name: "parent", Label: "Parent epic", Options: epicOptions(d.epics, iss.Key)}),
		form.NewSelect(form.Spec{Name: "sprint", Label: "Sprint", Options: sprintOptions(d.sprints, "")}),
		form.NewNumber(form.Spec{Name: "points", Label: "Story points"}),
		form.NewLine(form.Spec{Name: "labels", Label: "Labels", Help: "Separate labels with commas.", CharLimit: 255}),
		form.NewLine(form.Spec{Name: "due", Label: "Due date", Help: "YYYY-MM-DD, or empty for none.", CharLimit: 10}),
	}
	f := form.NewForm(formEdit, "Edit "+iss.Key, fields, m.formStyles())
	for name, v := range editValues(d.view) {
		m.setDefault(&f, name, v)
	}
	if iss.Fields.StoryPoints > 0 {
		if err := f.SetValue("points", iss.Fields.StoryPoints); err != nil {
			m.setErr("points", err)
		}
	}
	f.MarkClean()
	assert.That(f.ID() == formEdit, "edit form must have its ID")
	return f
}

// editValues returns the text values of an issue for the edit form.
func editValues(v service.IssueView) map[string]string {
	f := v.Issue.Fields
	assert.That(len(f.Labels) < 1<<12, "labels must stay bounded")
	out := map[string]string{
		"summary": f.Summary, "description": v.Description, "priority": priorityName(f.Priority),
		"labels": strings.Join(f.Labels, ", "), "due": f.DueDate,
	}
	if f.Assignee != nil {
		out["assignee"] = firstID(*f.Assignee)
	}
	if f.Parent != nil {
		out["parent"] = f.Parent.Key
	}
	assert.That(len(out) >= 5, "edit values must hold the text fields")
	return out
}

func (m *Model) openEdit(key0 string) tea.Cmd {
	assert.That(m != nil && key0 != "", "model and key must be set")
	m.flow = flowState{kind: flowEdit, key: key0}
	assert.That(m.flow.kind == flowEdit, "flow must be an edit")
	return m.loadFormData()
}

func (m *Model) openPlainComment(key0 string) tea.Cmd {
	assert.That(m != nil && key0 != "", "model and key must be set")
	if err := m.be.RequirePlain("comment"); err != nil {
		m.setErr("comment", err)
		return nil
	}
	m.flow = flowState{kind: flowComment, key: key0}
	area := form.NewArea(form.Spec{Name: "body", Label: "Comment", Help: "Markdown. ctrl+e opens $EDITOR, ctrl+p shows a preview.", Required: true, Rows: 10})
	return m.showForm(form.NewForm(formComment, "Comment on "+key0, []form.Field{area}, m.formStyles()))
}

func (m *Model) openEditComment(key0 string) tea.Cmd {
	assert.That(m != nil && key0 != "", "model and key must be set")
	c, ok := m.selectedComment()
	if !ok {
		return m.setStatus("Select a comment with ] first", false)
	}
	m.flow = flowState{kind: flowEditComment, key: key0, commentID: c.ID}
	area := form.NewArea(form.Spec{Name: "body", Label: "Comment", Help: "Markdown. ctrl+e opens $EDITOR.", Required: true, Rows: 10})
	f := form.NewForm(formComment, "Edit comment on "+key0, []form.Field{area}, m.formStyles())
	m.setDefault(&f, "body", c.Markdown)
	f.MarkClean()
	return m.showForm(f)
}

func (m *Model) openWorklog(key0 string) tea.Cmd {
	assert.That(m != nil && key0 != "", "model and key must be set")
	m.flow = flowState{kind: flowWorklog, key: key0}
	fields := []form.Field{
		form.NewLine(form.Spec{Name: "spent", Label: "Time spent", Help: "For example 1h 30m.", Required: true, CharLimit: 32}),
		form.NewArea(form.Spec{Name: "comment", Label: "Work note", Help: "Optional Markdown.", Rows: 4}),
	}
	assert.That(len(fields) == 2, "worklog form must hold 2 fields")
	return m.showForm(form.NewForm(formWorklog, "Log work on "+key0, fields, m.formStyles()))
}

// onSubmit moves a flow to its next step.
func (m Model) onSubmit(msg form.SubmitMsg) (tea.Model, tea.Cmd) {
	assert.That(m.flow.kind != flowNone, "submit needs a flow")
	m.flow.saved = m.form
	switch m.flow.kind {
	case flowTemplate:
		m.flow.values, m.flow.kind = msg.Values, flowExtras
		m.overlay = overlayNone
		return m, m.loadFormData()
	case flowWorklog:
		m.overlay = overlayNone
		return m, m.cmdWorklog(msg.Values)
	case flowTransition:
		return m.onTransitionSubmit(msg.Values)
	case flowExtras, flowBlank:
		m.flow.extras = extrasFrom(msg.Values)
	}
	if m.flow.kind != flowExtras {
		m.flow.values = msg.Values
	}
	m.overlay = overlayNone
	assert.That(m.flow.values != nil || m.flow.kind == flowExtras, "values must be kept")
	return m, m.cmdPreview()
}

// extrasFrom reads the Jira fields of a form.
func extrasFrom(v map[string]any) service.Extras {
	assert.That(len(v) <= form.MaxFields, "values must stay bounded")
	ex := service.Extras{Assignee: str(v["assignee"]), Sprint: str(v["sprint"]), Parent: str(v["parent"]), Labels: splitLabels(str(v["labels"]))}
	if p, ok := v["points"].(float64); ok {
		ex.Points = &p
	}
	assert.That(len(ex.Labels) <= len(v)*256+1, "labels must stay bounded")
	return ex
}

func str(v any) string {
	s, ok := v.(string)
	assert.That(!ok || len(s) < 1<<22, "text must stay bounded")
	if !ok {
		return ""
	}
	assert.That(ok, "value must be text")
	return strings.TrimSpace(s)
}

func splitLabels(s string) []string {
	assert.That(len(s) < 1<<16, "label text must stay bounded")
	var out []string
	for _, l := range strings.Split(s, ",") {
		if v := strings.Join(strings.Fields(l), "-"); v != "" {
			out = append(out, v)
		}
	}
	assert.That(len(out) <= len(s)+1, "label count must stay bounded")
	return out
}

// templateRequest builds the service request of a template flow.
func (m Model) templateRequest(dryRun bool) (service.TemplateRequest, error) {
	assert.That(m.flow.tmpl != "", "template flow needs a template")
	data, err := jsonMarshal(m.flow.values)
	req := service.TemplateRequest{Name: m.flow.tmpl, Data: data, IssueKey: m.flow.key, Extras: m.flow.extras, DryRun: dryRun}
	assert.That(req.Name != "", "request must name the template")
	return req, err
}
