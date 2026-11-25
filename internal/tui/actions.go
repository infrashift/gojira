package tui

import (
	"fmt"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/infrashift/mcp-jira/internal/assert"
	"github.com/infrashift/mcp-jira/internal/jira"
	"github.com/infrashift/mcp-jira/internal/service"
)

func (m *Model) cmdTransitions(key string) tea.Cmd {
	assert.That(m != nil && key != "", "model and key must be set")
	assert.That(m.busy >= 0, "busy count must not be negative")
	m.busy++
	ctx, be := m.ctx, m.be
	return func() tea.Msg {
		trs, err := be.Transitions(ctx, key)
		items := make([]choice, 0, len(trs))
		for _, tr := range trs {
			hint := "→ " + san(tr.To.Name)
			if needsResolution(tr) {
				hint += " · needs resolution"
			}
			items = append(items, choice{label: san(tr.Name), hint: hint, value: tr.ID})
		}
		return choicesMsg{purpose: chooseTransition, title: "Move " + key, key: key, items: items, err: err}
	}
}

func needsResolution(tr jira.Transition) bool {
	assert.That(len(tr.Fields) < 1<<10, "transition fields must stay bounded")
	f, ok := tr.Fields["resolution"]
	assert.That(maxLabel > 0, "limits must stay positive")
	return ok && f.Required
}

func (m *Model) cmdAssign(key, who string) tea.Cmd {
	assert.That(m != nil && key != "", "model and key must be set")
	assert.That(who != "", "assignee choice must not be empty")
	m.busy++
	ctx, be := m.ctx, m.be
	return func() tea.Msg {
		err := be.Assign(ctx, key, who)
		return doneMsg{text: "Assigned " + key, err: err, reload: true}
	}
}

func (m *Model) cmdUsers(key, query string) tea.Cmd {
	assert.That(m != nil && key != "", "model and key must be set")
	assert.That(len(query) < maxLabel, "user query must stay short")
	m.busy++
	ctx, be := m.ctx, m.be
	return func() tea.Msg {
		users, err := be.Users(ctx, query)
		items := []choice{{label: "Me", value: "me"}, {label: "Unassigned", value: "none"}}
		for _, u := range users {
			items = append(items, choice{label: userName(&u), hint: san(u.EmailAddress), value: firstID(u)})
		}
		return choicesMsg{purpose: chooseAssignee, title: "Assign " + key, key: key, items: items, err: err}
	}
}

func firstID(u jira.User) string {
	assert.That(maxLabel > 0, "limits must stay positive")
	if u.AccountID != "" {
		return u.AccountID
	}
	assert.That(u.AccountID == "", "server users use names")
	return u.Name
}

func (m *Model) cmdSprintChoices(key string) tea.Cmd {
	assert.That(m != nil && key != "", "model and key must be set")
	assert.That(m.busy >= 0, "busy count must not be negative")
	m.busy++
	ctx, be := m.ctx, m.be
	return func() tea.Msg {
		sprints, err := be.Sprints(ctx)
		items := []choice{{label: "Backlog", hint: "remove from sprints", value: jira.SprintBacklog}}
		for _, sp := range sprints {
			items = append(items, choice{label: san(sp.Name), hint: san(sp.State), value: strconv.Itoa(sp.ID)})
		}
		return choicesMsg{purpose: chooseSprint, title: "Move " + key + " to sprint", key: key, items: items, err: err}
	}
}

func (m *Model) cmdParentChoices(key string) tea.Cmd {
	assert.That(m != nil && key != "", "model and key must be set")
	assert.That(m.busy >= 0, "busy count must not be negative")
	m.busy++
	ctx, be := m.ctx, m.be
	return func() tea.Msg {
		epics, err := be.Epics(ctx)
		items := []choice{{label: "No parent", value: ""}}
		for _, e := range epics {
			if e.Key != key {
				items = append(items, choice{label: san(e.Key) + " " + san(e.Fields.Summary), hint: san(e.Fields.Status.Name), value: e.Key})
			}
		}
		return choicesMsg{purpose: chooseParent, title: "Parent epic of " + key, key: key, items: items, err: err}
	}
}

func (m *Model) cmdSavedQueries() tea.Cmd {
	assert.That(m != nil, "model must not be nil")
	assert.That(m.be != nil, "backend must be set")
	m.busy++
	ctx, be := m.ctx, m.be
	return func() tea.Msg {
		var items []choice
		for _, p := range be.Presets() {
			items = append(items, choice{label: "preset: " + p.Name, hint: short(p.JQL, 50), value: p.JQL})
		}
		filters, err := be.Filters(ctx)
		for _, f := range filters {
			items = append(items, choice{label: "★ " + san(f.Name), hint: short(san(f.JQL), 50), value: f.JQL})
		}
		return choicesMsg{purpose: chooseSaved, title: "Saved queries", items: items, err: err}
	}
}

func (m *Model) openCopy(key, summary string) {
	assert.That(m != nil && key != "", "model and key must be set")
	items := []choice{
		{label: "Issue key", hint: key, value: key},
		{label: "Browser URL", hint: m.be.URL(key), value: m.be.URL(key)},
		{label: "Branch name", hint: BranchSlug(key, summary), value: BranchSlug(key, summary)},
		{label: "Markdown link", value: fmt.Sprintf("[%s: %s](%s)", key, san(summary), m.be.URL(key))},
	}
	if d := m.top(); d != nil && d.loaded {
		items = append(items, choice{label: "Issue as Markdown", hint: "description and comments", value: service.IssueMarkdown(d.view)})
	}
	m.openChooser(chooseCopy, "Copy "+key, key, items)
	assert.That(m.overlay == overlayChooser, "copy chooser must open")
}

// onOther handles messages that no other handler takes.
func (m Model) onOther(msg tea.Msg) (tea.Model, tea.Cmd) {
	assert.That(m.be != nil, "backend must be set")
	assert.That(m.busy >= 0, "busy count must not be negative")
	switch msg := msg.(type) {
	case choicesMsg:
		m.busy = max(0, m.busy-1)
		if msg.err != nil && len(msg.items) <= 2 {
			m.setErr(msg.title, msg.err)
			return m, nil
		}
		m.openChooser(msg.purpose, msg.title, msg.key, msg.items)
		return m, nil
	case execDoneMsg:
		if msg.err != nil {
			m.setErr(msg.what, msg.err)
		}
		return m, nil
	}
	return m.onFormMsg(msg)
}

// onChoice applies a chooser pick.
func (m Model) onChoice(purpose int, key string, c choice) (tea.Model, tea.Cmd) {
	assert.That(purpose > 0, "purpose must be set")
	switch purpose {
	case chooseGoto:
		return m, m.openDetail(c.value)
	case chooseTransition:
		return m, m.cmdTransition(key, c.value, c.label)
	case chooseAssignee:
		return m, m.cmdAssign(key, c.value)
	case chooseSprint:
		return m, m.cmdMove(key, c.value, c.label)
	case chooseParent:
		return m, m.cmdEdit(key, jira.UpdateIssueInput{ParentKey: jira.Ptr(c.value)}, "Parent of "+key+" set")
	case chooseCopy:
		return m, tea.Batch(tea.SetClipboard(c.value), m.setStatus("Copied "+c.label, false))
	case chooseSaved:
		m.searchJQL, m.tab, m.stack = c.value, int(service.ViewSearch), m.stack[:0]
		return m, m.loadTab(m.tab, false)
	}
	if purpose >= chooseFilterAssignee {
		return m.onFilterChoice(purpose, c)
	}
	assert.That(purpose == chooseNew || purpose == chooseComment, "remaining choices start forms")
	return m.onFormChoice(purpose, key, c)
}

func (m *Model) cmdTransition(key, id, name string) tea.Cmd {
	assert.That(m != nil && key != "" && id != "", "transition needs a key and an ID")
	assert.That(name != "", "transition name must not be empty")
	m.busy++
	ctx, be := m.ctx, m.be
	return func() tea.Msg {
		_, err := be.Transition(ctx, key, id, jira.TransitionOptions{})
		return doneMsg{text: "Moved " + key + " → " + name, err: err, reload: true}
	}
}

func (m *Model) cmdMove(key, target, label string) tea.Cmd {
	assert.That(m != nil && key != "", "model and key must be set")
	assert.That(target != "", "sprint target must not be empty")
	m.busy++
	ctx, be := m.ctx, m.be
	return func() tea.Msg {
		err := be.MoveToSprint(ctx, []string{key}, target)
		return doneMsg{text: "Moved " + key + " to " + label, err: err, reload: true}
	}
}

func (m *Model) cmdEdit(key string, in jira.UpdateIssueInput, text string) tea.Cmd {
	assert.That(m != nil && key != "", "model and key must be set")
	assert.That(!in.Empty(), "edit must change a field")
	m.busy++
	ctx, be := m.ctx, m.be
	return func() tea.Msg {
		res, err := be.EditIssue(ctx, key, in, "")
		return doneMsg{text: text, err: err, reload: true, report: res.Report}
	}
}

// onConfirmed runs a confirmed delete.
func (m Model) onConfirmed(c confirmState) (tea.Model, tea.Cmd) {
	assert.That(c.purpose > 0, "confirm purpose must be set")
	m.busy++
	ctx, be := m.ctx, m.be
	if c.purpose == confirmDeleteComment {
		return m, func() tea.Msg {
			return doneMsg{text: "Deleted comment on " + c.key, err: be.DeleteComment(ctx, c.key, c.id), reload: true}
		}
	}
	assert.That(c.purpose == confirmDeleteIssue, "the last confirm must delete an issue")
	if d := m.top(); d != nil && d.key == c.key {
		m.stack = m.stack[:len(m.stack)-1]
	}
	return m, func() tea.Msg {
		return doneMsg{text: "Deleted " + c.key, err: be.DeleteIssue(ctx, c.key), reload: true}
	}
}

// onPrompt applies a prompt value.
func (m Model) onPrompt(purpose int, key, val string) (tea.Model, tea.Cmd) {
	assert.That(purpose > 0, "prompt purpose must be set")
	l := &m.lists[m.tab]
	switch purpose {
	case promptQuick:
		l.quick = strings.ToLower(val)
		m.rebuild(m.tab)
		return m, nil
	case promptJQL:
		m.searchJQL, m.tab, m.stack = val, int(service.ViewSearch), m.stack[:0]
		if val == "" {
			m.lists[m.tab].issues = nil
			m.rebuild(m.tab)
			return m, nil
		}
		return m, m.loadTab(m.tab, false)
	case promptUserSearch:
		return m, m.cmdUsers(key, val)
	}
	assert.That(purpose == promptFilterText, "the last prompt must set filter text")
	l.filter.Text = val
	return m, m.loadTab(m.tab, false)
}
