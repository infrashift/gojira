package tui

import (
	"fmt"
	"strconv"
	"strings"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/infrashift/gojira/internal/assert"
	"github.com/infrashift/gojira/internal/service"
	"github.com/infrashift/gojira/jiraclient"
)

// detailHeadLines is the height of the title and the metadata pills.
const detailHeadLines = 3

// detailState is one issue screen on the stack.
type detailState struct {
	key      string
	view     service.IssueView
	loaded   bool
	vp       viewport.Model
	heads    []int
	selected int
}

// top returns the detail screen on top of the stack, or nil.
func (m *Model) top() *detailState {
	assert.That(m != nil, "model must not be nil")
	if len(m.stack) == 0 {
		return nil
	}
	assert.That(len(m.stack) <= maxStack, "stack must stay bounded")
	return &m.stack[len(m.stack)-1]
}

// openDetail pushes a detail screen for key and loads it.
func (m *Model) openDetail(key string) tea.Cmd {
	assert.That(m != nil, "model must not be nil")
	if strings.TrimSpace(key) == "" {
		return nil
	}
	if len(m.stack) >= maxStack {
		m.stack = m.stack[1:]
	}
	vp := viewport.New(viewport.WithWidth(m.w), viewport.WithHeight(max(3, m.bodyHeight()-detailHeadLines)))
	m.stack = append(m.stack, detailState{key: key, vp: vp, selected: -1})
	assert.That(len(m.stack) <= maxStack, "stack must stay bounded")
	return m.loadDetail(key)
}

func (m Model) onView(msg viewMsg) (tea.Model, tea.Cmd) {
	assert.That(len(m.stack) <= maxStack, "stack must stay bounded")
	assert.That(msg.key != "", "view result must name an issue")
	m.busy = max(0, m.busy-1)
	if msg.err != nil && msg.view.Issue.Key == "" {
		m.setErr("open "+msg.key, msg.err)
		return m, nil
	}
	for i := range m.stack {
		d := &m.stack[i]
		if d.key != msg.key {
			continue
		}
		offset := d.vp.YOffset()
		d.view, d.loaded = msg.view, true
		m.renderDetail(d)
		d.vp.SetYOffset(offset)
	}
	if msg.err != nil {
		m.setErr("load "+msg.key, msg.err)
	}
	return m, nil
}

// renderDetail builds the viewport content of a detail screen.
func (m *Model) renderDetail(d *detailState) {
	assert.That(m != nil && d != nil, "model and detail must not be nil")
	if !d.loaded {
		d.vp.SetContent(m.st.Muted.Render("loading " + san(d.key) + "…"))
		return
	}
	width := max(20, min(m.w-2, 120))
	v := d.view
	w := &lineWriter{}
	w.add(m.st.Section.Render("Description"))
	if len(v.Lossy) > 0 {
		w.add(m.st.Warn.Render("⚠ Some content cannot show as Markdown: " + san(strings.Join(v.Lossy, ", "))))
	}
	desc := m.md.Render(v.Description, width, m.st.Theme)
	if desc == "" {
		desc = m.st.Muted.Render("No description.")
	}
	w.add(desc)
	w.add("")
	m.addChildren(w, v.Children)
	d.heads = m.addComments(w, v.Comments, d.selected, width)
	d.vp.SetContent(w.b.String())
	assert.That(len(d.heads) == len(v.Comments), "every comment needs a head line")
}

// lineWriter builds text and counts its lines.
type lineWriter struct {
	b     strings.Builder
	lines int
}

func (w *lineWriter) add(s string) {
	assert.That(w != nil, "writer must not be nil")
	assert.That(len(s) < 1<<24, "line block must stay bounded")
	w.b.WriteString(s)
	w.b.WriteString("\n")
	w.lines += strings.Count(s, "\n") + 1
}

func (m *Model) addChildren(w *lineWriter, children []jiraclient.Issue) {
	assert.That(m != nil, "model must not be nil")
	assert.That(len(children) <= maxRows, "child list must stay bounded")
	if len(children) == 0 {
		return
	}
	w.add(m.st.Section.Render(fmt.Sprintf("Child issues (%d)", len(children))))
	for _, c := range children {
		st := m.st.StatusStyle(c.Fields.Status.StatusCategory.Key, c.Fields.Status.Name)
		w.add(fmt.Sprintf("%s %-11s %s %s", typeGlyph(c.Fields.IssueType.Name), san(c.Key), st.Render(short(san(c.Fields.Status.Name), 13)), san(c.Fields.Summary)))
	}
	w.add("")
}

// addComments writes the comments and returns the line of each comment head.
func (m *Model) addComments(w *lineWriter, comments []service.CommentView, selected, width int) []int {
	assert.That(m != nil && w != nil, "model and writer must not be nil")
	heads := make([]int, 0, len(comments))
	w.add(m.st.Section.Render(fmt.Sprintf("Comments (%d)", len(comments))))
	if len(comments) == 0 {
		w.add(m.st.Muted.Render("No comments. Press c to add one."))
	}
	for i, c := range comments {
		heads = append(heads, w.lines)
		head := m.st.CommentHead
		if i == selected {
			head = m.st.Selected.Padding(0, 1)
		}
		when := ago(m.clock.Now(), parseJiraTime(c.Created))
		if c.Updated != "" && c.Updated != c.Created {
			when += " · edited"
		}
		w.add(head.Render(fmt.Sprintf("%s · %s", userName(c.Author), when)))
		w.add(m.md.Render(c.Markdown, width, m.st.Theme))
		w.add("")
	}
	assert.That(len(heads) == len(comments), "every comment needs a head line")
	return heads
}

// detailBody draws the title, the metadata pills, and the viewport.
func (m Model) detailBody(d *detailState) string {
	assert.That(d != nil, "detail must not be nil")
	iss := d.view.Issue
	title := m.st.Title.Render(san(d.key)) + "  " + san(iss.Fields.Summary)
	if !d.loaded {
		title = m.st.Title.Render(san(d.key))
	}
	pct := fmt.Sprintf("%3.0f%%", d.vp.ScrollPercent()*100)
	title += "  " + m.st.Muted.Render(pct)
	out := lipgloss.JoinVertical(lipgloss.Left, short(title, m.w*3), m.metaPills(iss), "", d.vp.View())
	assert.That(out != "", "detail body must not be empty")
	return out
}

// metaPills renders type, status, priority, assignee, points, sprint, parent, and labels.
func (m Model) metaPills(iss jiraclient.Issue) string {
	assert.That(m.w > 0, "width must be positive")
	f := iss.Fields
	if iss.Key == "" {
		return ""
	}
	parts := []string{
		m.st.PillAccent.Render(typeGlyph(f.IssueType.Name) + " " + san(f.IssueType.Name)),
		m.st.StatusPill(f.Status.StatusCategory.Key, f.Status.Name).Render(san(f.Status.Name)),
	}
	if f.Priority != nil {
		parts = append(parts, m.st.PriorityStyle(f.Priority.Name).Render(priorityGlyph(f.Priority)+" "+san(f.Priority.Name)))
	}
	parts = append(parts, m.st.Info.Render("@"+userName(f.Assignee)))
	if f.StoryPoints > 0 {
		parts = append(parts, m.st.PillMuted.Render(points(f.StoryPoints)+" pts"))
	}
	if s := service.SprintNames(iss); s != "" {
		parts = append(parts, m.st.Muted.Render("⟳ "+san(s)))
	}
	if f.Parent != nil {
		parts = append(parts, m.st.Muted.Render("↑ "+san(f.Parent.Key)))
	}
	if len(f.Labels) > 0 {
		parts = append(parts, m.st.Muted.Render("#"+san(strings.Join(f.Labels, " #"))))
	}
	assert.That(len(parts) >= 3, "pills must include type, status, and assignee")
	return short(strings.Join(parts, " "), m.w*3)
}

// detailKey handles keys on the detail screen.
func (m Model) detailKey(k tea.KeyPressMsg) (tea.Model, tea.Cmd, bool) {
	d := m.top()
	assert.That(d != nil, "detail key needs a detail screen")
	switch {
	case key.Matches(k, m.keys.Back):
		m.stack = m.stack[:len(m.stack)-1]
		return m, nil, true
	case key.Matches(k, m.keys.NextComment), key.Matches(k, m.keys.PrevComment):
		m.jumpComment(d, key.Matches(k, m.keys.NextComment))
		return m, nil, true
	case key.Matches(k, m.keys.Top):
		d.vp.GotoTop()
		return m, nil, true
	case key.Matches(k, m.keys.Bottom):
		d.vp.GotoBottom()
		return m, nil, true
	case key.Matches(k, m.keys.Open):
		return m, m.openGoto(d), true
	case key.Matches(k, m.keys.Refresh):
		return m, m.loadDetail(d.key), true
	}
	if key.Matches(k, m.keys.Up, m.keys.Down) || k.String() == "pgup" || k.String() == "pgdown" || k.String() == "space" {
		var cmd tea.Cmd
		d.vp, cmd = d.vp.Update(k)
		return m, cmd, true
	}
	assert.That(d.key != "", "detail key must be set")
	return m, nil, false
}

// jumpComment selects the next or previous comment and scrolls to it.
func (m *Model) jumpComment(d *detailState, next bool) {
	assert.That(m != nil && d != nil, "model and detail must not be nil")
	n := len(d.heads)
	if n == 0 {
		return
	}
	switch {
	case next && d.selected < n-1:
		d.selected++
	case !next && d.selected > 0:
		d.selected--
	case d.selected < 0:
		d.selected = 0
	}
	m.renderDetail(d)
	d.vp.SetYOffset(d.heads[d.selected])
	assert.That(d.selected >= 0 && d.selected < n, "selected comment must stay in range")
}

// selectedComment returns the selected comment of the detail screen.
func (m Model) selectedComment() (service.CommentView, bool) {
	assert.That(len(m.stack) <= maxStack, "stack must stay bounded")
	d := m.top()
	if d == nil || d.selected < 0 || d.selected >= len(d.view.Comments) {
		return service.CommentView{}, false
	}
	c := d.view.Comments[d.selected]
	assert.That(d.selected < len(d.view.Comments), "selection must index a comment")
	return c, c.ID != ""
}

// openGoto offers the parent, the child issues, and the linked issues.
func (m *Model) openGoto(d *detailState) tea.Cmd {
	assert.That(m != nil && d != nil, "model and detail must not be nil")
	f := d.view.Issue.Fields
	var items []choice
	if f.Parent != nil {
		items = append(items, choice{label: "↑ " + san(f.Parent.Key) + " " + san(f.Parent.Fields.Summary), value: f.Parent.Key})
	}
	for _, c := range d.view.Children {
		items = append(items, choice{label: "↓ " + san(c.Key) + " " + san(c.Fields.Summary), value: c.Key})
	}
	for _, l := range f.IssueLinks {
		if ref := linkRef(l); ref != nil {
			items = append(items, choice{label: "↔ " + san(ref.Key) + " " + san(ref.Fields.Summary), hint: san(l.Type.Name), value: ref.Key})
		}
	}
	if len(items) == 0 {
		return m.setStatus("No parent, child, or linked issues", false)
	}
	m.openChooser(chooseGoto, "Go to issue", d.key, items)
	assert.That(m.overlay == overlayChooser, "chooser must open")
	return nil
}

func linkRef(l jiraclient.IssueLink) *jiraclient.IssueRef {
	assert.That(maxStack > 0, "limits must stay positive")
	if l.OutwardIssue != nil {
		return l.OutwardIssue
	}
	assert.That(l.OutwardIssue == nil, "outward link takes priority")
	return l.InwardIssue
}

func itoa(n int) string {
	out := strconv.Itoa(n)
	assert.That(out != "", "number text must not be empty")
	assert.That(len(out) < 24, "number text must stay short")
	return out
}
