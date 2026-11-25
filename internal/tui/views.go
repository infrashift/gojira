package tui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/infrashift/mcp-jira/internal/assert"
	"github.com/infrashift/mcp-jira/internal/jira"
	"github.com/infrashift/mcp-jira/internal/sanitize"
)

// View renders the Bubble Tea v2 screen with alt-screen enabled.
func (m Model) View() tea.View {
	assert.That(m.w >= 40 && m.h >= 12, "viewport size must stay clamped")
	assert.That(m.tab >= 0 && m.tab < tabCount, "active tab must stay in bounds")
	header := m.headerView()
	body := m.mainView()
	footer := m.footerView()
	screen := lipgloss.JoinVertical(lipgloss.Left, header, body, footer)
	if m.overlay != overlayNone {
		dialog := m.overlayView()
		screen = lipgloss.Place(m.w, m.h, lipgloss.Center, lipgloss.Center, dialog)
	}
	v := tea.NewView(m.st.App.Width(m.w).Render(screen))
	v.AltScreen = true
	return v
}

func (m Model) headerView() string {
	assert.That(m.w >= 40, "width must stay >= 40")
	names := []string{"1 My Work", "2 Sprint Board", "3 Backlog & Epics", "4 Search"}
	tabs := make([]string, 0, len(names))
	for i, n := range names {
		if i == m.tab {
			tabs = append(tabs, m.st.TabActive.Render(n))
		} else {
			tabs = append(tabs, m.st.TabInactive.Render(n))
		}
	}
	user := sanitize.SingleLine(m.me.DisplayName)
	if user == "" {
		user = "Jira"
	}
	top := m.st.Header.Width(m.w).Render(fmt.Sprintf("mcp-jira | %s | theme: %s", user, m.st.Theme.Name))
	bar := lipgloss.JoinHorizontal(lipgloss.Left, tabs...)
	assert.That(len(tabs) == tabCount, "header must render all 4 tabs")
	return lipgloss.JoinVertical(lipgloss.Left, top, bar)
}

func (m Model) mainView() string {
	assert.That(m.tab >= 0 && m.tab < tabCount, "tab must stay in bounds")
	var b strings.Builder
	switch m.tab {
	case tabMyWork:
		b.WriteString(m.st.Title.Render("Assigned Sprint & Active Issues") + "\n")
		b.WriteString(m.issueTableView(m.myIssues, m.cursors[tabMyWork]))
	case tabSprint:
		b.WriteString(m.sprintSummaryView() + "\n")
		b.WriteString(m.issueTableView(m.sprintItems, m.cursors[tabSprint]))
	case tabBacklog:
		b.WriteString(m.epicsBarView() + "\n")
		b.WriteString(m.issueTableView(m.backlog, m.cursors[tabBacklog]))
	default:
		b.WriteString(m.st.Title.Render("JQL Search & Favorite Filters (press / to query)") + "\n")
		b.WriteString(m.issueTableView(m.searchItems, m.cursors[tabSearch]))
	}
	assert.That(b.Len() > 0, "main view must not be empty")
	return m.st.Panel.Width(max(36, m.w-2)).Render(b.String())
}

func (m Model) sprintSummaryView() string {
	assert.That(maxListRows > 0, "maxListRows must stay positive")
	donePts, totalPts := 0.0, 0.0
	doneCount := 0
	for _, iss := range m.sprintItems {
		totalPts += iss.Fields.StoryPoints
		if strings.EqualFold(iss.Fields.Status.StatusCategory.Key, "done") {
			doneCount++
			donePts += iss.Fields.StoryPoints
		}
	}
	title := m.sprintName
	if title == "" {
		title = "Sprint Board"
	}
	line := fmt.Sprintf("%s  (%d/%d done | %.0f/%.0f pts)", title, doneCount, len(m.sprintItems), donePts, totalPts)
	if m.sprintGoal != "" {
		line += "  " + m.st.Muted.Render("Goal: "+m.sprintGoal)
	}
	assert.That(doneCount <= len(m.sprintItems), "done count must not exceed sprint count")
	return m.st.Title.Render(line)
}

func (m Model) epicsBarView() string {
	assert.That(m.tab == tabBacklog, "epics bar belongs to backlog tab")
	if len(m.epics) == 0 {
		return m.st.Title.Render("Backlog Triage (no epics on board)")
	}
	limit := min(len(m.epics), 5)
	parts := make([]string, 0, limit)
	for i := 0; i < limit; i++ {
		ep := m.epics[i]
		parts = append(parts, fmt.Sprintf("%s:%s", ep.Key, sanitize.SingleLine(ep.Name)))
	}
	assert.That(len(parts) == limit, "epic pill count must match limit")
	return m.st.Title.Render("Backlog & Epics") + "  " + m.st.Info.Render(strings.Join(parts, " | "))
}

func (m Model) issueTableView(items []jira.Issue, cursor int) string {
	assert.That(cursor >= 0, "cursor must not be negative")
	if len(items) == 0 {
		return m.st.Muted.Render("(no issues)")
	}
	maxRows := max(4, m.h-10)
	start := max(0, min(cursor-maxRows/2, len(items)-maxRows))
	var b strings.Builder
	for j := 0; j < maxRows; j++ {
		i := start + j
		if i >= len(items) {
			break
		}
		iss := items[i]
		prio := "-"
		if iss.Fields.Priority != nil {
			prio = sanitize.SingleLine(iss.Fields.Priority.Name)
		}
		line := fmt.Sprintf("%-10s %-14s %-8s %s",
			sanitize.SingleLine(iss.Key),
			sanitize.SingleLine(iss.Fields.Status.Name),
			prio,
			sanitize.SingleLine(iss.Fields.Summary),
		)
		if i == cursor {
			b.WriteString(m.st.Selected.Render("> "+line) + "\n")
		} else {
			st := m.st.StatusStyle(iss.Fields.Status.StatusCategory.Key, iss.Fields.Status.Name)
			b.WriteString("  " + st.Render(line) + "\n")
		}
	}
	assert.That(b.Len() > 0, "non-empty issue list must render rows")
	return strings.TrimRight(b.String(), "\n")
}

func (m Model) overlayView() string {
	assert.That(m.overlay != overlayNone, "overlayView requires an active overlay")
	switch m.overlay {
	case overlayTheme:
		return m.pickerView()
	case overlayDetail:
		return m.detailView()
	case overlayTransition:
		return m.transitionView()
	case overlayWorklog, overlayComment, overlaySearch:
		return m.st.Dialog.Render(m.st.Title.Render("Input") + "\n\n" + m.input.View() + "\n\n" + m.st.Muted.Render("enter submit | esc cancel"))
	default:
		assert.That(m.overlay == overlayHelp, "remaining overlay must be help")
		return m.st.Dialog.Render(m.st.Title.Render("Keys") + "\n\n1-4 tabs | j/k move | enter detail | s transition | w worklog | c comment\n/ JQL search | y branch slug | T theme picker | t cycle theme | r refresh | q quit")
	}
}

func (m Model) detailView() string {
	assert.That(m.overlay == overlayDetail, "detailView requires detail overlay")
	var b strings.Builder
	b.WriteString(m.st.Title.Render(fmt.Sprintf("%s: %s", sanitize.SingleLine(m.detail.Key), sanitize.SingleLine(m.detail.Fields.Summary))) + "\n\n")
	fmt.Fprintf(&b, "Status: %s   Type: %s\n\n", sanitize.SingleLine(m.detail.Fields.Status.Name), sanitize.SingleLine(m.detail.Fields.IssueType.Name))
	md := sanitize.Text(m.detail.DescriptionMarkdown())
	if md == "" {
		md = "(no description)"
	}
	b.WriteString(md + "\n\n" + m.st.Muted.Render("esc close"))
	assert.That(b.Len() > 0, "detail text must not be empty")
	return m.st.Dialog.Width(min(84, max(40, m.w-6))).Render(b.String())
}

func (m Model) transitionView() string {
	assert.That(m.overlay == overlayTransition, "transitionView requires transition overlay")
	var b strings.Builder
	b.WriteString(m.st.Title.Render("Transition Issue") + "\n\n")
	if len(m.transitions) == 0 {
		b.WriteString(m.st.Muted.Render("(no transitions available)") + "\n")
	}
	for i, tr := range m.transitions {
		row := fmt.Sprintf("%s -> %s", sanitize.SingleLine(tr.Name), sanitize.SingleLine(tr.To.Name))
		if i == m.transCursor {
			b.WriteString(m.st.Selected.Render("> "+row) + "\n")
		} else {
			b.WriteString("  " + row + "\n")
		}
	}
	b.WriteString("\n" + m.st.Muted.Render("j/k select | enter apply | esc cancel"))
	assert.That(b.Len() > 0, "transition dialog must not be empty")
	return m.st.Dialog.Render(b.String())
}

func (m Model) footerView() string {
	assert.That(m.w >= 40, "width must stay >= 40")
	text := m.statusText
	if text == "" {
		text = "1-4 tabs | enter detail | s transition | w worklog | c comment | / search | T theme | ? help | q quit"
	}
	if m.statusErr {
		assert.That(m.statusText != "", "error status must have text")
		return m.st.StatusError.Width(m.w).Render(text)
	}
	return m.st.Status.Width(m.w).Render(text)
}
