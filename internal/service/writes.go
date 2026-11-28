package service

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/infrashift/gojira/internal/assert"
	"github.com/infrashift/gojira/internal/contentcheck"
	"github.com/infrashift/gojira/jiraclient"
)

// Extras holds Jira fields that a write sets after it creates an issue.
type Extras struct {
	// Assignee is "me", "none", an account ID, or an email address.
	Assignee string `json:"assignee,omitempty"`
	// Sprint is "active", "backlog", or a numeric sprint ID.
	Sprint string   `json:"sprint,omitempty"`
	Points *float64 `json:"points,omitempty"`
	Labels []string `json:"labels,omitempty"`
	Parent string   `json:"parent,omitempty"`
}

// WriteResult is the outcome of a checked write.
type WriteResult struct {
	Issue   jiraclient.Issue    `json:"issue"`
	Comment *jiraclient.Comment `json:"comment,omitempty"`
	URL     string              `json:"url,omitempty"`
	Report  contentcheck.Report `json:"checks"`
	DryRun  bool                `json:"dry_run,omitempty"`
	// Markdown is the checked body: the description or the comment.
	Markdown string `json:"markdown,omitempty"`
}

// CreateIssue checks the content, creates the issue, and applies extras.
func (s *Service) CreateIssue(ctx context.Context, in jiraclient.CreateIssueInput, ex Extras, dryRun bool) (WriteResult, error) {
	assert.That(s != nil && ctx != nil, "service and context must not be nil")
	if strings.TrimSpace(in.ProjectKey) == "" {
		in.ProjectKey = s.Project()
	}
	if in.ProjectKey == "" {
		return WriteResult{}, errNoProject
	}
	applyCreateExtras(&in, ex)
	rep, err := s.Check(ctx, CheckInput{Kind: contentcheck.KindIssue, Target: "jira:draft/issue", Summary: in.Summary, Markdown: in.DescriptionMarkdown})
	res := WriteResult{Report: rep, DryRun: dryRun, Markdown: in.DescriptionMarkdown}
	if err != nil || dryRun {
		return res, err
	}
	iss, err := s.client.CreateIssue(ctx, in)
	if err != nil {
		return res, err
	}
	res.Issue, res.URL = iss, s.URL(iss.Key)
	err = s.applyPostCreate(ctx, iss.Key, ex)
	assert.That(res.Issue.Key != "" || err != nil, "a created issue must have a key")
	return res, err
}

func applyCreateExtras(in *jiraclient.CreateIssueInput, ex Extras) {
	assert.That(in != nil, "input pointer must not be nil")
	if ex.Points != nil {
		in.StoryPoints = *ex.Points
	}
	if strings.TrimSpace(ex.Parent) != "" {
		in.ParentKey = strings.TrimSpace(ex.Parent)
	}
	in.Labels = append(in.Labels, ex.Labels...)
	assert.That(in.Summary != "" || in.ProjectKey != "", "create input must stay usable")
}

// applyPostCreate assigns the issue and moves it to a sprint.
func (s *Service) applyPostCreate(ctx context.Context, key string, ex Extras) error {
	assert.That(s != nil && ctx != nil, "service and context must not be nil")
	assert.That(key != "", "key must not be empty")
	if strings.TrimSpace(ex.Assignee) != "" {
		if err := s.Assign(ctx, key, ex.Assignee); err != nil {
			return fmt.Errorf("created %s, but assign failed: %w", key, err)
		}
	}
	if strings.TrimSpace(ex.Sprint) != "" {
		if err := s.MoveToSprint(ctx, []string{key}, ex.Sprint); err != nil {
			return fmt.Errorf("created %s, but the sprint move failed: %w", key, err)
		}
	}
	return nil
}

// EditIssue checks changed text, updates fields, and moves the issue to sprint when sprint is not empty.
func (s *Service) EditIssue(ctx context.Context, key string, in jiraclient.UpdateIssueInput, sprint string) (WriteResult, error) {
	assert.That(s != nil && ctx != nil, "service and context must not be nil")
	clean := strings.TrimSpace(key)
	if clean == "" {
		return WriteResult{}, fmt.Errorf("%w: issue key is empty", errBadInput)
	}
	var res WriteResult
	if in.Summary != nil || in.DescriptionMarkdown != nil {
		summary, desc := deref(in.Summary), deref(in.DescriptionMarkdown)
		rep, err := s.Check(ctx, CheckInput{Kind: contentcheck.KindIssue, Target: "jira:issue/" + clean, Summary: summary, Markdown: desc})
		res.Report, res.Markdown = rep, desc
		if err != nil {
			return res, err
		}
	}
	if !in.Empty() {
		if err := s.client.UpdateIssue(ctx, clean, in); err != nil {
			return res, err
		}
	}
	if strings.TrimSpace(sprint) != "" {
		if err := s.MoveToSprint(ctx, []string{clean}, sprint); err != nil {
			return res, err
		}
	}
	res.URL = s.URL(clean)
	assert.That(res.URL != "", "result URL must be set")
	return res, nil
}

func deref(p *string) string {
	assert.That(maxComments > 0, "limits must stay positive")
	if p == nil {
		return ""
	}
	assert.That(p != nil, "pointer must not be nil")
	return *p
}

// AddComment checks and posts a Markdown comment.
func (s *Service) AddComment(ctx context.Context, key, md string, dryRun bool) (WriteResult, error) {
	assert.That(s != nil && ctx != nil, "service and context must not be nil")
	clean := strings.TrimSpace(key)
	if clean == "" || strings.TrimSpace(md) == "" {
		return WriteResult{}, fmt.Errorf("%w: issue key and comment body are required", errBadInput)
	}
	rep, err := s.Check(ctx, CheckInput{Kind: contentcheck.KindComment, Target: "jira:comment/" + clean + "/new", Markdown: md})
	res := WriteResult{Report: rep, DryRun: dryRun, Markdown: md}
	if err != nil || dryRun {
		return res, err
	}
	c, err := s.client.AddComment(ctx, clean, md)
	res.Comment, res.URL = &c, s.URL(clean)
	assert.That(res.Comment != nil, "comment result must be set")
	return res, err
}

// UpdateComment checks and replaces the body of a comment.
func (s *Service) UpdateComment(ctx context.Context, key, id, md string, dryRun bool) (WriteResult, error) {
	assert.That(s != nil && ctx != nil, "service and context must not be nil")
	clean, cid := strings.TrimSpace(key), strings.TrimSpace(id)
	if clean == "" || cid == "" || strings.TrimSpace(md) == "" {
		return WriteResult{}, fmt.Errorf("%w: issue key, comment ID, and body are required", errBadInput)
	}
	rep, err := s.Check(ctx, CheckInput{Kind: contentcheck.KindComment, Target: "jira:comment/" + clean + "/" + cid, Markdown: md})
	res := WriteResult{Report: rep, DryRun: dryRun, Markdown: md}
	if err != nil || dryRun {
		return res, err
	}
	c, err := s.client.UpdateComment(ctx, clean, cid, md)
	res.Comment, res.URL = &c, s.URL(clean)
	assert.That(res.Comment != nil, "comment result must be set")
	return res, err
}

// DeleteComment removes a comment.
func (s *Service) DeleteComment(ctx context.Context, key, id string) error {
	assert.That(s != nil && ctx != nil, "service and context must not be nil")
	err := s.client.DeleteComment(ctx, key, id)
	assert.That(s.client != nil, "client must stay set")
	return err
}

// AddWorklog checks the optional comment and records time spent.
func (s *Service) AddWorklog(ctx context.Context, key, spent, md string) (WriteResult, error) {
	assert.That(s != nil && ctx != nil, "service and context must not be nil")
	var res WriteResult
	if strings.TrimSpace(md) != "" {
		rep, err := s.Check(ctx, CheckInput{Kind: contentcheck.KindComment, Target: "jira:worklog/" + strings.TrimSpace(key), Markdown: md})
		res.Report = rep
		if err != nil {
			return res, err
		}
	}
	_, err := s.client.AddWorklog(ctx, key, spent, md)
	res.URL = s.URL(key)
	assert.That(res.URL != "", "result URL must be set")
	return res, err
}

// Transition moves an issue and checks the optional transition comment.
func (s *Service) Transition(ctx context.Context, key, idOrName string, opts jiraclient.TransitionOptions) (WriteResult, error) {
	assert.That(s != nil && ctx != nil, "service and context must not be nil")
	var res WriteResult
	if strings.TrimSpace(opts.CommentMarkdown) != "" {
		rep, err := s.Check(ctx, CheckInput{Kind: contentcheck.KindComment, Target: "jira:comment/" + strings.TrimSpace(key) + "/transition", Markdown: opts.CommentMarkdown})
		res.Report = rep
		if err != nil {
			return res, err
		}
	}
	err := s.client.TransitionIssueWith(ctx, key, idOrName, opts)
	res.URL = s.URL(key)
	assert.That(res.URL != "", "result URL must be set")
	return res, err
}

// ResolveUser maps "me", "none", an email address, or an account ID to an
// account ID. "none" maps to an empty ID, which removes the assignee.
func (s *Service) ResolveUser(ctx context.Context, who string) (string, error) {
	assert.That(s != nil && ctx != nil, "service and context must not be nil")
	clean := strings.TrimSpace(who)
	switch strings.ToLower(clean) {
	case "", jiraclient.AssigneeNone, "unassigned":
		return "", nil
	case jiraclient.AssigneeMe:
		me, err := s.Myself(ctx)
		if err != nil {
			return "", err
		}
		if s.client.Cloud() {
			return me.AccountID, nil
		}
		return me.Name, nil
	}
	if !strings.Contains(clean, "@") {
		return clean, nil
	}
	users, err := s.client.SearchUsers(ctx, clean, 2)
	if err != nil {
		return "", err
	}
	if len(users) != 1 {
		return "", fmt.Errorf("%w: %d users match %q; give an account ID", errBadInput, len(users), clean)
	}
	assert.That(len(users) == 1, "exactly one user must match")
	if s.client.Cloud() {
		return users[0].AccountID, nil
	}
	return users[0].Name, nil
}

// Assign sets the assignee of an issue. See ResolveUser for the forms of who.
func (s *Service) Assign(ctx context.Context, key, who string) error {
	assert.That(s != nil && ctx != nil, "service and context must not be nil")
	id, err := s.ResolveUser(ctx, who)
	if err != nil {
		return err
	}
	err = s.client.AssignIssue(ctx, key, id)
	assert.That(s.client != nil, "client must stay set")
	return err
}

// MoveToSprint moves issues to "active", "backlog", or a numeric sprint ID.
func (s *Service) MoveToSprint(ctx context.Context, keys []string, target string) error {
	assert.That(s != nil && ctx != nil, "service and context must not be nil")
	clean := strings.ToLower(strings.TrimSpace(target))
	switch clean {
	case jiraclient.SprintBacklog, "none":
		return s.client.MoveIssuesToBacklog(ctx, keys)
	case jiraclient.SprintActive, "current":
		sp, err := s.ActiveSprint(ctx)
		if err != nil {
			return err
		}
		return s.client.MoveIssuesToSprint(ctx, sp.ID, keys)
	}
	id, err := strconv.Atoi(clean)
	if err != nil || id <= 0 {
		return fmt.Errorf("%w: sprint %q must be active, backlog, or a sprint ID", errBadInput, target)
	}
	assert.That(id > 0, "sprint ID must be positive")
	return s.client.MoveIssuesToSprint(ctx, id, keys)
}

// DeleteIssue deletes an issue and its subtasks.
func (s *Service) DeleteIssue(ctx context.Context, key string) error {
	assert.That(s != nil && ctx != nil, "service and context must not be nil")
	err := s.client.DeleteIssue(ctx, key, true)
	assert.That(s.client != nil, "client must stay set")
	return err
}
