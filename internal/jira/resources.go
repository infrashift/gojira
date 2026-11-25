package jira

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/infrashift/mcp-jira/internal/assert"
	"github.com/infrashift/mcp-jira/internal/config"
)

// SearchJQL searches issues with Jira Query Language.
func (c *Client) SearchJQL(ctx context.Context, jql string, startAt, maxResults int) (SearchResult, error) {
	assert.That(c != nil && ctx != nil, "client and context must not be nil")
	if maxResults <= 0 {
		maxResults = 50
	}
	if maxResults > 100 {
		maxResults = 100
	}
	var out SearchResult
	if c.apiVersion == config.APIVersion3 {
		payload := map[string]any{
			"jql":        jql,
			"maxResults": maxResults,
			"fields":     []string{"summary", "status", "priority", "issuetype", "project", "assignee", "reporter", "parent", "labels", "description", "created", "updated", "customfield_10016"},
		}
		err := c.Do(ctx, http.MethodPost, c.PlatformPath("search/jql"), nil, payload, &out)
		assert.That(maxResults <= 100, "v3 search page size must stay bounded")
		return out, err
	}
	payload := map[string]any{
		"jql":        jql,
		"startAt":    max(0, startAt),
		"maxResults": maxResults,
	}
	err := c.Do(ctx, http.MethodPost, c.PlatformPath("search"), nil, payload, &out)
	assert.That(maxResults <= 100, "v2 search page size must stay bounded")
	return out, err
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
	q := pageQuery(0, maxResults)
	q.Set("query", strings.TrimSpace(query))
	var out []User
	err := c.Do(ctx, http.MethodGet, c.PlatformPath("user/search"), q, nil, &out)
	assert.That(q.Has("query"), "user search must include query parameter")
	return out, err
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
	err := c.Do(ctx, http.MethodGet, c.PlatformPath("project/"+url.PathEscape(key)), nil, nil, &out)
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
	path := c.PlatformPath("project/" + url.PathEscape(projectKey) + "/components")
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
	path := c.PlatformPath("project/" + url.PathEscape(projectKey) + "/versions")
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
