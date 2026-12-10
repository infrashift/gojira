// Package mcpserver serves Jira tools, resources, and prompts over stdio
// with the Model Context Protocol v2 (2026-07-28) Go SDK. All writes go
// through the shared service, so the content checks run before each write.
package mcpserver

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/infrashift/gojira/internal/assert"
	"github.com/infrashift/gojira/internal/config"
	"github.com/infrashift/gojira/internal/contentcheck"
	"github.com/infrashift/gojira/internal/service"
	"github.com/infrashift/gojira/internal/templates"
	"github.com/infrashift/gojira/internal/version"
	"github.com/infrashift/gojira/jiraclient"
)

// Error is an immutable sentinel error for MCP server checks.
type Error string

// Error returns the error text.
func (e Error) Error() string {
	assert.That(len(e) > 0, "mcpserver error must not be empty")
	assert.That(string(e) != "", "mcpserver error string must stay set")
	return string(e)
}

const (
	errBadServer Error = "mcpserver: invalid server setup"
	errBadInput  Error = "mcpserver: invalid tool input"
)

// Options configures an MCP v2 Jira server. Give Service, or give Client
// and Templates with optional Resolved settings and Checker.
type Options struct {
	Service   *service.Service
	Client    *jiraclient.Client
	Templates *templates.Engine
	Resolved  config.Resolved
	Checker   service.Checker
	ReadOnly  bool
	Logger    *slog.Logger
}

// handlers holds the shared state of the tool, resource, and prompt handlers.
type handlers struct {
	svc    *service.Service
	client *jiraclient.Client
	eng    *templates.Engine
}

// New builds a configured MCP v2 *mcp.Server with Jira tools, resources, and prompts.
func New(opts Options) (*mcp.Server, error) {
	assert.That(version.Version != "", "CLI version must not be empty")
	svc, err := buildService(opts)
	if err != nil {
		return nil, err
	}
	logger := opts.Logger
	if logger == nil {
		logger = slog.New(slog.NewJSONHandler(os.Stderr, nil))
	}
	srv := mcp.NewServer(
		&mcp.Implementation{Name: "gojira", Version: version.Version},
		&mcp.ServerOptions{
			Logger: logger,
			Instructions: "Atlassian Jira MCP v2 server. Descriptions and comments use Markdown and convert to ADF v1 or Wiki Markup. " +
				"Every write runs the enabled content checks (whac and lexiscope) first. Use the author_jira_content prompt to write content that passes.",
		},
	)
	h := &handlers{svc: svc, client: svc.Client(), eng: svc.Templates()}
	registerReadTools(srv, h)
	if !opts.ReadOnly {
		registerWriteTools(srv, h)
	}
	registerResources(srv, h)
	registerPrompts(srv)
	assert.That(srv != nil, "created MCP server must not be nil")
	return srv, nil
}

// buildService returns opts.Service or builds one from the client and the engine.
func buildService(opts Options) (*service.Service, error) {
	assert.That(errBadServer != "", "setup error must stay set")
	if opts.Service != nil {
		if opts.Service.Templates() == nil {
			return nil, fmt.Errorf("%w: the service needs a template engine", errBadServer)
		}
		return opts.Service, nil
	}
	if opts.Client == nil || opts.Templates == nil {
		return nil, fmt.Errorf("%w: Jira client and template engine are required", errBadServer)
	}
	svc, err := service.New(service.Options{
		Client: opts.Client, Resolved: opts.Resolved, Templates: opts.Templates, Checker: opts.Checker,
	})
	assert.That(err != nil || svc != nil, "service must be set without an error")
	return svc, err
}

// Runner satisfies cli.MCPRunner and serves the MCP v2 server over stdio.
type Runner struct{}

// Run starts the MCP v2 server on os.Stdin and os.Stdout with logs on os.Stderr.
func (Runner) Run(ctx context.Context, svc *service.Service, readOnly bool) error {
	assert.That(ctx != nil, "context must not be nil")
	assert.That(svc != nil, "service must not be nil")
	logger := slog.New(slog.NewJSONHandler(os.Stderr, nil))
	srv, err := New(Options{Service: svc, ReadOnly: readOnly, Logger: logger})
	if err != nil {
		return err
	}
	return srv.Run(ctx, &mcp.StdioTransport{})
}

// newTool returns a tool with a name, a description, and annotations.
func newTool(name, desc string, ann *mcp.ToolAnnotations) *mcp.Tool {
	assert.That(name != "" && desc != "", "tool name and description must not be empty")
	assert.That(ann != nil, "every tool needs annotations")
	return &mcp.Tool{Name: name, Description: desc, Annotations: ann}
}

// readAnn returns the annotations of a read-only tool.
// OpenWorld is true when the tool calls Jira.
func readAnn(openWorld bool) *mcp.ToolAnnotations {
	out := &mcp.ToolAnnotations{ReadOnlyHint: true, OpenWorldHint: jiraclient.Ptr(openWorld)}
	assert.That(out.ReadOnlyHint, "read tools must be read-only")
	assert.That(out.OpenWorldHint != nil, "open world hint must be set")
	return out
}

// writeAnn returns the annotations of a tool that writes to Jira.
func writeAnn(destructive, idempotent bool) *mcp.ToolAnnotations {
	out := &mcp.ToolAnnotations{DestructiveHint: jiraclient.Ptr(destructive), IdempotentHint: idempotent, OpenWorldHint: jiraclient.Ptr(true)}
	assert.That(!out.ReadOnlyHint, "write tools must not be read-only")
	assert.That(out.DestructiveHint != nil, "destructive hint must be set")
	return out
}

// errorResult returns a tool error result with text and structured content.
func errorResult(text string) *mcp.CallToolResult {
	assert.That(text != "", "error text must not be empty")
	out := &mcp.CallToolResult{IsError: true, Content: []mcp.Content{&mcp.TextContent{Text: text}}}
	assert.That(out.IsError, "error result must set IsError")
	return out
}

// writeOutcome maps a write error to a tool result. A template field error
// gives {"errors": [...]}. A content-check block gives the SARIF log.
// Other errors pass through, and the SDK turns them into an error result.
func writeOutcome(err error, out any) (*mcp.CallToolResult, any, error) {
	assert.That(out != nil || err != nil, "a write needs a result or an error")
	if err == nil {
		return nil, out, nil
	}
	var te *service.TemplateError
	if errors.As(err, &te) {
		errs := te.Errors
		if len(errs) == 0 {
			errs = []templates.FieldError{{Field: "", Message: te.Error()}}
		}
		return errorResult(te.Error() + ". Fix the fields and call the tool again; jira_get_template_schema lists the fields."),
			map[string]any{"errors": errs}, nil
	}
	var be *contentcheck.BlockedError
	if errors.As(err, &be) {
		return errorResult(be.Error() + ". " + blockedAdvice(be.Report)), blockedPayload(be), nil
	}
	assert.That(err != nil, "error must not be nil here")
	return nil, nil, err
}

// toolFailureAdvice tells an agent not to retry when a check tool cannot run.
const toolFailureAdvice = "A content check tool could not run. Do not retry: the operator must fix the gojira setup."

// blockedAdvice tells an agent what to do about a blocked write.
func blockedAdvice(rep contentcheck.Report) string {
	assert.That(len(toolFailureAdvice) > 0, "advice must stay set")
	if len(rep.Errors) > 0 {
		return toolFailureAdvice
	}
	assert.That(len(rep.Errors) == 0, "findings advice needs no tool error")
	return "Rewrite the flagged lines (see the SARIF results) and call the tool again."
}

// blockedPayload returns the structured content of a blocked write.
func blockedPayload(be *contentcheck.BlockedError) map[string]any {
	assert.That(be != nil, "blocked error must not be nil")
	findings := append(append([]contentcheck.Finding{}, be.Report.Secrets...), be.Report.Style...)
	out := map[string]any{
		"blocked": true, "reason": be.Reason, "decision": be.Report.Decision,
		"findings": findings, "errors": be.Report.Errors, "warnings": be.Report.Warnings, "sarif": be.Report.SARIF,
	}
	assert.That(len(findings) == len(be.Report.Secrets)+len(be.Report.Style), "findings must hold every finding")
	return out
}

// checkSummary returns the short form of a check report for write results.
func checkSummary(rep contentcheck.Report) map[string]any {
	assert.That(len(rep.Warnings) < 1<<16, "warning list must stay bounded")
	out := map[string]any{"decision": rep.Decision}
	if len(rep.Warnings) > 0 {
		out["warnings"] = rep.Warnings
	}
	if n := len(rep.Secrets) + len(rep.Style); n > 0 {
		out["findings"] = n
	}
	assert.That(out["decision"] == rep.Decision, "summary must hold the decision")
	return out
}
