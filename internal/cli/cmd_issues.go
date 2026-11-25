package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/infrashift/mcp-jira/internal/assert"
	"github.com/infrashift/mcp-jira/internal/jira"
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
		Short: "Fetch a Jira issue by key",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, _, _, err := app.jiraClient()
			if err != nil {
				return err
			}
			issue, err := client.GetIssue(cmd.Context(), args[0])
			if err != nil {
				return err
			}
			return printIssue(app, issue)
		},
	}
	assert.That(cmd.Use == "get <key>", "issue get use must match")
	return cmd
}

func printIssue(app *App, issue jira.Issue) error {
	assert.That(app != nil, "app must not be nil")
	assert.That(len(app.Output) < 64, "output mode must stay short")
	if app.Output == "json" {
		return app.writeJSON(issue)
	}
	if app.Output == "markdown" {
		var b strings.Builder
		fmt.Fprintf(&b, "# %s: %s\n\n", issue.Key, issue.Fields.Summary)
		fmt.Fprintf(&b, "- **Status:** %s\n", issue.Fields.Status.Name)
		fmt.Fprintf(&b, "- **Type:** %s\n", issue.Fields.IssueType.Name)
		if issue.Fields.Priority != nil {
			fmt.Fprintf(&b, "- **Priority:** %s\n", issue.Fields.Priority.Name)
		}
		if issue.Fields.Assignee != nil {
			fmt.Fprintf(&b, "- **Assignee:** %s\n", issue.Fields.Assignee.DisplayName)
		}
		if md := issue.DescriptionMarkdown(); md != "" {
			fmt.Fprintf(&b, "\n%s\n", md)
		}
		return app.writeLine(strings.TrimRight(b.String(), "\n"))
	}
	assignee := "Unassigned"
	if issue.Fields.Assignee != nil {
		assignee = issue.Fields.Assignee.DisplayName
	}
	return app.writeTable(
		[]string{"KEY", "TYPE", "STATUS", "ASSIGNEE", "SUMMARY"},
		[][]string{{issue.Key, issue.Fields.IssueType.Name, issue.Fields.Status.Name, assignee, issue.Fields.Summary}},
	)
}

func newIssueCreateCmd(app *App) *cobra.Command {
	assert.That(app != nil, "app must not be nil")
	var project, issueType, summary, desc, priority, parent string
	var labels []string
	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create a Jira issue with a Markdown description",
		RunE: func(cmd *cobra.Command, _ []string) error {
			client, res, _, err := app.jiraClient()
			if err != nil {
				return err
			}
			if project == "" {
				project = res.DefaultProject
			}
			out, err := client.CreateIssue(cmd.Context(), jira.CreateIssueInput{
				ProjectKey:          project,
				IssueType:           issueType,
				Summary:             summary,
				DescriptionMarkdown: desc,
				Priority:            priority,
				ParentKey:           parent,
				Labels:              labels,
			})
			if err != nil {
				return err
			}
			return app.writeJSON(out)
		},
	}
	cmd.Flags().StringVarP(&project, "project", "p", "", "Project key")
	cmd.Flags().StringVarP(&issueType, "type", "t", "Task", "Issue type")
	cmd.Flags().StringVarP(&summary, "summary", "s", "", "Issue summary")
	cmd.Flags().StringVarP(&desc, "description", "d", "", "Markdown description")
	cmd.Flags().StringVar(&priority, "priority", "", "Priority name")
	cmd.Flags().StringVar(&parent, "parent", "", "Parent or epic key")
	cmd.Flags().StringSliceVar(&labels, "label", nil, "Issue labels")
	assert.That(cmd.Use == "create", "issue create use must match")
	return cmd
}

func newIssueUpdateCmd(app *App) *cobra.Command {
	assert.That(app != nil, "app must not be nil")
	var summary, desc, priority string
	cmd := &cobra.Command{
		Use:   "update <key>",
		Short: "Update fields on a Jira issue",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, _, _, err := app.jiraClient()
			if err != nil {
				return err
			}
			if err := client.UpdateIssue(cmd.Context(), args[0], jira.UpdateIssueInput{
				Summary:             jira.NonEmpty(summary),
				DescriptionMarkdown: jira.NonEmpty(desc),
				Priority:            jira.NonEmpty(priority),
			}); err != nil {
				return err
			}
			return app.writeLine("Updated " + args[0])
		},
	}
	cmd.Flags().StringVarP(&summary, "summary", "s", "", "New summary")
	cmd.Flags().StringVarP(&desc, "description", "d", "", "New Markdown description")
	cmd.Flags().StringVar(&priority, "priority", "", "New priority")
	assert.That(cmd.Use == "update <key>", "issue update use must match")
	return cmd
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
		Use:   "assign <key> [account-id]",
		Short: "Assign an issue to an account ID or unassign when empty",
		Args:  cobra.RangeArgs(1, 2),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, _, _, err := app.jiraClient()
			if err != nil {
				return err
			}
			accountID := ""
			if len(args) == 2 {
				accountID = args[1]
			}
			if err := client.AssignIssue(cmd.Context(), args[0], accountID); err != nil {
				return err
			}
			return app.writeLine("Assigned " + args[0])
		},
	}
	assert.That(cmd.Use == "assign <key> [account-id]", "issue assign use must match")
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

func newIssueTransitionCmd(app *App) *cobra.Command {
	assert.That(app != nil, "app must not be nil")
	cmd := &cobra.Command{
		Use:   "transition <key> <id-or-name>",
		Short: "Move an issue to another workflow status",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, _, _, err := app.jiraClient()
			if err != nil {
				return err
			}
			if err := client.TransitionIssue(cmd.Context(), args[0], args[1]); err != nil {
				return err
			}
			return app.writeLine("Transitioned " + args[0] + " -> " + args[1])
		},
	}
	assert.That(cmd.Use == "transition <key> <id-or-name>", "transition use must match")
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
	cmd := &cobra.Command{Use: "comment", Short: "List, add, and delete issue comments"}
	cmd.AddCommand(newCommentListCmd(app), newCommentAddCmd(app), newCommentDeleteCmd(app))
	assert.That(len(cmd.Commands()) == 3, "comment command must have 3 subcommands")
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

func newCommentAddCmd(app *App) *cobra.Command {
	assert.That(app != nil, "app must not be nil")
	var body string
	cmd := &cobra.Command{
		Use:   "add <key>",
		Short: "Add a Markdown comment to an issue",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, _, _, err := app.jiraClient()
			if err != nil {
				return err
			}
			c, err := client.AddComment(cmd.Context(), args[0], body)
			if err != nil {
				return err
			}
			return app.writeJSON(c)
		},
	}
	cmd.Flags().StringVarP(&body, "body", "b", "", "Markdown comment body")
	assert.That(cmd.Use == "add <key>", "comment add use must match")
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
	var timeSpent, note string
	addCmd := &cobra.Command{
		Use:   "add <key>",
		Short: "Record time spent on an issue",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, _, _, err := app.jiraClient()
			if err != nil {
				return err
			}
			wl, err := client.AddWorklog(cmd.Context(), args[0], timeSpent, note)
			if err != nil {
				return err
			}
			return app.writeJSON(wl)
		},
	}
	addCmd.Flags().StringVar(&timeSpent, "time", "", "Time spent (for example 1h 30m)")
	addCmd.Flags().StringVar(&note, "comment", "", "Optional Markdown worklog comment")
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

func newSearchCmd(app *App) *cobra.Command {
	assert.That(app != nil, "app must not be nil")
	var preset string
	var limit int
	cmd := &cobra.Command{
		Use:   "search [jql]",
		Short: "Search Jira issues with JQL or a named preset",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			jql := presetJQL(preset)
			if len(args) == 1 && strings.TrimSpace(args[0]) != "" {
				jql = args[0]
			}
			if strings.TrimSpace(jql) == "" {
				jql = "assignee = currentUser() AND statusCategory != Done ORDER BY updated DESC"
			}
			client, _, _, err := app.jiraClient()
			if err != nil {
				return err
			}
			res, err := client.SearchJQL(cmd.Context(), jql, 0, limit)
			if err != nil {
				return err
			}
			if app.Output == "json" {
				return app.writeJSON(res)
			}
			rows := make([][]string, 0, len(res.Issues))
			for _, iss := range res.Issues {
				assignee := "Unassigned"
				if iss.Fields.Assignee != nil {
					assignee = iss.Fields.Assignee.DisplayName
				}
				rows = append(rows, []string{iss.Key, iss.Fields.IssueType.Name, iss.Fields.Status.Name, assignee, iss.Fields.Summary})
			}
			return app.writeTable([]string{"KEY", "TYPE", "STATUS", "ASSIGNEE", "SUMMARY"}, rows)
		},
	}
	cmd.Flags().StringVar(&preset, "preset", "", "Preset: my-sprint, assigned, unassigned, blocked, review")
	cmd.Flags().IntVar(&limit, "limit", 50, "Maximum issues to return")
	assert.That(cmd.Use == "search [jql]", "search use must match")
	return cmd
}

func presetJQL(name string) string {
	assert.That(maxPresetName > 0, "preset name limit must stay positive")
	if len(name) > maxPresetName {
		return ""
	}
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "my-sprint":
		return "assignee = currentUser() AND sprint in openSprints() ORDER BY priority DESC"
	case "assigned":
		return "assignee = currentUser() AND statusCategory != Done ORDER BY updated DESC"
	case "unassigned":
		return "assignee is EMPTY AND statusCategory != Done ORDER BY priority DESC"
	case "blocked":
		return "status = Blocked OR labels = blocked ORDER BY updated DESC"
	case "review":
		return "status = \"In Review\" ORDER BY updated DESC"
	default:
		assert.That(name != "my-sprint", "my-sprint case already handled")
		return ""
	}
}
