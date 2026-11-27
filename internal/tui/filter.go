package tui

import (
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/infrashift/gojira/internal/assert"
	"github.com/infrashift/gojira/internal/service"
	"github.com/infrashift/gojira/jiraclient"
)

// openFilterMenu shows the filter fields of the active tab.
func (m *Model) openFilterMenu() tea.Cmd {
	assert.That(m != nil, "model must not be nil")
	f := m.lists[m.tab].filter
	items := []choice{
		{label: "Assignee", hint: orAny(f.Assignee), value: "assignee"},
		{label: "Status", hint: orAny(strings.Join(f.Statuses, ", ")), value: "status"},
		{label: "Sprint", hint: orAny(f.Sprint), value: "sprint"},
		{label: "Type", hint: orAny(strings.Join(f.Types, ", ")), value: "type"},
		{label: "Text", hint: orAny(f.Text), value: "text"},
		{label: "Clear all filters", value: "clear"},
	}
	m.openChooser(chooseFilterMenu, "Filter "+service.View(m.tab).Name(), "", items)
	assert.That(m.overlay == overlayChooser, "filter menu must open")
	return nil
}

func orAny(s string) string {
	assert.That(len(s) < 1<<16, "value must stay bounded")
	if strings.TrimSpace(s) == "" {
		return "any"
	}
	assert.That(s != "", "value must not be empty")
	return san(s)
}

// onFilterChoice applies a filter menu pick or a filter value.
func (m Model) onFilterChoice(purpose int, c choice) (tea.Model, tea.Cmd) {
	assert.That(purpose >= chooseFilterAssignee, "purpose must be a filter purpose")
	l := &m.lists[m.tab]
	switch purpose {
	case chooseFilterMenu:
		return m, m.openFilterField(c.value)
	case chooseFilterAssignee:
		l.filter.Assignee = c.value
	case chooseFilterSprint:
		l.filter.Sprint = c.value
	case chooseFilterStatus:
		l.filter.Statuses = toggle(l.filter.Statuses, c.value)
		cmd := m.loadTab(m.tab, false)
		return m, tea.Batch(cmd, m.cmdFilterStatuses())
	case chooseFilterType:
		l.filter.Types = toggle(l.filter.Types, c.value)
	}
	assert.That(m.tab >= 0, "tab must not be negative")
	return m, m.loadTab(m.tab, false)
}

// toggle adds v to list, or removes it when present. An empty v clears the list.
func toggle(list []string, v string) []string {
	assert.That(len(list) < 64, "filter list must stay bounded")
	if v == "" {
		return nil
	}
	out := make([]string, 0, len(list)+1)
	found := false
	for _, s := range list {
		if s == v {
			found = true
			continue
		}
		out = append(out, s)
	}
	if !found {
		out = append(out, v)
	}
	assert.That(len(out) <= len(list)+1, "toggle must add at most one value")
	return out
}

func (m *Model) openFilterField(field string) tea.Cmd {
	assert.That(m != nil, "model must not be nil")
	switch field {
	case "assignee":
		return m.cmdFilterUsers()
	case "status":
		return m.cmdFilterStatuses()
	case "sprint":
		return m.cmdFilterSprints()
	case "type":
		items := []choice{{label: "Any type", value: ""}}
		for _, t := range []string{"Epic", "Story", "Task", "Bug", "Subtask"} {
			items = append(items, choice{label: mark(m.lists[m.tab].filter.Types, t) + t, value: t})
		}
		m.openChooser(chooseFilterType, "Filter by type", "", items)
		return nil
	case "text":
		return m.openPrompt(promptFilterText, "Filter by text (Jira text search)", "", m.lists[m.tab].filter.Text)
	}
	m.lists[m.tab].filter = jiraclient.IssueFilter{}
	assert.That(!m.lists[m.tab].filter.Active(), "clear must remove every filter")
	return m.loadTab(m.tab, false)
}

func mark(list []string, v string) string {
	assert.That(len(list) < 64, "filter list must stay bounded")
	for _, s := range list {
		if s == v {
			return "✓ "
		}
	}
	assert.That(len(v) < 1<<10, "value must stay short")
	return "  "
}

func (m *Model) cmdFilterUsers() tea.Cmd {
	assert.That(m != nil, "model must not be nil")
	assert.That(m.tab >= 0 && m.tab < tabCount, "tab must stay in bounds")
	m.busy++
	ctx, be := m.ctx, m.be
	return func() tea.Msg {
		users, err := be.Users(ctx, "")
		items := []choice{{label: "Anyone", value: ""}, {label: "Me", value: jiraclient.AssigneeMe}, {label: "Unassigned", value: jiraclient.AssigneeNone}}
		for _, u := range users {
			items = append(items, choice{label: userName(&u), hint: san(u.EmailAddress), value: firstID(u)})
		}
		return choicesMsg{purpose: chooseFilterAssignee, title: "Filter by assignee", items: items, err: err}
	}
}

func (m *Model) cmdFilterStatuses() tea.Cmd {
	assert.That(m != nil, "model must not be nil")
	assert.That(m.tab >= 0 && m.tab < tabCount, "tab must stay in bounds")
	m.busy++
	ctx, be, current := m.ctx, m.be, append([]string(nil), m.lists[m.tab].filter.Statuses...)
	return func() tea.Msg {
		names, err := be.Statuses(ctx)
		items := []choice{{label: "Any status", value: ""}}
		for _, n := range names {
			items = append(items, choice{label: mark(current, n) + san(n), value: n})
		}
		return choicesMsg{purpose: chooseFilterStatus, title: "Filter by status (enter toggles, esc closes)", items: items, err: err}
	}
}

func (m *Model) cmdFilterSprints() tea.Cmd {
	assert.That(m != nil, "model must not be nil")
	assert.That(m.tab >= 0 && m.tab < tabCount, "tab must stay in bounds")
	m.busy++
	ctx, be := m.ctx, m.be
	return func() tea.Msg {
		sprints, err := be.Sprints(ctx)
		items := []choice{{label: "Any sprint", value: ""}, {label: "Active sprint", value: jiraclient.SprintActive},
			{label: "Future sprints", value: jiraclient.SprintFuture}, {label: "Backlog (no sprint)", value: jiraclient.SprintBacklog}}
		for _, sp := range sprints {
			items = append(items, choice{label: san(sp.Name), hint: san(sp.State), value: strconv.Itoa(sp.ID)})
		}
		return choicesMsg{purpose: chooseFilterSprint, title: "Filter by sprint", items: items, err: err}
	}
}
