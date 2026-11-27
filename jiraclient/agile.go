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

// ListAllBoards lists the boards of a project, or of all projects when
// projectKey is empty. It follows up to 20 pages of 50 boards.
func (c *Client) ListAllBoards(ctx context.Context, projectKey string) ([]Board, error) {
	assert.That(c != nil && ctx != nil, "client and context must not be nil")
	var all []Board
	for page := 0; page < maxAgilePages; page++ {
		res, err := c.ListBoards(ctx, projectKey, len(all), maxAgileBatch)
		if err != nil {
			return all, err
		}
		all = append(all, res.Values...)
		if res.IsLast || len(res.Values) < maxAgileBatch {
			break
		}
	}
	assert.That(len(all) <= maxAgilePages*maxAgileBatch, "board list must stay bounded")
	return all, nil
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

const (
	maxAgileBatch = 50
	maxAgilePages = 20
)

// ListBoardSprints lists all sprints of a board, filtered by optional state
// (active, future, closed). It follows up to 20 pages of 50 sprints.
func (c *Client) ListBoardSprints(ctx context.Context, boardID int, state string) (SprintList, error) {
	assert.That(c != nil && ctx != nil, "client and context must not be nil")
	var all SprintList
	for page := 0; page < maxAgilePages; page++ {
		res, err := c.ListBoardSprintsPage(ctx, boardID, state, len(all.Values), maxAgileBatch)
		if err != nil {
			return all, err
		}
		all.Values = append(all.Values, res.Values...)
		if res.IsLast || len(res.Values) < maxAgileBatch {
			break
		}
	}
	all.IsLast, all.MaxResults = true, len(all.Values)
	assert.That(len(all.Values) <= maxAgilePages*maxAgileBatch, "sprint list must stay bounded")
	return all, nil
}

// ListBoardSprintsPage lists one page of sprints for a board.
func (c *Client) ListBoardSprintsPage(ctx context.Context, boardID int, state string, startAt, maxResults int) (SprintList, error) {
	assert.That(c != nil && ctx != nil, "client and context must not be nil")
	if boardID <= 0 {
		return SprintList{}, fmt.Errorf("%w: board ID must be positive", errBadRequest)
	}
	q := pageQuery(startAt, maxResults)
	if strings.TrimSpace(state) != "" {
		q.Set("state", strings.TrimSpace(state))
	}
	var out SprintList
	err := c.Do(ctx, http.MethodGet, c.AgilePath("board/"+strconv.Itoa(boardID)+"/sprint"), q, nil, &out)
	assert.That(boardID > 0, "boardID must stay positive")
	return out, err
}

func (c *Client) agileIssueQuery(startAt, maxResults int) url.Values {
	assert.That(c != nil, "client must not be nil")
	q := pageQuery(startAt, maxResults)
	q.Set("fields", strings.Join(c.searchFields(), ","))
	assert.That(q.Has("fields"), "agile issue query must limit fields")
	return q
}

// ListSprintIssues lists issues assigned to a sprint.
func (c *Client) ListSprintIssues(ctx context.Context, sprintID int, startAt, maxResults int) (SearchResult, error) {
	assert.That(c != nil && ctx != nil, "client and context must not be nil")
	if sprintID <= 0 {
		return SearchResult{}, fmt.Errorf("%w: sprint ID must be positive", errBadRequest)
	}
	q := c.agileIssueQuery(startAt, maxResults)
	var out SearchResult
	err := c.Do(ctx, http.MethodGet, c.AgilePath("sprint/"+strconv.Itoa(sprintID)+"/issue"), q, nil, &out)
	c.decorate(out.Issues)
	assert.That(sprintID > 0, "sprintID must stay positive")
	return out, err
}

// ListBoardBacklog lists backlog issues for a board.
func (c *Client) ListBoardBacklog(ctx context.Context, boardID int, startAt, maxResults int) (SearchResult, error) {
	assert.That(c != nil && ctx != nil, "client and context must not be nil")
	if boardID <= 0 {
		return SearchResult{}, fmt.Errorf("%w: board ID must be positive", errBadRequest)
	}
	q := c.agileIssueQuery(startAt, maxResults)
	var out SearchResult
	err := c.Do(ctx, http.MethodGet, c.AgilePath("board/"+strconv.Itoa(boardID)+"/backlog"), q, nil, &out)
	c.decorate(out.Issues)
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
	q := c.agileIssueQuery(startAt, maxResults)
	var out SearchResult
	path := c.AgilePath("epic/" + url.PathEscape(strings.TrimSpace(epicIDOrKey)) + "/issue")
	err := c.Do(ctx, http.MethodGet, path, q, nil, &out)
	c.decorate(out.Issues)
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

// MoveIssuesToSprint moves issue keys into a sprint in batches of 50.
func (c *Client) MoveIssuesToSprint(ctx context.Context, sprintID int, issueKeys []string) error {
	assert.That(c != nil && ctx != nil, "client and context must not be nil")
	if sprintID <= 0 {
		return fmt.Errorf("%w: sprint ID must be positive", errBadRequest)
	}
	path := c.AgilePath("sprint/" + strconv.Itoa(sprintID) + "/issue")
	assert.That(strings.HasSuffix(path, "/issue"), "sprint path must end with /issue")
	return c.moveInBatches(ctx, path, issueKeys)
}

// MoveIssuesToBacklog moves issue keys out of sprints into the backlog in batches of 50.
func (c *Client) MoveIssuesToBacklog(ctx context.Context, issueKeys []string) error {
	assert.That(c != nil && ctx != nil, "client and context must not be nil")
	path := c.AgilePath("backlog/issue")
	assert.That(strings.HasSuffix(path, "/issue"), "backlog path must end with /issue")
	return c.moveInBatches(ctx, path, issueKeys)
}

// MoveIssuesToEpic assigns issue keys to an epic in batches of 50.
func (c *Client) MoveIssuesToEpic(ctx context.Context, epicIDOrKey string, issueKeys []string) error {
	assert.That(c != nil && ctx != nil, "client and context must not be nil")
	if strings.TrimSpace(epicIDOrKey) == "" {
		return fmt.Errorf("%w: epic key is empty", errBadRequest)
	}
	path := c.AgilePath("epic/" + url.PathEscape(strings.TrimSpace(epicIDOrKey)) + "/issue")
	assert.That(strings.HasSuffix(path, "/issue"), "epic path must end with /issue")
	return c.moveInBatches(ctx, path, issueKeys)
}

func (c *Client) moveInBatches(ctx context.Context, path string, issueKeys []string) error {
	assert.That(c != nil && ctx != nil, "client and context must not be nil")
	keys := cleanKeys(issueKeys)
	if len(keys) == 0 || len(keys) > maxAgileBatch*maxAgilePages {
		return fmt.Errorf("%w: issues must count 1..%d", errBadRequest, maxAgileBatch*maxAgilePages)
	}
	for start := 0; start < len(keys); start += maxAgileBatch {
		end := min(start+maxAgileBatch, len(keys))
		body := map[string]any{"issues": keys[start:end]}
		if err := c.Do(ctx, http.MethodPost, path, nil, body, nil); err != nil {
			return fmt.Errorf("move issues %d..%d: %w", start+1, end, err)
		}
	}
	assert.That(len(keys) > 0, "moved keys must not be empty")
	return nil
}

func cleanKeys(keys []string) []string {
	assert.That(len(keys) < 1<<20, "key list must stay bounded")
	out := make([]string, 0, len(keys))
	for _, k := range keys {
		if v := strings.TrimSpace(k); v != "" {
			out = append(out, v)
		}
	}
	assert.That(len(out) <= len(keys), "clean keys must not grow")
	return out
}
