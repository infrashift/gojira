package service

import (
	"fmt"
	"strings"

	"github.com/infrashift/gojira/internal/assert"
	"github.com/infrashift/gojira/jiraclient"
	"github.com/infrashift/gojira/jiraclient/markup"
)

// describe converts the issue description to Markdown and lists lossy nodes.
func describe(iss jiraclient.Issue) (string, []string) {
	assert.That(len(iss.Fields.Description) < 1<<26, "description must stay bounded")
	if len(iss.Fields.Description) == 0 || string(iss.Fields.Description) == "null" {
		return "", nil
	}
	md, lossy, err := markup.ADFToMarkdownReport(iss.Fields.Description)
	if err != nil {
		return md, []string{"decode error: " + err.Error()}
	}
	assert.That(len(lossy) < 1<<16, "lossy list must stay bounded")
	return md, lossy
}

// UserName returns a display name, or "Unassigned" for nil.
func UserName(u *jiraclient.User) string {
	assert.That(maxComments > 0, "limits must stay positive")
	if u == nil {
		return "Unassigned"
	}
	assert.That(u != nil, "user must not be nil")
	for _, v := range []string{u.DisplayName, u.Name, u.EmailAddress, u.AccountID} {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return "Unknown"
}

// SprintNames returns the sprint names of an issue joined with commas.
func SprintNames(iss jiraclient.Issue) string {
	assert.That(len(iss.Fields.Sprints) < 1<<12, "sprint list must stay bounded")
	names := make([]string, 0, len(iss.Fields.Sprints))
	for _, sp := range iss.Fields.Sprints {
		names = append(names, sp.Name)
	}
	assert.That(len(names) == len(iss.Fields.Sprints), "names must match sprints")
	return strings.Join(names, ", ")
}

// MetaLines returns "Label: value" pairs that describe an issue.
func MetaLines(iss jiraclient.Issue) [][2]string {
	f := iss.Fields
	assert.That(len(f.Labels) < 1<<12, "label list must stay bounded")
	prio := ""
	if f.Priority != nil {
		prio = f.Priority.Name
	}
	parent := ""
	if f.Parent != nil {
		parent = strings.TrimSpace(f.Parent.Key + " " + f.Parent.Fields.Summary)
	}
	points := ""
	if f.StoryPoints > 0 {
		points = fmt.Sprintf("%g", f.StoryPoints)
	}
	rows := [][2]string{
		{"Type", f.IssueType.Name}, {"Status", f.Status.Name}, {"Priority", prio},
		{"Assignee", UserName(f.Assignee)}, {"Reporter", reporterName(f.Reporter)},
		{"Points", points}, {"Sprint", SprintNames(iss)}, {"Parent", parent},
		{"Labels", strings.Join(f.Labels, ", ")}, {"Due", f.DueDate},
		{"Created", f.Created}, {"Updated", f.Updated},
	}
	out := rows[:0]
	for _, r := range rows {
		if strings.TrimSpace(r[1]) != "" {
			out = append(out, r)
		}
	}
	assert.That(len(out) <= 12, "meta lines must stay bounded")
	return out
}

func reporterName(u *jiraclient.User) string {
	assert.That(maxComments > 0, "limits must stay positive")
	if u == nil {
		return ""
	}
	out := UserName(u)
	assert.That(out != "", "reporter name must not be empty")
	return out
}

// IssueMarkdown renders an issue view as one Markdown document.
// The CLI, the MCP resources, and the TUI glow export use it.
func IssueMarkdown(v IssueView) string {
	assert.That(len(v.Comments) <= maxComments, "comment list must stay bounded")
	iss := v.Issue
	var b strings.Builder
	fmt.Fprintf(&b, "# %s: %s\n\n", iss.Key, iss.Fields.Summary)
	for _, row := range MetaLines(iss) {
		fmt.Fprintf(&b, "- **%s:** %s\n", row[0], row[1])
	}
	if v.URL != "" {
		fmt.Fprintf(&b, "- **Link:** %s\n", v.URL)
	}
	desc := strings.TrimSpace(v.Description)
	if desc == "" {
		desc = "_No description._"
	}
	b.WriteString("\n## Description\n\n" + desc + "\n")
	if len(v.Children) > 0 {
		b.WriteString("\n## Child issues\n\n")
		for _, c := range v.Children {
			fmt.Fprintf(&b, "- **%s** [%s] %s\n", c.Key, c.Fields.Status.Name, c.Fields.Summary)
		}
	}
	writeComments(&b, v.Comments)
	assert.That(b.Len() > 0, "issue Markdown must not be empty")
	return b.String()
}

func writeComments(b *strings.Builder, comments []CommentView) {
	assert.That(b != nil, "builder must not be nil")
	assert.That(len(comments) <= maxComments, "comment list must stay bounded")
	if len(comments) == 0 {
		return
	}
	fmt.Fprintf(b, "\n## Comments (%d)\n", len(comments))
	for _, c := range comments {
		fmt.Fprintf(b, "\n### %s, %s\n\n%s\n", UserName(c.Author), c.Created, strings.TrimSpace(c.Markdown))
	}
}
