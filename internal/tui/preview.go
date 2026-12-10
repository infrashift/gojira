package tui

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/infrashift/gojira/internal/assert"
	"github.com/infrashift/gojira/internal/contentcheck"
	"github.com/infrashift/gojira/internal/service"
	"github.com/infrashift/gojira/jiraclient"
)

const maxPreviewLines = 400

func jsonMarshal(v map[string]any) ([]byte, error) {
	assert.That(len(v) <= 1<<10, "values must stay bounded")
	out, err := json.Marshal(v)
	assert.That(err != nil || len(out) > 0, "encoded values must not be empty")
	return out, err
}

// flowText returns the summary and the Markdown body that a plain flow writes.
func (m Model) flowText() (string, string, string) {
	assert.That(m.flow.kind != flowNone, "flow must be set")
	v := m.flow.values
	switch m.flow.kind {
	case flowComment, flowEditComment:
		return "", str(v["body"]), contentcheck.KindComment
	case flowEdit:
		return str(v["summary"]), str(v["description"]), contentcheck.KindIssue
	}
	assert.That(m.flow.kind == flowBlank, "the last plain flow must be a blank issue")
	return str(v["summary"]), str(v["description"]), contentcheck.KindIssue
}

// cmdPreview renders the flow and runs the content checks without a write.
func (m *Model) cmdPreview() tea.Cmd {
	assert.That(m != nil && m.flow.kind != flowNone, "preview needs a flow")
	m.busy++
	ctx, be := m.ctx, m.be
	if m.flow.tmpl != "" {
		req, err := m.templateRequest(true)
		return func() tea.Msg {
			if err != nil {
				return previewMsg{err: err}
			}
			res, err := be.CheckTemplate(ctx, req)
			return previewMsg{markdown: previewHead(res.Rendered.Summary) + res.Rendered.Markdown, report: res.Report, err: err}
		}
	}
	summary, body, kind := m.flowText()
	target := "jira:draft/" + kind
	if m.flow.key != "" {
		target = "jira:" + kind + "/" + m.flow.key
	}
	assert.That(target != "", "check target must be set")
	return func() tea.Msg {
		rep, err := be.Check(ctx, service.CheckInput{Kind: kind, Target: target, Summary: summary, Markdown: body})
		return previewMsg{markdown: previewHead(summary) + body, report: rep, err: err}
	}
}

func previewHead(summary string) string {
	assert.That(len(summary) < 1<<16, "summary must stay bounded")
	if strings.TrimSpace(summary) == "" {
		return ""
	}
	assert.That(summary != "", "summary must not be empty")
	return "# " + summary + "\n\n"
}

// onPreview shows the preview, or returns to the form with field errors.
func (m Model) onPreview(msg previewMsg) (tea.Model, tea.Cmd) {
	assert.That(m.flow.kind != flowNone, "preview needs a flow")
	m.busy = max(0, m.busy-1)
	var te *service.TemplateError
	if errors.As(msg.err, &te) {
		if m.flow.kind == flowExtras {
			m.flow.kind = flowTemplate
		}
		cmd := m.showFormKeep()
		return m, tea.Batch(cmd, m.form.SetErrors(te.Errors))
	}
	var be *contentcheck.BlockedError
	m.flow.blocked = errors.As(msg.err, &be)
	if m.flow.blocked {
		msg.report = be.Report
	} else if msg.err != nil {
		m.setErr("preview", msg.err)
		m.flow = flowState{}
		return m, nil
	}
	m.flow.preview, m.flow.report = msg.markdown, msg.report
	m.overlay = overlayPreview
	assert.That(m.overlay == overlayPreview, "preview must open")
	return m, nil
}

// showFormKeep shows the saved form of the flow again with its values.
func (m *Model) showFormKeep() tea.Cmd {
	assert.That(m != nil, "model must not be nil")
	m.form, m.overlay = m.flow.saved, overlayForm
	assert.That(m.form.ID() != "", "the kept form must have an ID")
	return m.form.Init()
}

func (m Model) previewView() string {
	assert.That(m.overlay == overlayPreview, "preview view needs a preview")
	width := min(max(50, m.w-10), 110)
	body := m.md.Render(m.flow.preview, width-6, m.st.Theme)
	lines := strings.Split(body, "\n")
	room := max(4, m.bodyHeight()-12-len(m.flow.report.Style)-len(m.flow.report.Secrets))
	if len(lines) > min(room, maxPreviewLines) {
		lines = append(lines[:min(room, maxPreviewLines)], m.st.Muted.Render("…"))
	}
	out := m.st.Title.Render("Preview") + "\n\n" + strings.Join(lines, "\n") + "\n\n" + m.findingLines()
	hint := "enter write to Jira · e back to the form · esc cancel"
	box := m.st.Dialog
	if m.flow.blocked {
		hint, box = "e back to the form · esc cancel", m.st.DangerBox
	}
	assert.That(out != "", "preview must not be empty")
	return box.Width(width).Render(out + "\n" + m.st.Muted.Render(hint))
}

// findingLines lists the content check findings of the preview.
func (m Model) findingLines() string {
	rep := m.flow.report
	assert.That(len(rep.Style) < 1<<16 && len(rep.Secrets) < 1<<16, "findings must stay bounded")
	if rep.Decision == contentcheck.DecisionUnchecked {
		return m.st.Muted.Render("no content check integration is enabled") + "\n"
	}
	if len(rep.Style)+len(rep.Secrets)+len(rep.Errors)+len(rep.Warnings) == 0 {
		who := "content checks"
		if len(rep.Tools) > 0 {
			who = strings.Join(rep.Tools, " and ")
		}
		return m.st.OK.Render("✓ "+who+" found nothing") + "\n"
	}
	var b strings.Builder
	for i, f := range append(append([]contentcheck.Finding{}, rep.Secrets...), rep.Style...) {
		if i >= maxFindingLines {
			fmt.Fprintf(&b, "… %d more\n", len(rep.Secrets)+len(rep.Style)-i)
			break
		}
		st := m.st.Warn
		if f.Tool == contentcheck.ToolWhac || m.flow.blocked {
			st = m.st.Danger
		}
		b.WriteString(st.Render(fmt.Sprintf("%s %s line %d: %s", san(f.Tool), san(f.RuleID), f.Line, short(san(f.Message), 80))) + "\n")
	}
	for _, e := range rep.Errors {
		b.WriteString(m.st.Danger.Render("error: "+san(e)) + "\n")
	}
	for _, w := range rep.Warnings {
		b.WriteString(m.st.Muted.Render("note: "+san(w)) + "\n")
	}
	return b.String()
}

func (m Model) previewKey(k tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	assert.That(m.overlay == overlayPreview, "preview key needs a preview")
	switch k.String() {
	case "esc", "q":
		m.overlay, m.flow = overlayNone, flowState{}
		return m, m.setStatus("Canceled", false)
	case "e":
		if m.flow.kind == flowExtras {
			m.flow.kind = flowTemplate
		}
		return m, m.showFormKeep()
	case "enter", "ctrl+s":
		if m.flow.blocked {
			return m, m.setStatus("The content checks block this write. Press e to fix the text.", true)
		}
		m.overlay = overlayNone
		return m, m.cmdCommit()
	}
	assert.That(m.flow.kind != flowNone, "flow must stay set")
	return m, nil
}

// cmdCommit runs the write of the flow. The service checks the content again.
func (m *Model) cmdCommit() tea.Cmd {
	assert.That(m != nil && m.flow.kind != flowNone, "commit needs a flow")
	m.busy++
	ctx, be, fl := m.ctx, m.be, m.flow
	m.flow = flowState{}
	if fl.tmpl != "" {
		req, err := (Model{flow: fl}).templateRequest(false)
		return func() tea.Msg {
			if err != nil {
				return doneMsg{err: err}
			}
			res, err := be.ApplyTemplate(ctx, req)
			return doneMsg{text: doneText(fl, res.Issue.Key), err: err, reload: true, report: res.Report}
		}
	}
	return commitPlain(ctx, be, fl)
}

func doneText(fl flowState, created string) string {
	assert.That(fl.kind != flowNone, "flow must be set")
	if fl.kind == flowCommentTemplate {
		return "Posted comment on " + fl.key
	}
	assert.That(fl.tmpl != "" || created != "", "an issue flow needs a template or a key")
	return "Created " + created + " from template " + fl.tmpl
}

// updateFromForm compares the edit form values with the issue and keeps changes only.
func updateFromForm(fl flowState) (jiraclient.UpdateIssueInput, string) {
	assert.That(fl.kind == flowEdit, "update needs an edit flow")
	v, old := fl.values, editValues(fl.original)
	var in jiraclient.UpdateIssueInput
	if s := str(v["summary"]); s != strings.TrimSpace(old["summary"]) {
		in.Summary = &s
	}
	if s := str(v["description"]); s != strings.TrimSpace(old["description"]) {
		in.DescriptionMarkdown = &s
	}
	in.Priority = changed(v, old, "priority")
	in.AssigneeAccountID = changed(v, old, "assignee")
	in.ParentKey = changed(v, old, "parent")
	in.DueDate = changed(v, old, "due")
	if s := str(v["labels"]); s != strings.TrimSpace(old["labels"]) {
		in.Labels = splitLabels(s)
		if in.Labels == nil {
			in.Labels = []string{}
		}
	}
	p, ok := v["points"].(float64)
	switch {
	case ok && p != fl.original.Issue.Fields.StoryPoints:
		in.StoryPoints = &p
	case !ok && fl.original.Issue.Fields.StoryPoints > 0:
		in.ClearStoryPoints = true
	}
	assert.That(len(in.Labels) <= 256, "labels must stay bounded")
	return in, str(v["sprint"])
}

// changed returns the new text of a field, or nil when it did not change.
func changed(v map[string]any, old map[string]string, name string) *string {
	assert.That(v != nil && old != nil, "value maps must not be nil")
	s := str(v[name])
	if s == strings.TrimSpace(old[name]) {
		return nil
	}
	assert.That(name != "", "field name must not be empty")
	return &s
}

// commitPlain runs the write of a flow with no template.
func commitPlain(ctx context.Context, be Backend, fl flowState) tea.Cmd {
	assert.That(ctx != nil && be != nil, "context and backend must be set")
	assert.That(fl.kind != flowNone, "flow must be set")
	return func() tea.Msg {
		v := fl.values
		switch fl.kind {
		case flowComment:
			res, err := be.AddComment(ctx, fl.key, str(v["body"]), false)
			return doneMsg{text: "Posted comment on " + fl.key, err: err, reload: true, report: res.Report}
		case flowEditComment:
			res, err := be.UpdateComment(ctx, fl.key, fl.commentID, str(v["body"]), false)
			return doneMsg{text: "Updated comment on " + fl.key, err: err, reload: true, report: res.Report}
		case flowEdit:
			in, sprint := updateFromForm(fl)
			if in.Empty() && sprint == "" {
				return doneMsg{text: "No changes to " + fl.key}
			}
			res, err := be.EditIssue(ctx, fl.key, in, sprint)
			return doneMsg{text: "Updated " + fl.key, err: err, reload: true, report: res.Report}
		}
		in := jiraclient.CreateIssueInput{IssueType: fl.issueType, Summary: str(v["summary"]), DescriptionMarkdown: str(v["description"]), Priority: str(v["priority"])}
		res, err := be.CreateIssue(ctx, in, fl.extras, false)
		return doneMsg{text: "Created " + res.Issue.Key, err: err, reload: true, report: res.Report}
	}
}

// cmdWorklog records time spent with an optional note.
func (m *Model) cmdWorklog(v map[string]any) tea.Cmd {
	assert.That(m != nil && m.flow.key != "", "worklog needs an issue")
	m.busy++
	ctx, be, key := m.ctx, m.be, m.flow.key
	m.flow = flowState{}
	assert.That(v != nil, "values must not be nil")
	return func() tea.Msg {
		res, err := be.AddWorklog(ctx, key, str(v["spent"]), str(v["comment"]))
		return doneMsg{text: "Logged " + str(v["spent"]) + " on " + key, err: err, reload: true, report: res.Report}
	}
}
