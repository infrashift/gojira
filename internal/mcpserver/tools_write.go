package mcpserver

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/infrashift/gojira/internal/assert"
	"github.com/infrashift/gojira/internal/contentcheck"
	"github.com/infrashift/gojira/internal/service"
	"github.com/infrashift/gojira/jiraclient"
)

type createIssueToolInput struct {
	ProjectKey          string   `json:"project_key,omitempty" jsonschema:"Jira project key (default: the configured project)"`
	IssueType           string   `json:"issue_type,omitempty" jsonschema:"Issue type such as Epic, Story, Task, or Bug (default Task)"`
	Summary             string   `json:"summary" jsonschema:"Ticket summary"`
	DescriptionMarkdown string   `json:"description_markdown,omitempty" jsonschema:"Ticket description in Markdown"`
	Priority            string   `json:"priority,omitempty" jsonschema:"Priority name"`
	ParentKey           string   `json:"parent_key,omitempty" jsonschema:"Optional parent or epic key"`
	Labels              []string `json:"labels,omitempty" jsonschema:"Optional labels"`
	StoryPoints         *float64 `json:"story_points,omitempty" jsonschema:"Optional story point estimate"`
	DueDate             string   `json:"due_date,omitempty" jsonschema:"Optional due date as YYYY-MM-DD"`
	Assignee            string   `json:"assignee,omitempty" jsonschema:"Assignee: me, none, an account ID, or an email address"`
	Sprint              string   `json:"sprint,omitempty" jsonschema:"Sprint: active, backlog, or a sprint ID"`
	DryRun              bool     `json:"dry_run,omitempty" jsonschema:"Check the content, but do not write to Jira"`
}

type updateIssueToolInput struct {
	Key                 string   `json:"key" jsonschema:"Jira issue key"`
	Summary             string   `json:"summary,omitempty" jsonschema:"New summary"`
	DescriptionMarkdown string   `json:"description_markdown,omitempty" jsonschema:"New Markdown description"`
	Priority            string   `json:"priority,omitempty" jsonschema:"New priority name"`
	Assignee            string   `json:"assignee,omitempty" jsonschema:"New assignee: me, none, an account ID, or an email address"`
	Parent              string   `json:"parent,omitempty" jsonschema:"New parent or epic key"`
	StoryPoints         *float64 `json:"story_points,omitempty" jsonschema:"New story point estimate"`
	DueDate             string   `json:"due_date,omitempty" jsonschema:"New due date as YYYY-MM-DD"`
	Labels              []string `json:"labels,omitempty" jsonschema:"Replace all labels with this list"`
	AddLabels           []string `json:"add_labels,omitempty" jsonschema:"Labels to add"`
	RemoveLabels        []string `json:"remove_labels,omitempty" jsonschema:"Labels to remove"`
	Clear               []string `json:"clear,omitempty" jsonschema:"Fields to clear: assignee, parent, story_points, due_date, description, priority, or labels"`
	Sprint              string   `json:"sprint,omitempty" jsonschema:"Move to a sprint: active, backlog, or a sprint ID"`
}

type transitionToolInput struct {
	Key        string `json:"key" jsonschema:"Jira issue key"`
	Transition string `json:"transition" jsonschema:"Transition ID or target status name"`
	Resolution string `json:"resolution,omitempty" jsonschema:"Optional resolution name, such as Done"`
	Comment    string `json:"comment,omitempty" jsonschema:"Optional Markdown comment for the transition"`
}

type commentToolInput struct {
	Key          string `json:"key" jsonschema:"Jira issue key"`
	MarkdownBody string `json:"markdown_body" jsonschema:"Comment body in Markdown"`
	DryRun       bool   `json:"dry_run,omitempty" jsonschema:"Check the content, but do not write to Jira"`
}

type updateCommentToolInput struct {
	Key          string `json:"key" jsonschema:"Jira issue key"`
	CommentID    string `json:"comment_id" jsonschema:"Comment ID from jira_list_comments"`
	MarkdownBody string `json:"markdown_body" jsonschema:"New comment body in Markdown"`
}

type worklogToolInput struct {
	Key       string `json:"key" jsonschema:"Jira issue key"`
	TimeSpent string `json:"time_spent" jsonschema:"Duration string such as 1h 30m"`
	Comment   string `json:"comment,omitempty" jsonschema:"Optional Markdown comment"`
}

type assignToolInput struct {
	Key       string `json:"key" jsonschema:"Jira issue key"`
	AccountID string `json:"account_id,omitempty" jsonschema:"Assignee account ID, me, or an email address"`
	Unassign  bool   `json:"unassign,omitempty" jsonschema:"Set true to remove the assignee; account_id must then be empty"`
}

type moveSprintToolInput struct {
	SprintID  int      `json:"sprint_id" jsonschema:"Target sprint ID"`
	IssueKeys []string `json:"issue_keys" jsonschema:"Issue keys to move into the sprint"`
}

type moveBacklogToolInput struct {
	IssueKeys []string `json:"issue_keys" jsonschema:"Issue keys to move to the backlog"`
}

type linkToolInput struct {
	LinkType   string `json:"link_type" jsonschema:"Link type name such as Blocks or Relates"`
	InwardKey  string `json:"inward_key" jsonschema:"Inward issue key"`
	OutwardKey string `json:"outward_key" jsonschema:"Outward issue key"`
}

func registerWriteTools(srv *mcp.Server, h *handlers) {
	assert.That(srv != nil && h != nil, "server and handlers must not be nil")
	assert.That(h.svc != nil, "service must not be nil")
	registerIssueWriteTools(srv, h)
	registerWorkflowWriteTools(srv, h)
}

func registerIssueWriteTools(srv *mcp.Server, h *handlers) {
	assert.That(srv != nil && h != nil, "server and handlers must not be nil")
	mcp.AddTool(srv, newTool("jira_create_issue",
		"Create a Jira issue from a Markdown description and fields. Content checks run first. "+
			"When the config requires a template for the issue type, use jira_create_from_template.", writeAnn(false, false)), h.createIssue)
	mcp.AddTool(srv, newTool("jira_create_from_template",
		"Render a CUE template (epic, story, task, or comment), check it, and create the issue, or the comment on issue_key. "+
			"Field errors and blocked checks return an error result with details.", writeAnn(false, false)), h.createFromTemplate)
	mcp.AddTool(srv, newTool("jira_update_issue",
		"Update fields on a Jira issue. Fields that you leave out stay as they are; list fields to empty in clear.", writeAnn(true, true)), h.updateIssue)
	mcp.AddTool(srv, newTool("jira_add_comment",
		"Post a checked Markdown comment on a Jira issue. When the config requires a comment template, use jira_create_from_template.",
		writeAnn(false, false)), h.addComment)
	mcp.AddTool(srv, newTool("jira_update_comment", "Replace the Markdown body of a comment after content checks.", writeAnn(true, true)), h.updateComment)
	assert.That(srv != nil, "server remains valid after issue write tools")
}

func registerWorkflowWriteTools(srv *mcp.Server, h *handlers) {
	assert.That(srv != nil && h != nil, "server and handlers must not be nil")
	mcp.AddTool(srv, newTool("jira_transition_issue",
		"Move a Jira issue to another workflow status, with an optional resolution and a checked comment.", writeAnn(true, false)), h.transitionIssue)
	mcp.AddTool(srv, newTool("jira_log_work", "Record time spent on a Jira issue.", writeAnn(false, false)), h.logWork)
	mcp.AddTool(srv, newTool("jira_assign_issue",
		"Assign a Jira issue to account_id, or set unassign to true to remove the assignee.", writeAnn(true, true)), h.assignIssue)
	mcp.AddTool(srv, newTool("jira_move_issues_to_sprint", "Move issues into an agile sprint.", writeAnn(true, true)), h.moveToSprint)
	mcp.AddTool(srv, newTool("jira_move_issues_to_backlog", "Move issues out of their sprint to the backlog.", writeAnn(true, true)), h.moveToBacklog)
	mcp.AddTool(srv, newTool("jira_link_issues", "Create a typed link between two Jira issues.", writeAnn(false, false)), h.linkIssues)
	assert.That(srv != nil, "server remains valid after workflow write tools")
}

// prepare discovers custom field IDs when need is true.
func (h *handlers) prepare(ctx context.Context, need bool) error {
	assert.That(h != nil && h.svc != nil, "handlers and service must not be nil")
	assert.That(ctx != nil, "context must not be nil")
	if !need {
		return nil
	}
	return h.svc.Prepare(ctx)
}

// planOnly tells the agent to use a template when the config needs one.
func planOnly(err error) error {
	assert.That(err != nil, "error must not be nil")
	out := fmt.Errorf("%w; call jira_get_template_schema, then jira_create_from_template", err)
	assert.That(out != nil, "wrapped error must not be nil")
	return out
}

func (h *handlers) createIssue(ctx context.Context, _ *mcp.CallToolRequest, in createIssueToolInput) (*mcp.CallToolResult, any, error) {
	assert.That(h != nil && h.svc != nil, "handlers and service must not be nil")
	assert.That(ctx != nil, "context must not be nil")
	issueType := strings.TrimSpace(in.IssueType)
	if issueType == "" {
		issueType = "Task"
	}
	if err := h.svc.RequirePlain(issueType); err != nil {
		return nil, nil, planOnly(err)
	}
	if err := h.prepare(ctx, in.StoryPoints != nil && !in.DryRun); err != nil {
		return nil, nil, err
	}
	create := jiraclient.CreateIssueInput{
		ProjectKey: in.ProjectKey, IssueType: issueType, Summary: in.Summary, DescriptionMarkdown: in.DescriptionMarkdown,
		Priority: in.Priority, DueDate: in.DueDate,
	}
	ex := service.Extras{Assignee: in.Assignee, Sprint: in.Sprint, Points: in.StoryPoints, Labels: in.Labels, Parent: in.ParentKey}
	res, err := h.svc.CreateIssue(ctx, create, ex, in.DryRun)
	return writeOutcome(err, writeOutput(res, in.Summary))
}

// writeOutput returns the structured content of a checked write.
func writeOutput(res service.WriteResult, summary string) map[string]any {
	assert.That(len(summary) < 1<<16, "summary must stay bounded")
	out := map[string]any{"url": res.URL, "checks": checkSummary(res.Report), "dry_run": res.DryRun}
	if res.Issue.Key != "" {
		out["key"], out["summary"] = res.Issue.Key, summary
	}
	if res.Comment != nil {
		out["comment_id"] = res.Comment.ID
	}
	assert.That(out["dry_run"] == res.DryRun, "output must keep the dry-run flag")
	return out
}

func (h *handlers) updateIssue(ctx context.Context, _ *mcp.CallToolRequest, in updateIssueToolInput) (*mcp.CallToolResult, any, error) {
	assert.That(h != nil && h.svc != nil, "handlers and service must not be nil")
	assert.That(ctx != nil, "context must not be nil")
	upd, err := h.updateInput(ctx, in)
	if err != nil {
		return nil, nil, err
	}
	if upd.Empty() && strings.TrimSpace(in.Sprint) == "" {
		return nil, nil, fmt.Errorf("%w: give at least one field to update", errBadInput)
	}
	if err := h.prepare(ctx, upd.StoryPoints != nil || upd.ClearStoryPoints); err != nil {
		return nil, nil, err
	}
	res, err := h.svc.EditIssue(ctx, in.Key, upd, in.Sprint)
	out := writeOutput(res, "")
	out["key"] = in.Key
	return writeOutcome(err, out)
}

// updateInput maps the tool input to an update. Empty fields send nothing.
func (h *handlers) updateInput(ctx context.Context, in updateIssueToolInput) (jiraclient.UpdateIssueInput, error) {
	assert.That(h != nil && h.svc != nil, "handlers and service must not be nil")
	assert.That(ctx != nil, "context must not be nil")
	upd := jiraclient.UpdateIssueInput{
		Summary: jiraclient.NonEmpty(in.Summary), Priority: jiraclient.NonEmpty(in.Priority), ParentKey: jiraclient.NonEmpty(in.Parent),
		DueDate: jiraclient.NonEmpty(in.DueDate), StoryPoints: in.StoryPoints, Labels: in.Labels,
		AddLabels: in.AddLabels, RemoveLabels: in.RemoveLabels,
	}
	if strings.TrimSpace(in.DescriptionMarkdown) != "" {
		upd.DescriptionMarkdown = jiraclient.Ptr(in.DescriptionMarkdown)
	}
	if strings.TrimSpace(in.Assignee) != "" {
		id, err := h.svc.ResolveUser(ctx, in.Assignee)
		if err != nil {
			return upd, err
		}
		upd.AssigneeAccountID = jiraclient.Ptr(id)
	}
	return upd, applyClears(&upd, in.Clear)
}

// applyClears empties each named field. The input cannot change and clear the same field.
func applyClears(upd *jiraclient.UpdateIssueInput, names []string) error {
	assert.That(upd != nil, "update must not be nil")
	assert.That(len(names) < 64, "clear list must stay short")
	for _, raw := range names {
		name := strings.ToLower(strings.TrimSpace(raw))
		var set bool
		switch name {
		case "assignee":
			set, upd.AssigneeAccountID = upd.AssigneeAccountID != nil, jiraclient.Ptr("")
		case "parent":
			set, upd.ParentKey = upd.ParentKey != nil, jiraclient.Ptr("")
		case "story_points", "points":
			set, upd.ClearStoryPoints = upd.StoryPoints != nil, true
		case "due_date", "due":
			set, upd.DueDate = upd.DueDate != nil, jiraclient.Ptr("")
		case "description":
			set, upd.DescriptionMarkdown = upd.DescriptionMarkdown != nil, jiraclient.Ptr("")
		case "priority":
			set, upd.Priority = upd.Priority != nil, jiraclient.Ptr("")
		case "labels":
			set, upd.Labels = len(upd.Labels) > 0, []string{}
		default:
			return fmt.Errorf("%w: clear %q is not a field that can be cleared", errBadInput, raw)
		}
		if set {
			return fmt.Errorf("%w: %s is both set and cleared", errBadInput, name)
		}
	}
	return nil
}

func (h *handlers) addComment(ctx context.Context, _ *mcp.CallToolRequest, in commentToolInput) (*mcp.CallToolResult, any, error) {
	assert.That(h != nil && h.svc != nil, "handlers and service must not be nil")
	assert.That(ctx != nil, "context must not be nil")
	if err := h.svc.RequirePlain(contentcheck.KindComment); err != nil {
		return nil, nil, planOnly(err)
	}
	res, err := h.svc.AddComment(ctx, in.Key, in.MarkdownBody, in.DryRun)
	out := writeOutput(res, "")
	out["key"] = in.Key
	return writeOutcome(err, out)
}

func (h *handlers) updateComment(ctx context.Context, _ *mcp.CallToolRequest, in updateCommentToolInput) (*mcp.CallToolResult, any, error) {
	assert.That(h != nil && h.svc != nil, "handlers and service must not be nil")
	assert.That(ctx != nil, "context must not be nil")
	res, err := h.svc.UpdateComment(ctx, in.Key, in.CommentID, in.MarkdownBody, false)
	out := writeOutput(res, "")
	out["key"] = in.Key
	return writeOutcome(err, out)
}

func (h *handlers) transitionIssue(ctx context.Context, _ *mcp.CallToolRequest, in transitionToolInput) (*mcp.CallToolResult, any, error) {
	assert.That(h != nil && h.svc != nil, "handlers and service must not be nil")
	assert.That(ctx != nil, "context must not be nil")
	opts := jiraclient.TransitionOptions{Resolution: strings.TrimSpace(in.Resolution), CommentMarkdown: in.Comment}
	res, err := h.svc.Transition(ctx, in.Key, in.Transition, opts)
	out := writeOutput(res, "")
	out["key"], out["transition"] = in.Key, in.Transition
	return writeOutcome(err, out)
}

func (h *handlers) logWork(ctx context.Context, _ *mcp.CallToolRequest, in worklogToolInput) (*mcp.CallToolResult, any, error) {
	assert.That(h != nil && h.svc != nil, "handlers and service must not be nil")
	assert.That(ctx != nil, "context must not be nil")
	res, err := h.svc.AddWorklog(ctx, in.Key, in.TimeSpent, in.Comment)
	out := writeOutput(res, "")
	out["key"], out["time_spent"] = in.Key, in.TimeSpent
	return writeOutcome(err, out)
}

func (h *handlers) assignIssue(ctx context.Context, _ *mcp.CallToolRequest, in assignToolInput) (*mcp.CallToolResult, any, error) {
	assert.That(h != nil && h.svc != nil, "handlers and service must not be nil")
	assert.That(ctx != nil, "context must not be nil")
	who := strings.TrimSpace(in.AccountID)
	switch {
	case who == "" && !in.Unassign:
		return nil, nil, fmt.Errorf("%w: give account_id, or set unassign to true", errBadInput)
	case who != "" && in.Unassign:
		return nil, nil, fmt.Errorf("%w: give account_id or unassign, not both", errBadInput)
	case in.Unassign:
		who = jiraclient.AssigneeNone
	}
	if err := h.svc.Assign(ctx, in.Key, who); err != nil {
		return nil, nil, err
	}
	return nil, map[string]any{"key": in.Key, "assignee": who}, nil
}

func (h *handlers) moveToSprint(ctx context.Context, _ *mcp.CallToolRequest, in moveSprintToolInput) (*mcp.CallToolResult, any, error) {
	assert.That(h != nil && h.svc != nil, "handlers and service must not be nil")
	assert.That(ctx != nil, "context must not be nil")
	if in.SprintID <= 0 || len(in.IssueKeys) == 0 {
		return nil, nil, fmt.Errorf("%w: give a positive sprint_id and at least one issue key", errBadInput)
	}
	if err := h.svc.MoveToSprint(ctx, in.IssueKeys, strconv.Itoa(in.SprintID)); err != nil {
		return nil, nil, err
	}
	return nil, map[string]any{"sprint_id": in.SprintID, "count": len(in.IssueKeys)}, nil
}

func (h *handlers) moveToBacklog(ctx context.Context, _ *mcp.CallToolRequest, in moveBacklogToolInput) (*mcp.CallToolResult, any, error) {
	assert.That(h != nil && h.svc != nil, "handlers and service must not be nil")
	assert.That(ctx != nil, "context must not be nil")
	if len(in.IssueKeys) == 0 {
		return nil, nil, fmt.Errorf("%w: give at least one issue key", errBadInput)
	}
	if err := h.svc.MoveToSprint(ctx, in.IssueKeys, jiraclient.SprintBacklog); err != nil {
		return nil, nil, err
	}
	return nil, map[string]any{"backlog": true, "count": len(in.IssueKeys)}, nil
}

func (h *handlers) linkIssues(ctx context.Context, _ *mcp.CallToolRequest, in linkToolInput) (*mcp.CallToolResult, any, error) {
	assert.That(h != nil && h.client != nil, "handlers and client must not be nil")
	assert.That(ctx != nil, "context must not be nil")
	if err := h.client.LinkIssues(ctx, in.LinkType, in.InwardKey, in.OutwardKey); err != nil {
		return nil, nil, err
	}
	return nil, map[string]string{"inward": in.InwardKey, "outward": in.OutwardKey}, nil
}
