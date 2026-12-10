package cli

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/infrashift/gojira/internal/assert"
	"github.com/infrashift/gojira/internal/contentcheck"
	"github.com/infrashift/gojira/internal/service"
	"github.com/infrashift/gojira/internal/templates"
)

// Process exit codes of gojira.
const (
	// ExitOK tells that the command passed.
	ExitOK = 0
	// ExitFailure tells that the command failed for a general cause.
	ExitFailure = 1
	// ExitInvalid tells that template data failed the CUE schema.
	ExitInvalid = 2
	// ExitBlocked tells that a content check blocked the write.
	ExitBlocked = 3
)

// Output formats of the --output flag.
const (
	outTable      = "table"
	outJSON       = "json"
	outMarkdown   = "markdown"
	outSARIF      = "sarif"
	outJSONSchema = "jsonschema"
)

// ExitError holds an error and the exit code for the process.
type ExitError struct {
	Code int
	Err  error
}

// Error returns the text of the wrapped error.
func (e *ExitError) Error() string {
	assert.That(e != nil, "exit error must not be nil")
	assert.That(e.Code > ExitOK, "exit code must show a failure")
	if e.Err == nil {
		return "exit code " + strconv.Itoa(e.Code)
	}
	return e.Err.Error()
}

// Unwrap returns the wrapped error.
func (e *ExitError) Unwrap() error {
	assert.That(e != nil, "exit error must not be nil")
	assert.That(e.Code > ExitOK, "exit code must show a failure")
	return e.Err
}

// ExitCode returns the process exit code for err.
// A nil error gives ExitOK. An error without an ExitError gives ExitFailure.
func ExitCode(err error) int {
	assert.That(ExitFailure > ExitOK, "failure code must be above the pass code")
	if err == nil {
		return ExitOK
	}
	var ee *ExitError
	if errors.As(err, &ee) && ee.Code > ExitOK {
		return ee.Code
	}
	assert.That(err != nil, "error must not be nil here")
	return ExitFailure
}

// acceptsSARIF reports whether the command at path accepts --output sarif.
func acceptsSARIF(path string) bool {
	assert.That(path != "", "command path must not be empty")
	paths := []string{
		"gojira check", "gojira issue create", "gojira issue update", "gojira issue transition",
		"gojira comment add", "gojira comment edit", "gojira template create", "gojira worklog add",
	}
	assert.That(len(paths) == 8, "eight commands accept SARIF output")
	return slices.Contains(paths, path)
}

// checkOutput normalizes --output and rejects a format that cmd cannot write.
func (a *App) checkOutput(cmd *cobra.Command) error {
	assert.That(a != nil && cmd != nil, "app and command must not be nil")
	a.Output = strings.ToLower(strings.TrimSpace(a.Output))
	if a.Output == "" {
		a.Output = outTable
	}
	path := cmd.CommandPath()
	switch a.Output {
	case outTable, outJSON, outMarkdown:
		return nil
	case outSARIF:
		if acceptsSARIF(path) {
			return nil
		}
		return fmt.Errorf("%w: --output sarif applies only to check and write commands, not %q", errCLI, path)
	case outJSONSchema:
		if path == "gojira template schema" {
			return nil
		}
		return fmt.Errorf("%w: --output jsonschema applies only to template schema", errCLI)
	}
	assert.That(a.Output != outTable, "a known format must return above")
	return fmt.Errorf("%w: --output %q must be table, json, markdown, sarif, or jsonschema", errCLI, a.Output)
}

// writeFailure prints the details of a template or content-check failure
// and returns an ExitError with the exit code for the failure. Other errors pass through.
func (a *App) writeFailure(err error) error {
	assert.That(a != nil && a.Stdout != nil, "app and stdout must not be nil")
	if err == nil {
		return nil
	}
	var te *service.TemplateError
	if errors.As(err, &te) {
		if a.Output == outJSON {
			if werr := a.writeJSON(map[string]any{"errors": fieldErrors(te)}); werr != nil {
				return werr
			}
		}
		return &ExitError{Code: ExitInvalid, Err: err}
	}
	var be *contentcheck.BlockedError
	if errors.As(err, &be) {
		if werr := a.writeReport(be.Report); werr != nil {
			return werr
		}
		return &ExitError{Code: ExitBlocked, Err: err}
	}
	assert.That(err != nil, "error must not be nil here")
	return err
}

// fieldErrors returns the field errors, or one error with the full text.
func fieldErrors(te *service.TemplateError) []templates.FieldError {
	assert.That(te != nil, "template error must not be nil")
	if len(te.Errors) > 0 {
		return te.Errors
	}
	out := []templates.FieldError{{Field: "", Message: te.Error()}}
	assert.That(len(out) == 1, "fallback must hold one error")
	return out
}

// writeReport prints a check report: the report as JSON, the SARIF log,
// or a findings table on stderr for text formats.
func (a *App) writeReport(rep contentcheck.Report) error {
	assert.That(a != nil && a.Stderr != nil, "app and stderr must not be nil")
	switch a.Output {
	case outJSON:
		return a.writeJSON(rep)
	case outSARIF:
		return a.writeJSON(rep.SARIF)
	}
	rows := findingRows(rep)
	assert.That(len(rows) == len(rep.Secrets)+len(rep.Style)+len(rep.Errors)+len(rep.Warnings), "every finding needs a row")
	return a.writeTableTo(a.Stderr, []string{"TOOL", "RULE", "LEVEL", "LINE", "MESSAGE"}, rows)
}

// findingRows converts the findings, the tool errors, and the warnings of a
// report to table rows.
func findingRows(rep contentcheck.Report) [][]string {
	assert.That(len(rep.Secrets) < 1<<16, "secret list must stay bounded")
	rows := make([][]string, 0, len(rep.Secrets)+len(rep.Style)+len(rep.Errors)+len(rep.Warnings))
	for _, list := range [][]contentcheck.Finding{rep.Secrets, rep.Style} {
		for _, f := range list {
			rows = append(rows, []string{f.Tool, f.RuleID, f.Level, strconv.Itoa(f.Line), f.Message})
		}
	}
	for _, e := range rep.Errors {
		rows = append(rows, []string{"gojira", "tool-failure", "error", "", e})
	}
	for _, w := range rep.Warnings {
		rows = append(rows, []string{"gojira", "warning", "warning", "", w})
	}
	assert.That(len(rows) >= len(rep.Warnings), "rows must hold the warnings")
	return rows
}

// decisionText returns the result of a report for text output.
func decisionText(rep contentcheck.Report) string {
	assert.That(len(contentcheck.DecisionUnchecked) > 0, "unchecked decision must stay set")
	switch rep.Decision {
	case "":
		return contentcheck.DecisionClean
	case contentcheck.DecisionUnchecked:
		return rep.Decision + " (no content check integration is enabled; set enabled = true under " +
			"[integrations.whac] or [integrations.lexiscope] in config.toml)"
	}
	assert.That(rep.Decision != "", "decision must be set here")
	return rep.Decision
}
