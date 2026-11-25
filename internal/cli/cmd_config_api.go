package cli

import (
	"fmt"
	"net/url"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/infrashift/mcp-jira/internal/assert"
	"github.com/infrashift/mcp-jira/internal/config"
)

func newConfigCmd(app *App) *cobra.Command {
	assert.That(app != nil, "app must not be nil")
	cmd := &cobra.Command{Use: "config", Short: "Manage mcp-jira profiles and connection tests"}
	cmd.AddCommand(newConfigInitCmd(app), newConfigShowCmd(app), newConfigTestCmd(app))
	assert.That(len(cmd.Commands()) == 3, "config command must have 3 subcommands")
	return cmd
}

func newConfigInitCmd(app *App) *cobra.Command {
	assert.That(app != nil, "app must not be nil")
	var name, baseURL, email, authMode, apiVer, project string
	var boardID int
	cmd := &cobra.Command{
		Use:   "init",
		Short: "Write a named profile to config.toml with mode 0600",
		RunE: func(_ *cobra.Command, _ []string) error {
			paths, err := app.resolvePaths()
			if err != nil {
				return err
			}
			f, err := config.Load(paths.File)
			if err != nil {
				return err
			}
			if f.Profiles == nil {
				f.Profiles = map[string]config.Profile{}
			}
			f.ActiveProfile = name
			f.Profiles[name] = config.Profile{
				BaseURL:        strings.TrimSpace(baseURL),
				Email:          strings.TrimSpace(email),
				AuthMode:       strings.TrimSpace(authMode),
				APIVersion:     strings.TrimSpace(apiVer),
				DefaultProject: strings.TrimSpace(project),
				DefaultBoardID: boardID,
			}
			if err := config.SaveFile(paths.File, f); err != nil {
				return err
			}
			return app.writeLine("Saved profile " + name + " to " + paths.File)
		},
	}
	cmd.Flags().StringVar(&name, "name", "default", "Profile name")
	cmd.Flags().StringVar(&baseURL, "url", "", "Jira base URL")
	cmd.Flags().StringVar(&email, "email", "", "Atlassian account email")
	cmd.Flags().StringVar(&authMode, "auth-mode", config.AuthBasic, "Auth mode: basic or pat")
	cmd.Flags().StringVar(&apiVer, "version", config.APIVersion3, "REST API version: 3 or 2")
	cmd.Flags().StringVar(&project, "project", "", "Default Jira project key")
	cmd.Flags().IntVar(&boardID, "board-id", 0, "Default agile board ID")
	assert.That(cmd.Use == "init", "init command use must equal init")
	return cmd
}

func newConfigShowCmd(app *App) *cobra.Command {
	assert.That(app != nil, "app must not be nil")
	cmd := &cobra.Command{
		Use:   "show",
		Short: "Print resolved non-secret settings",
		RunE: func(_ *cobra.Command, _ []string) error {
			res, paths, err := app.resolveConfig()
			if err != nil {
				return err
			}
			summary := map[string]any{
				"config_file":     paths.File,
				"profile":         res.ProfileName,
				"base_url":        res.BaseURL,
				"email":           res.Email,
				"auth_mode":       res.AuthMode,
				"api_version":     res.APIVersion,
				"default_project": res.DefaultProject,
				"default_board":   res.DefaultBoardID,
				"theme":           res.Theme,
				"token_set":       res.APIToken != "" || res.PAT != "",
			}
			return app.writeJSON(summary)
		},
	}
	assert.That(cmd.Use == "show", "show command use must equal show")
	return cmd
}

func newConfigTestCmd(app *App) *cobra.Command {
	assert.That(app != nil, "app must not be nil")
	cmd := &cobra.Command{
		Use:   "test",
		Short: "Verify Jira authentication against /myself",
		RunE: func(cmd *cobra.Command, _ []string) error {
			client, _, _, err := app.jiraClient()
			if err != nil {
				return err
			}
			me, err := client.GetMyself(cmd.Context())
			if err != nil {
				return err
			}
			if app.Output == "json" {
				return app.writeJSON(me)
			}
			return app.writeLine(fmt.Sprintf("Authenticated as %s (%s)", me.DisplayName, me.EmailAddress))
		},
	}
	assert.That(cmd.Use == "test", "test command use must equal test")
	return cmd
}

func newAPICmd(app *App) *cobra.Command {
	assert.That(app != nil, "app must not be nil")
	var queryPairs []string
	var bodyArg string
	cmd := &cobra.Command{
		Use:   "api <METHOD> <path>",
		Short: "Send a raw authenticated HTTP request to any Jira REST endpoint",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, _, _, err := app.jiraClient()
			if err != nil {
				return err
			}
			q, err := parseQueryPairs(queryPairs)
			if err != nil {
				return err
			}
			payload, err := readBodyArg(bodyArg)
			if err != nil {
				return err
			}
			_, raw, err := client.RawRequest(cmd.Context(), args[0], args[1], q, payload)
			if err != nil {
				return err
			}
			return app.writeLine(string(raw))
		},
	}
	cmd.Flags().StringArrayVarP(&queryPairs, "query", "q", nil, "Query pair key=value (repeatable)")
	cmd.Flags().StringVarP(&bodyArg, "body", "b", "", "JSON body string or @path/to/file.json")
	assert.That(cmd.Use == "api <METHOD> <path>", "api command signature must match")
	return cmd
}

func parseQueryPairs(pairs []string) (url.Values, error) {
	assert.That(maxQueryPairs > 0, "query pair limit must stay positive")
	if len(pairs) > maxQueryPairs {
		return nil, fmt.Errorf("%w: more than %d query pairs", errCLI, maxQueryPairs)
	}
	q := url.Values{}
	for _, pair := range pairs {
		k, v, ok := strings.Cut(pair, "=")
		if !ok || strings.TrimSpace(k) == "" {
			return nil, fmt.Errorf("%w: query flag %q must use key=value", errCLI, pair)
		}
		q.Add(strings.TrimSpace(k), v)
	}
	assert.That(q != nil, "query map must not be nil")
	return q, nil
}

func readBodyArg(arg string) ([]byte, error) {
	assert.That(maxBodyBytes > 0, "body size limit must stay positive")
	if len(arg) > maxBodyBytes {
		return nil, fmt.Errorf("%w: body flag exceeds %d bytes", errCLI, maxBodyBytes)
	}
	tr := strings.TrimSpace(arg)
	if tr == "" {
		return nil, nil
	}
	if strings.HasPrefix(tr, "@") {
		path := strings.TrimPrefix(tr, "@")
		data, err := os.ReadFile(path)
		assert.That(path != "", "body file path must not be empty")
		return data, err
	}
	assert.That(tr != "", "inline body must not be empty")
	return []byte(tr), nil
}
