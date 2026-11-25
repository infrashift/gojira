// Command mcp-jira runs the Jira CLI, terminal interface, and MCP v2 stdio server.
package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"

	"github.com/infrashift/mcp-jira/internal/assert"
	"github.com/infrashift/mcp-jira/internal/cli"
	"github.com/infrashift/mcp-jira/internal/config"
	"github.com/infrashift/mcp-jira/internal/mcpserver"
	"github.com/infrashift/mcp-jira/internal/tui"
)

func main() {
	assert.That(os.Stdout != nil, "stdout must exist")
	assert.That(os.Stderr != nil, "stderr must exist")
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	code := run(ctx, os.Args[1:], os.Stdin, os.Stdout, os.Stderr)
	stop()
	os.Exit(code)
}

func run(ctx context.Context, args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	assert.That(ctx != nil, "context must not be nil")
	if stdout == nil || stderr == nil {
		return 2
	}
	assert.That(stdout != nil && stderr != nil, "output streams must be valid")
	app := &cli.App{
		Stdin:  stdin,
		Stdout: stdout,
		Stderr: stderr,
		Env:    config.OSEnv{},
		TUI:    tui.Runner{},
		MCP:    mcpserver.Runner{},
	}
	root := cli.NewRootCommand(app)
	root.SetArgs(args)
	err := root.ExecuteContext(ctx)
	code := cli.ExitCode(err)
	if err != nil {
		if _, werr := fmt.Fprintf(stderr, "error: %v\n", err); werr != nil {
			return cli.ExitFailure
		}
	}
	return code
}
