package tui

import (
	"context"

	tea "charm.land/bubbletea/v2"

	"github.com/infrashift/gojira/internal/assert"
	"github.com/infrashift/gojira/internal/cli"
	"github.com/infrashift/gojira/internal/service"
	"github.com/infrashift/gojira/internal/theme"
)

// Runner satisfies cli.TUIRunner and launches the Bubble Tea v2 program.
type Runner struct{}

// Run builds the service with content checks, loads themes, and runs the TUI.
func (Runner) Run(ctx context.Context, req cli.TUIRequest) error {
	assert.That(ctx != nil && req.Client != nil, "context and Jira client must not be nil")
	checker, err := service.NewChecker(req.Resolved.Checks, req.Resolved.Integrations, "")
	if err != nil {
		return err
	}
	svc, err := service.New(service.Options{Client: req.Client, Resolved: req.Resolved, Templates: req.Templates, Checker: checker})
	if err != nil {
		return err
	}
	fileThemes, themeErrs := theme.LoadDir(req.Paths.Themes)
	m, err := New(ctx, Options{
		Backend: svc, Paths: req.Paths, Themes: fileThemes, ThemeErrs: themeErrs, ReadOnly: req.ReadOnly, NoMouse: req.NoMouse,
		Choice: theme.Choice{
			Flag: req.ThemeFlag, Env: req.Resolved.ThemeEnv, Config: req.Resolved.Theme,
			NoColor: req.Resolved.NoColor, Dark: true,
			DarkName: req.Resolved.ThemeDark, LightName: req.Resolved.ThemeLight,
		},
	})
	if err != nil {
		return err
	}
	_, err = tea.NewProgram(m, tea.WithContext(ctx)).Run()
	assert.That(m.be != nil, "model backend must be set")
	return err
}
