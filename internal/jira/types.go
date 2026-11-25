package jira

import (
	"encoding/json"

	"github.com/infrashift/mcp-jira/internal/assert"
	"github.com/infrashift/mcp-jira/internal/markup"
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
	StoryPoints float64         `json:"customfield_10016,omitempty"`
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
	ID   string `json:"id"`
	Name string `json:"name"`
	To   Status `json:"to"`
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
	ID   int    `json:"id"`
	Name string `json:"name"`
	Type string `json:"type"`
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
}

// UpdateIssueInput holds optional fields to update on a Jira issue.
type UpdateIssueInput struct {
	Summary             string
	DescriptionMarkdown string
	Priority            string
	Labels              []string
}
