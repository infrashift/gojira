// Package mcpserver serves Jira tools, resources, and prompts over stdio
// with the Model Context Protocol v2 (2026-07-28) Go SDK.
package mcpserver

import (
	"context"
	"fmt"
	"log/slog"
	"os"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/infrashift/mcp-jira/internal/assert"
	"github.com/infrashift/mcp-jira/internal/jira"
	"github.com/infrashift/mcp-jira/internal/templates"
	"github.com/infrashift/mcp-jira/internal/version"
)

// Error is an immutable sentinel error for MCP server checks.
type Error string

// Error returns the error text.
func (e Error) Error() string {
	assert.That(len(e) > 0, "mcpserver error must not be empty")
	assert.That(string(e) != "", "mcpserver error string must stay set")
	return string(e)
}

const errBadServer Error = "mcpserver: invalid server setup"

// Options configures an MCP v2 Jira server.
type Options struct {
	Client    *jira.Client
	Templates *templates.Engine
	ReadOnly  bool
	Logger    *slog.Logger
}

// New builds a configured MCP v2 *mcp.Server with Jira tools, resources, and prompts.
func New(opts Options) (*mcp.Server, error) {
	assert.That(version.Version != "", "CLI version must not be empty")
	if opts.Client == nil || opts.Templates == nil {
		return nil, fmt.Errorf("%w: Jira client and template engine are required", errBadServer)
	}
	logger := opts.Logger
	if logger == nil {
		logger = slog.New(slog.NewJSONHandler(os.Stderr, nil))
	}
	srv := mcp.NewServer(
		&mcp.Implementation{
			Name:    "mcp-jira",
			Version: version.Version,
		},
		&mcp.ServerOptions{
			Logger:       logger,
			Instructions: "Atlassian Jira MCP v2 server. Ticket descriptions and comments use Markdown and convert to ADF v1 or Wiki Markup automatically.",
		},
	)
	registerReadTools(srv, opts.Client, opts.Templates)
	if !opts.ReadOnly {
		registerWriteTools(srv, opts.Client, opts.Templates)
	}
	registerResources(srv, opts.Client, opts.Templates)
	registerPrompts(srv)
	assert.That(srv != nil, "created MCP server must not be nil")
	return srv, nil
}

// Runner satisfies cli.MCPRunner and serves the MCP v2 server over stdio.
type Runner struct{}

// Run starts the MCP v2 server on os.Stdin and os.Stdout with logs on os.Stderr.
func (Runner) Run(ctx context.Context, client *jira.Client, eng *templates.Engine, readOnly bool) error {
	assert.That(ctx != nil, "context must not be nil")
	assert.That(client != nil && eng != nil, "client and template engine must not be nil")
	logger := slog.New(slog.NewJSONHandler(os.Stderr, nil))
	srv, err := New(Options{
		Client:    client,
		Templates: eng,
		ReadOnly:  readOnly,
		Logger:    logger,
	})
	if err != nil {
		return err
	}
	return srv.Run(ctx, &mcp.StdioTransport{})
}
