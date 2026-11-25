package tui

import (
	"context"

	tea "charm.land/bubbletea/v2"

	"github.com/infrashift/mcp-jira/internal/assert"
	"github.com/infrashift/mcp-jira/internal/config"
	"github.com/infrashift/mcp-jira/internal/jira"
	"github.com/infrashift/mcp-jira/internal/templates"
	"github.com/infrashift/mcp-jira/internal/theme"
)

// Runner satisfies cli.TUIRunner and launches the Bubble Tea v2 program.
type Runner struct{}

// Run loads dynamic themes from XDG config and executes the TUI program.
func (Runner) Run(ctx context.Context, client *jira.Client, eng *templates.Engine, resolved config.Resolved, paths config.Paths) error {
	assert.That(ctx != nil && client != nil, "context and Jira client must not be nil")
	fileThemes, themeErrs := theme.LoadDir(paths.Themes)
	m, err := New(ctx, Options{
		Service:   client,
		Templates: eng,
		Resolved:  resolved,
		Paths:     paths,
		Themes:    fileThemes,
		ThemeErrs: themeErrs,
		Choice: theme.Choice{
			Config:    resolved.Theme,
			NoColor:   resolved.NoColor,
			Dark:      true,
			DarkName:  resolved.ThemeDark,
			LightName: resolved.ThemeLight,
		},
	})
	if err != nil {
		return err
	}
	p := tea.NewProgram(m, tea.WithContext(ctx))
	_, err = p.Run()
	assert.That(paths.Themes != "", "theme path must stay set")
	return err
}
