package jira

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/infrashift/mcp-jira/internal/assert"
	"github.com/infrashift/mcp-jira/internal/templates"
)

// GetIssue fetches one issue by key or ID.
func (c *Client) GetIssue(ctx context.Context, key string) (Issue, error) {
	assert.That(c != nil && ctx != nil, "client and context must not be nil")
	clean := strings.TrimSpace(key)
	if clean == "" {
		return Issue{}, fmt.Errorf("%w: issue key is empty", errBadRequest)
	}
	var out Issue
	err := c.Do(ctx, http.MethodGet, c.PlatformPath("issue/"+url.PathEscape(clean)), nil, nil, &out)
	assert.That(err != nil || out.Key != "" || out.ID != "", "successful GetIssue returns issue identity")
	return out, err
}

// CreateIssue creates a Jira issue and converts DescriptionMarkdown to ADF or Wiki.
func (c *Client) CreateIssue(ctx context.Context, in CreateIssueInput) (Issue, error) {
	assert.That(c != nil && ctx != nil, "client and context must not be nil")
	if strings.TrimSpace(in.ProjectKey) == "" || strings.TrimSpace(in.Summary) == "" {
		return Issue{}, fmt.Errorf("%w: project and summary are required", errBadRequest)
	}
	issueType := strings.TrimSpace(in.IssueType)
	if issueType == "" {
		issueType = "Task"
	}
	fields := map[string]any{
		"project":   map[string]string{"key": strings.TrimSpace(in.ProjectKey)},
		"issuetype": map[string]string{"name": issueType},
		"summary":   strings.TrimSpace(in.Summary),
	}
	if strings.TrimSpace(in.DescriptionMarkdown) != "" {
		fields["description"] = c.RichText(in.DescriptionMarkdown)
	}
	if strings.TrimSpace(in.Priority) != "" {
		fields["priority"] = map[string]string{"name": strings.TrimSpace(in.Priority)}
	}
	if strings.TrimSpace(in.ParentKey) != "" {
		fields["parent"] = map[string]string{"key": strings.TrimSpace(in.ParentKey)}
	}
	if len(in.Labels) > 0 {
		fields["labels"] = in.Labels
	}
	if strings.TrimSpace(in.AssigneeAccountID) != "" {
		fields["assignee"] = map[string]string{"accountId": strings.TrimSpace(in.AssigneeAccountID)}
	}
	if in.StoryPoints > 0 {
		fields["customfield_10016"] = in.StoryPoints
	}
	var out Issue
	err := c.Do(ctx, http.MethodPost, c.PlatformPath("issue"), nil, map[string]any{"fields": fields}, &out)
	assert.That(issueType != "", "issueType must not be empty")
	return out, err
}

// CreateIssueFromTemplate creates a Jira issue from a rendered CUE template.
func (c *Client) CreateIssueFromTemplate(ctx context.Context, r templates.Rendered) (Issue, error) {
	assert.That(c != nil && ctx != nil, "client and context must not be nil")
	if r.IssueType == "" {
		return Issue{}, fmt.Errorf("%w: template %q is not an issue template", errBadRequest, r.Name)
	}
	parent := r.ParentKey
	if parent == "" {
		parent = r.EpicKey
	}
	issue, err := c.CreateIssue(ctx, CreateIssueInput{
		ProjectKey:          r.Project,
		IssueType:           r.IssueType,
		Summary:             r.Summary,
		DescriptionMarkdown: r.Markdown,
		Priority:            r.Priority,
		ParentKey:           parent,
		Labels:              r.Labels,
		StoryPoints:         r.StoryPoints,
	})
	assert.That(r.IssueType != "", "template issue type must not be empty")
	return issue, err
}

// UpdateIssue updates fields on a Jira issue.
func (c *Client) UpdateIssue(ctx context.Context, key string, in UpdateIssueInput) error {
	assert.That(c != nil && ctx != nil, "client and context must not be nil")
	clean := strings.TrimSpace(key)
	if clean == "" {
		return fmt.Errorf("%w: issue key is empty", errBadRequest)
	}
	fields := map[string]any{}
	if strings.TrimSpace(in.Summary) != "" {
		fields["summary"] = strings.TrimSpace(in.Summary)
	}
	if strings.TrimSpace(in.DescriptionMarkdown) != "" {
		fields["description"] = c.RichText(in.DescriptionMarkdown)
	}
	if strings.TrimSpace(in.Priority) != "" {
		fields["priority"] = map[string]string{"name": strings.TrimSpace(in.Priority)}
	}
	if in.Labels != nil {
		fields["labels"] = in.Labels
	}
	if len(fields) == 0 {
		return fmt.Errorf("%w: no fields set to update", errBadRequest)
	}
	assert.That(len(fields) > 0, "update payload must contain fields")
	return c.Do(ctx, http.MethodPut, c.PlatformPath("issue/"+url.PathEscape(clean)), nil, map[string]any{"fields": fields}, nil)
}

// DeleteIssue deletes an issue by key.
func (c *Client) DeleteIssue(ctx context.Context, key string, deleteSubtasks bool) error {
	assert.That(c != nil && ctx != nil, "client and context must not be nil")
	if strings.TrimSpace(key) == "" {
		return fmt.Errorf("%w: issue key is empty", errBadRequest)
	}
	q := url.Values{}
	if deleteSubtasks {
		q.Set("deleteSubtasks", "true")
	}
	assert.That(strings.TrimSpace(key) != "", "issue key must not be empty")
	return c.Do(ctx, http.MethodDelete, c.PlatformPath("issue/"+url.PathEscape(key)), q, nil, nil)
}

// AssignIssue sets the assignee account ID (or unassigns when accountID is empty).
func (c *Client) AssignIssue(ctx context.Context, key, accountID string) error {
	assert.That(c != nil && ctx != nil, "client and context must not be nil")
	if strings.TrimSpace(key) == "" {
		return fmt.Errorf("%w: issue key is empty", errBadRequest)
	}
	var payload map[string]any
	if strings.TrimSpace(accountID) == "" {
		payload = map[string]any{"accountId": nil}
	} else {
		payload = map[string]any{"accountId": strings.TrimSpace(accountID)}
	}
	assert.That(payload != nil, "assignee payload must not be nil")
	return c.Do(ctx, http.MethodPut, c.PlatformPath("issue/"+url.PathEscape(key)+"/assignee"), nil, payload, nil)
}

// ListTransitions returns available workflow transitions for an issue.
func (c *Client) ListTransitions(ctx context.Context, key string) ([]Transition, error) {
	assert.That(c != nil && ctx != nil, "client and context must not be nil")
	if strings.TrimSpace(key) == "" {
		return nil, fmt.Errorf("%w: issue key is empty", errBadRequest)
	}
	var resp struct {
		Transitions []Transition `json:"transitions"`
	}
	err := c.Do(ctx, http.MethodGet, c.PlatformPath("issue/"+url.PathEscape(key)+"/transitions"), nil, nil, &resp)
	assert.That(strings.TrimSpace(key) != "", "key must not be empty")
	return resp.Transitions, err
}

// TransitionIssue moves an issue by transition ID or transition name.
func (c *Client) TransitionIssue(ctx context.Context, key, idOrName string) error {
	assert.That(c != nil && ctx != nil, "client and context must not be nil")
	target := strings.TrimSpace(idOrName)
	if strings.TrimSpace(key) == "" || target == "" {
		return fmt.Errorf("%w: issue key and transition are required", errBadRequest)
	}
	transitions, err := c.ListTransitions(ctx, key)
	if err != nil {
		return err
	}
	chosenID := matchTransitionID(transitions, target)
	if chosenID == "" {
		return fmt.Errorf("%w: no transition matching %q for %s", errBadRequest, target, key)
	}
	body := map[string]any{"transition": map[string]string{"id": chosenID}}
	assert.That(chosenID != "", "matched transition ID must not be empty")
	return c.Do(ctx, http.MethodPost, c.PlatformPath("issue/"+url.PathEscape(key)+"/transitions"), nil, body, nil)
}

func matchTransitionID(transitions []Transition, target string) string {
	assert.That(target != "", "transition target must not be empty")
	for _, tr := range transitions {
		if tr.ID == target || strings.EqualFold(tr.Name, target) || strings.EqualFold(tr.To.Name, target) {
			assert.That(tr.ID != "", "transition ID must not be empty")
			return tr.ID
		}
	}
	return ""
}

// ListComments returns comments on an issue.
func (c *Client) ListComments(ctx context.Context, key string, startAt, maxResults int) (CommentList, error) {
	assert.That(c != nil && ctx != nil, "client and context must not be nil")
	if strings.TrimSpace(key) == "" {
		return CommentList{}, fmt.Errorf("%w: issue key is empty", errBadRequest)
	}
	q := pageQuery(startAt, maxResults)
	var out CommentList
	err := c.Do(ctx, http.MethodGet, c.PlatformPath("issue/"+url.PathEscape(key)+"/comment"), q, nil, &out)
	assert.That(startAt >= 0, "startAt must stay non-negative")
	return out, err
}

// AddComment posts a Markdown comment encoded as ADF (v3) or Wiki (v2).
func (c *Client) AddComment(ctx context.Context, key, markdownBody string) (Comment, error) {
	assert.That(c != nil && ctx != nil, "client and context must not be nil")
	if strings.TrimSpace(key) == "" || strings.TrimSpace(markdownBody) == "" {
		return Comment{}, fmt.Errorf("%w: issue key and comment body are required", errBadRequest)
	}
	payload := map[string]any{"body": c.RichText(markdownBody)}
	var out Comment
	err := c.Do(ctx, http.MethodPost, c.PlatformPath("issue/"+url.PathEscape(key)+"/comment"), nil, payload, &out)
	assert.That(payload["body"] != nil, "comment body must not be nil")
	return out, err
}

// DeleteComment removes a comment by ID.
func (c *Client) DeleteComment(ctx context.Context, key, commentID string) error {
	assert.That(c != nil && ctx != nil, "client and context must not be nil")
	if strings.TrimSpace(key) == "" || strings.TrimSpace(commentID) == "" {
		return fmt.Errorf("%w: issue key and comment ID are required", errBadRequest)
	}
	path := c.PlatformPath("issue/" + url.PathEscape(key) + "/comment/" + url.PathEscape(commentID))
	assert.That(strings.Contains(path, "/comment/"), "delete comment path must include /comment/")
	return c.Do(ctx, http.MethodDelete, path, nil, nil, nil)
}

// ListWorklogs returns worklogs recorded on an issue.
func (c *Client) ListWorklogs(ctx context.Context, key string) (WorklogList, error) {
	assert.That(c != nil && ctx != nil, "client and context must not be nil")
	if strings.TrimSpace(key) == "" {
		return WorklogList{}, fmt.Errorf("%w: issue key is empty", errBadRequest)
	}
	var out WorklogList
	err := c.Do(ctx, http.MethodGet, c.PlatformPath("issue/"+url.PathEscape(key)+"/worklog"), nil, nil, &out)
	assert.That(strings.TrimSpace(key) != "", "issue key must not be empty")
	return out, err
}

// AddWorklog records time spent (such as "2h 30m") and an optional Markdown comment.
func (c *Client) AddWorklog(ctx context.Context, key, timeSpent, commentMD string) (Worklog, error) {
	assert.That(c != nil && ctx != nil, "client and context must not be nil")
	if strings.TrimSpace(key) == "" || strings.TrimSpace(timeSpent) == "" {
		return Worklog{}, fmt.Errorf("%w: issue key and timeSpent are required", errBadRequest)
	}
	payload := map[string]any{"timeSpent": strings.TrimSpace(timeSpent)}
	if strings.TrimSpace(commentMD) != "" {
		payload["comment"] = c.RichText(commentMD)
	}
	var out Worklog
	err := c.Do(ctx, http.MethodPost, c.PlatformPath("issue/"+url.PathEscape(key)+"/worklog"), nil, payload, &out)
	assert.That(payload["timeSpent"] != "", "timeSpent must not be empty")
	return out, err
}

// UploadAttachment uploads content as a file attachment on key.
func (c *Client) UploadAttachment(ctx context.Context, key, fileName string, content []byte) ([]Attachment, error) {
	assert.That(c != nil && ctx != nil, "client and context must not be nil")
	if strings.TrimSpace(key) == "" || strings.TrimSpace(fileName) == "" {
		return nil, fmt.Errorf("%w: issue key and filename are required", errBadRequest)
	}
	var out []Attachment
	path := c.PlatformPath("issue/" + url.PathEscape(key) + "/attachments")
	err := c.UploadMultipart(ctx, path, "file", fileName, content, &out)
	assert.That(strings.HasSuffix(path, "/attachments"), "attachment path must end with /attachments")
	return out, err
}

// LinkIssues creates a typed link between inwardKey and outwardKey.
func (c *Client) LinkIssues(ctx context.Context, linkType, inwardKey, outwardKey string) error {
	assert.That(c != nil && ctx != nil, "client and context must not be nil")
	if strings.TrimSpace(linkType) == "" || strings.TrimSpace(inwardKey) == "" || strings.TrimSpace(outwardKey) == "" {
		return fmt.Errorf("%w: link type, inward key, and outward key are required", errBadRequest)
	}
	body := map[string]any{
		"type":         map[string]string{"name": strings.TrimSpace(linkType)},
		"inwardIssue":  map[string]string{"key": strings.TrimSpace(inwardKey)},
		"outwardIssue": map[string]string{"key": strings.TrimSpace(outwardKey)},
	}
	assert.That(len(body) == 3, "issue link payload must contain 3 keys")
	return c.Do(ctx, http.MethodPost, c.PlatformPath("issueLink"), nil, body, nil)
}

// AddWatcher adds a user account ID as a watcher on an issue.
func (c *Client) AddWatcher(ctx context.Context, key, accountID string) error {
	assert.That(c != nil && ctx != nil, "client and context must not be nil")
	if strings.TrimSpace(key) == "" || strings.TrimSpace(accountID) == "" {
		return fmt.Errorf("%w: issue key and accountId are required", errBadRequest)
	}
	path := c.PlatformPath("issue/" + url.PathEscape(key) + "/watchers")
	assert.That(strings.HasSuffix(path, "/watchers"), "watchers path must end with /watchers")
	return c.Do(ctx, http.MethodPost, path, nil, strings.TrimSpace(accountID), nil)
}

// AddVote casts the caller vote on an issue.
func (c *Client) AddVote(ctx context.Context, key string) error {
	assert.That(c != nil && ctx != nil, "client and context must not be nil")
	if strings.TrimSpace(key) == "" {
		return fmt.Errorf("%w: issue key is empty", errBadRequest)
	}
	path := c.PlatformPath("issue/" + url.PathEscape(key) + "/votes")
	assert.That(strings.HasSuffix(path, "/votes"), "votes path must end with /votes")
	return c.Do(ctx, http.MethodPost, path, nil, nil, nil)
}

func pageQuery(startAt, maxResults int) url.Values {
	assert.That(maxResults >= 0, "maxResults must not be negative")
	q := url.Values{}
	if startAt > 0 {
		q.Set("startAt", strconv.Itoa(startAt))
	}
	if maxResults > 0 {
		q.Set("maxResults", strconv.Itoa(maxResults))
	}
	assert.That(startAt >= 0, "startAt must not be negative")
	return q
}
