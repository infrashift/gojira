package cli

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/infrashift/mcp-jira/internal/assert"
	"github.com/infrashift/mcp-jira/internal/contentcheck"
	"github.com/infrashift/mcp-jira/internal/service"
)

// commentFlags holds the flags of comment add and comment edit.
type commentFlags struct {
	body       string
	bodyFile   string
	noTemplate bool
	tpl        templateFlags
}

// bindCommentFlags adds the body, template, and check flags.
func bindCommentFlags(cmd *cobra.Command, f *commentFlags, withTemplate bool) {
	assert.That(cmd != nil && f != nil, "command and flags must not be nil")
	fs := cmd.Flags()
	fs.StringVarP(&f.body, "body", "b", "", "Markdown comment body, or - for stdin")
	fs.StringVar(&f.bodyFile, "body-file", "", "File with the Markdown comment body, or - for stdin")
	fs.BoolVar(&f.noTemplate, "no-template", false, "Skip the templates.require policy for a plain comment")
	bindCheckFlags(cmd, &f.tpl)
	if withTemplate {
		bindTemplateDataFlags(cmd, &f.tpl, true)
	}
	assert.That(fs.Lookup("body") != nil, "body flag must exist")
}

// plainBody reads the body and applies the templates.require policy.
// Rest holds the positional arguments after the key and the comment ID.
func (f *commentFlags) plainBody(app *App, svc *service.Service, rest []string) (string, error) {
	assert.That(f != nil && app != nil, "flags and app must not be nil")
	assert.That(svc != nil, "service must not be nil")
	if !f.noTemplate {
		if err := svc.RequirePlain(contentcheck.KindComment); err != nil {
			return "", err
		}
	}
	inline := f.body
	if len(rest) > 0 {
		if rest[0] != stdinArg || inline != "" || f.bodyFile != "" {
			return "", fmt.Errorf("%w: the last argument must be - (stdin) and needs no --body or --body-file", errCLI)
		}
		inline = stdinArg
	}
	body, err := app.readBody(inline, f.bodyFile, "body")
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(body) == "" {
		return "", fmt.Errorf("%w: give a comment body with --body, --body-file, or - for stdin", errCLI)
	}
	return body, nil
}

func newCommentAddCmd(app *App) *cobra.Command {
	assert.That(app != nil, "app must not be nil")
	f := &commentFlags{}
	cmd := &cobra.Command{
		Use:   "add <key> [-]",
		Short: "Add a checked Markdown comment, or a comment from a CUE template",
		Long:  "Add a comment to an issue. Content checks run before the write.\n" + templateHelp(app),
		Args:  cobra.RangeArgs(1, 2),
		RunE: func(cmd *cobra.Command, args []string) error {
			svc, _, _, err := app.service(f.tpl.checks)
			if err != nil {
				return err
			}
			if strings.TrimSpace(f.tpl.name) != "" {
				f.tpl.issue = args[0]
				return app.runTemplateWrite(cmd.Context(), svc, f.tpl, service.Extras{})
			}
			body, err := f.plainBody(app, svc, args[1:])
			if err != nil {
				return err
			}
			res, err := svc.AddComment(cmd.Context(), args[0], body, f.tpl.dryRun)
			if err != nil {
				return app.writeFailure(err)
			}
			return app.writeResult(res, args[0], "")
		},
	}
	bindCommentFlags(cmd, f, true)
	assert.That(cmd.Use == "add <key> [-]", "comment add use must match")
	return cmd
}

func newCommentEditCmd(app *App) *cobra.Command {
	assert.That(app != nil, "app must not be nil")
	f := &commentFlags{}
	cmd := &cobra.Command{
		Use:   "edit <key> <comment-id> [-]",
		Short: "Replace the body of a comment after content checks",
		Args:  cobra.RangeArgs(2, 3),
		RunE: func(cmd *cobra.Command, args []string) error {
			svc, _, _, err := app.service(f.tpl.checks)
			if err != nil {
				return err
			}
			body, err := f.plainBody(app, svc, args[2:])
			if err != nil {
				return err
			}
			res, err := svc.UpdateComment(cmd.Context(), args[0], args[1], body, f.tpl.dryRun)
			if err != nil {
				return app.writeFailure(err)
			}
			return app.writeResult(res, args[0], "")
		},
	}
	bindCommentFlags(cmd, f, false)
	assert.That(cmd.Use == "edit <key> <comment-id> [-]", "comment edit use must match")
	return cmd
}
