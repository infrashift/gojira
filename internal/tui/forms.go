package tui

import (
	"strings"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"

	"github.com/infrashift/mcp-jira/internal/assert"
	"github.com/infrashift/mcp-jira/internal/contentcheck"
	"github.com/infrashift/mcp-jira/internal/service"
	"github.com/infrashift/mcp-jira/internal/templates"
	"github.com/infrashift/mcp-jira/internal/theme"
	"github.com/infrashift/mcp-jira/internal/tui/form"
)

// Flow kinds. A flow is a write that takes one or more forms and a preview.
const (
	flowNone = iota
	flowTemplate
	flowExtras
	flowBlank
	flowEdit
	flowComment
	flowCommentTemplate
	flowEditComment
	flowWorklog
	flowTransition
)

// Form IDs. The IDs tell SubmitMsg and CancelMsg values apart.
const (
	formTemplate = "template"
	formExtras   = "extras"
	formBlank    = "blank"
	formEdit     = "edit"
	formComment  = "comment"
	formWorklog  = "worklog"
)

// flowState holds a write while its forms and the preview show.
type flowState struct {
	kind      int
	key       string
	commentID string
	trID      string
	trName    string
	tmpl      string
	issueType string
	parent    string
	values    map[string]any
	extras    service.Extras
	original  service.IssueView
	preview   string
	report    contentcheck.Report
	blocked   bool
	saved     form.Form
}

// formPreviewer renders the ctrl+p preview of a text area with glamour.
type formPreviewer struct {
	md *mdRenderer
	th theme.Theme
}

// Render returns styled Markdown.
func (p formPreviewer) Render(md string, width int) string {
	assert.That(p.md != nil, "renderer must be set")
	assert.That(width >= 0, "width must not be negative")
	return p.md.Render(md, width, p.th)
}

// formStyles copies the theme styles into form styles.
func (m Model) formStyles() form.Styles {
	assert.That(theme.ValidName(m.st.Theme.Name), "theme must be valid")
	out := form.Styles{
		Label: m.st.Text.Bold(true), Help: m.st.Muted, Focused: m.st.Accent, Blurred: m.st.Text,
		Error: m.st.Danger, Selected: m.st.Selected, Muted: m.st.Muted, Title: m.st.Title, Dialog: m.st.Dialog,
	}
	assert.That(out.Error.GetBold(), "form errors must stay bold")
	return out
}

// showForm opens f as the form overlay.
func (m *Model) showForm(f form.Form) tea.Cmd {
	assert.That(m != nil, "model must not be nil")
	f.SetSize(min(max(50, m.w-10), 110), max(8, m.bodyHeight()-2))
	f.SetPreviewer(formPreviewer{md: m.md, th: m.st.Theme})
	m.form, m.overlay = f, overlayForm
	assert.That(m.overlay == overlayForm, "form must open")
	return m.form.Init()
}

func (m Model) formView() string {
	assert.That(m.overlay == overlayForm, "form view needs a form")
	assert.That(m.w > 0, "width must be positive")
	return m.form.View()
}

func (m Model) formKey(k tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	assert.That(m.overlay == overlayForm, "form key needs a form")
	var cmd tea.Cmd
	m.form, cmd = m.form.Update(k)
	assert.That(m.form.ID() != "", "form must have an ID")
	return m, cmd
}

// formActionKey handles the keys that open forms or verify boxes.
func (m Model) formActionKey(k tea.KeyPressMsg, key0 string) (tea.Model, tea.Cmd, bool) {
	assert.That(m.overlay == overlayNone, "form actions need no overlay")
	assert.That(key0 != "", "action needs an issue")
	switch {
	case key.Matches(k, m.keys.DeleteComment):
		c, ok := m.selectedComment()
		if !ok {
			return m, m.setStatus("Select a comment with ] first", false), true
		}
		m.openConfirm(confirmDeleteComment, "Delete comment on "+key0, short(san(c.Markdown), 200), "delete", key0, c.ID)
		return m, nil, true
	case key.Matches(k, m.keys.Comment):
		m.openCommentChooser(key0)
		return m, nil, true
	case key.Matches(k, m.keys.EditComment):
		return m, m.openEditComment(key0), true
	case key.Matches(k, m.keys.Edit):
		return m, m.openEdit(key0), true
	case key.Matches(k, m.keys.Worklog):
		return m, m.openWorklog(key0), true
	}
	return m, nil, false
}

// openNew offers the issue templates and blank issue types.
func (m *Model) openNew(contextKey string) tea.Cmd {
	assert.That(m != nil, "model must not be nil")
	assert.That(len(contextKey) < maxLabel, "context key must stay short")
	parent := m.parentContext()
	var items []choice
	if eng := m.be.Templates(); eng != nil {
		for _, info := range eng.List() {
			if info.Kind == templates.SchemaIssue {
				items = append(items, choice{label: info.IssueType + " from template " + info.Name, hint: info.Source, value: "tpl:" + info.Name})
			}
		}
	}
	for _, t := range []string{"Epic", "Story", "Task", "Bug", "Subtask"} {
		items = append(items, choice{label: "Blank " + t, value: "blank:" + t})
	}
	title := "New issue"
	if parent != "" {
		title += " under " + parent
	}
	m.flow = flowState{parent: parent}
	m.openChooser(chooseNew, title, parent, items)
	return nil
}

// parentContext returns the epic that a new issue goes under: the open epic,
// or the selected row of the Epics tab.
func (m Model) parentContext() string {
	assert.That(m.tab >= 0 && m.tab < tabCount, "tab must stay in bounds")
	if d := m.top(); d != nil && strings.EqualFold(d.view.Issue.Fields.IssueType.Name, "epic") {
		return d.key
	}
	if service.View(m.tab) == service.ViewEpics && len(m.stack) == 0 {
		if iss, ok := m.selected(); ok {
			return iss.Key
		}
	}
	assert.That(len(m.stack) <= maxStack, "stack must stay bounded")
	return ""
}

func (m *Model) openCommentChooser(key0 string) {
	assert.That(m != nil && key0 != "", "model and key must be set")
	items := []choice{{label: "Plain comment", hint: "Markdown", value: "plain"}}
	if eng := m.be.Templates(); eng != nil {
		for _, info := range eng.List() {
			if info.Kind == templates.SchemaComment {
				items = append(items, choice{label: "Comment from template " + info.Name, hint: info.Source, value: "tpl:" + info.Name})
			}
		}
	}
	m.openChooser(chooseComment, "Comment on "+key0, key0, items)
	assert.That(m.overlay == overlayChooser, "comment chooser must open")
}

// onFormChoice starts the flow of a New or Comment chooser pick.
func (m Model) onFormChoice(purpose int, key0 string, c choice) (tea.Model, tea.Cmd) {
	assert.That(purpose == chooseNew || purpose == chooseComment, "purpose must start a form")
	if purpose == chooseComment && c.value == "plain" {
		return m, m.openPlainComment(key0)
	}
	kind, name, found := strings.Cut(c.value, ":")
	if !found {
		return m, m.setStatus("Unknown choice "+c.value, true)
	}
	if kind == "tpl" {
		return m, m.openTemplateForm(purpose, key0, name)
	}
	if err := m.be.RequirePlain(name); err != nil {
		m.setErr("new "+name, err)
		return m, nil
	}
	m.flow.kind, m.flow.issueType = flowBlank, name
	assert.That(kind == "blank", "the last choice must be a blank type")
	return m, m.loadFormData()
}

// openTemplateForm builds a form from a template schema.
func (m *Model) openTemplateForm(purpose int, key0, name string) tea.Cmd {
	assert.That(m != nil && name != "", "model and template must be set")
	eng := m.be.Templates()
	if eng == nil {
		return m.setStatus("No template engine", true)
	}
	sch, err := eng.Schema(name)
	if err != nil {
		m.setErr("template "+name, err)
		return nil
	}
	f, err := form.FromSchema(sch, m.formStyles())
	if err != nil {
		m.setErr("template "+name, err)
		return nil
	}
	m.prefill(&f, sch)
	m.flow.kind, m.flow.tmpl, m.flow.issueType = flowTemplate, name, sch.IssueType
	if purpose == chooseComment {
		m.flow.kind, m.flow.key = flowCommentTemplate, key0
	}
	assert.That(m.flow.tmpl == name, "flow must hold the template")
	return m.showForm(f)
}

// prefill sets the project and the parent fields of a template form.
func (m *Model) prefill(f *form.Form, sch templates.Schema) {
	assert.That(m != nil && f != nil, "model and form must not be nil")
	for _, fs := range sch.Fields {
		switch fs.Name {
		case "project":
			m.setDefault(f, "project", m.be.Project())
		case "epic_key", "parent_key":
			m.setDefault(f, fs.Name, m.flow.parent)
		}
	}
	assert.That(len(sch.Fields) <= form.MaxFields, "schema fields must stay bounded")
}

// setDefault sets a form value when v is not empty. An error shows in the status bar.
func (m *Model) setDefault(f *form.Form, name, v string) {
	assert.That(m != nil && f != nil, "model and form must not be nil")
	assert.That(name != "", "field name must not be empty")
	if strings.TrimSpace(v) == "" {
		return
	}
	if err := f.SetValue(name, v); err != nil {
		m.setErr("default "+name, err)
	}
}
