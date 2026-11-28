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

// issueCreateFlags holds the flags of issue create.
type issueCreateFlags struct {
	project    string
	issueType  string
	summary    string
	desc       string
	descFile   string
	priority   string
	due        string
	noTemplate bool
	tpl        templateFlags
}

func newIssueCreateCmd(app *App) *cobra.Command {
	assert.That(app != nil, "app must not be nil")
	f := &issueCreateFlags{}
	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create a Jira issue from Markdown or from a CUE template",
		Long: "Create a Jira issue. Content checks run before the write.\n" +
			"Use --template with --data and --set to create from a CUE template.\n" + templateHelp(app),
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return f.run(cmd, app)
		},
	}
	fs := cmd.Flags()
	fs.StringVarP(&f.project, "project", "p", "", "Project key (default: default_project)")
	fs.StringVarP(&f.issueType, "type", "t", "Task", "Issue type")
	fs.StringVarP(&f.summary, "summary", "s", "", "Issue summary")
	fs.StringVar(&f.desc, "description", "", "Markdown description, or - for stdin")
	fs.StringVar(&f.descFile, "description-file", "", "File with the Markdown description, or - for stdin")
	fs.StringVar(&f.priority, "priority", "", "Priority name")
	fs.StringVar(&f.due, "due", "", "Due date as YYYY-MM-DD")
	fs.BoolVar(&f.noTemplate, "no-template", false, "Skip the templates.require policy for a plain write")
	bindExtraFlags(cmd, &f.tpl.extras)
	bindCheckFlags(cmd, &f.tpl)
	bindTemplateDataFlags(cmd, &f.tpl, true)
	assert.That(cmd.Use == "create", "issue create use must match")
	return cmd
}

// run creates the issue from a template or from the plain flags.
func (f *issueCreateFlags) run(cmd *cobra.Command, app *App) error {
	assert.That(f != nil && app != nil, "flags and app must not be nil")
	assert.That(cmd != nil, "command must not be nil")
	svc, _, _, err := app.service(f.tpl.checks)
	if err != nil {
		return err
	}
	ctx, ex := cmd.Context(), f.tpl.extras.toExtras(cmd)
	if strings.TrimSpace(f.tpl.name) != "" {
		return app.runTemplateWrite(ctx, svc, f.tpl, ex)
	}
	if f.tpl.data != "" || len(f.tpl.set) > 0 {
		return fmt.Errorf("%w: --data and --set need --template", errCLI)
	}
	if !f.noTemplate {
		if err := svc.RequirePlain(f.issueType); err != nil {
			return err
		}
	}
	desc, err := app.readBody(f.desc, f.descFile, "description")
	if err != nil {
		return err
	}
	if err := prepareFor(ctx, svc, ex.Points != nil); err != nil {
		return err
	}
	in := jiraclient.CreateIssueInput{
		ProjectKey: strings.TrimSpace(f.project), IssueType: strings.TrimSpace(f.issueType),
		Summary: strings.TrimSpace(f.summary), DescriptionMarkdown: desc,
		Priority: strings.TrimSpace(f.priority), DueDate: strings.TrimSpace(f.due),
	}
	res, err := svc.CreateIssue(ctx, in, ex, f.tpl.dryRun)
	if err != nil {
		return app.writeFailure(err)
	}
	return app.writeResult(res, res.Issue.Key, in.Summary)
}

// prepareFor discovers custom field IDs when need is true.
func prepareFor(ctx context.Context, svc *service.Service, need bool) error {
	assert.That(ctx != nil && svc != nil, "context and service must not be nil")
	if !need {
		return nil
	}
	err := svc.Prepare(ctx)
	assert.That(svc.Client() != nil, "service client must stay set")
	return err
}

// issueUpdateFlags holds the flags of issue update.
type issueUpdateFlags struct {
	summary  string
	desc     string
	descFile string
	priority string
	assignee string
	parent   string
	points   float64
	due      string
	labels   []string
	add      []string
	remove   []string
	clear    []string
	sprint   string
	checks   string
}

func newIssueUpdateCmd(app *App) *cobra.Command {
	assert.That(app != nil, "app must not be nil")
	f := &issueUpdateFlags{}
	cmd := &cobra.Command{
		Use:   "update <key>",
		Short: "Update fields on a Jira issue; flags that you do not give stay as they are",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return f.run(cmd, app, args[0])
		},
	}
	fs := cmd.Flags()
	fs.StringVarP(&f.summary, "summary", "s", "", "New summary")
	fs.StringVar(&f.desc, "description", "", "New Markdown description, or - for stdin")
	fs.StringVar(&f.descFile, "description-file", "", "File with the new Markdown description, or - for stdin")
	fs.StringVar(&f.priority, "priority", "", "New priority name")
	fs.StringVar(&f.assignee, "assignee", "", "Assignee: me, none, an account ID, or an email address")
	fs.StringVar(&f.parent, "parent", "", "New parent or epic key")
	fs.Float64Var(&f.points, "points", 0, "New story point estimate")
	fs.StringVar(&f.due, "due", "", "New due date as YYYY-MM-DD")
	fs.StringArrayVar(&f.labels, "label", nil, "Replace all labels (repeatable)")
	fs.StringArrayVar(&f.add, "add-label", nil, "Add a label (repeatable)")
	fs.StringArrayVar(&f.remove, "remove-label", nil, "Remove a label (repeatable)")
	fs.StringArrayVar(&f.clear, "clear", nil, "Clear a field: assignee, parent, points, due, description, or priority (repeatable)")
	fs.StringVar(&f.sprint, "sprint", "", "Move to a sprint: active, backlog, or a sprint ID")
	fs.StringVar(&f.checks, "checks", "", "Content check mode: default, warn, or off")
	assert.That(cmd.Use == "update <key>", "issue update use must match")
	return cmd
}

// run builds the update from the changed flags and sends it.
func (f *issueUpdateFlags) run(cmd *cobra.Command, app *App, key string) error {
	assert.That(f != nil && app != nil, "flags and app must not be nil")
	assert.That(cmd != nil, "command must not be nil")
	svc, _, _, err := app.service(f.checks)
	if err != nil {
		return err
	}
	ctx := cmd.Context()
	in, err := f.input(ctx, cmd, app, svc)
	if err != nil {
		return err
	}
	if in.Empty() && strings.TrimSpace(f.sprint) == "" {
		return fmt.Errorf("%w: give at least one field to update", errCLI)
	}
	if err := prepareFor(ctx, svc, in.StoryPoints != nil || in.ClearStoryPoints); err != nil {
		return err
	}
	res, err := svc.EditIssue(ctx, key, in, f.sprint)
	if err != nil {
		return app.writeFailure(err)
	}
	if app.Output == outJSON || app.Output == outSARIF {
		return app.writeResult(res, key, "")
	}
	if err := app.writeWarnings(res.Report); err != nil {
		return err
	}
	return app.writeLine("Updated " + key)
}

// input maps the changed flags to an update. Unchanged flags send nothing.
func (f *issueUpdateFlags) input(ctx context.Context, cmd *cobra.Command, app *App, svc *service.Service) (jiraclient.UpdateIssueInput, error) {
	assert.That(f != nil && cmd != nil, "flags and command must not be nil")
	assert.That(app != nil && svc != nil, "app and service must not be nil")
	fs := cmd.Flags()
	var in jiraclient.UpdateIssueInput
	if fs.Changed("summary") {
		in.Summary = jiraclient.Ptr(strings.TrimSpace(f.summary))
	}
	if fs.Changed("description") || fs.Changed("description-file") {
		desc, err := app.readBody(f.desc, f.descFile, "description")
		if err != nil {
			return in, err
		}
		in.DescriptionMarkdown = jiraclient.Ptr(desc)
	}
	if fs.Changed("priority") {
		in.Priority = jiraclient.Ptr(strings.TrimSpace(f.priority))
	}
	if fs.Changed("assignee") {
		id, err := svc.ResolveUser(ctx, f.assignee)
		if err != nil {
			return in, err
		}
		in.AssigneeAccountID = jiraclient.Ptr(id)
	}
	if fs.Changed("parent") {
		in.ParentKey = jiraclient.Ptr(strings.TrimSpace(f.parent))
	}
	if fs.Changed("points") {
		in.StoryPoints = jiraclient.Ptr(f.points)
	}
	if fs.Changed("due") {
		in.DueDate = jiraclient.Ptr(strings.TrimSpace(f.due))
	}
	if fs.Changed("label") {
		in.Labels = cleanList(f.labels)
	}
	in.AddLabels, in.RemoveLabels = cleanList(f.add), cleanList(f.remove)
	return in, applyClears(cmd, &in, f.clear)
}

// applyClears empties each named field. A flag cannot change and clear the same field.
func applyClears(cmd *cobra.Command, in *jiraclient.UpdateIssueInput, names []string) error {
	assert.That(cmd != nil && in != nil, "command and input must not be nil")
	clearFlags := map[string]string{
		"assignee": "assignee", "parent": "parent", "points": "points",
		"due": "due", "description": "description", "priority": "priority",
	}
	assert.That(len(clearFlags) == 6, "six fields can be cleared")
	for _, raw := range names {
		name := strings.ToLower(strings.TrimSpace(raw))
		flag, ok := clearFlags[name]
		if !ok {
			return fmt.Errorf("%w: --clear %q must be assignee, parent, points, due, description, or priority", errCLI, raw)
		}
		if cmd.Flags().Changed(flag) || (name == "description" && cmd.Flags().Changed("description-file")) {
			return fmt.Errorf("%w: --clear %s conflicts with --%s", errCLI, name, flag)
		}
		switch name {
		case "assignee":
			in.AssigneeAccountID = jiraclient.Ptr("")
		case "parent":
			in.ParentKey = jiraclient.Ptr("")
		case "points":
			in.ClearStoryPoints = true
		case "due":
			in.DueDate = jiraclient.Ptr("")
		case "description":
			in.DescriptionMarkdown = jiraclient.Ptr("")
		default:
			in.Priority = jiraclient.Ptr("")
		}
	}
	return nil
}

func newIssueTransitionCmd(app *App) *cobra.Command {
	assert.That(app != nil, "app must not be nil")
	var resolution, comment, commentFile, checks string
	cmd := &cobra.Command{
		Use:   "transition <key> <id-or-name>",
		Short: "Move an issue to another workflow status, with an optional resolution and comment",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			svc, _, _, err := app.service(checks)
			if err != nil {
				return err
			}
			body, err := app.readBody(comment, commentFile, "comment")
			if err != nil {
				return err
			}
			opts := jiraclient.TransitionOptions{Resolution: strings.TrimSpace(resolution), CommentMarkdown: body}
			res, err := svc.Transition(cmd.Context(), args[0], args[1], opts)
			if err != nil {
				return app.writeFailure(err)
			}
			if app.Output == outJSON || app.Output == outSARIF {
				return app.writeResult(res, args[0], "")
			}
			return app.writeLine("Transitioned " + args[0] + " -> " + args[1])
		},
	}
	cmd.Flags().StringVar(&resolution, "resolution", "", "Resolution name, such as Done or Won't Do")
	cmd.Flags().StringVar(&comment, "comment", "", "Markdown comment for the transition, or - for stdin")
	cmd.Flags().StringVar(&commentFile, "comment-file", "", "File with the Markdown comment, or - for stdin")
	cmd.Flags().StringVar(&checks, "checks", "", "Content check mode: default, warn, or off")
	assert.That(cmd.Use == "transition <key> <id-or-name>", "transition use must match")
	return cmd
}
