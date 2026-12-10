package service

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/infrashift/gojira/internal/config"
	"github.com/infrashift/gojira/internal/contentcheck"
	"github.com/infrashift/gojira/internal/sarif"
	"github.com/infrashift/gojira/jiraclient"
)

type fakeJira struct {
	mu    sync.Mutex
	calls []string
	jql   []string
}

func (f *fakeJira) handler(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	f.mu.Lock()
	f.calls = append(f.calls, r.Method+" "+r.URL.Path)
	f.mu.Unlock()
	switch {
	case r.URL.Path == "/rest/api/3/search/jql":
		var req map[string]any
		_ = json.Unmarshal(body, &req)
		jql, _ := req["jql"].(string)
		f.mu.Lock()
		f.jql = append(f.jql, jql)
		f.mu.Unlock()
		if strings.HasPrefix(jql, "parent in") {
			_, _ = w.Write([]byte(`{"isLast":true,"issues":[
				{"key":"P-2","fields":{"parent":{"key":"P-1"},"status":{"name":"Done","statusCategory":{"key":"done"}},"customfield_10016":3}},
				{"key":"P-3","fields":{"parent":{"key":"P-1"},"status":{"name":"To Do","statusCategory":{"key":"new"}},"customfield_10016":2}}]}`))
			return
		}
		_, _ = w.Write([]byte(`{"isLast":true,"issues":[{"key":"P-2","fields":{"summary":"child"}}]}`))
	case r.URL.Path == "/rest/api/3/issue/P-1":
		_, _ = w.Write([]byte(`{"key":"P-1","fields":{"summary":"Epic","issuetype":{"name":"Epic"},"status":{"name":"To Do"}}}`))
	case strings.HasSuffix(r.URL.Path, "/comment") && r.Method == http.MethodGet:
		_, _ = w.Write([]byte(`{"total":1,"comments":[{"id":"9","author":{"displayName":"Ada"},"body":{"type":"doc","version":1,"content":[{"type":"paragraph","content":[{"type":"text","text":"hello"}]}]}}]}`))
	case r.URL.Path == "/rest/api/3/myself":
		_, _ = w.Write([]byte(`{"accountId":"acc-me","displayName":"Me"}`))
	case r.URL.Path == "/rest/agile/1.0/board":
		_, _ = w.Write([]byte(`{"values":[{"id":1,"name":"B"}]}`))
	case r.URL.Path == "/rest/agile/1.0/board/5":
		_, _ = w.Write([]byte(`{"id":5,"name":"OPS board","type":"kanban","location":{"projectKey":"OPS"}}`))
	case r.URL.Path == "/rest/agile/1.0/board/6":
		_, _ = w.Write([]byte(`{"id":6,"name":"Cross board","type":"scrum"}`))
	case r.URL.Path == "/rest/agile/1.0/board/5/sprint":
		_, _ = w.Write([]byte(`{"isLast":true,"values":[{"id":50,"name":"OPS 1","state":"active"}]}`))
	case r.URL.Path == "/rest/agile/1.0/board/1/sprint":
		_, _ = w.Write([]byte(`{"isLast":true,"values":[{"id":2,"name":"S0","state":"active"},{"id":3,"name":"S1","state":"future"}]}`))
	case r.Method == http.MethodPost && r.URL.Path == "/rest/api/3/issue":
		_, _ = w.Write([]byte(`{"id":"1","key":"P-9"}`))
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}

func (f *fakeJira) seen(prefix string) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, c := range f.calls {
		if strings.HasPrefix(c, prefix) {
			return true
		}
	}
	return false
}

type fakeChecker struct{ block bool }

func (f fakeChecker) Check(_ context.Context, c contentcheck.Content) (contentcheck.Report, error) {
	run := sarif.Run{Tool: sarif.Tool{Driver: sarif.Driver{Name: "whac"}}}
	rep := contentcheck.Report{Decision: contentcheck.DecisionClean, SARIF: sarif.Merge(sarif.Log{Version: sarif.Version, Runs: []sarif.Run{run}})}
	if f.block && strings.Contains(c.Markdown, "SECRET") {
		rep.Blocked, rep.Decision = true, contentcheck.DecisionBlocked
		rep.Secrets = []contentcheck.Finding{{Tool: contentcheck.ToolWhac, RuleID: "x", Level: "error", Line: 1}}
	}
	return rep, nil
}

func newService(t *testing.T, chk Checker, mutate func(*config.Resolved)) (*Service, *fakeJira) {
	t.Helper()
	fj := &fakeJira{}
	srv := httptest.NewServer(http.HandlerFunc(fj.handler))
	t.Cleanup(srv.Close)
	c, err := jiraclient.New(jiraclient.Config{BaseURL: srv.URL, Email: "a@b.test", APIToken: "synthetic", RetryDelay: time.Millisecond})
	if err != nil {
		t.Fatal(err)
	}
	res := config.Resolved{DefaultProject: "P"}
	if mutate != nil {
		mutate(&res)
	}
	s, err := New(Options{Client: c, Resolved: res, Checker: chk})
	if err != nil {
		t.Fatal(err)
	}
	return s, fj
}

func TestBlockedWritesNeverReachJira(t *testing.T) {
	s, fj := newService(t, fakeChecker{block: true}, nil)
	ctx := context.Background()
	_, err := s.CreateIssue(ctx, jiraclient.CreateIssueInput{Summary: "x", DescriptionMarkdown: "has SECRET"}, Extras{}, false)
	if !contentcheck.IsBlocked(err) {
		t.Fatalf("create err = %v, want blocked", err)
	}
	_, err = s.AddComment(ctx, "P-1", "SECRET here", false)
	if !contentcheck.IsBlocked(err) {
		t.Fatalf("comment err = %v, want blocked", err)
	}
	_, err = s.EditIssue(ctx, "P-1", jiraclient.UpdateIssueInput{DescriptionMarkdown: jiraclient.Ptr("SECRET")}, "")
	if !contentcheck.IsBlocked(err) {
		t.Fatalf("edit err = %v, want blocked", err)
	}
	if fj.seen("POST /rest/api/3/issue") || fj.seen("PUT ") {
		t.Fatalf("blocked writes reached Jira: %v", fj.calls)
	}
	res, err := s.CreateIssue(ctx, jiraclient.CreateIssueInput{Summary: "ok"}, Extras{Assignee: "me", Sprint: "active"}, false)
	if err != nil || res.Issue.Key != "P-9" {
		t.Fatalf("clean create = %+v, %v", res, err)
	}
	if !fj.seen("PUT /rest/api/3/issue/P-9/assignee") || !fj.seen("POST /rest/agile/1.0/sprint/2/issue") {
		t.Fatalf("extras not applied: %v", fj.calls)
	}
}

func TestDryRunChecksWithoutWriting(t *testing.T) {
	s, fj := newService(t, fakeChecker{}, nil)
	res, err := s.AddComment(context.Background(), "P-1", "fine", true)
	if err != nil || !res.DryRun || fj.seen("POST") {
		t.Fatalf("dry run = %+v, %v, calls %v", res, err, fj.calls)
	}
}

func TestViewsProgressAndIssueView(t *testing.T) {
	s, fj := newService(t, nil, nil)
	ctx := context.Background()
	if _, err := s.SearchView(ctx, ViewSprint, jiraclient.IssueFilter{Assignee: "me", Statuses: []string{"In Review"}}, "", 50); err != nil {
		t.Fatal(err)
	}
	want := `project = "P" AND assignee = currentUser() AND status in ("In Review")`
	if len(fj.jql) == 0 || !strings.Contains(fj.jql[0], "sprint in openSprints()") || !strings.Contains(fj.jql[0], want) {
		t.Fatalf("sprint view JQL = %v", fj.jql)
	}
	prog, err := s.EpicProgress(ctx, []string{"P-1"})
	if err != nil || prog["P-1"].Done != 1 || prog["P-1"].Total != 2 || prog["P-1"].TotalPoints != 5 {
		t.Fatalf("progress = %+v, %v", prog, err)
	}
	v, err := s.IssueView(ctx, "P-1")
	if err != nil || len(v.Comments) != 1 || len(v.Children) != 1 {
		t.Fatalf("issue view = %+v, %v", v, err)
	}
	md := IssueMarkdown(v)
	for _, part := range []string{"# P-1: Epic", "## Comments (1)", "hello", "## Child issues"} {
		if !strings.Contains(md, part) {
			t.Fatalf("markdown lacks %q:\n%s", part, md)
		}
	}
	if _, err := s.PresetJQL("review"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.PresetJQL("nope"); err == nil {
		t.Fatal("unknown preset must fail")
	}
}

func TestResolveUserAndSprints(t *testing.T) {
	s, _ := newService(t, nil, nil)
	ctx := context.Background()
	if id, err := s.ResolveUser(ctx, "me"); err != nil || id != "acc-me" {
		t.Fatalf("me = %q, %v", id, err)
	}
	if id, _ := s.ResolveUser(ctx, "none"); id != "" {
		t.Fatalf("none = %q", id)
	}
	sp, err := s.ActiveSprint(ctx)
	if err != nil || sp.ID != 2 {
		t.Fatalf("active sprint = %+v, %v", sp, err)
	}
	if err := s.MoveToSprint(ctx, []string{"P-1"}, "soon"); err == nil {
		t.Fatal("bad sprint target must fail")
	}
}

func TestCheckerConfigAndOverride(t *testing.T) {
	on := true
	if _, err := NewChecker(config.Checks{}, config.Integrations{}, "off"); err == nil {
		t.Fatal("override without allow_override must fail")
	}
	cfg, err := CheckConfig(config.Integrations{})
	if err != nil || cfg.WhacMode != contentcheck.ModeOff || cfg.LexiscopeMode != contentcheck.ModeOff {
		t.Fatalf("no integration must turn both tools off: %+v, %v", cfg, err)
	}
	in := config.Integrations{
		Whac:      config.WhacIntegration{Enabled: &on},
		Lexiscope: config.LexiscopeIntegration{Enabled: &on, Mode: "block", AllowTerms: []string{"Kubernetes"}},
	}
	cfg, err = CheckConfig(in)
	if err != nil || cfg.WhacMode != contentcheck.ModeBlock || cfg.LexiscopeMode != contentcheck.ModeBlock {
		t.Fatalf("config = %+v, %v", cfg, err)
	}
	if cfg.AllowTerms[len(cfg.AllowTerms)-1] != "Kubernetes" {
		t.Fatalf("allow terms = %q", cfg.AllowTerms)
	}
	in.Whac.Mode = "warn"
	if cfg, err = CheckConfig(in); err != nil || cfg.WhacMode != contentcheck.ModeWarn {
		t.Fatalf("whac warn = %+v, %v", cfg, err)
	}
	only := config.Integrations{Whac: config.WhacIntegration{Enabled: &on}}
	if _, err := NewChecker(config.Checks{AllowOverride: true}, only, "warn"); err != nil {
		t.Fatalf("override: %v", err)
	}
	dir := t.TempDir()
	s, _ := newService(t, fakeChecker{}, func(r *config.Resolved) { r.Checks.SARIFDir = dir })
	if _, err := s.AddComment(context.Background(), "P-1", "ok", true); err != nil {
		t.Fatal(err)
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) != 1 || !strings.HasSuffix(entries[0].Name(), ".sarif") {
		t.Fatalf("saved SARIF = %v", entries)
	}
}

func TestBoardsAndSwitchBoard(t *testing.T) {
	s, fj := newService(t, nil, nil)
	ctx := context.Background()
	boards, err := s.Boards(ctx)
	if err != nil || len(boards) != 1 || boards[0].Name != "B" {
		t.Fatalf("Boards = %+v, %v", boards, err)
	}
	b, err := s.SwitchBoard(ctx, 5)
	if err != nil || b.ProjectKey() != "OPS" {
		t.Fatalf("SwitchBoard = %+v, %v", b, err)
	}
	if s.Project() != "OPS" {
		t.Fatalf("project = %q, want OPS", s.Project())
	}
	sp, err := s.ActiveSprint(ctx)
	if err != nil || sp.ID != 50 || !fj.seen("GET /rest/agile/1.0/board/5/sprint") {
		t.Fatalf("active sprint after switch = %+v, %v", sp, err)
	}
	if _, err := s.SwitchBoard(ctx, 6); err != nil || s.Project() != "OPS" {
		t.Fatalf("a board with no project must keep the project: %q, %v", s.Project(), err)
	}
	if s.Config().DefaultProject != "P" {
		t.Fatal("a switch must not change the config")
	}
	if _, err := s.SwitchBoard(ctx, 0); err == nil {
		t.Fatal("board 0 must fail")
	}
}
