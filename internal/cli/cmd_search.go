package cli

import (
	"context"
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/infrashift/gojira/internal/assert"
	"github.com/infrashift/gojira/internal/service"
	"github.com/infrashift/gojira/jiraclient"
)

// searchFlags holds the flags of search.
type searchFlags struct {
	preset   string
	project  string
	assignee string
	statuses []string
	sprint   string
	types    []string
	labels   []string
	epic     string
	text     string
	cursor   string
	limit    int
}

func newSearchCmd(app *App) *cobra.Command {
	assert.That(app != nil, "app must not be nil")
	f := &searchFlags{}
	cmd := &cobra.Command{
		Use:   "search [jql]",
		Short: "Search Jira issues with JQL, a named preset, or filter flags",
		Long: "Search Jira issues. Give raw JQL, --preset, or filter flags; do not mix them.\n" +
			"Presets: my-sprint, assigned, unassigned, review, blocked, recent.\n" +
			"Use --cursor with the next page token of the last page to read the next page.",
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return f.run(cmd, app, args)
		},
	}
	fs := cmd.Flags()
	fs.StringVar(&f.preset, "preset", "", "Preset: my-sprint, assigned, unassigned, review, blocked, or recent")
	fs.StringVarP(&f.project, "project", "p", "", "Project key (default: default_project)")
	fs.StringVar(&f.assignee, "assignee", "", "Assignee: me, none, or an account ID")
	fs.StringArrayVar(&f.statuses, "status", nil, "Status name (repeatable)")
	fs.StringVar(&f.sprint, "sprint", "", "Sprint: active, future, backlog, or a sprint ID")
	fs.StringArrayVar(&f.types, "type", nil, "Issue type (repeatable)")
	fs.StringArrayVar(&f.labels, "label", nil, "Label (repeatable)")
	fs.StringVar(&f.epic, "epic", "", "Parent epic key")
	fs.StringVar(&f.text, "text", "", "Text in the summary, description, or comments")
	fs.StringVar(&f.cursor, "cursor", "", "Opaque next page token from the last page")
	fs.IntVar(&f.limit, "limit", 50, "Maximum issues on one page (1-100)")
	assert.That(cmd.Use == "search [jql]", "search use must match")
	return cmd
}

// filter returns the filter flags as an issue filter.
func (f *searchFlags) filter() jiraclient.IssueFilter {
	assert.That(f != nil, "flags must not be nil")
	out := jiraclient.IssueFilter{
		Project: strings.TrimSpace(f.project), Assignee: strings.TrimSpace(f.assignee),
		Statuses: cleanList(f.statuses), Sprint: strings.TrimSpace(f.sprint), Types: cleanList(f.types),
		Labels: cleanList(f.labels), Epic: strings.TrimSpace(f.epic), Text: strings.TrimSpace(f.text),
	}
	assert.That(len(out.Statuses) <= len(f.statuses), "clean lists must not grow")
	return out
}

// hasFilter reports whether the user gave a filter flag other than --project.
func (f *searchFlags) hasFilter() bool {
	assert.That(f != nil, "flags must not be nil")
	in := f.filter()
	set := in.Assignee != "" || in.Sprint != "" || in.Epic != "" || in.Text != "" ||
		len(in.Statuses) > 0 || len(in.Types) > 0 || len(in.Labels) > 0
	assert.That(in.Project == strings.TrimSpace(f.project), "project must pass through the filter")
	return set
}

// run picks the query, reads one page, and prints it.
func (f *searchFlags) run(cmd *cobra.Command, app *App, args []string) error {
	assert.That(f != nil && app != nil, "flags and app must not be nil")
	assert.That(len(args) <= 1, "search takes at most one argument")
	if f.limit < 1 || f.limit > 100 {
		return fmt.Errorf("%w: --limit must be 1 to 100", errCLI)
	}
	jql := ""
	if len(args) == 1 {
		jql = strings.TrimSpace(args[0])
	}
	modes := 0
	for _, on := range []bool{jql != "", strings.TrimSpace(f.preset) != "", f.hasFilter()} {
		if on {
			modes++
		}
	}
	if modes > 1 {
		return fmt.Errorf("%w: give JQL, --preset, or filter flags, not more than one", errCLI)
	}
	svc, _, _, err := app.service("")
	if err != nil {
		return err
	}
	page, err := f.page(cmd.Context(), svc, jql)
	if err != nil {
		return err
	}
	return app.writePage(page)
}

// page runs the query of the chosen mode.
func (f *searchFlags) page(ctx context.Context, svc *service.Service, jql string) (service.Page, error) {
	assert.That(f != nil && svc != nil, "flags and service must not be nil")
	assert.That(ctx != nil, "context must not be nil")
	preset := strings.TrimSpace(f.preset)
	if jql == "" && preset == "" && !f.hasFilter() {
		preset = "assigned"
	}
	if preset != "" {
		if len(preset) > maxPresetName {
			return service.Page{}, fmt.Errorf("%w: --preset exceeds %d bytes", errCLI, maxPresetName)
		}
		q, err := svc.PresetJQL(preset)
		if err != nil {
			return service.Page{}, err
		}
		jql = q
	}
	if jql != "" {
		return svc.Search(ctx, jql, f.cursor, f.limit)
	}
	return svc.SearchView(ctx, service.ViewSearch, f.filter(), f.cursor, f.limit)
}

// writePage prints a page as JSON, or as a table with a hint for the next page.
func (a *App) writePage(page service.Page) error {
	assert.That(a != nil, "app must not be nil")
	assert.That(len(page.Issues) <= 1000, "page must stay bounded")
	if a.Output == outJSON {
		return a.writeJSON(page)
	}
	if err := a.writeIssues(page.Issues); err != nil {
		return err
	}
	if page.Last || page.Next == "" {
		return nil
	}
	return a.writeLine("more: --cursor " + page.Next)
}
