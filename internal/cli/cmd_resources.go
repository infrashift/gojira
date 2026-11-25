package cli

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/infrashift/mcp-jira/internal/assert"
)

func newProjectCmd(app *App) *cobra.Command {
	assert.That(app != nil, "app must not be nil")
	cmd := &cobra.Command{Use: "project", Short: "Inspect Jira projects, components, and versions"}
	cmd.AddCommand(
		newProjectListCmd(app),
		newProjectGetCmd(app),
		newProjectComponentsCmd(app),
		newProjectVersionsCmd(app),
	)
	assert.That(len(cmd.Commands()) == 4, "project command must have 4 subcommands")
	return cmd
}

func newProjectListCmd(app *App) *cobra.Command {
	assert.That(app != nil, "app must not be nil")
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List visible Jira projects",
		RunE: func(cmd *cobra.Command, _ []string) error {
			client, _, _, err := app.jiraClient()
			if err != nil {
				return err
			}
			items, err := client.ListProjects(cmd.Context())
			if err != nil {
				return err
			}
			if app.Output == "json" {
				return app.writeJSON(items)
			}
			rows := make([][]string, 0, len(items))
			for _, p := range items {
				rows = append(rows, []string{p.Key, p.Name, p.ProjectTypeKey})
			}
			return app.writeTable([]string{"KEY", "NAME", "TYPE"}, rows)
		},
	}
	assert.That(cmd.Use == "list", "project list use must equal list")
	return cmd
}

func newProjectGetCmd(app *App) *cobra.Command {
	assert.That(app != nil, "app must not be nil")
	cmd := &cobra.Command{
		Use:   "get <key>",
		Short: "Fetch one Jira project",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, _, _, err := app.jiraClient()
			if err != nil {
				return err
			}
			p, err := client.GetProject(cmd.Context(), args[0])
			if err != nil {
				return err
			}
			return app.writeJSON(p)
		},
	}
	assert.That(cmd.Use == "get <key>", "project get use must match")
	return cmd
}

func newProjectComponentsCmd(app *App) *cobra.Command {
	assert.That(app != nil, "app must not be nil")
	cmd := &cobra.Command{
		Use:   "components <key>",
		Short: "List components of a project",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, _, _, err := app.jiraClient()
			if err != nil {
				return err
			}
			items, err := client.ListComponents(cmd.Context(), args[0])
			if err != nil {
				return err
			}
			return app.writeJSON(items)
		},
	}
	assert.That(cmd.Use == "components <key>", "project components use must match")
	return cmd
}

func newProjectVersionsCmd(app *App) *cobra.Command {
	assert.That(app != nil, "app must not be nil")
	cmd := &cobra.Command{
		Use:   "versions <key>",
		Short: "List release versions of a project",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, _, _, err := app.jiraClient()
			if err != nil {
				return err
			}
			items, err := client.ListVersions(cmd.Context(), args[0])
			if err != nil {
				return err
			}
			return app.writeJSON(items)
		},
	}
	assert.That(cmd.Use == "versions <key>", "project versions use must match")
	return cmd
}

func newUserCmd(app *App) *cobra.Command {
	assert.That(app != nil, "app must not be nil")
	cmd := &cobra.Command{Use: "user", Short: "Inspect Jira user profiles"}
	cmd.AddCommand(
		&cobra.Command{
			Use:   "myself",
			Short: "Fetch the authenticated user profile",
			RunE: func(cmd *cobra.Command, _ []string) error {
				client, _, _, err := app.jiraClient()
				if err != nil {
					return err
				}
				u, err := client.GetMyself(cmd.Context())
				if err != nil {
					return err
				}
				return app.writeJSON(u)
			},
		},
		&cobra.Command{
			Use:   "search <query>",
			Short: "Search Jira users",
			Args:  cobra.ExactArgs(1),
			RunE: func(cmd *cobra.Command, args []string) error {
				client, _, _, err := app.jiraClient()
				if err != nil {
					return err
				}
				users, err := client.SearchUsers(cmd.Context(), args[0], 25)
				if err != nil {
					return err
				}
				return app.writeJSON(users)
			},
		},
	)
	assert.That(len(cmd.Commands()) == 2, "user command must have 2 subcommands")
	return cmd
}

func newBoardCmd(app *App) *cobra.Command {
	assert.That(app != nil, "app must not be nil")
	cmd := &cobra.Command{Use: "board", Short: "Inspect Jira Software agile boards"}
	cmd.AddCommand(newBoardListCmd(app), newBoardBacklogCmd(app), newBoardEpicsCmd(app))
	assert.That(len(cmd.Commands()) == 3, "board command must have 3 subcommands")
	return cmd
}

func newBoardListCmd(app *App) *cobra.Command {
	assert.That(app != nil, "app must not be nil")
	var project string
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List agile boards",
		RunE: func(cmd *cobra.Command, _ []string) error {
			client, _, _, err := app.jiraClient()
			if err != nil {
				return err
			}
			boards, err := client.ListBoards(cmd.Context(), project, 0, 50)
			if err != nil {
				return err
			}
			if app.Output == "json" {
				return app.writeJSON(boards)
			}
			rows := make([][]string, 0, len(boards.Values))
			for _, b := range boards.Values {
				rows = append(rows, []string{strconv.Itoa(b.ID), b.Name, b.Type})
			}
			return app.writeTable([]string{"ID", "NAME", "TYPE"}, rows)
		},
	}
	cmd.Flags().StringVarP(&project, "project", "p", "", "Filter boards by project key")
	assert.That(cmd.Use == "list", "board list use must equal list")
	return cmd
}

func newBoardBacklogCmd(app *App) *cobra.Command {
	assert.That(app != nil, "app must not be nil")
	cmd := &cobra.Command{
		Use:   "backlog <board-id>",
		Short: "List backlog issues on a board",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := strconv.Atoi(args[0])
			if err != nil {
				return err
			}
			client, _, _, err := app.jiraClient()
			if err != nil {
				return err
			}
			res, err := client.ListBoardBacklog(cmd.Context(), id, 0, 50)
			if err != nil {
				return err
			}
			return app.writeJSON(res)
		},
	}
	assert.That(cmd.Use == "backlog <board-id>", "board backlog use must match")
	return cmd
}

func newBoardEpicsCmd(app *App) *cobra.Command {
	assert.That(app != nil, "app must not be nil")
	cmd := &cobra.Command{
		Use:   "epics <board-id>",
		Short: "List epics on a board",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := strconv.Atoi(args[0])
			if err != nil {
				return err
			}
			client, _, _, err := app.jiraClient()
			if err != nil {
				return err
			}
			res, err := client.ListBoardEpics(cmd.Context(), id, 0, 50)
			if err != nil {
				return err
			}
			return app.writeJSON(res)
		},
	}
	assert.That(cmd.Use == "epics <board-id>", "board epics use must match")
	return cmd
}

func newSprintCmd(app *App) *cobra.Command {
	assert.That(app != nil, "app must not be nil")
	cmd := &cobra.Command{Use: "sprint", Short: "Manage Jira Software sprints"}
	cmd.AddCommand(newSprintListCmd(app), newSprintIssuesCmd(app), newSprintCreateCmd(app), newSprintMoveCmd(app))
	assert.That(len(cmd.Commands()) == 4, "sprint command must have 4 subcommands")
	return cmd
}

func newSprintListCmd(app *App) *cobra.Command {
	assert.That(app != nil, "app must not be nil")
	var state string
	cmd := &cobra.Command{
		Use:   "list <board-id>",
		Short: "List sprints on a board",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := strconv.Atoi(args[0])
			if err != nil {
				return err
			}
			client, _, _, err := app.jiraClient()
			if err != nil {
				return err
			}
			res, err := client.ListBoardSprints(cmd.Context(), id, state)
			if err != nil {
				return err
			}
			if app.Output == "json" {
				return app.writeJSON(res)
			}
			rows := make([][]string, 0, len(res.Values))
			for _, s := range res.Values {
				rows = append(rows, []string{strconv.Itoa(s.ID), s.Name, s.State, s.Goal})
			}
			return app.writeTable([]string{"ID", "NAME", "STATE", "GOAL"}, rows)
		},
	}
	cmd.Flags().StringVar(&state, "state", "", "Filter sprint state: active, future, or closed")
	assert.That(cmd.Use == "list <board-id>", "sprint list use must match")
	return cmd
}

func newSprintIssuesCmd(app *App) *cobra.Command {
	assert.That(app != nil, "app must not be nil")
	cmd := &cobra.Command{
		Use:   "issues <sprint-id>",
		Short: "List issues in a sprint",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := strconv.Atoi(args[0])
			if err != nil {
				return err
			}
			client, _, _, err := app.jiraClient()
			if err != nil {
				return err
			}
			res, err := client.ListSprintIssues(cmd.Context(), id, 0, 50)
			if err != nil {
				return err
			}
			return app.writeJSON(res)
		},
	}
	assert.That(cmd.Use == "issues <sprint-id>", "sprint issues use must match")
	return cmd
}

func newSprintCreateCmd(app *App) *cobra.Command {
	assert.That(app != nil, "app must not be nil")
	var goal string
	cmd := &cobra.Command{
		Use:   "create <board-id> <name>",
		Short: "Create a new sprint on a board",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := strconv.Atoi(args[0])
			if err != nil {
				return err
			}
			client, _, _, err := app.jiraClient()
			if err != nil {
				return err
			}
			sp, err := client.CreateSprint(cmd.Context(), args[1], id, goal)
			if err != nil {
				return err
			}
			return app.writeJSON(sp)
		},
	}
	cmd.Flags().StringVar(&goal, "goal", "", "Sprint goal text")
	assert.That(cmd.Use == "create <board-id> <name>", "sprint create use must match")
	return cmd
}

func newSprintMoveCmd(app *App) *cobra.Command {
	assert.That(app != nil, "app must not be nil")
	cmd := &cobra.Command{
		Use:   "move <sprint-id> <issue-key>...",
		Short: "Move issues into a sprint",
		Args:  cobra.MinimumNArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := strconv.Atoi(args[0])
			if err != nil {
				return err
			}
			client, _, _, err := app.jiraClient()
			if err != nil {
				return err
			}
			if err := client.MoveIssuesToSprint(cmd.Context(), id, args[1:]); err != nil {
				return err
			}
			return app.writeLine(fmt.Sprintf("Moved %d issue(s) to sprint %d", len(args)-1, id))
		},
	}
	assert.That(cmd.Use == "move <sprint-id> <issue-key>...", "sprint move use must match")
	return cmd
}

func newEpicCmd(app *App) *cobra.Command {
	assert.That(app != nil, "app must not be nil")
	cmd := &cobra.Command{Use: "epic", Short: "Inspect and update Jira agile epics"}
	cmd.AddCommand(
		&cobra.Command{
			Use:   "issues <epic-key>",
			Short: "List issues assigned to an epic",
			Args:  cobra.ExactArgs(1),
			RunE: func(cmd *cobra.Command, args []string) error {
				client, _, _, err := app.jiraClient()
				if err != nil {
					return err
				}
				res, err := client.ListEpicIssues(cmd.Context(), args[0], 0, 50)
				if err != nil {
					return err
				}
				return app.writeJSON(res)
			},
		},
		&cobra.Command{
			Use:   "move <epic-key> <issue-key>...",
			Short: "Assign issues to an epic",
			Args:  cobra.MinimumNArgs(2),
			RunE: func(cmd *cobra.Command, args []string) error {
				client, _, _, err := app.jiraClient()
				if err != nil {
					return err
				}
				if err := client.MoveIssuesToEpic(cmd.Context(), args[0], args[1:]); err != nil {
					return err
				}
				return app.writeLine("Assigned issues to epic " + args[0])
			},
		},
	)
	assert.That(len(cmd.Commands()) == 2, "epic command must have 2 subcommands")
	return cmd
}

func newMetadataCmd(app *App) *cobra.Command {
	assert.That(app != nil, "app must not be nil")
	cmd := &cobra.Command{Use: "meta", Short: "Inspect Jira fields, issue types, priorities, statuses, filters, dashboards, and server info"}
	specs := []struct {
		use   string
		short string
		kind  string
	}{
		{"fields", "List Jira fields", "fields"},
		{"issuetypes", "List issue types", "issuetypes"},
		{"priorities", "List priorities", "priorities"},
		{"statuses", "List statuses", "statuses"},
		{"resolutions", "List resolutions", "resolutions"},
		{"filters", "List favorite filters", "filters"},
		{"dashboards", "List dashboards", "dashboards"},
		{"server-info", "Show Jira server info", "server-info"},
	}
	for _, sp := range specs {
		cmd.AddCommand(newMetaItemCmd(app, sp.use, sp.short, sp.kind))
	}
	assert.That(len(cmd.Commands()) == len(specs), "meta command must register all specs")
	return cmd
}

func newMetaItemCmd(app *App, use, short, kind string) *cobra.Command {
	assert.That(app != nil && use != "", "app and use must stay valid")
	cmd := &cobra.Command{
		Use:   use,
		Short: short,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runMetaKind(cmd, app, kind)
		},
	}
	assert.That(cmd.Use == use, "meta subcommand use must match")
	return cmd
}

func runMetaKind(cmd *cobra.Command, app *App, kind string) error {
	assert.That(cmd != nil && app != nil, "cmd and app must not be nil")
	client, _, _, err := app.jiraClient()
	if err != nil {
		return err
	}
	ctx := cmd.Context()
	var out any
	switch kind {
	case "fields":
		out, err = client.ListFields(ctx)
	case "issuetypes":
		out, err = client.ListIssueTypes(ctx)
	case "priorities":
		out, err = client.ListPriorities(ctx)
	case "statuses":
		out, err = client.ListStatuses(ctx)
	case "resolutions":
		out, err = client.ListResolutions(ctx)
	case "filters":
		out, err = client.ListFilters(ctx)
	case "dashboards":
		out, err = client.ListDashboards(ctx)
	case "server-info":
		out, err = client.GetServerInfo(ctx)
	default:
		return fmt.Errorf("%w: unknown metadata kind %q", errCLI, kind)
	}
	if err != nil {
		return err
	}
	assert.That(kind != "", "metadata kind must not be empty")
	return app.writeJSON(out)
}

func newTUICmd(app *App) *cobra.Command {
	assert.That(app != nil, "app must not be nil")
	var readOnly bool
	cmd := &cobra.Command{
		Use:   "tui",
		Short: "Launch the Bubble Tea v2 Jira terminal interface",
		RunE: func(cmd *cobra.Command, _ []string) error {
			if app.TUI == nil {
				return fmt.Errorf("%w: TUI runner is not registered", errCLI)
			}
			client, res, paths, err := app.jiraClient()
			if err != nil {
				return err
			}
			eng, err := app.templateEngine()
			if err != nil {
				return err
			}
			return app.TUI.Run(cmd.Context(), TUIRequest{
				Client: client, Templates: eng, Resolved: res, Paths: paths,
				ThemeFlag: strings.TrimSpace(app.Theme), ReadOnly: readOnly,
			})
		},
	}
	cmd.Flags().BoolVar(&readOnly, "read-only", false, "Turn off every write key in the TUI")
	assert.That(cmd.Use == "tui", "tui command use must equal tui")
	return cmd
}

func newMCPCmd(app *App) *cobra.Command {
	assert.That(app != nil, "app must not be nil")
	var readOnly bool
	cmd := &cobra.Command{
		Use:   "mcp",
		Short: "Serve Jira tools, resources, and prompts over MCP v2 stdio",
		RunE: func(cmd *cobra.Command, _ []string) error {
			if app.MCP == nil {
				return fmt.Errorf("%w: MCP server runner is not registered", errCLI)
			}
			client, _, _, err := app.jiraClient()
			if err != nil {
				return err
			}
			eng, err := app.templateEngine()
			if err != nil {
				return err
			}
			return app.MCP.Run(cmd.Context(), client, eng, readOnly)
		},
	}
	cmd.Flags().BoolVar(&readOnly, "read-only", false, "Omit write tools from MCP discovery and dispatch")
	assert.That(cmd.Use == "mcp", "mcp command use must equal mcp")
	return cmd
}
