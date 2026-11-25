package cli

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/infrashift/mcp-jira/internal/config"
	"github.com/infrashift/mcp-jira/internal/markup"
)

type testEnv map[string]string

func (m testEnv) Lookup(key string) (string, bool) {
	v, ok := m[key]
	return v, ok
}

func TestCLITemplateListRenderAndVerify(t *testing.T) {
	dir := t.TempDir()
	dataFile := filepath.Join(dir, "task.yaml")
	yamlBody := "project: ENG\nsummary: Add tests\nobjective: Cover CLI.\nimplementation_steps:\n  - Write test\nverification_steps:\n  - Run go test\n"
	if err := os.WriteFile(dataFile, []byte(yamlBody), 0o600); err != nil {
		t.Fatalf("write data file failed: %v", err)
	}

	var out bytes.Buffer
	app := &App{Stdout: &out, Stderr: &out, Env: testEnv{}}
	root := NewRootCommand(app)
	root.SetArgs([]string{"--config", filepath.Join(dir, "config.toml"), "template", "list"})
	if err := root.Execute(); err != nil {
		t.Fatalf("template list failed: %v", err)
	}
	if !strings.Contains(out.String(), "epic") || !strings.Contains(out.String(), "comment") {
		t.Fatalf("template list output = %q", out.String())
	}

	out.Reset()
	root = NewRootCommand(&App{Stdout: &out, Stderr: &out, Env: testEnv{}})
	root.SetArgs([]string{"--config", filepath.Join(dir, "config.toml"), "template", "render", "task", "--data", dataFile, "--format", "adf"})
	if err := root.Execute(); err != nil {
		t.Fatalf("template render failed: %v", err)
	}
	if !strings.Contains(out.String(), `"type":"doc"`) {
		t.Fatalf("template render adf = %q", out.String())
	}
}

func TestCLIIssueSearchAPIAndAgile(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/rest/api/3/issue/ENG-1":
			adf, _ := markup.EncodeADF(markup.MarkdownToADF("## Details\n\nFix bug."))
			_, _ = w.Write([]byte(`{"key":"ENG-1","fields":{"summary":"Bug","status":{"name":"Open"},"issuetype":{"name":"Bug"},"description":` + string(adf) + `}}`))
		case r.Method == http.MethodPost && r.URL.Path == "/rest/api/3/search/jql":
			_, _ = w.Write([]byte(`{"total":1,"issues":[{"key":"ENG-1","fields":{"summary":"Bug","status":{"name":"Open"},"issuetype":{"name":"Bug"}}}]}`))
		case r.Method == http.MethodGet && r.URL.Path == "/rest/api/3/serverInfo":
			_, _ = w.Write([]byte(`{"baseUrl":"https://acme.test","version":"1001.0.0"}`))
		case r.Method == http.MethodGet && r.URL.Path == "/rest/agile/1.0/board":
			_, _ = w.Write([]byte(`{"values":[{"id":3,"name":"Dev Scrum","type":"scrum"}]}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	env := testEnv{
		config.EnvBaseURL:  srv.URL,
		config.EnvEmail:    "dev@acme.test",
		config.EnvAPIToken: "synthetic-cli-token",
	}
	cfgPath := filepath.Join(t.TempDir(), "config.toml")

	runArgs := func(args ...string) string {
		t.Helper()
		var out bytes.Buffer
		root := NewRootCommand(&App{Stdout: &out, Stderr: &out, Env: env})
		full := append([]string{"--config", cfgPath}, args...)
		root.SetArgs(full)
		if err := root.Execute(); err != nil {
			t.Fatalf("Execute(%v) failed: %v", args, err)
		}
		return out.String()
	}

	if got := runArgs("--output", "markdown", "issue", "get", "ENG-1"); !strings.Contains(got, "# ENG-1: Bug") || !strings.Contains(got, "## Details") {
		t.Fatalf("issue get markdown = %q", got)
	}
	if got := runArgs("search", "--preset", "assigned"); !strings.Contains(got, "ENG-1") {
		t.Fatalf("search output = %q", got)
	}
	if got := runArgs("api", "GET", "/rest/api/3/serverInfo"); !strings.Contains(got, "1001.0.0") {
		t.Fatalf("api output = %q", got)
	}
	if got := runArgs("board", "list"); !strings.Contains(got, "Dev Scrum") {
		t.Fatalf("board list output = %q", got)
	}
}
