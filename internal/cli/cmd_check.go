package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/infrashift/gojira/internal/assert"
	"github.com/infrashift/gojira/internal/contentcheck"
	"github.com/infrashift/gojira/internal/service"
	"github.com/infrashift/gojira/internal/templates"
)

// checkFlags holds the flags of the check command.
type checkFlags struct {
	kind     string
	summary  string
	sarifOut string
	tpl      templateFlags
}

func newCheckCmd(app *App) *cobra.Command {
	assert.That(app != nil, "app must not be nil")
	f := &checkFlags{}
	cmd := &cobra.Command{
		Use:   "check [FILE|-]",
		Short: "Run the whac and lexiscope content checks on Markdown or a rendered template, with no write",
		Long: "Check Markdown from FILE or stdin, or a rendered template, with the content checks.\n" +
			"The exit code is 3 when the checks block the content, 2 when template data is not valid, and 0 otherwise.\n" +
			templateHelp(app),
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return f.run(cmd.Context(), app, args)
		},
	}
	fs := cmd.Flags()
	fs.StringVar(&f.kind, "kind", contentcheck.KindIssue, "Content kind: issue or comment")
	fs.StringVar(&f.summary, "summary", "", "Issue summary to check with the Markdown")
	fs.StringVar(&f.sarifOut, "sarif-out", "", "Write the merged SARIF log to this file (mode 0600)")
	fs.StringVar(&f.tpl.checks, "checks", "", "Content check mode: default, warn, or off")
	bindTemplateDataFlags(cmd, &f.tpl, true)
	assert.That(cmd.Use == "check [FILE|-]", "check use must match")
	return cmd
}

// run checks the content, prints the report, and writes the SARIF file.
func (f *checkFlags) run(ctx context.Context, app *App, args []string) error {
	assert.That(f != nil && app != nil, "flags and app must not be nil")
	assert.That(ctx != nil, "context must not be nil")
	svc, err := app.checkService(f.tpl.checks)
	if err != nil {
		return err
	}
	rep, err := f.check(ctx, app, svc, args)
	var te *service.TemplateError
	if errors.As(err, &te) {
		return app.writeFailure(err)
	}
	var be *contentcheck.BlockedError
	if err != nil && !errors.As(err, &be) {
		return err
	}
	if be != nil {
		rep = be.Report
	}
	if werr := f.writeSARIF(rep); werr != nil {
		return werr
	}
	if werr := app.writeCheckReport(rep); werr != nil {
		return werr
	}
	if be != nil || rep.Blocked {
		return &ExitError{Code: ExitBlocked, Err: errBlocked(err)}
	}
	return nil
}

// errBlocked returns err, or a fixed error when the report blocked without one.
func errBlocked(err error) error {
	assert.That(len(contentcheck.DecisionBlocked) > 0, "blocked decision must stay set")
	if err != nil {
		return err
	}
	out := errors.New("content check " + contentcheck.DecisionBlocked)
	assert.That(out != nil, "fallback error must not be nil")
	return out
}

// check runs the template check or the Markdown check.
func (f *checkFlags) check(ctx context.Context, app *App, svc *service.Service, args []string) (contentcheck.Report, error) {
	assert.That(f != nil && app != nil, "flags and app must not be nil")
	assert.That(svc != nil && ctx != nil, "service and context must not be nil")
	if strings.TrimSpace(f.tpl.name) != "" {
		if len(args) > 0 {
			return contentcheck.Report{}, fmt.Errorf("%w: give --template or a FILE, not both", errCLI)
		}
		data, err := app.readSource(f.tpl.data, "data")
		if err != nil {
			return contentcheck.Report{}, err
		}
		res, err := svc.CheckTemplate(ctx, service.TemplateRequest{Name: f.tpl.name, Data: data, Set: f.tpl.set})
		return res.Report, err
	}
	kind := strings.ToLower(strings.TrimSpace(f.kind))
	if kind != contentcheck.KindIssue && kind != contentcheck.KindComment {
		return contentcheck.Report{}, fmt.Errorf("%w: --kind must be issue or comment", errCLI)
	}
	if len(args) == 0 {
		return contentcheck.Report{}, fmt.Errorf("%w: give a FILE, - for stdin, or --template", errCLI)
	}
	md, err := app.readSource(args[0], "file")
	if err != nil {
		return contentcheck.Report{}, err
	}
	return svc.Check(ctx, service.CheckInput{Kind: kind, Target: "jira:draft/" + kind, Summary: strings.TrimSpace(f.summary), Markdown: string(md)})
}

// writeSARIF writes the SARIF log to --sarif-out with mode 0600.
func (f *checkFlags) writeSARIF(rep contentcheck.Report) error {
	assert.That(f != nil, "flags must not be nil")
	path := strings.TrimSpace(f.sarifOut)
	if path == "" {
		return nil
	}
	data, err := json.MarshalIndent(rep.SARIF, "", "  ")
	if err != nil {
		return err
	}
	assert.That(len(data) > 0, "SARIF data must not be empty")
	return os.WriteFile(path, append(data, '\n'), 0o600)
}

// writeCheckReport prints the report as SARIF, JSON, or a findings table.
func (a *App) writeCheckReport(rep contentcheck.Report) error {
	assert.That(a != nil, "app must not be nil")
	assert.That(a.Stdout != nil, "stdout must not be nil")
	switch a.Output {
	case outJSON:
		return a.writeJSON(rep)
	case outSARIF:
		return a.writeJSON(rep.SARIF)
	}
	rows := findingRows(rep)
	if len(rows) > 0 {
		if err := a.writeTable([]string{"TOOL", "RULE", "LEVEL", "LINE", "MESSAGE"}, rows); err != nil {
			return err
		}
	}
	if rep.Decision == contentcheck.DecisionUnchecked {
		return a.writeLine("decision: " + decisionText(rep))
	}
	return a.writeLine(fmt.Sprintf("decision: %s (%d secret, %d style finding(s), %d tool error(s))",
		decisionText(rep), len(rep.Secrets), len(rep.Style), len(rep.Errors)))
}

// checkService builds an offline service for checks. It needs no Jira connection.
func (a *App) checkService(checks string) (*service.Service, error) {
	assert.That(a != nil, "app must not be nil")
	res, paths, err := a.resolveConfig()
	if err != nil {
		return nil, err
	}
	eng, err := templates.New(paths.Templates)
	if err != nil {
		return nil, err
	}
	chk, err := a.checker(res, checks)
	if err != nil {
		return nil, err
	}
	assert.That(chk != nil, "checker must be set")
	return service.NewOffline(res, eng, chk), nil
}
