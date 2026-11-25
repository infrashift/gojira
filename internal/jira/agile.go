package jira

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/infrashift/mcp-jira/internal/assert"
)

// ListBoards lists Scrum and Kanban boards, optionally filtered by project key.
func (c *Client) ListBoards(ctx context.Context, projectKey string, startAt, maxResults int) (BoardList, error) {
	assert.That(c != nil && ctx != nil, "client and context must not be nil")
	q := pageQuery(startAt, maxResults)
	if strings.TrimSpace(projectKey) != "" {
		q.Set("projectKeyOrId", strings.TrimSpace(projectKey))
	}
	var out BoardList
	err := c.Do(ctx, http.MethodGet, c.AgilePath("board"), q, nil, &out)
	assert.That(startAt >= 0, "startAt must not be negative")
	return out, err
}

// GetBoard fetches one agile board by ID.
func (c *Client) GetBoard(ctx context.Context, boardID int) (Board, error) {
	assert.That(c != nil && ctx != nil, "client and context must not be nil")
	if boardID <= 0 {
		return Board{}, fmt.Errorf("%w: board ID must be positive", errBadRequest)
	}
	var out Board
	err := c.Do(ctx, http.MethodGet, c.AgilePath("board/"+strconv.Itoa(boardID)), nil, nil, &out)
	assert.That(boardID > 0, "boardID must stay positive")
	return out, err
}

// ListBoardSprints lists sprints for a board filtered by optional state (active, future, closed).
func (c *Client) ListBoardSprints(ctx context.Context, boardID int, state string) (SprintList, error) {
	assert.That(c != nil && ctx != nil, "client and context must not be nil")
	if boardID <= 0 {
		return SprintList{}, fmt.Errorf("%w: board ID must be positive", errBadRequest)
	}
	q := url.Values{}
	if strings.TrimSpace(state) != "" {
		q.Set("state", strings.TrimSpace(state))
	}
	var out SprintList
	err := c.Do(ctx, http.MethodGet, c.AgilePath("board/"+strconv.Itoa(boardID)+"/sprint"), q, nil, &out)
	assert.That(boardID > 0, "boardID must stay positive")
	return out, err
}

// ListSprintIssues lists issues assigned to a sprint.
func (c *Client) ListSprintIssues(ctx context.Context, sprintID int, startAt, maxResults int) (SearchResult, error) {
	assert.That(c != nil && ctx != nil, "client and context must not be nil")
	if sprintID <= 0 {
		return SearchResult{}, fmt.Errorf("%w: sprint ID must be positive", errBadRequest)
	}
	q := pageQuery(startAt, maxResults)
	var out SearchResult
	err := c.Do(ctx, http.MethodGet, c.AgilePath("sprint/"+strconv.Itoa(sprintID)+"/issue"), q, nil, &out)
	assert.That(sprintID > 0, "sprintID must stay positive")
	return out, err
}

// ListBoardBacklog lists backlog issues for a board.
func (c *Client) ListBoardBacklog(ctx context.Context, boardID int, startAt, maxResults int) (SearchResult, error) {
	assert.That(c != nil && ctx != nil, "client and context must not be nil")
	if boardID <= 0 {
		return SearchResult{}, fmt.Errorf("%w: board ID must be positive", errBadRequest)
	}
	q := pageQuery(startAt, maxResults)
	var out SearchResult
	err := c.Do(ctx, http.MethodGet, c.AgilePath("board/"+strconv.Itoa(boardID)+"/backlog"), q, nil, &out)
	assert.That(boardID > 0, "boardID must stay positive")
	return out, err
}

// ListBoardEpics lists epics mapped to a board.
func (c *Client) ListBoardEpics(ctx context.Context, boardID int, startAt, maxResults int) (EpicList, error) {
	assert.That(c != nil && ctx != nil, "client and context must not be nil")
	if boardID <= 0 {
		return EpicList{}, fmt.Errorf("%w: board ID must be positive", errBadRequest)
	}
	q := pageQuery(startAt, maxResults)
	var out EpicList
	err := c.Do(ctx, http.MethodGet, c.AgilePath("board/"+strconv.Itoa(boardID)+"/epic"), q, nil, &out)
	assert.That(boardID > 0, "boardID must stay positive")
	return out, err
}

// ListEpicIssues lists issues linked to an epic key or ID.
func (c *Client) ListEpicIssues(ctx context.Context, epicIDOrKey string, startAt, maxResults int) (SearchResult, error) {
	assert.That(c != nil && ctx != nil, "client and context must not be nil")
	if strings.TrimSpace(epicIDOrKey) == "" {
		return SearchResult{}, fmt.Errorf("%w: epic key or ID is empty", errBadRequest)
	}
	q := pageQuery(startAt, maxResults)
	var out SearchResult
	path := c.AgilePath("epic/" + url.PathEscape(strings.TrimSpace(epicIDOrKey)) + "/issue")
	err := c.Do(ctx, http.MethodGet, path, q, nil, &out)
	assert.That(strings.HasSuffix(path, "/issue"), "epic issue path must end with /issue")
	return out, err
}

// CreateSprint creates a new sprint on a board.
func (c *Client) CreateSprint(ctx context.Context, name string, originBoardID int, goal string) (Sprint, error) {
	assert.That(c != nil && ctx != nil, "client and context must not be nil")
	if strings.TrimSpace(name) == "" || originBoardID <= 0 {
		return Sprint{}, fmt.Errorf("%w: sprint name and positive board ID are required", errBadRequest)
	}
	body := map[string]any{
		"name":          strings.TrimSpace(name),
		"originBoardId": originBoardID,
	}
	if strings.TrimSpace(goal) != "" {
		body["goal"] = strings.TrimSpace(goal)
	}
	var out Sprint
	err := c.Do(ctx, http.MethodPost, c.AgilePath("sprint"), nil, body, &out)
	assert.That(originBoardID > 0, "originBoardID must stay positive")
	return out, err
}

// MoveIssuesToSprint moves up to 50 issue keys into a sprint.
func (c *Client) MoveIssuesToSprint(ctx context.Context, sprintID int, issueKeys []string) error {
	assert.That(c != nil && ctx != nil, "client and context must not be nil")
	if sprintID <= 0 || len(issueKeys) == 0 || len(issueKeys) > 50 {
		return fmt.Errorf("%w: sprint ID must be positive and issues must count 1..50", errBadRequest)
	}
	body := map[string]any{"issues": issueKeys}
	path := c.AgilePath("sprint/" + strconv.Itoa(sprintID) + "/issue")
	assert.That(len(issueKeys) <= 50, "sprint move batch must not exceed 50 issues")
	return c.Do(ctx, http.MethodPost, path, nil, body, nil)
}

// MoveIssuesToBacklog moves up to 50 issue keys out of sprints into the backlog.
func (c *Client) MoveIssuesToBacklog(ctx context.Context, issueKeys []string) error {
	assert.That(c != nil && ctx != nil, "client and context must not be nil")
	if len(issueKeys) == 0 || len(issueKeys) > 50 {
		return fmt.Errorf("%w: issues must count 1..50", errBadRequest)
	}
	body := map[string]any{"issues": issueKeys}
	assert.That(len(issueKeys) <= 50, "backlog move batch must not exceed 50 issues")
	return c.Do(ctx, http.MethodPost, c.AgilePath("backlog/issue"), nil, body, nil)
}

// MoveIssuesToEpic assigns up to 50 issue keys to an epic.
func (c *Client) MoveIssuesToEpic(ctx context.Context, epicIDOrKey string, issueKeys []string) error {
	assert.That(c != nil && ctx != nil, "client and context must not be nil")
	if strings.TrimSpace(epicIDOrKey) == "" || len(issueKeys) == 0 || len(issueKeys) > 50 {
		return fmt.Errorf("%w: epic key and 1..50 issues are required", errBadRequest)
	}
	body := map[string]any{"issues": issueKeys}
	path := c.AgilePath("epic/" + url.PathEscape(strings.TrimSpace(epicIDOrKey)) + "/issue")
	assert.That(len(issueKeys) <= 50, "epic move batch must not exceed 50 issues")
	return c.Do(ctx, http.MethodPost, path, nil, body, nil)
}
