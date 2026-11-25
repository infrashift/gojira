package service

import (
	"github.com/infrashift/mcp-jira/internal/assert"
	"github.com/infrashift/mcp-jira/internal/config"
	"github.com/infrashift/mcp-jira/internal/templates"
)

// NewOffline builds a Service without a Jira client for local content checks.
// Only Check, CheckTemplate, RenderTemplate, and RequirePlain work on it.
// The CLI check command uses it, so the checks need no Jira connection.
func NewOffline(res config.Resolved, eng *templates.Engine, chk Checker) *Service {
	assert.That(eng != nil, "template engine must not be nil")
	s := &Service{cfg: res, eng: eng, checker: chk, boardID: res.DefaultBoardID}
	assert.That(s.client == nil, "an offline service must not hold a client")
	return s
}
