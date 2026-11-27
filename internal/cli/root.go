// Package cli builds the Cobra command tree for gojira across Jira REST
// resource groups, CUE templates, the TUI, and the MCP v2 stdio server.
package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"text/tabwriter"

	"github.com/spf13/cobra"

	"github.com/infrashift/gojira/internal/assert"
	"github.com/infrashift/gojira/internal/config"
	"github.com/infrashift/gojira/internal/sanitize"
	"github.com/infrashift/gojira/internal/service"
	"github.com/infrashift/gojira/internal/templates"
	"github.com/infrashift/gojira/internal/version"
	"github.com/infrashift/gojira/jiraclient"
)

// Version identifies the gojira binary build.
const Version = version.Version

// Error is an immutable sentinel error for CLI checks.
type Error string

// Error returns the CLI error text.
func (e Error) Error() string {
	assert.That(len(e) > 0, "cli error text must not be empty")
	assert.That(string(e) != "", "cli error string must stay set")
	return string(e)
}

const errCLI Error = "cli: command error"

// Input limits for flags and files that users and agents give.
const (
	maxPresetName = 64
	maxQueryPairs = 256
	maxBodyBytes  = 1 << 20
	maxPathBytes  = 4096
)

// TUIRequest holds what the TUI needs to start.
type TUIRequest struct {
	Client    *jiraclient.Client
	Templates *templates.Engine
	Resolved  config.Resolved
	Paths     config.Paths
	ThemeFlag string
	ReadOnly  bool
	NoMouse   bool
}

// TUIRunner starts the interactive Bubble Tea v2 terminal interface.
type TUIRunner interface {
	Run(ctx context.Context, req TUIRequest) error
}

// MCPRunner starts the MCP v2 stdio server on a shared service.
type MCPRunner interface {
	Run(ctx context.Context, svc *service.Service, readOnly bool) error
}

// App holds global flags, IO streams, and optional TUI and MCP runners.
type App struct {
	Stdin  io.Reader
	Stdout io.Writer
	Stderr io.Writer
	Env    config.EnvReader
	TUI    TUIRunner
	MCP    MCPRunner
	// Checker replaces the whac and lexiscope checker when it is not nil.
	// Tests use it to block content without the external tools.
	Checker service.Checker

	Profile    string
	BaseURL    string
	APIVersion string
	Output     string
	Theme      string
	NoColor    bool
	ConfigPath string
}

// NewRootCommand constructs the full Cobra command hierarchy for app.
func NewRootCommand(app *App) *cobra.Command {
	assert.That(app != nil, "cli App must not be nil")
	if app.Env == nil {
		app.Env = config.OSEnv{}
	}
	if app.Stdout == nil {
		app.Stdout = os.Stdout
	}
	if app.Stderr == nil {
		app.Stderr = os.Stderr
	}
	if app.Stdin == nil {
		app.Stdin = os.Stdin
	}
	root := &cobra.Command{
		Use:           "gojira",
		Short:         "Atlassian Jira CLI, terminal interface, CUE templates, and MCP v2 server",
		SilenceUsage:  true,
		SilenceErrors: true,
		Version:       Version,
	}
	root.SetIn(app.Stdin)
	root.SetOut(app.Stdout)
	root.SetErr(app.Stderr)
	bindGlobalFlags(root, app)
	root.PersistentPreRunE = func(cmd *cobra.Command, _ []string) error {
		return app.checkOutput(cmd)
	}
	registerSubcommands(root, app)
	assert.That(root.Use == "gojira", "root command use must equal gojira")
	return root
}

func bindGlobalFlags(root *cobra.Command, app *App) {
	assert.That(root != nil && app != nil, "root and app must not be nil")
	pf := root.PersistentFlags()
	pf.StringVar(&app.Profile, "profile", "", "Named Jira profile from config.toml")
	pf.StringVar(&app.BaseURL, "base-url", "", "Override Jira base URL")
	pf.StringVar(&app.APIVersion, "api-version", "", "Override Jira REST API version (3 or 2)")
	pf.StringVarP(&app.Output, "output", "o", outTable, "Output format: table, json, markdown, sarif (checks), or jsonschema (template schema)")
	pf.StringVar(&app.Theme, "theme", "", "TUI theme name")
	pf.BoolVar(&app.NoColor, "no-color", false, "Force monochrome output")
	pf.StringVar(&app.ConfigPath, "config", "", "Path to config.toml")
	assert.That(pf != nil, "persistent flags must not be nil")
}

func registerSubcommands(root *cobra.Command, app *App) {
	assert.That(root != nil && app != nil, "root and app must not be nil")
	root.AddCommand(
		newConfigCmd(app),
		newAPICmd(app),
		newTemplateCmd(app),
		newIssueCmd(app),
		newCommentCmd(app),
		newWorklogCmd(app),
		newAttachmentCmd(app),
		newSearchCmd(app),
		newCheckCmd(app),
		newProjectCmd(app),
		newUserCmd(app),
		newBoardCmd(app),
		newSprintCmd(app),
		newEpicCmd(app),
		newMetadataCmd(app),
		newTUICmd(app),
		newMCPCmd(app),
	)
	assert.That(len(root.Commands()) >= 17, "root must register all command groups")
}

func (a *App) resolveConfig() (config.Resolved, config.Paths, error) {
	assert.That(a != nil && a.Env != nil, "app and env must not be nil")
	paths, err := a.resolvePaths()
	if err != nil {
		return config.Resolved{}, config.Paths{}, err
	}
	f, err := config.Load(paths.File)
	if err != nil {
		return config.Resolved{}, config.Paths{}, err
	}
	res, err := config.Resolve(f, a.Profile, a.Env)
	if err != nil {
		return config.Resolved{}, config.Paths{}, err
	}
	if strings.TrimSpace(a.BaseURL) != "" {
		res.BaseURL = strings.TrimRight(strings.TrimSpace(a.BaseURL), "/")
	}
	if strings.TrimSpace(a.APIVersion) != "" {
		res.APIVersion = strings.TrimSpace(a.APIVersion)
	}
	if a.NoColor {
		res.NoColor = true
	}
	assert.That(paths.File != "", "resolved config file path must not be empty")
	return res, paths, nil
}

func (a *App) resolvePaths() (config.Paths, error) {
	assert.That(a != nil, "app must not be nil")
	if strings.TrimSpace(a.ConfigPath) != "" {
		clean := strings.TrimSpace(a.ConfigPath)
		dir := filepath.Dir(clean)
		assert.That(clean != "", "explicit config path must not be empty")
		return config.Paths{
			Dir:       dir,
			File:      clean,
			Themes:    filepath.Join(dir, config.ThemeDir),
			Templates: filepath.Join(dir, config.TemplateDir),
		}, nil
	}
	paths, err := config.DefaultPaths()
	assert.That(err != nil || paths.File != "", "default paths must set config file")
	return paths, err
}

func (a *App) jiraClient() (*jiraclient.Client, config.Resolved, config.Paths, error) {
	assert.That(a != nil, "app must not be nil")
	res, paths, err := a.resolveConfig()
	if err != nil {
		return nil, config.Resolved{}, config.Paths{}, err
	}
	cli, err := jiraFromResolved(res)
	if err != nil {
		return nil, config.Resolved{}, config.Paths{}, err
	}
	assert.That(cli != nil, "jira client must not be nil")
	return cli, res, paths, nil
}

func (a *App) templateEngine() (*templates.Engine, error) {
	assert.That(a != nil, "app must not be nil")
	paths, err := a.resolvePaths()
	if err != nil {
		return nil, err
	}
	eng, err := templates.New(paths.Templates)
	assert.That(err != nil || eng != nil, "template engine must not be nil on success")
	return eng, err
}

// service builds the shared service with the client, the template engine,
// and the content checker. Checks is "", "default", "warn", or "off".
func (a *App) service(checks string) (*service.Service, config.Resolved, config.Paths, error) {
	assert.That(a != nil, "app must not be nil")
	client, res, paths, err := a.jiraClient()
	if err != nil {
		return nil, res, paths, err
	}
	eng, err := templates.New(paths.Templates)
	if err != nil {
		return nil, res, paths, err
	}
	chk, err := a.checker(res, checks)
	if err != nil {
		return nil, res, paths, err
	}
	svc, err := service.New(service.Options{Client: client, Resolved: res, Templates: eng, Checker: chk})
	assert.That(err != nil || svc != nil, "service must be set without an error")
	return svc, res, paths, err
}

// checker builds the content checker. It checks the override even when
// App.Checker replaces the checker.
func (a *App) checker(res config.Resolved, checks string) (service.Checker, error) {
	assert.That(a != nil, "app must not be nil")
	built, err := service.NewChecker(res.Checks, checks)
	if err != nil {
		return nil, err
	}
	assert.That(built != nil, "a checker must be built without an error")
	if a.Checker != nil {
		return a.Checker, nil
	}
	return built, nil
}

func (a *App) writeJSON(v any) error {
	assert.That(a != nil && a.Stdout != nil, "app and stdout must not be nil")
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(a.Stdout, "%s\n", data)
	assert.That(len(data) > 0, "marshaled JSON must not be empty")
	return err
}

func (a *App) writeTable(headers []string, rows [][]string) error {
	assert.That(a != nil && a.Stdout != nil, "app and stdout must not be nil")
	assert.That(len(headers) > 0, "table headers must not be empty")
	return a.writeTableTo(a.Stdout, headers, rows)
}

func (a *App) writeTableTo(w io.Writer, headers []string, rows [][]string) error {
	assert.That(a != nil && w != nil, "app and writer must not be nil")
	assert.That(len(headers) > 0, "table headers must not be empty")
	tw := tabwriter.NewWriter(w, 0, 2, 2, ' ', 0)
	if _, err := fmt.Fprintln(tw, strings.Join(headers, "\t")); err != nil {
		return err
	}
	for _, row := range rows {
		cleaned := make([]string, len(row))
		for i, col := range row {
			cleaned[i] = sanitize.SingleLine(col)
		}
		if _, err := fmt.Fprintln(tw, strings.Join(cleaned, "\t")); err != nil {
			return err
		}
	}
	return tw.Flush()
}

func (a *App) writeLine(text string) error {
	assert.That(a != nil && a.Stdout != nil, "app and stdout must not be nil")
	_, err := fmt.Fprintln(a.Stdout, text)
	assert.That(a.Stdout != nil, "stdout must remain valid")
	return err
}

// jiraFromResolved builds a Jira Client from resolved XDG and environment
// config.
func jiraFromResolved(r config.Resolved) (*jiraclient.Client, error) {
	assert.That(config.APIVersion3 == jiraclient.APIVersion3, "config must use the client API versions")
	c, err := jiraclient.New(jiraclient.Config{
		BaseURL:    r.BaseURL,
		Email:      r.Email,
		APIToken:   r.APIToken,
		PAT:        r.PAT,
		AuthMode:   r.AuthMode,
		APIVersion: r.APIVersion,
		Deployment: r.Deployment,
		Fields:     jiraclient.FieldMap{StoryPoints: r.StoryPointsField, Sprint: r.SprintField},
	})
	assert.That(err != nil || c != nil, "non-error New must return client")
	return c, err
}
