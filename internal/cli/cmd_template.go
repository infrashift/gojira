package cli

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/infrashift/mcp-jira/internal/assert"
	"github.com/infrashift/mcp-jira/internal/markup"
)

func newTemplateCmd(app *App) *cobra.Command {
	assert.That(app != nil, "app must not be nil")
	cmd := &cobra.Command{Use: "template", Short: "List, describe, check, render, and apply CUElang templates"}
	cmd.AddCommand(
		newTemplateListCmd(app),
		newTemplateShowCmd(app),
		newTemplateSchemaCmd(app),
		newTemplateExampleCmd(app),
		newTemplateVerifyCmd(app),
		newTemplateRenderCmd(app),
		newTemplateCreateCmd(app),
	)
	assert.That(len(cmd.Commands()) == 7, "template command must have 7 subcommands")
	return cmd
}

func newTemplateListCmd(app *App) *cobra.Command {
	assert.That(app != nil, "app must not be nil")
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List available built-in and custom CUE templates",
		RunE: func(_ *cobra.Command, _ []string) error {
			eng, err := app.templateEngine()
			if err != nil {
				return err
			}
			items := eng.List()
			if app.Output == outJSON {
				return app.writeJSON(items)
			}
			rows := make([][]string, 0, len(items))
			for _, it := range items {
				rows = append(rows, []string{it.Name, it.Kind, it.IssueType, it.Definition, it.Source})
			}
			return app.writeTable([]string{"NAME", "KIND", "ISSUE TYPE", "DEFINITION", "SOURCE"}, rows)
		},
	}
	assert.That(cmd.Use == "list", "list use must equal list")
	return cmd
}

func newTemplateShowCmd(app *App) *cobra.Command {
	assert.That(app != nil, "app must not be nil")
	cmd := &cobra.Command{
		Use:   "show <name>",
		Short: "Print the raw CUE schema of a template",
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			eng, err := app.templateEngine()
			if err != nil {
				return err
			}
			src, err := eng.Source(args[0])
			if err != nil {
				return err
			}
			return app.writeLine(src)
		},
	}
	assert.That(cmd.Use == "show <name>", "show use must match")
	return cmd
}

func newTemplateVerifyCmd(app *App) *cobra.Command {
	assert.That(app != nil, "app must not be nil")
	var dataFile string
	cmd := &cobra.Command{
		Use:     "verify <name>",
		Aliases: []string{"validate"},
		Short:   "Check YAML, JSON, or CUE input data against a template schema",
		Args:    cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			eng, err := app.templateEngine()
			if err != nil {
				return err
			}
			raw, err := app.readTemplateData(dataFile)
			if err != nil {
				return err
			}
			if err := eng.Verify(args[0], raw); err != nil {
				return err
			}
			return app.writeLine("PASS " + args[0])
		},
	}
	cmd.Flags().StringVarP(&dataFile, "data", "d", "", "YAML, JSON, or CUE data file, @file, or - for stdin")
	assert.That(cmd.Use == "verify <name>", "verify use must match")
	return cmd
}

func newTemplateRenderCmd(app *App) *cobra.Command {
	assert.That(app != nil, "app must not be nil")
	var dataFile, format string
	cmd := &cobra.Command{
		Use:   "render <name>",
		Short: "Render a CUE template as markdown, adf, or wiki",
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			eng, err := app.templateEngine()
			if err != nil {
				return err
			}
			raw, err := app.readTemplateData(dataFile)
			if err != nil {
				return err
			}
			rendered, err := eng.Render(args[0], raw)
			if err != nil {
				return err
			}
			switch strings.ToLower(strings.TrimSpace(format)) {
			case "adf":
				b, err := markup.EncodeADF(rendered.ADF)
				if err != nil {
					return err
				}
				return app.writeLine(string(b))
			case "wiki":
				return app.writeLine(rendered.Wiki)
			case "json":
				return app.writeJSON(rendered)
			default:
				return app.writeLine(rendered.Markdown)
			}
		},
	}
	cmd.Flags().StringVarP(&dataFile, "data", "d", "", "YAML, JSON, or CUE data file, @file, or - for stdin")
	cmd.Flags().StringVarP(&format, "format", "f", "markdown", "Output format: markdown, adf, wiki, or json")
	assert.That(cmd.Use == "render <name>", "render use must match")
	return cmd
}

func newTemplateCreateCmd(app *App) *cobra.Command {
	assert.That(app != nil, "app must not be nil")
	tf := &templateFlags{}
	cmd := &cobra.Command{
		Use:   "create <name>",
		Short: "Create a Jira issue or comment from a checked CUE template",
		Long: "Render a template, run the content checks, and create the issue or comment.\n" +
			"Use --dry-run to print the rendered Markdown and the payload with no write.\n" + templateHelp(app),
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			svc, _, _, err := app.service(tf.checks)
			if err != nil {
				return err
			}
			tf.name = args[0]
			return app.runTemplateWrite(cmd.Context(), svc, *tf, tf.extras.toExtras(cmd))
		},
	}
	bindTemplateDataFlags(cmd, tf, false)
	bindCheckFlags(cmd, tf)
	bindExtraFlags(cmd, &tf.extras)
	cmd.Flags().StringVar(&tf.issue, "issue", "", "Target issue key of a comment template")
	assert.That(cmd.Use == "create <name>", "create use must match")
	return cmd
}

func newTemplateSchemaCmd(app *App) *cobra.Command {
	assert.That(app != nil, "app must not be nil")
	cmd := &cobra.Command{
		Use:   "schema <name>",
		Short: "Print the fields of a template; -o json for the schema, -o jsonschema for JSON Schema",
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			eng, err := app.templateEngine()
			if err != nil {
				return err
			}
			sch, err := eng.Schema(args[0])
			if err != nil {
				return err
			}
			switch app.Output {
			case outJSON:
				return app.writeJSON(sch)
			case outJSONSchema:
				return app.writeJSON(sch.JSONSchema())
			}
			rows := make([][]string, 0, len(sch.Fields))
			for _, fs := range sch.Fields {
				rows = append(rows, []string{fs.Name, string(fs.Kind), strconv.FormatBool(fs.Required), strings.Join(fs.Options, "|"), fs.Help})
			}
			return app.writeTable([]string{"FIELD", "KIND", "REQUIRED", "OPTIONS", "HELP"}, rows)
		},
	}
	assert.That(cmd.Use == "schema <name>", "schema use must match")
	return cmd
}

func newTemplateExampleCmd(app *App) *cobra.Command {
	assert.That(app != nil, "app must not be nil")
	cmd := &cobra.Command{
		Use:   "example <name>",
		Short: "Print example JSON data for a template; use it as --data input",
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			eng, err := app.templateEngine()
			if err != nil {
				return err
			}
			data, err := eng.Example(args[0])
			if err != nil {
				return err
			}
			return app.writeLine(strings.TrimRight(string(data), "\n"))
		},
	}
	assert.That(cmd.Use == "example <name>", "example use must match")
	return cmd
}

// readTemplateData reads template data from a path, @path, or - for stdin.
func (a *App) readTemplateData(path string) ([]byte, error) {
	assert.That(a != nil, "app must not be nil")
	assert.That(maxPathBytes > 0, "path limit must stay positive")
	if strings.TrimSpace(path) == "" {
		return nil, fmt.Errorf("%w: --data is required: a file, @file, or - for stdin", errCLI)
	}
	return a.readSource(path, "data")
}
