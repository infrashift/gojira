package jiraclient

import (
	"encoding/json"
	"strings"

	"github.com/infrashift/gojira/jiraclient/internal/assert"
	"github.com/infrashift/gojira/jiraclient/markup"
)

// User represents a Jira user profile.
type User struct {
	AccountID    string `json:"accountId,omitempty"`
	Name         string `json:"name,omitempty"`
	Key          string `json:"key,omitempty"`
	EmailAddress string `json:"emailAddress,omitempty"`
	DisplayName  string `json:"displayName,omitempty"`
	Active       bool   `json:"active,omitempty"`
}

// Project represents a Jira project.
type Project struct {
	ID             string `json:"id,omitempty"`
	Key            string `json:"key"`
	Name           string `json:"name"`
	ProjectTypeKey string `json:"projectTypeKey,omitempty"`
	Style          string `json:"style,omitempty"`
}

// Component represents a Jira project component.
type Component struct {
	ID          string `json:"id,omitempty"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Project     string `json:"project,omitempty"`
}

// Version represents a Jira project release version.
type Version struct {
	ID          string `json:"id,omitempty"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	ProjectID   int    `json:"projectId,omitempty"`
	Released    bool   `json:"released,omitempty"`
	Archived    bool   `json:"archived,omitempty"`
	ReleaseDate string `json:"releaseDate,omitempty"`
}

// StatusCategory groups Jira workflow statuses into todo, indeterminate, or done.
type StatusCategory struct {
	ID   int    `json:"id,omitempty"`
	Key  string `json:"key,omitempty"`
	Name string `json:"name,omitempty"`
}

// Status represents a Jira workflow status.
type Status struct {
	ID             string         `json:"id,omitempty"`
	Name           string         `json:"name"`
	StatusCategory StatusCategory `json:"statusCategory,omitempty"`
}

// Priority represents a Jira issue priority.
type Priority struct {
	ID   string `json:"id,omitempty"`
	Name string `json:"name"`
}

// Resolution represents a Jira issue resolution.
type Resolution struct {
	ID   string `json:"id,omitempty"`
	Name string `json:"name"`
}

// IssueType represents a Jira issue type such as Epic, Story, Task, or Bug.
type IssueType struct {
	ID          string `json:"id,omitempty"`
	Name        string `json:"name"`
	Subtask     bool   `json:"subtask,omitempty"`
	Description string `json:"description,omitempty"`
	// HierarchyLevel is 1 for epics, 0 for standard types, and -1 for subtasks.
	HierarchyLevel int `json:"hierarchyLevel,omitempty"`
}

// IssueRef is a compact issue reference used for parent or linked issues.
type IssueRef struct {
	ID     string `json:"id,omitempty"`
	Key    string `json:"key"`
	Fields struct {
		Summary   string    `json:"summary,omitempty"`
		Status    Status    `json:"status,omitempty"`
		Priority  Priority  `json:"priority,omitempty"`
		IssueType IssueType `json:"issuetype,omitempty"`
	} `json:"fields,omitempty"`
}

// IssueLinkType describes a link relationship between two issues.
type IssueLinkType struct {
	ID      string `json:"id,omitempty"`
	Name    string `json:"name"`
	Inward  string `json:"inward,omitempty"`
	Outward string `json:"outward,omitempty"`
}

// IssueLink connects two Jira issues.
type IssueLink struct {
	ID           string        `json:"id,omitempty"`
	Type         IssueLinkType `json:"type"`
	InwardIssue  *IssueRef     `json:"inwardIssue,omitempty"`
	OutwardIssue *IssueRef     `json:"outwardIssue,omitempty"`
}

// Comment represents a Jira issue comment.
type Comment struct {
	ID      string          `json:"id,omitempty"`
	Author  *User           `json:"author,omitempty"`
	Body    json.RawMessage `json:"body,omitempty"`
	Created string          `json:"created,omitempty"`
	Updated string          `json:"updated,omitempty"`
}

// BodyMarkdown converts the comment body from ADF v1 or Wiki Markup to Markdown.
func (c Comment) BodyMarkdown() string {
	assert.That(len(c.Body) <= maxResponseBytes, "comment body size must stay bounded")
	md := markup.RawADFToMarkdown(c.Body)
	assert.That(len(md) <= maxResponseBytes, "markdown body size must stay bounded")
	return md
}

// CommentList is a paginated list of issue comments.
type CommentList struct {
	StartAt    int       `json:"startAt"`
	MaxResults int       `json:"maxResults"`
	Total      int       `json:"total"`
	Comments   []Comment `json:"comments"`
}

// Worklog represents one time log entry on a Jira issue.
type Worklog struct {
	ID               string          `json:"id,omitempty"`
	Author           *User           `json:"author,omitempty"`
	TimeSpent        string          `json:"timeSpent,omitempty"`
	TimeSpentSeconds int             `json:"timeSpentSeconds,omitempty"`
	Started          string          `json:"started,omitempty"`
	Comment          json.RawMessage `json:"comment,omitempty"`
}

// WorklogList is a paginated list of worklogs.
type WorklogList struct {
	StartAt    int       `json:"startAt"`
	MaxResults int       `json:"maxResults"`
	Total      int       `json:"total"`
	Worklogs   []Worklog `json:"worklogs"`
}

// Attachment represents a file attached to a Jira issue.
type Attachment struct {
	ID       string `json:"id,omitempty"`
	Filename string `json:"filename"`
	Size     int64  `json:"size,omitempty"`
	MimeType string `json:"mimeType,omitempty"`
	Content  string `json:"content,omitempty"`
}

// IssueFields holds the core fields of a Jira issue.
type IssueFields struct {
	Summary     string          `json:"summary"`
	Description json.RawMessage `json:"description,omitempty"`
	Status      Status          `json:"status,omitempty"`
	Priority    *Priority       `json:"priority,omitempty"`
	Resolution  *Resolution     `json:"resolution,omitempty"`
	IssueType   IssueType       `json:"issuetype,omitempty"`
	Project     Project         `json:"project,omitempty"`
	Assignee    *User           `json:"assignee,omitempty"`
	Reporter    *User           `json:"reporter,omitempty"`
	Parent      *IssueRef       `json:"parent,omitempty"`
	Labels      []string        `json:"labels,omitempty"`
	Components  []Component     `json:"components,omitempty"`
	Subtasks    []IssueRef      `json:"subtasks,omitempty"`
	IssueLinks  []IssueLink     `json:"issuelinks,omitempty"`
	Comment     *CommentList    `json:"comment,omitempty"`
	Worklog     *WorklogList    `json:"worklog,omitempty"`
	Attachment  []Attachment    `json:"attachment,omitempty"`
	Created     string          `json:"created,omitempty"`
	Updated     string          `json:"updated,omitempty"`
	DueDate     string          `json:"duedate,omitempty"`
	// StoryPoints and Sprints come from the custom fields in the client FieldMap.
	StoryPoints float64  `json:"story_points,omitempty"`
	Sprints     []Sprint `json:"sprints,omitempty"`
	// Custom holds raw custom field values by field ID.
	Custom map[string]json.RawMessage `json:"-"`
}

// Issue represents one Jira ticket.
type Issue struct {
	ID     string      `json:"id,omitempty"`
	Key    string      `json:"key"`
	Self   string      `json:"self,omitempty"`
	Fields IssueFields `json:"fields"`
}

// DescriptionMarkdown converts the issue description from ADF v1 or Wiki Markup to Markdown.
func (i Issue) DescriptionMarkdown() string {
	assert.That(len(i.Fields.Description) <= maxResponseBytes, "description size must stay bounded")
	md := markup.RawADFToMarkdown(i.Fields.Description)
	assert.That(len(md) <= maxResponseBytes, "markdown description size must stay bounded")
	return md
}

// Transition represents an available workflow transition for an issue.
type Transition struct {
	ID     string                     `json:"id"`
	Name   string                     `json:"name"`
	To     Status                     `json:"to"`
	Fields map[string]TransitionField `json:"fields,omitempty"`
}

// TransitionField describes a field on a transition screen.
type TransitionField struct {
	Required      bool          `json:"required"`
	Name          string        `json:"name"`
	AllowedValues []NamedObject `json:"allowedValues,omitempty"`
}

// NamedObject is a generic Jira object with an ID and a name or value.
type NamedObject struct {
	ID    string `json:"id,omitempty"`
	Name  string `json:"name,omitempty"`
	Value string `json:"value,omitempty"`
}

// FieldSchema describes the data type of a Jira field.
type FieldSchema struct {
	Type   string `json:"type,omitempty"`
	Items  string `json:"items,omitempty"`
	System string `json:"system,omitempty"`
	Custom string `json:"custom,omitempty"`
}

// FieldMeta describes one editable or creatable field.
type FieldMeta struct {
	FieldID       string        `json:"fieldId,omitempty"`
	Key           string        `json:"key,omitempty"`
	Name          string        `json:"name"`
	Required      bool          `json:"required"`
	Schema        FieldSchema   `json:"schema"`
	Operations    []string      `json:"operations,omitempty"`
	AllowedValues []NamedObject `json:"allowedValues,omitempty"`
}

// EditMeta maps field IDs to the edit rules of one issue.
type EditMeta struct {
	Fields map[string]FieldMeta `json:"fields"`
}

// IssueTypeStatuses lists the workflow statuses of one issue type.
type IssueTypeStatuses struct {
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	Subtask  bool     `json:"subtask"`
	Statuses []Status `json:"statuses"`
}

// TransitionOptions sets optional fields and a comment on a transition.
type TransitionOptions struct {
	Resolution      string
	CommentMarkdown string
}

// SearchResult holds a page of JQL search hits.
type SearchResult struct {
	StartAt       int     `json:"startAt"`
	MaxResults    int     `json:"maxResults"`
	Total         int     `json:"total"`
	NextPageToken string  `json:"nextPageToken,omitempty"`
	IsLast        bool    `json:"isLast,omitempty"`
	Issues        []Issue `json:"issues"`
}

// Field describes a Jira system or custom field.
type Field struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Custom bool   `json:"custom"`
}

// Filter describes a saved Jira JQL filter.
type Filter struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	JQL         string `json:"jql"`
	Favourite   bool   `json:"favourite,omitempty"`
}

// Dashboard describes a Jira dashboard.
type Dashboard struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	View string `json:"view,omitempty"`
}

// ServerInfo describes the Jira instance metadata.
type ServerInfo struct {
	BaseURL        string `json:"baseUrl"`
	Version        string `json:"version"`
	DeploymentType string `json:"deploymentType,omitempty"`
	ServerTitle    string `json:"serverTitle,omitempty"`
}

// Board represents a Jira Software Scrum or Kanban board.
type Board struct {
	ID       int            `json:"id"`
	Name     string         `json:"name"`
	Type     string         `json:"type"`
	Location *BoardLocation `json:"location,omitempty"`
}

// BoardLocation names the project that holds a board.
type BoardLocation struct {
	ProjectKey  string `json:"projectKey,omitempty"`
	ProjectName string `json:"projectName,omitempty"`
	DisplayName string `json:"displayName,omitempty"`
}

// ProjectKey returns the key of the project that holds the board, or "".
func (b Board) ProjectKey() string {
	assert.That(b.ID >= 0, "board ID must not be negative")
	if b.Location == nil {
		return ""
	}
	out := strings.TrimSpace(b.Location.ProjectKey)
	assert.That(len(out) <= len(b.Location.ProjectKey), "trim must not grow the key")
	return out
}

// BoardList is a paginated list of boards.
type BoardList struct {
	StartAt    int     `json:"startAt"`
	MaxResults int     `json:"maxResults"`
	Total      int     `json:"total"`
	IsLast     bool    `json:"isLast"`
	Values     []Board `json:"values"`
}

// Sprint represents a Jira Software sprint.
type Sprint struct {
	ID            int    `json:"id"`
	Name          string `json:"name"`
	State         string `json:"state"`
	StartDate     string `json:"startDate,omitempty"`
	EndDate       string `json:"endDate,omitempty"`
	OriginBoardID int    `json:"originBoardId,omitempty"`
	Goal          string `json:"goal,omitempty"`
}

// SprintList is a paginated list of sprints.
type SprintList struct {
	StartAt    int      `json:"startAt"`
	MaxResults int      `json:"maxResults"`
	IsLast     bool     `json:"isLast"`
	Values     []Sprint `json:"values"`
}

// Epic represents a Jira Software agile epic.
type Epic struct {
	ID      int    `json:"id"`
	Key     string `json:"key"`
	Name    string `json:"name"`
	Summary string `json:"summary"`
	Done    bool   `json:"done"`
}

// EpicList is a paginated list of epics.
type EpicList struct {
	StartAt    int    `json:"startAt"`
	MaxResults int    `json:"maxResults"`
	IsLast     bool   `json:"isLast"`
	Values     []Epic `json:"values"`
}

// CreateIssueInput holds fields to create a Jira issue.
type CreateIssueInput struct {
	ProjectKey          string
	IssueType           string
	Summary             string
	DescriptionMarkdown string
	Priority            string
	ParentKey           string
	Labels              []string
	AssigneeAccountID   string
	StoryPoints         float64
	DueDate             string
}

// UpdateIssueInput holds optional fields to update on a Jira issue.
// A nil pointer leaves the field as it is. A pointer to an empty string
// clears the field. Labels replaces all labels when it is not nil.
type UpdateIssueInput struct {
	Summary             *string
	DescriptionMarkdown *string
	Priority            *string
	AssigneeAccountID   *string
	ParentKey           *string
	DueDate             *string
	StoryPoints         *float64
	ClearStoryPoints    bool
	Labels              []string
	AddLabels           []string
	RemoveLabels        []string
}

// Empty reports whether the input changes no field.
func (in UpdateIssueInput) Empty() bool {
	assert.That(len(in.AddLabels) < 1<<16, "label list must stay bounded")
	ptrs := in.Summary == nil && in.DescriptionMarkdown == nil && in.Priority == nil &&
		in.AssigneeAccountID == nil && in.ParentKey == nil && in.DueDate == nil && in.StoryPoints == nil
	lists := in.Labels == nil && len(in.AddLabels) == 0 && len(in.RemoveLabels) == 0
	assert.That(len(in.RemoveLabels) < 1<<16, "label list must stay bounded")
	return ptrs && lists && !in.ClearStoryPoints
}

// Ptr returns a pointer to v. Use it to build UpdateIssueInput values.
func Ptr[T any](v T) *T {
	p := &v
	assert.That(p != nil, "pointer must not be nil")
	assert.That(any(*p) != nil || any(v) == nil, "pointer must hold the value")
	return p
}

// NonEmpty returns a pointer to the trimmed v, or nil when v is blank.
// Use it to map optional flags to UpdateIssueInput. A blank flag keeps the field.
func NonEmpty(v string) *string {
	clean := strings.TrimSpace(v)
	assert.That(len(clean) <= len(v), "trim must not grow the value")
	if clean == "" {
		return nil
	}
	assert.That(clean != "", "value must not be empty")
	return &clean
}
