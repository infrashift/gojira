package cli

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/infrashift/mcp-jira/internal/assert"
	"github.com/infrashift/mcp-jira/internal/markup"
)

func newTemplateCmd(app *App) *cobra.Command {
	assert.That(app != nil, "app must not be nil")
	cmd := &cobra.Command{Use: "template", Short: "List, check, render, and apply CUElang templates"}
	cmd.AddCommand(
		newTemplateListCmd(app),
		newTemplateShowCmd(app),
		newTemplateVerifyCmd(app),
		newTemplateRenderCmd(app),
		newTemplateCreateCmd(app),
	)
	assert.That(len(cmd.Commands()) == 5, "template command must have 5 subcommands")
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
			if app.Output == "json" {
				return app.writeJSON(items)
			}
			rows := make([][]string, 0, len(items))
			for _, it := range items {
				rows = append(rows, []string{it.Name, it.Definition, it.Source})
			}
			return app.writeTable([]string{"NAME", "DEFINITION", "SOURCE"}, rows)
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
			raw, err := readTemplateData(dataFile)
			if err != nil {
				return err
			}
			if err := eng.Verify(args[0], raw); err != nil {
				return err
			}
			return app.writeLine("PASS " + args[0])
		},
	}
	cmd.Flags().StringVarP(&dataFile, "data", "d", "", "Path to YAML, JSON, or CUE data file")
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
			raw, err := readTemplateData(dataFile)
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
	cmd.Flags().StringVarP(&dataFile, "data", "d", "", "Path to YAML, JSON, or CUE data file")
	cmd.Flags().StringVarP(&format, "format", "f", "markdown", "Output format: markdown, adf, wiki, or json")
	assert.That(cmd.Use == "render <name>", "render use must match")
	return cmd
}

func newTemplateCreateCmd(app *App) *cobra.Command {
	assert.That(app != nil, "app must not be nil")
	var dataFile, issueKey string
	cmd := &cobra.Command{
		Use:   "create <name>",
		Short: "Create a Jira issue or comment from a checked CUE template",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			eng, err := app.templateEngine()
			if err != nil {
				return err
			}
			raw, err := readTemplateData(dataFile)
			if err != nil {
				return err
			}
			rendered, err := eng.Render(args[0], raw)
			if err != nil {
				return err
			}
			client, _, _, err := app.jiraClient()
			if err != nil {
				return err
			}
			if rendered.IssueType == "" {
				if strings.TrimSpace(issueKey) == "" {
					return fmt.Errorf("%w: --issue is required for comment templates", errCLI)
				}
				comment, err := client.AddComment(cmd.Context(), issueKey, rendered.Markdown)
				if err != nil {
					return err
				}
				return app.writeJSON(comment)
			}
			created, err := client.CreateIssueFromTemplate(cmd.Context(), rendered)
			if err != nil {
				return err
			}
			return app.writeJSON(created)
		},
	}
	cmd.Flags().StringVarP(&dataFile, "data", "d", "", "Path to YAML, JSON, or CUE data file")
	cmd.Flags().StringVar(&issueKey, "issue", "", "Target issue key when applying a comment template")
	assert.That(cmd.Use == "create <name>", "create use must match")
	return cmd
}

func readTemplateData(path string) ([]byte, error) {
	assert.That(maxPathBytes > 0, "path limit must stay positive")
	if len(path) > maxPathBytes {
		return nil, fmt.Errorf("%w: --data path exceeds %d bytes", errCLI, maxPathBytes)
	}
	clean := strings.TrimSpace(path)
	if clean == "" {
		return nil, fmt.Errorf("%w: --data file path is required", errCLI)
	}
	data, err := os.ReadFile(clean)
	assert.That(clean != "", "clean path must not be empty")
	return data, err
}
