package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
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
	h := newHarness(t)
	if got := h.mustRun("", "--output", "markdown", "issue", "get", "ENG-1"); !strings.Contains(got, "# ENG-1: Bug") || !strings.Contains(got, "## Details") {
		t.Fatalf("issue get markdown = %q", got)
	}
	if got := h.mustRun("", "search", "--preset", "assigned"); !strings.Contains(got, "ENG-1") {
		t.Fatalf("search output = %q", got)
	}
	if got := h.mustRun("", "api", "GET", "/rest/api/3/serverInfo"); !strings.Contains(got, "1001.0.0") {
		t.Fatalf("api output = %q", got)
	}
	if got := h.mustRun("", "board", "list"); !strings.Contains(got, "Dev Scrum") {
		t.Fatalf("board list output = %q", got)
	}
}
