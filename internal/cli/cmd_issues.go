package cli

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/infrashift/gojira/internal/assert"
	"github.com/infrashift/gojira/internal/service"
	"github.com/infrashift/gojira/jiraclient"
)

func newIssueCmd(app *App) *cobra.Command {
	assert.That(app != nil, "app must not be nil")
	cmd := &cobra.Command{Use: "issue", Short: "Create, read, update, transition, and link Jira issues"}
	cmd.AddCommand(
		newIssueGetCmd(app),
		newIssueCreateCmd(app),
		newIssueUpdateCmd(app),
		newIssueDeleteCmd(app),
		newIssueAssignCmd(app),
		newIssueTransitionsCmd(app),
		newIssueTransitionCmd(app),
		newIssueLinkCmd(app),
		newIssueWatchCmd(app),
		newIssueVoteCmd(app),
	)
	assert.That(len(cmd.Commands()) == 10, "issue command must register 10 subcommands")
	return cmd
}

func newIssueGetCmd(app *App) *cobra.Command {
	assert.That(app != nil, "app must not be nil")
	cmd := &cobra.Command{
		Use:   "get <key>",
		Short: "Fetch a Jira issue by key; -o markdown adds comments and child issues",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			svc, _, _, err := app.service("")
			if err != nil {
				return err
			}
			ctx := cmd.Context()
			if err := prepareFor(ctx, svc, app.Output != outTable); err != nil {
				return err
			}
			if app.Output == outMarkdown {
				view, err := svc.IssueView(ctx, args[0])
				if err != nil {
					return err
				}
				return app.writeLine(strings.TrimRight(service.IssueMarkdown(view), "\n"))
			}
			issue, err := svc.Client().GetIssue(ctx, args[0])
			if err != nil {
				return err
			}
			return printIssue(app, issue)
		},
	}
	assert.That(cmd.Use == "get <key>", "issue get use must match")
	return cmd
}

func printIssue(app *App, issue jiraclient.Issue) error {
	assert.That(app != nil, "app must not be nil")
	assert.That(len(app.Output) < 64, "output mode must stay short")
	if app.Output == outJSON {
		return app.writeJSON(issue)
	}
	return app.writeIssues([]jiraclient.Issue{issue})
}

func newIssueDeleteCmd(app *App) *cobra.Command {
	assert.That(app != nil, "app must not be nil")
	var subtasks bool
	cmd := &cobra.Command{
		Use:   "delete <key>",
		Short: "Delete a Jira issue by key",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, _, _, err := app.jiraClient()
			if err != nil {
				return err
			}
			if err := client.DeleteIssue(cmd.Context(), args[0], subtasks); err != nil {
				return err
			}
			return app.writeLine("Deleted " + args[0])
		},
	}
	cmd.Flags().BoolVar(&subtasks, "delete-subtasks", false, "Delete child subtasks too")
	assert.That(cmd.Use == "delete <key>", "issue delete use must match")
	return cmd
}

func newIssueAssignCmd(app *App) *cobra.Command {
	assert.That(app != nil, "app must not be nil")
	cmd := &cobra.Command{
		Use:   "assign <key> <me|none|account-id|email>",
		Short: "Assign an issue to a user, or unassign it with none",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			svc, _, _, err := app.service("")
			if err != nil {
				return err
			}
			if err := svc.Assign(cmd.Context(), args[0], args[1]); err != nil {
				return err
			}
			return app.writeLine("Assigned " + args[0])
		},
	}
	assert.That(strings.HasPrefix(cmd.Use, "assign"), "issue assign use must match")
	return cmd
}

func newIssueTransitionsCmd(app *App) *cobra.Command {
	assert.That(app != nil, "app must not be nil")
	cmd := &cobra.Command{
		Use:   "transitions <key>",
		Short: "List available workflow transitions for an issue",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, _, _, err := app.jiraClient()
			if err != nil {
				return err
			}
			trs, err := client.ListTransitions(cmd.Context(), args[0])
			if err != nil {
				return err
			}
			if app.Output == "json" {
				return app.writeJSON(trs)
			}
			rows := make([][]string, 0, len(trs))
			for _, tr := range trs {
				rows = append(rows, []string{tr.ID, tr.Name, tr.To.Name})
			}
			return app.writeTable([]string{"ID", "NAME", "TARGET"}, rows)
		},
	}
	assert.That(cmd.Use == "transitions <key>", "transitions use must match")
	return cmd
}

func newIssueLinkCmd(app *App) *cobra.Command {
	assert.That(app != nil, "app must not be nil")
	cmd := &cobra.Command{
		Use:   "link <type> <inward-key> <outward-key>",
		Short: "Link two Jira issues",
		Args:  cobra.ExactArgs(3),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, _, _, err := app.jiraClient()
			if err != nil {
				return err
			}
			if err := client.LinkIssues(cmd.Context(), args[0], args[1], args[2]); err != nil {
				return err
			}
			return app.writeLine("Linked " + args[1] + " -> " + args[2])
		},
	}
	assert.That(cmd.Use == "link <type> <inward-key> <outward-key>", "link use must match")
	return cmd
}

func newIssueWatchCmd(app *App) *cobra.Command {
	assert.That(app != nil, "app must not be nil")
	cmd := &cobra.Command{
		Use:   "watch <key> <account-id>",
		Short: "Add a watcher to an issue",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, _, _, err := app.jiraClient()
			if err != nil {
				return err
			}
			if err := client.AddWatcher(cmd.Context(), args[0], args[1]); err != nil {
				return err
			}
			return app.writeLine("Added watcher to " + args[0])
		},
	}
	assert.That(cmd.Use == "watch <key> <account-id>", "watch use must match")
	return cmd
}

func newIssueVoteCmd(app *App) *cobra.Command {
	assert.That(app != nil, "app must not be nil")
	cmd := &cobra.Command{
		Use:   "vote <key>",
		Short: "Vote for a Jira issue",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, _, _, err := app.jiraClient()
			if err != nil {
				return err
			}
			if err := client.AddVote(cmd.Context(), args[0]); err != nil {
				return err
			}
			return app.writeLine("Voted for " + args[0])
		},
	}
	assert.That(cmd.Use == "vote <key>", "vote use must match")
	return cmd
}

func newCommentCmd(app *App) *cobra.Command {
	assert.That(app != nil, "app must not be nil")
	cmd := &cobra.Command{Use: "comment", Short: "List, add, edit, and delete issue comments"}
	cmd.AddCommand(newCommentListCmd(app), newCommentAddCmd(app), newCommentEditCmd(app), newCommentDeleteCmd(app))
	assert.That(len(cmd.Commands()) == 4, "comment command must have 4 subcommands")
	return cmd
}

func newCommentListCmd(app *App) *cobra.Command {
	assert.That(app != nil, "app must not be nil")
	cmd := &cobra.Command{
		Use:   "list <key>",
		Short: "List comments on an issue",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, _, _, err := app.jiraClient()
			if err != nil {
				return err
			}
			list, err := client.ListComments(cmd.Context(), args[0], 0, 50)
			if err != nil {
				return err
			}
			if app.Output == "json" {
				return app.writeJSON(list)
			}
			rows := make([][]string, 0, len(list.Comments))
			for _, c := range list.Comments {
				author := ""
				if c.Author != nil {
					author = c.Author.DisplayName
				}
				rows = append(rows, []string{c.ID, author, c.BodyMarkdown()})
			}
			return app.writeTable([]string{"ID", "AUTHOR", "BODY"}, rows)
		},
	}
	assert.That(cmd.Use == "list <key>", "comment list use must match")
	return cmd
}

func newCommentDeleteCmd(app *App) *cobra.Command {
	assert.That(app != nil, "app must not be nil")
	cmd := &cobra.Command{
		Use:   "delete <key> <comment-id>",
		Short: "Delete a comment from an issue",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, _, _, err := app.jiraClient()
			if err != nil {
				return err
			}
			if err := client.DeleteComment(cmd.Context(), args[0], args[1]); err != nil {
				return err
			}
			return app.writeLine("Deleted comment " + args[1])
		},
	}
	assert.That(cmd.Use == "delete <key> <comment-id>", "comment delete use must match")
	return cmd
}

func newWorklogCmd(app *App) *cobra.Command {
	assert.That(app != nil, "app must not be nil")
	cmd := &cobra.Command{Use: "worklog", Short: "List and add issue worklogs"}
	var timeSpent, note, checks string
	addCmd := &cobra.Command{
		Use:   "add <key>",
		Short: "Record time spent on an issue",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			svc, _, _, err := app.service(checks)
			if err != nil {
				return err
			}
			res, err := svc.AddWorklog(cmd.Context(), args[0], timeSpent, note)
			if err != nil {
				return app.writeFailure(err)
			}
			return app.writeResult(res, args[0], "Logged "+timeSpent)
		},
	}
	addCmd.Flags().StringVar(&timeSpent, "time", "", "Time spent (for example 1h 30m)")
	addCmd.Flags().StringVar(&note, "comment", "", "Optional Markdown worklog comment")
	addCmd.Flags().StringVar(&checks, "checks", "", "Content check mode: default, warn, or off")
	listCmd := &cobra.Command{
		Use:   "list <key>",
		Short: "List worklogs on an issue",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, _, _, err := app.jiraClient()
			if err != nil {
				return err
			}
			wls, err := client.ListWorklogs(cmd.Context(), args[0])
			if err != nil {
				return err
			}
			return app.writeJSON(wls)
		},
	}
	cmd.AddCommand(listCmd, addCmd)
	assert.That(len(cmd.Commands()) == 2, "worklog command must have 2 subcommands")
	return cmd
}

func newAttachmentCmd(app *App) *cobra.Command {
	assert.That(app != nil, "app must not be nil")
	cmd := &cobra.Command{Use: "attachment", Short: "Upload issue attachments"}
	uploadCmd := &cobra.Command{
		Use:   "upload <key> <file>",
		Short: "Upload a file attachment to an issue",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			data, err := os.ReadFile(args[1])
			if err != nil {
				return err
			}
			client, _, _, err := app.jiraClient()
			if err != nil {
				return err
			}
			atts, err := client.UploadAttachment(cmd.Context(), args[0], filepath.Base(args[1]), data)
			if err != nil {
				return err
			}
			return app.writeJSON(atts)
		},
	}
	cmd.AddCommand(uploadCmd)
	assert.That(len(cmd.Commands()) == 1, "attachment command must have 1 subcommand")
	return cmd
}
