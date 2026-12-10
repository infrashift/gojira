package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/infrashift/gojira/internal/config"
	"github.com/infrashift/gojira/internal/contentcheck"
	"github.com/infrashift/gojira/internal/sarif"
	"github.com/infrashift/gojira/jiraclient/markup"
)

type fakeReq struct {
	Method string
	Path   string
	Body   string
}

// fakeJira is a Jira Cloud server for CLI tests. It keeps a record of each request.
type fakeJira struct {
	mu   sync.Mutex
	reqs []fakeReq
}

func (f *fakeJira) handler(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	f.mu.Lock()
	f.reqs = append(f.reqs, fakeReq{Method: r.Method, Path: r.URL.Path, Body: string(body)})
	f.mu.Unlock()
	key := r.Method + " " + r.URL.Path
	switch {
	case key == "GET /rest/api/3/field":
		_, _ = w.Write([]byte(`[{"id":"customfield_10016","name":"Story Points","custom":true}]`))
	case key == "POST /rest/api/3/search/jql" && strings.Contains(string(body), "parent = "):
		_, _ = w.Write([]byte(`{"isLast":true,"issues":[{"key":"ENG-2","fields":{"summary":"Child","status":{"name":"To Do"}}}]}`))
	case key == "POST /rest/api/3/search/jql":
		_, _ = w.Write([]byte(`{"isLast":false,"nextPageToken":"tok2","issues":[{"key":"ENG-1","fields":{"summary":"Bug","status":{"name":"Open"},"issuetype":{"name":"Bug"}}}]}`))
	case key == "GET /rest/api/3/issue/ENG-1":
		adf, _ := markup.EncodeADF(markup.MarkdownToADF("## Details\n\nFix bug."))
		_, _ = w.Write([]byte(`{"key":"ENG-1","fields":{"summary":"Bug","status":{"name":"Open"},"issuetype":{"name":"Bug"},"description":` + string(adf) + `}}`))
	case key == "GET /rest/api/3/issue/ENG-1/comment":
		_, _ = w.Write([]byte(`{"total":1,"comments":[{"id":"100","author":{"displayName":"Ada"},"body":{"type":"doc","version":1,"content":[{"type":"paragraph","content":[{"type":"text","text":"first note"}]}]}}]}`))
	case key == "POST /rest/api/3/issue":
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"id":"10","key":"ENG-9"}`))
	case key == "POST /rest/api/3/issue/ENG-1/comment", key == "PUT /rest/api/3/issue/ENG-1/comment/100":
		_, _ = w.Write([]byte(`{"id":"100"}`))
	case key == "GET /rest/api/3/myself":
		_, _ = w.Write([]byte(`{"accountId":"acc-me","displayName":"Me"}`))
	case key == "GET /rest/api/3/serverInfo":
		_, _ = w.Write([]byte(`{"baseUrl":"https://acme.test","version":"1001.0.0"}`))
	case key == "GET /rest/agile/1.0/board":
		_, _ = w.Write([]byte(`{"values":[{"id":3,"name":"Dev Scrum","type":"scrum"}]}`))
	case r.Method == http.MethodPut || r.Method == http.MethodPost:
		w.WriteHeader(http.StatusNoContent)
	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

func (f *fakeJira) find(method, path string) []fakeReq {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []fakeReq
	for _, r := range f.reqs {
		if r.Method == method && r.Path == path {
			out = append(out, r)
		}
	}
	return out
}

// markerChecker blocks content that holds the word SECRET.
type markerChecker struct{}

func (markerChecker) Check(_ context.Context, c contentcheck.Content) (contentcheck.Report, error) {
	run := sarif.Run{Tool: sarif.Tool{Driver: sarif.Driver{Name: contentcheck.ToolWhac}}, Results: []sarif.Result{}}
	rep := contentcheck.Report{Decision: contentcheck.DecisionClean}
	if strings.Contains(c.Markdown+c.Summary, "SECRET") {
		run.Results = append(run.Results, sarif.Result{RuleID: "generic-secret", Level: sarif.LevelError, Message: sarif.Message{Text: "possible secret"}})
		rep.Blocked, rep.Decision = true, contentcheck.DecisionBlocked
		rep.Secrets = []contentcheck.Finding{{Tool: contentcheck.ToolWhac, RuleID: "generic-secret", Level: "error", Line: 1, Message: "possible secret"}}
	}
	rep.SARIF = sarif.Log{Version: sarif.Version, Runs: []sarif.Run{run}}
	return rep, nil
}

type cliHarness struct {
	t       *testing.T
	fj      *fakeJira
	env     testEnv
	cfgPath string
}

func newHarness(t *testing.T) *cliHarness {
	t.Helper()
	fj := &fakeJira{}
	srv := httptest.NewServer(http.HandlerFunc(fj.handler))
	t.Cleanup(srv.Close)
	return &cliHarness{
		t:  t,
		fj: fj,
		env: testEnv{
			config.EnvBaseURL: srv.URL, config.EnvEmail: "dev@acme.test",
			config.EnvAPIToken: "synthetic-cli-token", config.EnvProject: "ENG",
		},
		cfgPath: filepath.Join(t.TempDir(), "config.toml"),
	}
}

// run executes the CLI and returns stdout, stderr, and the exit code.
func (h *cliHarness) run(stdin string, args ...string) (string, string, int) {
	h.t.Helper()
	var out, errOut bytes.Buffer
	app := &App{Stdin: strings.NewReader(stdin), Stdout: &out, Stderr: &errOut, Env: h.env, Checker: markerChecker{}}
	root := NewRootCommand(app)
	root.SetArgs(append([]string{"--config", h.cfgPath}, args...))
	err := root.Execute()
	if err != nil {
		errOut.WriteString("error: " + err.Error())
	}
	return out.String(), errOut.String(), ExitCode(err)
}

func (h *cliHarness) mustRun(stdin string, args ...string) string {
	h.t.Helper()
	out, errOut, code := h.run(stdin, args...)
	if code != ExitOK {
		h.t.Fatalf("run(%v) exit %d: %s", args, code, errOut)
	}
	return out
}

func TestCLISearchFiltersCursorAndPresets(t *testing.T) {
	h := newHarness(t)
	out := h.mustRun("", "-o", "json", "search", "--assignee", "me", "--status", "In Progress", "--type", "Bug",
		"--label", "ops", "--sprint", "active", "--text", "login", "--cursor", "tok1", "--limit", "10")
	var page map[string]any
	if err := json.Unmarshal([]byte(out), &page); err != nil {
		t.Fatalf("search JSON = %q: %v", out, err)
	}
	if page["next_page_token"] != "tok2" || page["is_last"] != false {
		t.Fatalf("search page = %v", page)
	}
	reqs := h.fj.find(http.MethodPost, "/rest/api/3/search/jql")
	if len(reqs) == 0 {
		t.Fatal("search sent no request")
	}
	body := reqs[len(reqs)-1].Body
	for _, want := range []string{`project = \"ENG\"`, "assignee = currentUser()", `\"In Progress\"`, `\"Bug\"`, `\"ops\"`, "openSprints()", `\"login\"`, `"nextPageToken":"tok1"`, `"maxResults":10`} {
		if !strings.Contains(body, want) {
			t.Errorf("search body lacks %s: %s", want, body)
		}
	}
	if got := h.mustRun("", "search", "--preset", "review"); !strings.Contains(got, "ENG-1") || !strings.Contains(got, "more: --cursor tok2") {
		t.Fatalf("search table = %q", got)
	}
	if _, errOut, code := h.run("", "search", "--preset", "nope"); code != ExitFailure || !strings.Contains(errOut, "unknown preset") {
		t.Fatalf("unknown preset: code %d, %q", code, errOut)
	}
	if _, errOut, code := h.run("", "search", "--preset", "review", "--assignee", "me"); code != ExitFailure || !strings.Contains(errOut, "not more than one") {
		t.Fatalf("mixed modes: code %d, %q", code, errOut)
	}
}

func TestCLIOutputFormatChecks(t *testing.T) {
	h := newHarness(t)
	if _, errOut, code := h.run("", "-o", "yaml", "template", "list"); code != ExitFailure || !strings.Contains(errOut, "must be table") {
		t.Fatalf("-o yaml: code %d, %q", code, errOut)
	}
	if _, errOut, code := h.run("", "-o", "sarif", "template", "list"); code != ExitFailure || !strings.Contains(errOut, "sarif") {
		t.Fatalf("-o sarif on list: code %d, %q", code, errOut)
	}
	if got := h.mustRun("", "-o", "JSON", "template", "list"); !strings.Contains(got, `"issue_type": "Story"`) {
		t.Fatalf("template list json = %q", got)
	}
}

func TestCLIIssueUpdateSendsOnlyChangedFields(t *testing.T) {
	h := newHarness(t)
	h.mustRun("", "issue", "update", "ENG-1", "--summary", "New title", "--clear", "assignee", "--clear", "points",
		"--add-label", "a", "--remove-label", "b", "--due", "2026-12-01")
	reqs := h.fj.find(http.MethodPut, "/rest/api/3/issue/ENG-1")
	if len(reqs) != 1 {
		t.Fatalf("PUT count = %d", len(reqs))
	}
	var payload struct {
		Fields map[string]any `json:"fields"`
		Update map[string]any `json:"update"`
	}
	if err := json.Unmarshal([]byte(reqs[0].Body), &payload); err != nil {
		t.Fatal(err)
	}
	f := payload.Fields
	if f["summary"] != "New title" || f["duedate"] != "2026-12-01" {
		t.Fatalf("fields = %v", f)
	}
	if v, ok := f["customfield_10016"]; !ok || v != nil {
		t.Fatalf("points clear = %v", f)
	}
	if a, ok := f["assignee"].(map[string]any); !ok || a["accountId"] != nil {
		t.Fatalf("assignee clear = %v", f["assignee"])
	}
	for _, absent := range []string{"priority", "description", "parent", "labels"} {
		if _, ok := f[absent]; ok {
			t.Fatalf("field %s sent without a flag: %v", absent, f)
		}
	}
	if _, ok := payload.Update["labels"]; !ok {
		t.Fatalf("label ops missing: %v", payload.Update)
	}
	if _, errOut, code := h.run("", "issue", "update", "ENG-1", "--assignee", "me", "--clear", "assignee"); code != ExitFailure || !strings.Contains(errOut, "conflicts") {
		t.Fatalf("set and clear: code %d, %q", code, errOut)
	}
}

func TestCLICommentAddEditAndBlock(t *testing.T) {
	h := newHarness(t)
	h.mustRun("Edited body from stdin\n", "comment", "edit", "ENG-1", "100", "-")
	reqs := h.fj.find(http.MethodPut, "/rest/api/3/issue/ENG-1/comment/100")
	if len(reqs) != 1 || !strings.Contains(reqs[0].Body, "Edited body from stdin") {
		t.Fatalf("comment edit requests = %v", reqs)
	}
	if got := h.mustRun("", "comment", "add", "ENG-1", "-b", "Looks good."); !strings.Contains(got, "100") {
		t.Fatalf("comment add table = %q", got)
	}
	out, _, code := h.run("", "-o", "sarif", "comment", "add", "ENG-1", "-b", "token SECRET here")
	if code != ExitBlocked {
		t.Fatalf("blocked comment exit = %d", code)
	}
	var lg sarif.Log
	if err := json.Unmarshal([]byte(out), &lg); err != nil || lg.Version != sarif.Version || len(lg.Runs) != 1 || len(lg.Runs[0].Results) != 1 {
		t.Fatalf("blocked SARIF = %q (%v)", out, err)
	}
	if n := len(h.fj.find(http.MethodPost, "/rest/api/3/issue/ENG-1/comment")); n != 1 {
		t.Fatalf("comment POST count = %d, want 1 (blocked write must not post)", n)
	}
}

func TestCLITemplateCreateSetStdinAndDryRun(t *testing.T) {
	h := newHarness(t)
	data := "summary: Add tests\nobjective: Cover CLI.\nimplementation_steps:\n  - Write test\nverification_steps:\n  - Run go test\n"
	out := h.mustRun(data, "-o", "json", "template", "create", "task", "--data", "-", "--set", "summary=Override", "--dry-run", "--points", "3")
	var res templateOutput
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("dry run JSON = %q: %v", out, err)
	}
	if !res.DryRun || !strings.Contains(res.RenderedMarkdown, "Cover CLI.") || res.Payload["summary"] != "Override" || res.Payload["project"] != "ENG" {
		t.Fatalf("dry run output = %+v", res)
	}
	if n := len(h.fj.find(http.MethodPost, "/rest/api/3/issue")); n != 0 {
		t.Fatalf("dry run sent %d create requests", n)
	}
	out = h.mustRun(data, "-o", "json", "issue", "create", "--template", "task", "--data", "-", "--set", "summary=Real")
	if err := json.Unmarshal([]byte(out), &res); err != nil || res.Key != "ENG-9" || res.URL == "" {
		t.Fatalf("template create JSON = %q (%v)", out, err)
	}
	reqs := h.fj.find(http.MethodPost, "/rest/api/3/issue")
	if len(reqs) != 1 || !strings.Contains(reqs[0].Body, `"summary":"Real"`) {
		t.Fatalf("create requests = %v", reqs)
	}
	cdata := filepath.Join(t.TempDir(), "c.json")
	if err := os.WriteFile(cdata, []byte(`{"summary":"Status","details":"Work is on track."}`), 0o600); err != nil {
		t.Fatal(err)
	}
	h.mustRun("", "comment", "add", "ENG-1", "--template", "comment", "--data", "@"+cdata)
	if n := len(h.fj.find(http.MethodPost, "/rest/api/3/issue/ENG-1/comment")); n != 1 {
		t.Fatalf("template comment POST count = %d", n)
	}
}

func TestCLITemplateValidationExitTwo(t *testing.T) {
	h := newHarness(t)
	out, _, code := h.run("", "-o", "json", "template", "create", "task", "--set", "summary=Only a title")
	if code != ExitInvalid {
		t.Fatalf("validation exit = %d, out %q", code, out)
	}
	var res struct {
		Errors []struct {
			Field   string `json:"field"`
			Message string `json:"message"`
		} `json:"errors"`
	}
	if err := json.Unmarshal([]byte(out), &res); err != nil || len(res.Errors) == 0 {
		t.Fatalf("errors JSON = %q (%v)", out, err)
	}
	if !strings.Contains(out, "objective") {
		t.Fatalf("errors must name the objective field: %q", out)
	}
	if n := len(h.fj.find(http.MethodPost, "/rest/api/3/issue")); n != 0 {
		t.Fatalf("invalid template sent %d create requests", n)
	}
}

func TestCLICheckCommand(t *testing.T) {
	h := newHarness(t)
	dir := t.TempDir()
	bad := filepath.Join(dir, "bad.md")
	if err := os.WriteFile(bad, []byte("Use the SECRET value.\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	sarifPath := filepath.Join(dir, "out.sarif")
	out, _, code := h.run("", "-o", "sarif", "check", bad, "--sarif-out", sarifPath)
	if code != ExitBlocked {
		t.Fatalf("check exit = %d", code)
	}
	var lg sarif.Log
	if err := json.Unmarshal([]byte(out), &lg); err != nil || len(lg.Runs) != 1 {
		t.Fatalf("check SARIF = %q (%v)", out, err)
	}
	info, err := os.Stat(sarifPath)
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("sarif-out stat = %v, %v", info, err)
	}
	if got := h.mustRun("A clean note.\n", "check", "--kind", "comment", "-"); !strings.Contains(got, "decision: clean") {
		t.Fatalf("clean check = %q", got)
	}
	if got := h.mustRun("", "check", "--template", "task", "--set", "summary=Ship it", "--set", "objective=Ship.",
		"--set", "implementation_steps=Build", "--set", "verification_steps=Test"); !strings.Contains(got, "decision: clean") {
		t.Fatalf("template check = %q", got)
	}
	if _, _, code := h.run("", "check", "--template", "task", "--set", "summary=x"); code != ExitInvalid {
		t.Fatalf("template check exit = %d, want %d", code, ExitInvalid)
	}
}

func TestCLIIssueCreatePolicyHelpAndMarkdown(t *testing.T) {
	h := newHarness(t)
	if err := os.WriteFile(h.cfgPath, []byte("[templates]\nrequire = [\"Story\"]\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, errOut, code := h.run("", "issue", "create", "--type", "Story", "-s", "Plain story"); code != ExitFailure || !strings.Contains(errOut, "requires a template") {
		t.Fatalf("policy: code %d, %q", code, errOut)
	}
	if got := h.mustRun("", "issue", "create", "--type", "Story", "-s", "Plain story", "--no-template"); !strings.Contains(got, "ENG-9") {
		t.Fatalf("no-template create = %q", got)
	}
	if got := h.mustRun("", "issue", "create", "--help"); !strings.Contains(got, "story (Story)") {
		t.Fatalf("create help = %q", got)
	}
	got := h.mustRun("", "-o", "markdown", "issue", "get", "ENG-1")
	for _, want := range []string{"# ENG-1: Bug", "## Details", "first note", "ENG-2"} {
		if !strings.Contains(got, want) {
			t.Fatalf("issue markdown lacks %q: %q", want, got)
		}
	}
}

func TestExitCode(t *testing.T) {
	if ExitCode(nil) != ExitOK || ExitCode(errCLI) != ExitFailure {
		t.Fatal("plain exit codes are wrong")
	}
	if ExitCode(&ExitError{Code: ExitBlocked, Err: errCLI}) != ExitBlocked {
		t.Fatal("blocked exit code is wrong")
	}
}

func TestFindingRowsAndDecisionText(t *testing.T) {
	rep := contentcheck.Report{Decision: contentcheck.DecisionBlocked, Errors: []string{"whac not found"}, Warnings: []string{"slow"}}
	rows := findingRows(rep)
	if len(rows) != 2 || rows[0][2] != "error" || rows[0][4] != "whac not found" || rows[1][2] != "warning" {
		t.Fatalf("rows = %q", rows)
	}
	if got := decisionText(contentcheck.Report{}); got != contentcheck.DecisionClean {
		t.Fatalf("empty decision = %q", got)
	}
	got := decisionText(contentcheck.Report{Decision: contentcheck.DecisionUnchecked})
	if !strings.HasPrefix(got, "unchecked (no content check integration is enabled") {
		t.Fatalf("unchecked = %q", got)
	}
}
