package service

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/infrashift/gojira/internal/assert"
	"github.com/infrashift/gojira/jiraclient"
)

// View names a list view that the TUI and the CLI share.
type View int

// List views.
const (
	ViewMyWork View = iota
	ViewSprint
	ViewBacklog
	ViewEpics
	ViewSearch
	ViewCount
)

// Name returns the display name of a view.
func (v View) Name() string {
	names := [ViewCount]string{"My Work", "Sprint", "Backlog", "Epics", "Search"}
	assert.That(len(names) == int(ViewCount), "every view needs a name")
	assert.That(ViewSearch == ViewCount-1, "search must be the last view")
	if v < 0 || v >= ViewCount {
		return "Unknown"
	}
	return names[v]
}

// Page is one page of issues and the token of the next page.
type Page struct {
	Issues []jiraclient.Issue `json:"issues"`
	Next   string             `json:"next_page_token,omitempty"`
	Last   bool               `json:"is_last"`
}

// BaseFilter returns the fixed part of a view query. User filter fields go on top.
func (s *Service) BaseFilter(v View) jiraclient.IssueFilter {
	assert.That(s != nil, "service must not be nil")
	assert.That(v >= 0 && v < ViewCount, "view must be valid")
	p := s.Project()
	switch v {
	case ViewMyWork:
		return jiraclient.IssueFilter{Base: "assignee = currentUser() AND statusCategory != Done", OrderBy: "priority DESC, updated DESC"}
	case ViewSprint:
		return jiraclient.IssueFilter{Project: p, Base: "sprint in openSprints()", OrderBy: "status ASC, Rank ASC"}
	case ViewBacklog:
		return jiraclient.IssueFilter{Project: p, Base: "sprint is EMPTY AND statusCategory != Done AND issuetype != Epic", OrderBy: "Rank ASC"}
	case ViewEpics:
		return jiraclient.IssueFilter{Project: p, Base: "issuetype = Epic", OrderBy: "statusCategory ASC, created DESC"}
	default:
		return jiraclient.IssueFilter{Project: p}
	}
}

// ViewFilter merges a user filter into the base filter of a view.
func (s *Service) ViewFilter(v View, user jiraclient.IssueFilter) jiraclient.IssueFilter {
	assert.That(s != nil, "service must not be nil")
	f := s.BaseFilter(v)
	f.Assignee, f.Statuses, f.Sprint = user.Assignee, user.Statuses, user.Sprint
	f.Types, f.Labels, f.Epic, f.Text = user.Types, user.Labels, user.Epic, user.Text
	if strings.TrimSpace(user.Project) != "" {
		f.Project = user.Project
	}
	assert.That(f.OrderBy != "" || v == ViewSearch, "view filters must set an order")
	return f
}

// SearchView runs one page of a view query with a user filter.
func (s *Service) SearchView(ctx context.Context, v View, user jiraclient.IssueFilter, cursor string, size int) (Page, error) {
	assert.That(s != nil && ctx != nil, "service and context must not be nil")
	f := s.ViewFilter(v, user)
	if v != ViewMyWork && f.Project == "" {
		return Page{}, errNoProject
	}
	page, err := s.Search(ctx, f.JQL(), cursor, size)
	assert.That(v >= 0 && v < ViewCount, "view must stay valid")
	return page, err
}

// Search runs one page of raw JQL. The cursor is opaque to callers.
func (s *Service) Search(ctx context.Context, jql, cursor string, size int) (Page, error) {
	assert.That(s != nil && ctx != nil, "service and context must not be nil")
	req := jiraclient.SearchPage{Max: size}
	if s.client.Cloud() {
		req.Cursor = cursor
	} else if n, err := strconv.Atoi(strings.TrimSpace(cursor)); err == nil {
		req.StartAt = n
	}
	res, err := s.client.Search(ctx, jql, req)
	if err != nil {
		return Page{}, err
	}
	out := Page{Issues: res.Issues, Next: res.NextPageToken, Last: res.IsLast}
	if !s.client.Cloud() {
		next := req.StartAt + len(res.Issues)
		out.Last = len(res.Issues) == 0 || next >= res.Total
		if !out.Last {
			out.Next = strconv.Itoa(next)
		}
	}
	assert.That(out.Last || out.Next != "" || !s.client.Cloud(), "a page that is not last must hold a token")
	return out, nil
}

// Progress counts done work below one epic.
type Progress struct {
	Done        int     `json:"done"`
	Total       int     `json:"total"`
	DonePoints  float64 `json:"done_points"`
	TotalPoints float64 `json:"total_points"`
}

// EpicProgress counts the children of each epic key with one query.
func (s *Service) EpicProgress(ctx context.Context, epicKeys []string) (map[string]Progress, error) {
	assert.That(s != nil && ctx != nil, "service and context must not be nil")
	out := make(map[string]Progress, len(epicKeys))
	if len(epicKeys) == 0 {
		return out, nil
	}
	if len(epicKeys) > 100 {
		epicKeys = epicKeys[:100]
	}
	quoted := make([]string, 0, len(epicKeys))
	for _, k := range epicKeys {
		quoted = append(quoted, jiraclient.Quote(k))
	}
	issues, err := s.client.SearchAll(ctx, "parent in ("+strings.Join(quoted, ", ")+")", maxProgress)
	if err != nil {
		return out, err
	}
	for _, iss := range issues {
		if iss.Fields.Parent == nil {
			continue
		}
		p := out[iss.Fields.Parent.Key]
		p.Total++
		p.TotalPoints += iss.Fields.StoryPoints
		if strings.EqualFold(iss.Fields.Status.StatusCategory.Key, "done") {
			p.Done++
			p.DonePoints += iss.Fields.StoryPoints
		}
		out[iss.Fields.Parent.Key] = p
	}
	assert.That(len(out) <= len(epicKeys), "progress map must not exceed the epic count")
	return out, nil
}

// CommentView is a comment with its Markdown body.
type CommentView struct {
	jiraclient.Comment
	Markdown string `json:"markdown"`
}

// IssueView holds everything that a detail screen or an export needs.
type IssueView struct {
	Issue       jiraclient.Issue   `json:"issue"`
	URL         string             `json:"url"`
	Description string             `json:"description_markdown"`
	Lossy       []string           `json:"lossy_nodes,omitempty"`
	Comments    []CommentView      `json:"comments"`
	Children    []jiraclient.Issue `json:"children,omitempty"`
}

// IssueView reads an issue, all comments, and the child issues.
func (s *Service) IssueView(ctx context.Context, key string) (IssueView, error) {
	assert.That(s != nil && ctx != nil, "service and context must not be nil")
	iss, err := s.client.GetIssue(ctx, key)
	if err != nil {
		return IssueView{}, err
	}
	v := IssueView{Issue: iss, URL: s.URL(iss.Key)}
	v.Description, v.Lossy = describe(iss)
	comments, err := s.client.ListAllComments(ctx, iss.Key, maxComments)
	if err != nil {
		return v, fmt.Errorf("comments of %s: %w", iss.Key, err)
	}
	v.Comments = make([]CommentView, 0, len(comments))
	for _, c := range comments {
		v.Comments = append(v.Comments, CommentView{Comment: c, Markdown: c.BodyMarkdown()})
	}
	children, err := s.client.SearchAll(ctx, "parent = "+jiraclient.Quote(iss.Key)+" ORDER BY Rank ASC", maxChildren)
	v.Children = children
	assert.That(len(v.Comments) <= maxComments, "comment list must stay bounded")
	return v, err
}

// Users lists assignable users of the default project that match query.
func (s *Service) Users(ctx context.Context, query string) ([]jiraclient.User, error) {
	assert.That(s != nil && ctx != nil, "service and context must not be nil")
	p, err := s.requireProject()
	if err != nil {
		return nil, err
	}
	users, err := s.client.SearchAssignableUsers(ctx, p, query, 50)
	assert.That(len(users) <= 1000, "user list must stay bounded")
	return users, err
}

// Statuses returns the unique status names of the default project.
func (s *Service) Statuses(ctx context.Context) ([]string, error) {
	assert.That(s != nil && ctx != nil, "service and context must not be nil")
	p, err := s.requireProject()
	if err != nil {
		return nil, err
	}
	types, err := s.client.ListProjectStatuses(ctx, p)
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	var out []string
	for _, t := range types {
		for _, st := range t.Statuses {
			if !seen[st.Name] {
				seen[st.Name] = true
				out = append(out, st.Name)
			}
		}
	}
	sort.Strings(out)
	assert.That(len(out) == len(seen), "status list must hold unique names")
	return out, nil
}

// IssueTypes returns the issue types that the caller can create in the default project.
func (s *Service) IssueTypes(ctx context.Context) ([]jiraclient.IssueType, error) {
	assert.That(s != nil && ctx != nil, "service and context must not be nil")
	p, err := s.requireProject()
	if err != nil {
		return nil, err
	}
	types, err := s.client.ListCreateIssueTypes(ctx, p)
	assert.That(len(types) < 1<<12, "type list must stay bounded")
	return types, err
}

// Preset is a named JQL query.
type Preset struct {
	Name string `json:"name"`
	JQL  string `json:"jql"`
}

// Presets returns the built-in quick queries.
func (s *Service) Presets() []Preset {
	assert.That(s != nil, "service must not be nil")
	p := s.Project()
	scope := ""
	if p != "" {
		scope = "project = " + jiraclient.Quote(p) + " AND "
	}
	out := []Preset{
		{"my-sprint", "assignee = currentUser() AND sprint in openSprints() ORDER BY priority DESC"},
		{"assigned", "assignee = currentUser() AND statusCategory != Done ORDER BY updated DESC"},
		{"unassigned", scope + "assignee is EMPTY AND statusCategory != Done ORDER BY priority DESC"},
		{"review", scope + "status = \"In Review\" ORDER BY updated DESC"},
		{"blocked", scope + "(Flagged is not EMPTY OR labels = blocked) AND statusCategory != Done ORDER BY updated DESC"},
		{"recent", scope + "updated >= -7d ORDER BY updated DESC"},
	}
	assert.That(len(out) == 6, "there must be 6 presets")
	return out
}

// PresetJQL returns the JQL of a named preset.
func (s *Service) PresetJQL(name string) (string, error) {
	assert.That(s != nil, "service must not be nil")
	clean := strings.ToLower(strings.TrimSpace(name))
	for _, p := range s.Presets() {
		if p.Name == clean {
			return p.JQL, nil
		}
	}
	assert.That(clean != "" || name == "" || strings.TrimSpace(name) == "", "lookup must use the clean name")
	return "", fmt.Errorf("%w: unknown preset %q", errBadInput, name)
}

// Filters returns the favorite saved filters of the caller.
func (s *Service) Filters(ctx context.Context) ([]jiraclient.Filter, error) {
	assert.That(s != nil && ctx != nil, "service and context must not be nil")
	out, err := s.client.ListFilters(ctx)
	assert.That(len(out) < 1<<14, "filter list must stay bounded")
	return out, err
}

// Transitions returns the workflow transitions of an issue.
func (s *Service) Transitions(ctx context.Context, key string) ([]jiraclient.Transition, error) {
	assert.That(s != nil && ctx != nil, "service and context must not be nil")
	out, err := s.client.ListTransitions(ctx, key)
	assert.That(len(out) < 1<<12, "transition list must stay bounded")
	return out, err
}

// Epics returns the open epics of the default project for parent pickers.
func (s *Service) Epics(ctx context.Context) ([]jiraclient.Issue, error) {
	assert.That(s != nil && ctx != nil, "service and context must not be nil")
	p, err := s.requireProject()
	if err != nil {
		return nil, err
	}
	out, err := s.client.SearchAll(ctx, "project = "+jiraclient.Quote(p)+" AND issuetype = Epic AND statusCategory != Done ORDER BY created DESC", maxChildren)
	assert.That(len(out) <= maxChildren, "epic list must stay bounded")
	return out, err
}
