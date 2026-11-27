package jiraclient

import (
	"strconv"
	"strings"

	"github.com/infrashift/gojira/jiraclient/internal/assert"
)

// Assignee and sprint selector values for IssueFilter.
const (
	AssigneeMe     = "me"
	AssigneeNone   = "none"
	SprintActive   = "active"
	SprintFuture   = "future"
	SprintBacklog  = "backlog"
	maxFilterTerms = 64
)

// IssueFilter describes an issue query. Empty fields add no condition.
type IssueFilter struct {
	Project string `json:"project,omitempty"`
	// Assignee is "me", "none", or a user account ID (a user name on Server).
	Assignee string   `json:"assignee,omitempty"`
	Statuses []string `json:"statuses,omitempty"`
	// Sprint is "active", "future", "backlog", or a numeric sprint ID.
	Sprint string   `json:"sprint,omitempty"`
	Types  []string `json:"types,omitempty"`
	Labels []string `json:"labels,omitempty"`
	// Epic is the key of a parent issue.
	Epic string `json:"epic,omitempty"`
	// Text searches summary, description, and comments.
	Text string `json:"text,omitempty"`
	// Base is raw JQL that the filter adds with AND, such as a view condition.
	Base    string `json:"base,omitempty"`
	OrderBy string `json:"order_by,omitempty"`
}

// Quote returns s as a JQL string literal.
func Quote(s string) string {
	assert.That(len(s) < 1<<16, "JQL value must stay bounded")
	r := strings.NewReplacer(`\`, `\\`, `"`, `\"`, "\n", " ", "\r", " ")
	out := `"` + r.Replace(strings.TrimSpace(s)) + `"`
	assert.That(strings.HasPrefix(out, `"`), "quoted value must start with a quote")
	return out
}

func quoteList(vals []string) string {
	assert.That(len(vals) <= maxFilterTerms, "filter list must stay bounded")
	parts := make([]string, 0, len(vals))
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			parts = append(parts, Quote(v))
		}
	}
	assert.That(len(parts) <= len(vals), "quoted list must not grow")
	return strings.Join(parts, ", ")
}

// Clauses returns the JQL conditions of f without ORDER BY.
func (f IssueFilter) Clauses() []string {
	assert.That(len(f.Statuses) <= maxFilterTerms && len(f.Types) <= maxFilterTerms, "filter lists must stay bounded")
	var out []string
	if b := strings.TrimSpace(f.Base); b != "" {
		out = append(out, "("+b+")")
	}
	if p := strings.TrimSpace(f.Project); p != "" {
		out = append(out, "project = "+Quote(p))
	}
	if c := assigneeClause(f.Assignee); c != "" {
		out = append(out, c)
	}
	if l := quoteList(f.Statuses); l != "" {
		out = append(out, "status in ("+l+")")
	}
	if c := sprintClause(f.Sprint); c != "" {
		out = append(out, c)
	}
	if l := quoteList(f.Types); l != "" {
		out = append(out, "issuetype in ("+l+")")
	}
	if l := quoteList(f.Labels); l != "" {
		out = append(out, "labels in ("+l+")")
	}
	if e := strings.TrimSpace(f.Epic); e != "" {
		out = append(out, "parent = "+Quote(e))
	}
	if t := strings.TrimSpace(f.Text); t != "" {
		out = append(out, "text ~ "+Quote(t))
	}
	assert.That(len(out) <= 9, "filter must produce at most 9 clauses")
	return out
}

// JQL returns the full query of f. An empty filter selects all issues that
// Jira allows, so callers set Project or Base for bounded queries.
func (f IssueFilter) JQL() string {
	clauses := f.Clauses()
	assert.That(len(clauses) <= 9, "clause count must stay bounded")
	q := strings.Join(clauses, " AND ")
	order := strings.TrimSpace(f.OrderBy)
	if order == "" {
		order = "updated DESC"
	}
	out := strings.TrimSpace(q + " ORDER BY " + order)
	assert.That(strings.Contains(out, "ORDER BY"), "JQL must hold ORDER BY")
	return out
}

// Active reports whether f holds a user filter beyond Project, Base, and OrderBy.
func (f IssueFilter) Active() bool {
	assert.That(len(f.Labels) <= maxFilterTerms, "label list must stay bounded")
	any := f.Assignee != "" || len(f.Statuses) > 0 || f.Sprint != "" ||
		len(f.Types) > 0 || len(f.Labels) > 0 || f.Epic != "" || f.Text != ""
	assert.That(any || f.Assignee == "", "inactive filter must have no assignee")
	return any
}

// Chips returns short labels of the user filter for display.
func (f IssueFilter) Chips() []string {
	assert.That(len(f.Statuses) <= maxFilterTerms, "status list must stay bounded")
	var out []string
	add := func(k string, v string) {
		if strings.TrimSpace(v) != "" {
			out = append(out, k+":"+strings.TrimSpace(v))
		}
	}
	add("assignee", f.Assignee)
	add("status", strings.Join(f.Statuses, ","))
	add("sprint", f.Sprint)
	add("type", strings.Join(f.Types, ","))
	add("label", strings.Join(f.Labels, ","))
	add("epic", f.Epic)
	add("text", f.Text)
	assert.That(len(out) <= 7, "chip count must stay bounded")
	return out
}

func assigneeClause(v string) string {
	clean := strings.TrimSpace(v)
	assert.That(len(clean) <= len(v), "trim must not grow the value")
	switch strings.ToLower(clean) {
	case "":
		return ""
	case AssigneeMe:
		return "assignee = currentUser()"
	case AssigneeNone, "unassigned":
		return "assignee is EMPTY"
	default:
		out := "assignee = " + Quote(clean)
		assert.That(strings.HasPrefix(out, "assignee"), "clause must name the assignee field")
		return out
	}
}

func sprintClause(v string) string {
	clean := strings.ToLower(strings.TrimSpace(v))
	assert.That(len(clean) <= len(v), "trim must not grow the value")
	switch clean {
	case "":
		return ""
	case SprintActive, "open", "current":
		return "sprint in openSprints()"
	case SprintFuture:
		return "sprint in futureSprints()"
	case SprintBacklog, "none":
		return "sprint is EMPTY"
	default:
		if id, err := strconv.Atoi(clean); err == nil && id > 0 {
			return "sprint = " + strconv.Itoa(id)
		}
		out := "sprint = " + Quote(v)
		assert.That(strings.HasPrefix(out, "sprint"), "clause must name the sprint field")
		return out
	}
}
