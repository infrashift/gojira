package jiraclient

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/infrashift/gojira/jiraclient/internal/assert"
)

// SearchPage selects one page of a JQL search. Jira Cloud pages with Cursor.
// Jira Server pages with StartAt. Empty Fields selects the list view fields.
type SearchPage struct {
	Cursor  string
	StartAt int
	Max     int
	Fields  []string
}

const (
	maxSearchPage  = 100
	maxSearchPages = 50
)

// SearchJQL searches one page of issues with Jira Query Language.
func (c *Client) SearchJQL(ctx context.Context, jql string, startAt, maxResults int) (SearchResult, error) {
	assert.That(c != nil && ctx != nil, "client and context must not be nil")
	res, err := c.Search(ctx, jql, SearchPage{StartAt: startAt, Max: maxResults})
	assert.That(len(res.Issues) <= maxSearchPage, "search page must stay bounded")
	return res, err
}

// Search runs one page of a JQL search. It uses /search/jql on Jira Cloud.
func (c *Client) Search(ctx context.Context, jql string, page SearchPage) (SearchResult, error) {
	assert.That(c != nil && ctx != nil, "client and context must not be nil")
	clean := strings.TrimSpace(jql)
	if clean == "" {
		return SearchResult{}, fmt.Errorf("%w: JQL is empty", errBadRequest)
	}
	size := page.Max
	if size <= 0 {
		size = 50
	}
	size = min(size, maxSearchPage)
	fields := page.Fields
	if len(fields) == 0 {
		fields = c.searchFields()
	}
	payload := map[string]any{"jql": clean, "maxResults": size, "fields": fields}
	path := c.PlatformPath("search")
	if c.cloud {
		path = c.PlatformPath("search/jql")
		if t := strings.TrimSpace(page.Cursor); t != "" {
			payload["nextPageToken"] = t
		}
	} else {
		payload["startAt"] = max(0, page.StartAt)
	}
	var out SearchResult
	if err := c.Do(ctx, http.MethodPost, path, nil, payload, &out); err != nil {
		return SearchResult{}, err
	}
	out.IsLast = out.IsLast || out.NextPageToken == "" && c.cloud
	c.decorate(out.Issues)
	assert.That(size <= maxSearchPage, "search page size must stay bounded")
	return out, nil
}

// SearchAll follows search pages until limit issues or the last page.
func (c *Client) SearchAll(ctx context.Context, jql string, limit int) ([]Issue, error) {
	assert.That(c != nil && ctx != nil, "client and context must not be nil")
	assert.That(limit > 0 && limit <= maxSearchPage*maxSearchPages, "search limit must stay bounded")
	out := make([]Issue, 0, min(limit, maxSearchPage))
	page := SearchPage{Max: min(limit, maxSearchPage)}
	for i := 0; i < maxSearchPages && len(out) < limit; i++ {
		res, err := c.Search(ctx, jql, page)
		if err != nil {
			return out, err
		}
		out = append(out, res.Issues...)
		if len(res.Issues) == 0 || res.IsLast || (!c.cloud && len(out) >= res.Total) {
			break
		}
		page.Cursor, page.StartAt = res.NextPageToken, len(out)
		page.Max = min(limit-len(out), maxSearchPage)
	}
	if len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

// GetMyself fetches the authenticated Jira user profile.
func (c *Client) GetMyself(ctx context.Context) (User, error) {
	assert.That(c != nil && ctx != nil, "client and context must not be nil")
	var out User
	err := c.Do(ctx, http.MethodGet, c.PlatformPath("myself"), nil, nil, &out)
	assert.That(c.apiVersion == "3" || c.apiVersion == "2", "apiVersion must stay valid")
	return out, err
}

// SearchUsers searches users by display name, email, or query string.
func (c *Client) SearchUsers(ctx context.Context, query string, maxResults int) ([]User, error) {
	assert.That(c != nil && ctx != nil, "client and context must not be nil")
	clean := strings.TrimSpace(query)
	if clean == "" {
		return nil, fmt.Errorf("%w: user query is empty", errBadRequest)
	}
	q := pageQuery(0, maxResults)
	q.Set(c.userQueryParam(), clean)
	var out []User
	err := c.Do(ctx, http.MethodGet, c.PlatformPath("user/search"), q, nil, &out)
	assert.That(len(q) > 0, "user search must include a query parameter")
	return out, err
}

// SearchAssignableUsers lists users that can take issues in projectKey.
// An empty query lists the first assignable users.
func (c *Client) SearchAssignableUsers(ctx context.Context, projectKey, query string, maxResults int) ([]User, error) {
	assert.That(c != nil && ctx != nil, "client and context must not be nil")
	project := strings.TrimSpace(projectKey)
	if project == "" {
		return nil, fmt.Errorf("%w: project key is empty", errBadRequest)
	}
	q := pageQuery(0, maxResults)
	q.Set("project", project)
	if clean := strings.TrimSpace(query); clean != "" {
		q.Set(c.userQueryParam(), clean)
	}
	var out []User
	err := c.Do(ctx, http.MethodGet, c.PlatformPath("user/assignable/search"), q, nil, &out)
	assert.That(q.Has("project"), "assignable search must include project")
	return out, err
}

func (c *Client) userQueryParam() string {
	assert.That(c != nil, "client must not be nil")
	if c.cloud {
		return "query"
	}
	assert.That(!c.cloud, "server mode must use username")
	return "username"
}

// ListProjectStatuses returns the workflow statuses of each issue type in a project.
func (c *Client) ListProjectStatuses(ctx context.Context, projectKey string) ([]IssueTypeStatuses, error) {
	assert.That(c != nil && ctx != nil, "client and context must not be nil")
	project := strings.TrimSpace(projectKey)
	if project == "" {
		return nil, fmt.Errorf("%w: project key is empty", errBadRequest)
	}
	var out []IssueTypeStatuses
	path := c.PlatformPath("project/" + url.PathEscape(project) + "/statuses")
	err := c.Do(ctx, http.MethodGet, path, nil, nil, &out)
	assert.That(strings.HasSuffix(path, "/statuses"), "statuses path must end with /statuses")
	return out, err
}

// ListCreateIssueTypes returns the issue types that the caller can create in a project.
func (c *Client) ListCreateIssueTypes(ctx context.Context, projectKey string) ([]IssueType, error) {
	assert.That(c != nil && ctx != nil, "client and context must not be nil")
	project := strings.TrimSpace(projectKey)
	if project == "" {
		return nil, fmt.Errorf("%w: project key is empty", errBadRequest)
	}
	var resp struct {
		IssueTypes []IssueType `json:"issueTypes"`
		Values     []IssueType `json:"values"`
	}
	path := c.PlatformPath("issue/createmeta/" + url.PathEscape(project) + "/issuetypes")
	if err := c.Do(ctx, http.MethodGet, path, nil, nil, &resp); err != nil {
		return nil, err
	}
	if len(resp.IssueTypes) == 0 {
		resp.IssueTypes = resp.Values
	}
	assert.That(strings.HasSuffix(path, "/issuetypes"), "createmeta path must end with /issuetypes")
	return resp.IssueTypes, nil
}

// ListProjects returns projects visible to the caller.
func (c *Client) ListProjects(ctx context.Context) ([]Project, error) {
	assert.That(c != nil && ctx != nil, "client and context must not be nil")
	var out []Project
	err := c.Do(ctx, http.MethodGet, c.PlatformPath("project"), nil, nil, &out)
	assert.That(c.baseURL != "", "baseURL must not be empty")
	return out, err
}

// GetProject fetches one project by key or ID.
func (c *Client) GetProject(ctx context.Context, key string) (Project, error) {
	assert.That(c != nil && ctx != nil, "client and context must not be nil")
	if strings.TrimSpace(key) == "" {
		return Project{}, fmt.Errorf("%w: project key is empty", errBadRequest)
	}
	var out Project
	err := c.Do(ctx, http.MethodGet, c.PlatformPath("project/"+url.PathEscape(strings.TrimSpace(key))), nil, nil, &out)
	assert.That(strings.TrimSpace(key) != "", "project key must not be empty")
	return out, err
}

// ListComponents returns components of a project.
func (c *Client) ListComponents(ctx context.Context, projectKey string) ([]Component, error) {
	assert.That(c != nil && ctx != nil, "client and context must not be nil")
	if strings.TrimSpace(projectKey) == "" {
		return nil, fmt.Errorf("%w: project key is empty", errBadRequest)
	}
	var out []Component
	path := c.PlatformPath("project/" + url.PathEscape(strings.TrimSpace(projectKey)) + "/components")
	err := c.Do(ctx, http.MethodGet, path, nil, nil, &out)
	assert.That(strings.HasSuffix(path, "/components"), "components path must end with /components")
	return out, err
}

// ListVersions returns release versions of a project.
func (c *Client) ListVersions(ctx context.Context, projectKey string) ([]Version, error) {
	assert.That(c != nil && ctx != nil, "client and context must not be nil")
	if strings.TrimSpace(projectKey) == "" {
		return nil, fmt.Errorf("%w: project key is empty", errBadRequest)
	}
	var out []Version
	path := c.PlatformPath("project/" + url.PathEscape(strings.TrimSpace(projectKey)) + "/versions")
	err := c.Do(ctx, http.MethodGet, path, nil, nil, &out)
	assert.That(strings.HasSuffix(path, "/versions"), "versions path must end with /versions")
	return out, err
}

// ListFields returns all system and custom fields in Jira.
func (c *Client) ListFields(ctx context.Context) ([]Field, error) {
	assert.That(c != nil && ctx != nil, "client and context must not be nil")
	var out []Field
	err := c.Do(ctx, http.MethodGet, c.PlatformPath("field"), nil, nil, &out)
	assert.That(c.baseURL != "", "baseURL must not be empty")
	return out, err
}

// ListIssueTypes returns all global issue types.
func (c *Client) ListIssueTypes(ctx context.Context) ([]IssueType, error) {
	assert.That(c != nil && ctx != nil, "client and context must not be nil")
	var out []IssueType
	err := c.Do(ctx, http.MethodGet, c.PlatformPath("issuetype"), nil, nil, &out)
	assert.That(c.baseURL != "", "baseURL must not be empty")
	return out, err
}

// ListPriorities returns all configured issue priorities.
func (c *Client) ListPriorities(ctx context.Context) ([]Priority, error) {
	assert.That(c != nil && ctx != nil, "client and context must not be nil")
	var out []Priority
	err := c.Do(ctx, http.MethodGet, c.PlatformPath("priority"), nil, nil, &out)
	assert.That(c.baseURL != "", "baseURL must not be empty")
	return out, err
}

// ListStatuses returns all workflow statuses.
func (c *Client) ListStatuses(ctx context.Context) ([]Status, error) {
	assert.That(c != nil && ctx != nil, "client and context must not be nil")
	var out []Status
	err := c.Do(ctx, http.MethodGet, c.PlatformPath("status"), nil, nil, &out)
	assert.That(c.baseURL != "", "baseURL must not be empty")
	return out, err
}

// ListResolutions returns all issue resolutions.
func (c *Client) ListResolutions(ctx context.Context) ([]Resolution, error) {
	assert.That(c != nil && ctx != nil, "client and context must not be nil")
	var out []Resolution
	err := c.Do(ctx, http.MethodGet, c.PlatformPath("resolution"), nil, nil, &out)
	assert.That(c.baseURL != "", "baseURL must not be empty")
	return out, err
}

// ListFilters returns the user favorite saved JQL filters.
func (c *Client) ListFilters(ctx context.Context) ([]Filter, error) {
	assert.That(c != nil && ctx != nil, "client and context must not be nil")
	var out []Filter
	err := c.Do(ctx, http.MethodGet, c.PlatformPath("filter/favourite"), nil, nil, &out)
	assert.That(c.baseURL != "", "baseURL must not be empty")
	return out, err
}

// ListDashboards returns dashboards visible to the caller.
func (c *Client) ListDashboards(ctx context.Context) ([]Dashboard, error) {
	assert.That(c != nil && ctx != nil, "client and context must not be nil")
	var resp struct {
		Dashboards []Dashboard `json:"dashboards"`
	}
	err := c.Do(ctx, http.MethodGet, c.PlatformPath("dashboard"), nil, nil, &resp)
	assert.That(c.baseURL != "", "baseURL must not be empty")
	return resp.Dashboards, err
}

// GetServerInfo fetches Jira instance version and host metadata.
func (c *Client) GetServerInfo(ctx context.Context) (ServerInfo, error) {
	assert.That(c != nil && ctx != nil, "client and context must not be nil")
	var out ServerInfo
	err := c.Do(ctx, http.MethodGet, c.PlatformPath("serverInfo"), nil, nil, &out)
	assert.That(c.baseURL != "", "baseURL must not be empty")
	return out, err
}
