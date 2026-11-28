package tui

import (
	"fmt"
	"strings"

	"charm.land/bubbles/v2/table"
	tea "charm.land/bubbletea/v2"

	"github.com/infrashift/gojira/internal/assert"
	"github.com/infrashift/gojira/internal/service"
	"github.com/infrashift/gojira/jiraclient"
)

func newIssueTable() table.Model {
	assert.That(maxRows > 0, "row limit must stay positive")
	t := table.New(table.WithFocused(true), table.WithHeight(10), table.WithWidth(80))
	assert.That(t.Focused(), "issue table must take keys")
	return t
}

// columns returns the table columns of a tab for width w. Summary takes the rest.
func columns(tab, w int) []table.Column {
	assert.That(tab >= 0 && tab < tabCount, "tab must stay in bounds")
	wide := w >= 100
	cols := []table.Column{{Title: "Key", Width: 11}, {Title: "T", Width: 1}, {Title: "Status", Width: 13}}
	if tab == int(service.ViewEpics) {
		cols = append(cols, table.Column{Title: "Progress", Width: 18})
	} else {
		cols = append(cols, table.Column{Title: "P", Width: 1})
		if wide {
			cols = append(cols, table.Column{Title: "Assignee", Width: 16})
		}
	}
	if wide {
		cols = append(cols, table.Column{Title: "Pts", Width: 4})
	}
	used := 0
	for _, c := range cols {
		used += c.Width + 2
	}
	cols = append(cols, table.Column{Title: "Summary", Width: max(12, w-used-2)})
	assert.That(len(cols) >= 5, "issue table must have at least 5 columns")
	return cols
}

// row returns the table cells of one issue for the given columns.
func (m *Model) row(tab int, iss jiraclient.Issue, cols []table.Column) table.Row {
	assert.That(m != nil && len(cols) >= 5, "model and columns must be set")
	f := iss.Fields
	out := make(table.Row, 0, len(cols))
	for _, c := range cols {
		switch c.Title {
		case "Key":
			out = append(out, san(iss.Key))
		case "T":
			out = append(out, typeGlyph(f.IssueType.Name))
		case "Status":
			out = append(out, m.st.StatusStyle(f.Status.StatusCategory.Key, f.Status.Name).Render(short(san(f.Status.Name), c.Width)))
		case "P":
			out = append(out, m.st.PriorityStyle(priorityName(f.Priority)).Render(priorityGlyph(f.Priority)))
		case "Assignee":
			out = append(out, short(userName(f.Assignee), c.Width))
		case "Pts":
			out = append(out, points(f.StoryPoints))
		case "Progress":
			out = append(out, m.progressCell(tab, iss.Key))
		default:
			out = append(out, san(f.Summary))
		}
	}
	assert.That(len(out) == len(cols), "row must have one cell per column")
	return out
}

func priorityName(p *jiraclient.Priority) string {
	assert.That(maxLabel > 0, "label limit must stay positive")
	if p == nil {
		return ""
	}
	assert.That(p != nil, "priority must not be nil")
	return p.Name
}

func (m *Model) progressCell(tab int, key string) string {
	assert.That(m != nil, "model must not be nil")
	p, ok := m.lists[tab].progress[key]
	if !ok {
		return m.st.Muted.Render(progressBar(0, 0, 10) + " -")
	}
	bar := progressBar(p.Done, p.Total, 10)
	assert.That(p.Done <= p.Total, "done must not exceed total")
	return m.st.OK.Render(bar) + fmt.Sprintf(" %d/%d", p.Done, p.Total)
}

// rebuild applies the quick filter and sets the columns and rows of a tab.
func (m *Model) rebuild(tab int) {
	assert.That(m != nil && tab >= 0 && tab < tabCount, "tab must stay in bounds")
	l := &m.lists[tab]
	cols := columns(tab, m.w)
	l.shown = l.shown[:0]
	rows := make([]table.Row, 0, len(l.issues))
	needle := strings.ToLower(l.quick)
	for i, iss := range l.issues {
		if needle != "" && !matches(iss, needle) {
			continue
		}
		l.shown = append(l.shown, i)
		rows = append(rows, m.row(tab, iss, cols))
	}
	cur := l.table.Cursor()
	l.table.SetRows(nil)
	l.table.SetColumns(cols)
	l.table.SetRows(rows)
	l.table.SetCursor(min(max(cur, 0), max(len(rows)-1, 0)))
	assert.That(len(l.shown) == len(rows), "shown index must match rows")
}

// matches reports whether an issue holds the lower-case needle.
func matches(iss jiraclient.Issue, needle string) bool {
	assert.That(needle == strings.ToLower(needle), "needle must be lower case")
	hay := []string{iss.Key, iss.Fields.Summary, iss.Fields.Status.Name, userName(iss.Fields.Assignee), strings.Join(iss.Fields.Labels, " ")}
	for _, h := range hay {
		if strings.Contains(strings.ToLower(h), needle) {
			return true
		}
	}
	assert.That(len(hay) == 5, "find must search 5 fields")
	return false
}

// selected returns the issue under the cursor of the active tab.
func (m Model) selected() (jiraclient.Issue, bool) {
	assert.That(m.tab >= 0 && m.tab < tabCount, "tab must stay in bounds")
	l := m.lists[m.tab]
	cur := l.table.Cursor()
	if cur < 0 || cur >= len(l.shown) || l.shown[cur] >= len(l.issues) {
		return jiraclient.Issue{}, false
	}
	iss := l.issues[l.shown[cur]]
	assert.That(cur < len(l.shown), "cursor must index the shown rows")
	return iss, iss.Key != ""
}

// target returns the issue key that an action applies to: the open detail
// issue, or the selected row.
func (m Model) target() (string, string, bool) {
	assert.That(m.tab >= 0 && m.tab < tabCount, "tab must stay in bounds")
	if d := m.top(); d != nil {
		return d.key, d.view.Issue.Fields.Summary, d.key != ""
	}
	iss, ok := m.selected()
	assert.That(!ok || iss.Key != "", "a selected issue must have a key")
	return iss.Key, iss.Fields.Summary, ok
}

// listBody draws the title line and the table of a tab.
func (m Model) listBody(tab int) string {
	assert.That(tab >= 0 && tab < tabCount, "tab must stay in bounds")
	l := m.lists[tab]
	title := m.st.Title.Render(service.View(tab).Name())
	head := m.listSummary(tab)
	if chips := l.filter.Chips(); len(chips) > 0 {
		pills := make([]string, 0, len(chips))
		for _, c := range chips {
			pills = append(pills, m.st.PillAccent.Render(san(c)))
		}
		head += "  " + strings.Join(pills, " ")
	}
	if l.quick != "" {
		head += "  " + m.st.PillInfo.Render("/"+san(l.quick))
	}
	if len(l.issues) == 0 {
		empty := "(no issues)"
		if l.loading {
			empty = "loading…"
		}
		return title + "  " + head + "\n\n" + m.st.Muted.Render(empty)
	}
	assert.That(len(l.issues) <= maxRows, "list must stay bounded")
	return title + "  " + head + "\n" + l.table.View()
}

// listSummary returns the muted summary of a tab, such as counts and points.
func (m Model) listSummary(tab int) string {
	assert.That(tab >= 0 && tab < tabCount, "tab must stay in bounds")
	l := m.lists[tab]
	more := ""
	if !l.last && l.next != "" {
		more = "+"
	}
	text := fmt.Sprintf("%d%s issues", len(l.issues), more)
	if len(l.shown) != len(l.issues) {
		text = fmt.Sprintf("%d of %d%s issues", len(l.shown), len(l.issues), more)
	}
	switch service.View(tab) {
	case service.ViewSprint:
		text = m.sprintSummary() + " · " + text
	case service.ViewSearch:
		if m.searchJQL != "" {
			text += " · " + short(san(m.searchJQL), 60)
		}
	}
	assert.That(text != "", "summary must not be empty")
	return m.st.Muted.Render(text)
}

func (m Model) sprintSummary() string {
	assert.That(tabCount > int(service.ViewSprint), "sprint tab must exist")
	l := m.lists[service.ViewSprint]
	done, total, dp, tp := 0, len(l.issues), 0.0, 0.0
	for _, iss := range l.issues {
		tp += iss.Fields.StoryPoints
		if strings.EqualFold(iss.Fields.Status.StatusCategory.Key, "done") {
			done++
			dp += iss.Fields.StoryPoints
		}
	}
	name := san(m.sprint.Name)
	if name == "" {
		// A Kanban board has no sprints. The tab then shows the open sprints of the project.
		name = "open sprints"
	}
	out := fmt.Sprintf("%s %s %d/%d done · %g/%g pts", name, progressBar(done, total, 12), done, total, dp, tp)
	if g := san(m.sprint.Goal); g != "" {
		out += " · goal: " + short(g, 40)
	}
	assert.That(done <= total, "done must not exceed total")
	return out
}

// maybeMore loads the next page when the cursor reaches the last row.
func (m *Model) maybeMore() tea.Cmd {
	assert.That(m != nil, "model must not be nil")
	l := &m.lists[m.tab]
	if l.loading || l.last || l.next == "" || l.quick != "" || len(l.issues) >= maxRows {
		return nil
	}
	if l.table.Cursor() < len(l.shown)-1 {
		return nil
	}
	assert.That(len(l.issues) < maxRows, "paging must respect the row limit")
	return m.loadTab(m.tab, true)
}
