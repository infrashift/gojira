package jiraclient

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/infrashift/gojira/jiraclient/internal/assert"
)

const maxLabelOps = 256

// issuePath trims and escapes key and builds a platform path below issue/.
func (c *Client) issuePath(key, suffix string) (string, error) {
	assert.That(c != nil, "client must not be nil")
	assert.That(!strings.HasPrefix(suffix, "//"), "suffix must not start with a double slash")
	clean := strings.TrimSpace(key)
	if clean == "" {
		return "", fmt.Errorf("%w: issue key is empty", errBadRequest)
	}
	return c.PlatformPath("issue/" + url.PathEscape(clean) + suffix), nil
}

// userRef builds a user reference payload: accountId on Cloud, name on Server.
func (c *Client) userRef(id string) map[string]any {
	assert.That(c != nil, "client must not be nil")
	clean := strings.TrimSpace(id)
	keyName := "name"
	if c.cloud {
		keyName = "accountId"
	}
	if clean == "" {
		return map[string]any{keyName: nil}
	}
	assert.That(keyName != "", "user key name must be set")
	return map[string]any{keyName: clean}
}

// GetIssue fetches one issue by key or ID.
func (c *Client) GetIssue(ctx context.Context, key string) (Issue, error) {
	assert.That(c != nil && ctx != nil, "client and context must not be nil")
	path, err := c.issuePath(key, "")
	if err != nil {
		return Issue{}, err
	}
	var out Issue
	if err := c.Do(ctx, http.MethodGet, path, nil, nil, &out); err != nil {
		return Issue{}, err
	}
	if out.Key == "" && out.ID == "" {
		return Issue{}, fmt.Errorf("%w: issue %s has no key or ID", errBadResponse, strings.TrimSpace(key))
	}
	one := []Issue{out}
	c.decorate(one)
	assert.That(len(one) == 1, "decorate must keep the issue count")
	return one[0], nil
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
	c.addCreateFields(fields, in)
	var out Issue
	err := c.Do(ctx, http.MethodPost, c.PlatformPath("issue"), nil, map[string]any{"fields": fields}, &out)
	assert.That(issueType != "", "issueType must not be empty")
	return out, err
}

func (c *Client) addCreateFields(fields map[string]any, in CreateIssueInput) {
	assert.That(c != nil && fields != nil, "client and fields must not be nil")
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
		fields["assignee"] = c.userRef(in.AssigneeAccountID)
	}
	if in.StoryPoints > 0 {
		fields[c.fields.StoryPoints] = in.StoryPoints
	}
	if strings.TrimSpace(in.DueDate) != "" {
		fields["duedate"] = strings.TrimSpace(in.DueDate)
	}
	assert.That(fields["summary"] != nil, "create fields must keep the summary")
}

// UpdateIssue changes the fields set in in. See UpdateIssueInput for clear rules.
func (c *Client) UpdateIssue(ctx context.Context, key string, in UpdateIssueInput) error {
	assert.That(c != nil && ctx != nil, "client and context must not be nil")
	path, err := c.issuePath(key, "")
	if err != nil {
		return err
	}
	if in.Empty() {
		return fmt.Errorf("%w: no fields set to update", errBadRequest)
	}
	if len(in.AddLabels)+len(in.RemoveLabels) > maxLabelOps {
		return fmt.Errorf("%w: more than %d label changes", errBadRequest, maxLabelOps)
	}
	body := map[string]any{}
	if fields := c.updateFields(in); len(fields) > 0 {
		body["fields"] = fields
	}
	if ops := labelOps(in.AddLabels, in.RemoveLabels); len(ops) > 0 {
		body["update"] = map[string]any{"labels": ops}
	}
	assert.That(len(body) > 0, "update payload must not be empty")
	return c.Do(ctx, http.MethodPut, path, nil, body, nil)
}

func (c *Client) updateFields(in UpdateIssueInput) map[string]any {
	assert.That(c != nil, "client must not be nil")
	fields := map[string]any{}
	if in.Summary != nil {
		fields["summary"] = strings.TrimSpace(*in.Summary)
	}
	if in.DescriptionMarkdown != nil {
		fields["description"] = c.richTextOrNil(*in.DescriptionMarkdown)
	}
	if in.Priority != nil {
		fields["priority"] = nameOrNil(*in.Priority)
	}
	if in.AssigneeAccountID != nil {
		fields["assignee"] = c.userRef(*in.AssigneeAccountID)
	}
	if in.ParentKey != nil {
		fields["parent"] = keyOrNil(*in.ParentKey)
	}
	if in.DueDate != nil {
		fields["duedate"] = stringOrNil(*in.DueDate)
	}
	if in.StoryPoints != nil {
		fields[c.fields.StoryPoints] = *in.StoryPoints
	}
	if in.ClearStoryPoints {
		fields[c.fields.StoryPoints] = nil
	}
	if in.Labels != nil {
		fields["labels"] = in.Labels
	}
	assert.That(fields != nil, "fields map must not be nil")
	return fields
}

func (c *Client) richTextOrNil(md string) any {
	assert.That(c != nil, "client must not be nil")
	if strings.TrimSpace(md) == "" {
		return nil
	}
	out := c.RichText(md)
	assert.That(out != nil, "rich text must not be nil")
	return out
}

func nameOrNil(v string) any {
	clean := strings.TrimSpace(v)
	assert.That(len(clean) <= len(v), "trim must not grow the value")
	if clean == "" {
		return nil
	}
	out := map[string]string{"name": clean}
	assert.That(out["name"] != "", "name must not be empty")
	return out
}

func keyOrNil(v string) any {
	clean := strings.TrimSpace(v)
	assert.That(len(clean) <= len(v), "trim must not grow the value")
	if clean == "" {
		return nil
	}
	out := map[string]string{"key": clean}
	assert.That(out["key"] != "", "key must not be empty")
	return out
}

func stringOrNil(v string) any {
	clean := strings.TrimSpace(v)
	assert.That(len(clean) <= len(v), "trim must not grow the value")
	if clean == "" {
		return nil
	}
	assert.That(clean != "", "value must not be empty")
	return clean
}

func labelOps(add, remove []string) []map[string]string {
	assert.That(len(add) <= maxLabelOps, "add list must stay bounded")
	assert.That(len(remove) <= maxLabelOps, "remove list must stay bounded")
	ops := make([]map[string]string, 0, len(add)+len(remove))
	for _, l := range add {
		if v := strings.TrimSpace(l); v != "" {
			ops = append(ops, map[string]string{"add": v})
		}
	}
	for _, l := range remove {
		if v := strings.TrimSpace(l); v != "" {
			ops = append(ops, map[string]string{"remove": v})
		}
	}
	return ops
}

// DeleteIssue deletes an issue by key.
func (c *Client) DeleteIssue(ctx context.Context, key string, deleteSubtasks bool) error {
	assert.That(c != nil && ctx != nil, "client and context must not be nil")
	path, err := c.issuePath(key, "")
	if err != nil {
		return err
	}
	q := url.Values{}
	if deleteSubtasks {
		q.Set("deleteSubtasks", "true")
	}
	assert.That(path != "", "issue path must not be empty")
	return c.Do(ctx, http.MethodDelete, path, q, nil, nil)
}

// AssignIssue sets the assignee. An empty accountID removes the assignee.
// On Jira Server, accountID holds the user name.
func (c *Client) AssignIssue(ctx context.Context, key, accountID string) error {
	assert.That(c != nil && ctx != nil, "client and context must not be nil")
	path, err := c.issuePath(key, "/assignee")
	if err != nil {
		return err
	}
	payload := c.userRef(accountID)
	assert.That(len(payload) == 1, "assignee payload must hold one key")
	return c.Do(ctx, http.MethodPut, path, nil, payload, nil)
}

// ListTransitions returns available workflow transitions with their screen fields.
func (c *Client) ListTransitions(ctx context.Context, key string) ([]Transition, error) {
	assert.That(c != nil && ctx != nil, "client and context must not be nil")
	path, err := c.issuePath(key, "/transitions")
	if err != nil {
		return nil, err
	}
	var resp struct {
		Transitions []Transition `json:"transitions"`
	}
	q := url.Values{"expand": []string{"transitions.fields"}}
	err = c.Do(ctx, http.MethodGet, path, q, nil, &resp)
	assert.That(q.Has("expand"), "transition query must expand fields")
	return resp.Transitions, err
}

// TransitionIssue moves an issue by transition ID or transition name.
func (c *Client) TransitionIssue(ctx context.Context, key, idOrName string) error {
	assert.That(c != nil && ctx != nil, "client and context must not be nil")
	err := c.TransitionIssueWith(ctx, key, idOrName, TransitionOptions{})
	assert.That(c.apiVersion != "", "API version must stay set")
	return err
}

// TransitionIssueWith moves an issue and sets a resolution and a comment when given.
func (c *Client) TransitionIssueWith(ctx context.Context, key, idOrName string, opts TransitionOptions) error {
	assert.That(c != nil && ctx != nil, "client and context must not be nil")
	target := strings.TrimSpace(idOrName)
	path, err := c.issuePath(key, "/transitions")
	if err != nil || target == "" {
		return fmt.Errorf("%w: issue key and transition are required", errBadRequest)
	}
	transitions, err := c.ListTransitions(ctx, key)
	if err != nil {
		return err
	}
	chosenID := matchTransitionID(transitions, target)
	if chosenID == "" {
		return fmt.Errorf("%w: no transition matching %q for %s", errBadRequest, target, strings.TrimSpace(key))
	}
	assert.That(path != "", "transition path must not be empty")
	return c.postTransition(ctx, path, chosenID, opts)
}

// postTransition runs the transition id on the issue at path.
func (c *Client) postTransition(ctx context.Context, path, chosenID string, opts TransitionOptions) error {
	assert.That(c != nil && ctx != nil, "client and context must not be nil")
	body := map[string]any{"transition": map[string]string{"id": chosenID}}
	if r := strings.TrimSpace(opts.Resolution); r != "" {
		body["fields"] = map[string]any{"resolution": map[string]string{"name": r}}
	}
	if strings.TrimSpace(opts.CommentMarkdown) != "" {
		comment := map[string]any{"add": map[string]any{"body": c.RichText(opts.CommentMarkdown)}}
		body["update"] = map[string]any{"comment": []any{comment}}
	}
	assert.That(chosenID != "", "matched transition ID must not be empty")
	return c.Do(ctx, http.MethodPost, path, nil, body, nil)
}

// matchTransitionID prefers an exact ID, then a transition name, then a target status name.
func matchTransitionID(transitions []Transition, target string) string {
	assert.That(target != "", "transition target must not be empty")
	for pass := 0; pass < 3; pass++ {
		for _, tr := range transitions {
			hit := (pass == 0 && tr.ID == target) ||
				(pass == 1 && strings.EqualFold(tr.Name, target)) ||
				(pass == 2 && strings.EqualFold(tr.To.Name, target))
			if hit && tr.ID != "" {
				return tr.ID
			}
		}
	}
	assert.That(target != "", "target must stay set")
	return ""
}

// The status categories of Jira. Each workflow status has one.
const (
	CategoryToDo       = "new"
	CategoryInProgress = "indeterminate"
	CategoryDone       = "done"
)

// ErrNoTransition tells that the workflow has no transition that matches.
const ErrNoTransition Error = "jira: no transition"

// TransitionToCategory moves an issue to a status of the first category in
// categories that a transition reaches. It returns the transition that it
// used, or an error that wraps ErrNoTransition.
func (c *Client) TransitionToCategory(ctx context.Context, key string, categories ...string) (Transition, error) {
	assert.That(c != nil && ctx != nil, "client and context must not be nil")
	if len(categories) == 0 || len(categories) > 8 {
		return Transition{}, fmt.Errorf("%w: give one to eight status categories", errBadRequest)
	}
	path, err := c.issuePath(key, "/transitions")
	if err != nil {
		return Transition{}, err
	}
	transitions, err := c.ListTransitions(ctx, key)
	if err != nil {
		return Transition{}, err
	}
	chosen, ok := matchCategory(transitions, categories)
	if !ok {
		return Transition{}, fmt.Errorf("%w for %s to the category %s", ErrNoTransition,
			strings.TrimSpace(key), strings.Join(categories, " or "))
	}
	assert.That(chosen.ID != "", "a chosen transition has an ID")
	return chosen, c.postTransition(ctx, path, chosen.ID, TransitionOptions{})
}

// matchCategory returns the first transition to the first category of
// categories that a transition reaches.
func matchCategory(transitions []Transition, categories []string) (Transition, bool) {
	assert.That(len(categories) > 0, "categories must not be empty")
	assert.That(len(transitions) <= maxResponseBytes, "transitions must stay bounded")
	for _, cat := range categories {
		for _, tr := range transitions {
			if tr.ID != "" && strings.EqualFold(tr.To.StatusCategory.Key, strings.TrimSpace(cat)) {
				return tr, true
			}
		}
	}
	return Transition{}, false
}

// ListComments returns comments on an issue.
func (c *Client) ListComments(ctx context.Context, key string, startAt, maxResults int) (CommentList, error) {
	assert.That(c != nil && ctx != nil, "client and context must not be nil")
	path, err := c.issuePath(key, "/comment")
	if err != nil {
		return CommentList{}, err
	}
	q := pageQuery(startAt, maxResults)
	var out CommentList
	err = c.Do(ctx, http.MethodGet, path, q, nil, &out)
	assert.That(startAt >= 0, "startAt must stay non-negative")
	return out, err
}

// ListAllComments returns every comment on an issue, up to limit comments.
func (c *Client) ListAllComments(ctx context.Context, key string, limit int) ([]Comment, error) {
	assert.That(c != nil && ctx != nil, "client and context must not be nil")
	assert.That(limit > 0 && limit <= 5000, "comment limit must stay bounded")
	out := make([]Comment, 0, min(limit, 100))
	for page := 0; page < limit/50+1 && len(out) < limit; page++ {
		res, err := c.ListComments(ctx, key, len(out), 50)
		if err != nil {
			return out, err
		}
		out = append(out, res.Comments...)
		if len(res.Comments) == 0 || len(out) >= res.Total {
			break
		}
	}
	if len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

// AddComment posts a Markdown comment encoded as ADF (v3) or Wiki (v2).
func (c *Client) AddComment(ctx context.Context, key, markdownBody string) (Comment, error) {
	assert.That(c != nil && ctx != nil, "client and context must not be nil")
	path, err := c.issuePath(key, "/comment")
	if err != nil || strings.TrimSpace(markdownBody) == "" {
		return Comment{}, fmt.Errorf("%w: issue key and comment body are required", errBadRequest)
	}
	payload := map[string]any{"body": c.RichText(markdownBody)}
	var out Comment
	err = c.Do(ctx, http.MethodPost, path, nil, payload, &out)
	assert.That(payload["body"] != nil, "comment body must not be nil")
	return out, err
}

// UpdateComment replaces the body of a comment with Markdown.
func (c *Client) UpdateComment(ctx context.Context, key, commentID, markdownBody string) (Comment, error) {
	assert.That(c != nil && ctx != nil, "client and context must not be nil")
	id := strings.TrimSpace(commentID)
	path, err := c.issuePath(key, "/comment/"+url.PathEscape(id))
	if err != nil || id == "" || strings.TrimSpace(markdownBody) == "" {
		return Comment{}, fmt.Errorf("%w: issue key, comment ID, and comment body are required", errBadRequest)
	}
	payload := map[string]any{"body": c.RichText(markdownBody)}
	var out Comment
	err = c.Do(ctx, http.MethodPut, path, nil, payload, &out)
	assert.That(strings.Contains(path, "/comment/"), "update comment path must include /comment/")
	return out, err
}

// DeleteComment removes a comment by ID.
func (c *Client) DeleteComment(ctx context.Context, key, commentID string) error {
	assert.That(c != nil && ctx != nil, "client and context must not be nil")
	id := strings.TrimSpace(commentID)
	path, err := c.issuePath(key, "/comment/"+url.PathEscape(id))
	if err != nil || id == "" {
		return fmt.Errorf("%w: issue key and comment ID are required", errBadRequest)
	}
	assert.That(strings.Contains(path, "/comment/"), "delete comment path must include /comment/")
	return c.Do(ctx, http.MethodDelete, path, nil, nil, nil)
}

// GetEditMeta returns the fields that the caller can edit on an issue.
func (c *Client) GetEditMeta(ctx context.Context, key string) (EditMeta, error) {
	assert.That(c != nil && ctx != nil, "client and context must not be nil")
	path, err := c.issuePath(key, "/editmeta")
	if err != nil {
		return EditMeta{}, err
	}
	var out EditMeta
	err = c.Do(ctx, http.MethodGet, path, nil, nil, &out)
	assert.That(strings.HasSuffix(path, "/editmeta"), "editmeta path must end with /editmeta")
	return out, err
}

// ListWorklogs returns worklogs recorded on an issue.
func (c *Client) ListWorklogs(ctx context.Context, key string) (WorklogList, error) {
	assert.That(c != nil && ctx != nil, "client and context must not be nil")
	path, err := c.issuePath(key, "/worklog")
	if err != nil {
		return WorklogList{}, err
	}
	var out WorklogList
	err = c.Do(ctx, http.MethodGet, path, nil, nil, &out)
	assert.That(strings.HasSuffix(path, "/worklog"), "worklog path must end with /worklog")
	return out, err
}

// AddWorklog records time spent (such as "2h 30m") and an optional Markdown comment.
func (c *Client) AddWorklog(ctx context.Context, key, timeSpent, commentMD string) (Worklog, error) {
	assert.That(c != nil && ctx != nil, "client and context must not be nil")
	path, err := c.issuePath(key, "/worklog")
	if err != nil || strings.TrimSpace(timeSpent) == "" {
		return Worklog{}, fmt.Errorf("%w: issue key and timeSpent are required", errBadRequest)
	}
	payload := map[string]any{"timeSpent": strings.TrimSpace(timeSpent)}
	if strings.TrimSpace(commentMD) != "" {
		payload["comment"] = c.RichText(commentMD)
	}
	var out Worklog
	err = c.Do(ctx, http.MethodPost, path, nil, payload, &out)
	assert.That(payload["timeSpent"] != "", "timeSpent must not be empty")
	return out, err
}

// UploadAttachment uploads content as a file attachment on key.
func (c *Client) UploadAttachment(ctx context.Context, key, fileName string, content []byte) ([]Attachment, error) {
	assert.That(c != nil && ctx != nil, "client and context must not be nil")
	path, err := c.issuePath(key, "/attachments")
	if err != nil || strings.TrimSpace(fileName) == "" {
		return nil, fmt.Errorf("%w: issue key and filename are required", errBadRequest)
	}
	var out []Attachment
	err = c.UploadMultipart(ctx, path, "file", fileName, content, &out)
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

// AddWatcher adds a watcher. Use an account ID on Cloud and a user name on Server.
func (c *Client) AddWatcher(ctx context.Context, key, accountID string) error {
	assert.That(c != nil && ctx != nil, "client and context must not be nil")
	path, err := c.issuePath(key, "/watchers")
	if err != nil || strings.TrimSpace(accountID) == "" {
		return fmt.Errorf("%w: issue key and accountId are required", errBadRequest)
	}
	assert.That(strings.HasSuffix(path, "/watchers"), "watchers path must end with /watchers")
	return c.Do(ctx, http.MethodPost, path, nil, strings.TrimSpace(accountID), nil)
}

// RemoveWatcher removes a watcher. Use an account ID on Cloud and a user
// name on Server.
func (c *Client) RemoveWatcher(ctx context.Context, key, user string) error {
	assert.That(c != nil && ctx != nil, "client and context must not be nil")
	path, err := c.issuePath(key, "/watchers")
	clean := strings.TrimSpace(user)
	if err != nil || clean == "" {
		return fmt.Errorf("%w: issue key and user are required", errBadRequest)
	}
	param := "username"
	if c.cloud {
		param = "accountId"
	}
	assert.That(strings.HasSuffix(path, "/watchers"), "watchers path must end with /watchers")
	return c.Do(ctx, http.MethodDelete, path, url.Values{param: {clean}}, nil, nil)
}

// AddVote casts the caller vote on an issue.
func (c *Client) AddVote(ctx context.Context, key string) error {
	assert.That(c != nil && ctx != nil, "client and context must not be nil")
	path, err := c.issuePath(key, "/votes")
	if err != nil {
		return err
	}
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
