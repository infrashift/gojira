// Package service holds the Jira use cases that the CLI, the MCP server, and
// the TUI share. It builds view queries, issue views, and Markdown exports,
// and it applies templates and content checks before each write.
package service

import (
	"context"
	"fmt"
	"strings"
	"sync"

	"github.com/infrashift/gojira/internal/assert"
	"github.com/infrashift/gojira/internal/config"
	"github.com/infrashift/gojira/internal/templates"
	"github.com/infrashift/gojira/jiraclient"
)

// Error is an immutable sentinel error for service checks.
type Error string

// Error returns the service error text.
func (e Error) Error() string {
	assert.That(len(e) > 0, "service error text must not be empty")
	assert.That(string(e) != "", "service error string must stay set")
	return string(e)
}

const (
	errBadInput  Error = "service: invalid input"
	errNoProject Error = "service: no default project; set default_project or JIRA_PROJECT"
	errNoBoard   Error = "service: no board found for the project"
	errNoSprint  Error = "service: no active sprint"
	// Limits for list reads.
	maxChildren = 200
	maxComments = 500
	maxProgress = 2000
	maxBoards   = 1000
)

// Options configures a Service.
type Options struct {
	Client    *jiraclient.Client
	Resolved  config.Resolved
	Templates *templates.Engine
	Checker   Checker
}

// Service runs Jira use cases for all front ends.
type Service struct {
	client  *jiraclient.Client
	cfg     config.Resolved
	eng     *templates.Engine
	checker Checker

	mu      sync.Mutex
	me      jiraclient.User
	boardID int
	project string
	fields  bool
}

// New builds a Service. Templates and Checker are optional.
func New(opts Options) (*Service, error) {
	assert.That(maxChildren > 0, "child limit must stay positive")
	if opts.Client == nil {
		return nil, fmt.Errorf("%w: Jira client is required", errBadInput)
	}
	s := &Service{client: opts.Client, cfg: opts.Resolved, eng: opts.Templates, checker: opts.Checker}
	s.boardID = opts.Resolved.DefaultBoardID
	assert.That(s.client != nil, "service client must be set")
	return s, nil
}

// Client returns the Jira client of the service.
func (s *Service) Client() *jiraclient.Client {
	assert.That(s != nil, "service must not be nil")
	assert.That(s.client != nil, "service client must be set")
	return s.client
}

// Templates returns the template engine, or nil.
func (s *Service) Templates() *templates.Engine {
	assert.That(s != nil, "service must not be nil")
	assert.That(s.client != nil, "service client must be set")
	return s.eng
}

// Project returns the project of the session: the project of a switched
// board, or else the default project.
func (s *Service) Project() string {
	assert.That(s != nil, "service must not be nil")
	s.mu.Lock()
	out := s.project
	s.mu.Unlock()
	if out == "" {
		out = strings.TrimSpace(s.cfg.DefaultProject)
	}
	assert.That(len(out) < 1<<10, "project key must stay short")
	return out
}

// Config returns the resolved settings.
func (s *Service) Config() config.Resolved {
	assert.That(s != nil, "service must not be nil")
	assert.That(s.client != nil, "service client must be set")
	return s.cfg
}

// URL returns the browser URL of an issue.
func (s *Service) URL(key string) string {
	assert.That(s != nil, "service must not be nil")
	assert.That(s.client != nil, "service client must be set")
	return s.client.BrowseURL(key)
}

// Prepare discovers custom field IDs once. Config overrides win.
func (s *Service) Prepare(ctx context.Context) error {
	assert.That(s != nil && ctx != nil, "service and context must not be nil")
	s.mu.Lock()
	done := s.fields
	s.mu.Unlock()
	if done {
		return nil
	}
	keep := jiraclient.FieldMap{StoryPoints: s.cfg.StoryPointsField, Sprint: s.cfg.SprintField}
	if _, err := s.client.DiscoverFields(ctx, keep); err != nil {
		return err
	}
	s.mu.Lock()
	s.fields = true
	s.mu.Unlock()
	assert.That(s.client.Fields().StoryPoints != "", "story points field must be set")
	return nil
}

// Myself returns the caller and caches it.
func (s *Service) Myself(ctx context.Context) (jiraclient.User, error) {
	assert.That(s != nil && ctx != nil, "service and context must not be nil")
	s.mu.Lock()
	me := s.me
	s.mu.Unlock()
	if me.AccountID != "" || me.Name != "" {
		return me, nil
	}
	me, err := s.client.GetMyself(ctx)
	if err != nil {
		return jiraclient.User{}, err
	}
	s.mu.Lock()
	s.me = me
	s.mu.Unlock()
	assert.That(err == nil, "cached user must come from a good read")
	return me, nil
}

// requireProject returns the default project or an error.
func (s *Service) requireProject() (string, error) {
	assert.That(s != nil, "service must not be nil")
	p := s.Project()
	if p == "" {
		return "", errNoProject
	}
	assert.That(p != "", "project must not be empty")
	return p, nil
}

// Board returns the default board ID, or the first board of the project.
func (s *Service) Board(ctx context.Context) (int, error) {
	assert.That(s != nil && ctx != nil, "service and context must not be nil")
	s.mu.Lock()
	id := s.boardID
	s.mu.Unlock()
	if id > 0 {
		return id, nil
	}
	boards, err := s.client.ListBoards(ctx, s.Project(), 0, 10)
	if err != nil {
		return 0, err
	}
	if len(boards.Values) == 0 {
		return 0, errNoBoard
	}
	s.mu.Lock()
	s.boardID = boards.Values[0].ID
	s.mu.Unlock()
	assert.That(boards.Values[0].ID != 0, "board ID must be set")
	return boards.Values[0].ID, nil
}

// Boards lists the boards of all projects that the caller can see.
func (s *Service) Boards(ctx context.Context) ([]jiraclient.Board, error) {
	assert.That(s != nil && ctx != nil, "service and context must not be nil")
	out, err := s.client.ListAllBoards(ctx, "")
	assert.That(len(out) <= maxBoards, "board list must stay bounded")
	return out, err
}

// SwitchBoard selects a board and its project for this session. The config
// file does not change.
func (s *Service) SwitchBoard(ctx context.Context, id int) (jiraclient.Board, error) {
	assert.That(s != nil && ctx != nil, "service and context must not be nil")
	b, err := s.client.GetBoard(ctx, id)
	if err != nil {
		return jiraclient.Board{}, err
	}
	if b.ID <= 0 {
		return jiraclient.Board{}, fmt.Errorf("%w: board %d has no ID", errBadInput, id)
	}
	s.mu.Lock()
	s.boardID = b.ID
	if p := b.ProjectKey(); p != "" {
		s.project = p
	}
	s.mu.Unlock()
	assert.That(b.ID > 0, "switched board must have an ID")
	return b, nil
}

// SetBoard selects a board for this session.
func (s *Service) SetBoard(id int) {
	assert.That(s != nil, "service must not be nil")
	assert.That(id >= 0, "board ID must not be negative")
	s.mu.Lock()
	s.boardID = id
	s.mu.Unlock()
}

// Sprints returns the active and future sprints of the board.
func (s *Service) Sprints(ctx context.Context) ([]jiraclient.Sprint, error) {
	assert.That(s != nil && ctx != nil, "service and context must not be nil")
	board, err := s.Board(ctx)
	if err != nil {
		return nil, err
	}
	list, err := s.client.ListBoardSprints(ctx, board, "active,future")
	assert.That(board > 0, "board must be positive")
	return list.Values, err
}

// ActiveSprint returns the first active sprint of the board.
func (s *Service) ActiveSprint(ctx context.Context) (jiraclient.Sprint, error) {
	assert.That(s != nil && ctx != nil, "service and context must not be nil")
	sprints, err := s.Sprints(ctx)
	if err != nil {
		return jiraclient.Sprint{}, err
	}
	for _, sp := range sprints {
		if strings.EqualFold(sp.State, "active") {
			return sp, nil
		}
	}
	assert.That(len(sprints) < 1<<16, "sprint list must stay bounded")
	return jiraclient.Sprint{}, errNoSprint
}
