package cli

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/infrashift/mcp-jira/internal/assert"
	"github.com/infrashift/mcp-jira/internal/config"
	"github.com/infrashift/mcp-jira/internal/service"
	"github.com/infrashift/mcp-jira/internal/templates"
)

// extraFlags holds the fields that a create sets after the issue exists.
type extraFlags struct {
	assignee string
	sprint   string
	parent   string
	points   float64
	labels   []string
}

// templateFlags holds the flags of a template write.
type templateFlags struct {
	name   string
	data   string
	set    []string
	issue  string
	dryRun bool
	checks string
	extras extraFlags
}

// bindExtraFlags adds --assignee, --sprint, --points, --label, and --parent.
func bindExtraFlags(cmd *cobra.Command, ex *extraFlags) {
	assert.That(cmd != nil && ex != nil, "command and flags must not be nil")
	fs := cmd.Flags()
	fs.StringVar(&ex.assignee, "assignee", "", "Assignee: me, none, an account ID, or an email address")
	fs.StringVar(&ex.sprint, "sprint", "", "Sprint: active, backlog, or a sprint ID")
	fs.Float64Var(&ex.points, "points", 0, "Story point estimate")
	fs.StringArrayVar(&ex.labels, "label", nil, "Issue label (repeatable)")
	fs.StringVar(&ex.parent, "parent", "", "Parent or epic key")
	assert.That(fs.Lookup("points") != nil, "points flag must exist")
}

// bindCheckFlags adds --dry-run and --checks.
func bindCheckFlags(cmd *cobra.Command, tf *templateFlags) {
	assert.That(cmd != nil && tf != nil, "command and flags must not be nil")
	fs := cmd.Flags()
	fs.BoolVar(&tf.dryRun, "dry-run", false, "Render and check the content, but do not write to Jira")
	fs.StringVar(&tf.checks, "checks", "", "Content check mode: default, warn, or off (warn and off need checks.allow_override)")
	assert.That(fs.Lookup("checks") != nil, "checks flag must exist")
}

// bindTemplateDataFlags adds --data and --set. The name flag is optional.
func bindTemplateDataFlags(cmd *cobra.Command, tf *templateFlags, withName bool) {
	assert.That(cmd != nil && tf != nil, "command and flags must not be nil")
	fs := cmd.Flags()
	if withName {
		fs.StringVar(&tf.name, "template", "", "Template name; see template list")
	}
	fs.StringVarP(&tf.data, "data", "d", "", "Template data: a YAML, JSON, or CUE file, @file, or - for stdin")
	fs.StringArrayVar(&tf.set, "set", nil, "Template field as field=value, or list+=item (repeatable)")
	assert.That(fs.Lookup("set") != nil, "set flag must exist")
}

// toExtras converts the flags to service extras. Points apply only when the flag changed.
func (ex extraFlags) toExtras(cmd *cobra.Command) service.Extras {
	assert.That(cmd != nil, "command must not be nil")
	out := service.Extras{
		Assignee: strings.TrimSpace(ex.assignee),
		Sprint:   strings.TrimSpace(ex.sprint),
		Parent:   strings.TrimSpace(ex.parent),
		Labels:   cleanList(ex.labels),
	}
	if cmd.Flags().Changed("points") {
		p := ex.points
		out.Points = &p
	}
	assert.That(len(out.Labels) <= len(ex.labels), "clean labels must not grow")
	return out
}

// cleanList trims each value and drops blank values.
func cleanList(in []string) []string {
	assert.That(len(in) < 1<<16, "list must stay bounded")
	out := make([]string, 0, len(in))
	for _, v := range in {
		if clean := strings.TrimSpace(v); clean != "" {
			out = append(out, clean)
		}
	}
	assert.That(len(out) <= len(in), "clean list must not grow")
	return out
}

// templateHelp returns help text that lists the templates in the default
// template directory. The list falls back to the built-in templates.
func templateHelp(app *App) string {
	assert.That(app != nil, "app must not be nil")
	dir := ""
	if paths, err := config.DefaultPaths(); err == nil {
		dir = paths.Templates
	}
	eng, err := templates.New(dir)
	if err != nil {
		eng, err = templates.New("")
	}
	if err != nil {
		return ""
	}
	items := eng.List()
	names := make([]string, 0, len(items))
	for _, it := range items {
		kind := it.Kind
		if it.IssueType != "" {
			kind = it.IssueType
		}
		names = append(names, fmt.Sprintf("%s (%s)", it.Name, kind))
	}
	assert.That(len(names) == len(items), "every template needs a help entry")
	return "Templates: " + strings.Join(names, ", ") + ".\nRun 'mcp-jira template schema NAME' to see the fields of a template."
}
