package mcpserver

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/infrashift/gojira/internal/config"
	"github.com/infrashift/gojira/internal/contentcheck"
	"github.com/infrashift/gojira/internal/sarif"
	"github.com/infrashift/gojira/internal/templates"
	"github.com/infrashift/gojira/jiraclient"
	"github.com/infrashift/gojira/jiraclient/markup"
)

type fakeReq struct {
	Method string
	Path   string
	Body   string
}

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
	case key == "GET /rest/api/3/issue/ENG-1":
		adf, _ := markup.EncodeADF(markup.MarkdownToADF("## Goal\n\nVerify MCP v2."))
		_, _ = w.Write([]byte(`{"key":"ENG-1","fields":{"summary":"MCP test","status":{"name":"In Progress"},"issuetype":{"name":"Story"},"description":` + string(adf) + `}}`))
	case key == "GET /rest/api/3/issue/ENG-1/comment":
		_, _ = w.Write([]byte(`{"total":1,"comments":[{"id":"7","author":{"displayName":"Ada"},"body":{"type":"doc","version":1,"content":[{"type":"paragraph","content":[{"type":"text","text":"note seven"}]}]}}]}`))
	case key == "POST /rest/api/3/search/jql" && strings.Contains(string(body), "parent = "):
		_, _ = w.Write([]byte(`{"isLast":true,"issues":[]}`))
	case key == "POST /rest/api/3/search/jql":
		_, _ = w.Write([]byte(`{"isLast":false,"nextPageToken":"next-2","issues":[{"key":"ENG-1","fields":{"summary":"MCP test","status":{"name":"In Progress"},"issuetype":{"name":"Story"}}}]}`))
	case key == "POST /rest/api/3/issue":
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"id":"200","key":"ENG-99"}`))
	case key == "POST /rest/api/3/issue/ENG-1/comment", key == "PUT /rest/api/3/issue/ENG-1/comment/7":
		_, _ = w.Write([]byte(`{"id":"7"}`))
	case key == "GET /rest/api/3/myself":
		_, _ = w.Write([]byte(`{"accountId":"acc-me"}`))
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
		rep.Secrets = []contentcheck.Finding{{Tool: contentcheck.ToolWhac, RuleID: "generic-secret", Level: "error", Line: 1}}
	}
	rep.SARIF = sarif.Log{Version: sarif.Version, Runs: []sarif.Run{run}}
	return rep, nil
}

func newTestJiraClient(t *testing.T) (*jiraclient.Client, *fakeJira) {
	t.Helper()
	fj := &fakeJira{}
	srv := httptest.NewServer(http.HandlerFunc(fj.handler))
	t.Cleanup(srv.Close)
	cli, err := jiraclient.New(jiraclient.Config{
		BaseURL: srv.URL, Email: "agent@acme.test", APIToken: "synthetic-mcp-token",
		AuthMode: config.AuthBasic, APIVersion: config.APIVersion3, RetryDelay: time.Millisecond,
	})
	if err != nil {
		t.Fatalf("jiraclient.New failed: %v", err)
	}
	return cli, fj
}

type mcpHarness struct {
	cs *mcp.ClientSession
	fj *fakeJira
}

func newMCP(t *testing.T, readOnly bool, require ...string) *mcpHarness {
	t.Helper()
	cli, fj := newTestJiraClient(t)
	eng, err := templates.New("")
	if err != nil {
		t.Fatalf("templates.New failed: %v", err)
	}
	res := config.Resolved{DefaultProject: "ENG", Templates: config.Templates{Require: require}}
	srv, err := New(Options{
		Client: cli, Templates: eng, Resolved: res, Checker: markerChecker{}, ReadOnly: readOnly,
		Logger: slog.New(slog.NewJSONHandler(io.Discard, nil)),
	})
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}
	ctx := context.Background()
	st, ct := mcp.NewInMemoryTransports()
	ss, err := srv.Connect(ctx, st, nil)
	if err != nil {
		t.Fatalf("server Connect failed: %v", err)
	}
	t.Cleanup(func() { _ = ss.Close() })
	mc := mcp.NewClient(&mcp.Implementation{Name: "test-client", Version: "1.0.0"}, nil)
	cs, err := mc.Connect(ctx, ct, nil)
	if err != nil {
		t.Fatalf("client Connect failed: %v", err)
	}
	t.Cleanup(func() { _ = cs.Close() })
	return &mcpHarness{cs: cs, fj: fj}
}

func (h *mcpHarness) call(t *testing.T, name string, args map[string]any) (*mcp.CallToolResult, map[string]any) {
	t.Helper()
	res, err := h.cs.CallTool(context.Background(), &mcp.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatalf("CallTool %s failed: %v", name, err)
	}
	var out map[string]any
	if res.StructuredContent != nil {
		raw, _ := json.Marshal(res.StructuredContent)
		_ = json.Unmarshal(raw, &out)
	}
	return res, out
}

var writeTools = []string{
	"jira_create_issue", "jira_create_from_template", "jira_update_issue", "jira_add_comment", "jira_update_comment",
	"jira_transition_issue", "jira_log_work", "jira_assign_issue", "jira_move_issues_to_sprint",
	"jira_move_issues_to_backlog", "jira_link_issues",
}

func listTools(t *testing.T, h *mcpHarness) map[string]*mcp.Tool {
	t.Helper()
	res, err := h.cs.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatalf("ListTools failed: %v", err)
	}
	out := map[string]*mcp.Tool{}
	for _, tool := range res.Tools {
		out[tool.Name] = tool
	}
	return out
}

func TestMCPReadOnlyToolsAndAnnotations(t *testing.T) {
	ro := listTools(t, newMCP(t, true))
	for _, name := range writeTools {
		if _, ok := ro[name]; ok {
			t.Errorf("read-only mode exposed write tool %q", name)
		}
	}
	for _, name := range []string{"jira_check_content", "jira_get_template_schema", "jira_api_get", "jira_search_issues", "jira_search_users", "jira_get_edit_meta"} {
		if _, ok := ro[name]; !ok {
			t.Errorf("read-only mode lacks tool %q", name)
		}
	}
	for name, tool := range ro {
		if tool.Annotations == nil || !tool.Annotations.ReadOnlyHint || tool.Annotations.OpenWorldHint == nil {
			t.Errorf("read tool %q annotations = %+v", name, tool.Annotations)
		}
	}
	rw := listTools(t, newMCP(t, false))
	for _, name := range writeTools {
		tool, ok := rw[name]
		if !ok {
			t.Fatalf("write mode lacks tool %q", name)
		}
		if a := tool.Annotations; a == nil || a.ReadOnlyHint || a.DestructiveHint == nil || a.OpenWorldHint == nil {
			t.Errorf("write tool %q annotations = %+v", name, tool.Annotations)
		}
	}
	if !*rw["jira_update_issue"].Annotations.DestructiveHint || *rw["jira_create_issue"].Annotations.DestructiveHint {
		t.Error("destructive hints are wrong")
	}
	if _, ok := rw["jira_list_epics"].InputSchema.(map[string]any)["properties"].(map[string]any)["state"]; ok {
		t.Error("jira_list_epics must not take a state argument")
	}
}

func TestMCPResourcesAndPrompts(t *testing.T) {
	h := newMCP(t, true)
	ctx := context.Background()
	resTpl, err := h.cs.ReadResource(ctx, &mcp.ReadResourceParams{URI: "jira://templates/story"})
	if err != nil || len(resTpl.Contents) != 1 || !strings.Contains(resTpl.Contents[0].Text, "#UserStory") {
		t.Fatalf("ReadResource template = (%+v, %v)", resTpl, err)
	}
	resIssue, err := h.cs.ReadResource(ctx, &mcp.ReadResourceParams{URI: "jira://issue/ENG%2D1"})
	if err != nil || len(resIssue.Contents) != 1 || !strings.Contains(resIssue.Contents[0].Text, "## Goal") || !strings.Contains(resIssue.Contents[0].Text, "note seven") {
		t.Fatalf("ReadResource issue = (%+v, %v)", resIssue, err)
	}
	if _, err := h.cs.ReadResource(ctx, &mcp.ReadResourceParams{URI: "jira://issue/NOPE-1"}); err == nil || !strings.Contains(err.Error(), "not found") {
		t.Fatalf("missing issue err = %v", err)
	}
	for _, name := range []string{"author_jira_content", "draft_comment", "draft_user_story"} {
		pr, err := h.cs.GetPrompt(ctx, &mcp.GetPromptParams{Name: name})
		if err != nil || len(pr.Messages) != 1 {
			t.Fatalf("GetPrompt %s = (%+v, %v)", name, pr, err)
		}
		if text := pr.Messages[0].Content.(*mcp.TextContent).Text; !strings.Contains(text, "jira_check_content") {
			t.Fatalf("prompt %s lacks the check loop: %q", name, text)
		}
	}
}

func TestMCPSearchPagingAndCheckContent(t *testing.T) {
	h := newMCP(t, true)
	res, out := h.call(t, "jira_search_jql", map[string]any{"jql": "project = ENG", "page_token": "tok-1"})
	if res.IsError || out["next_page_token"] != "next-2" || out["is_last"] != false {
		t.Fatalf("search = %+v %v", res, out)
	}
	if _, ok := out["total"]; ok {
		t.Fatal("search must not return a total")
	}
	if reqs := h.fj.find(http.MethodPost, "/rest/api/3/search/jql"); len(reqs) == 0 || !strings.Contains(reqs[0].Body, `"nextPageToken":"tok-1"`) {
		t.Fatalf("page token not sent: %v", reqs)
	}
	_, out = h.call(t, "jira_search_issues", map[string]any{"assignee": "me", "statuses": []string{"Open"}})
	if out["next_page_token"] != "next-2" {
		t.Fatalf("search issues = %v", out)
	}
	res, out = h.call(t, "jira_check_content", map[string]any{"kind": "comment", "markdown": "The SECRET is here."})
	if res.IsError || out["blocked"] != true || out["sarif"] == nil {
		t.Fatalf("check blocked = %+v %v", res, out)
	}
	if text := res.Content[0].(*mcp.TextContent).Text; !strings.Contains(text, "decision: blocked") {
		t.Fatalf("check text = %q", text)
	}
	_, out = h.call(t, "jira_check_content", map[string]any{"template": "comment", "data": map[string]any{"summary": "Done", "details": "All steps pass."}})
	if out["decision"] != contentcheck.DecisionClean {
		t.Fatalf("template check = %v", out)
	}
	_, out = h.call(t, "jira_get_template_schema", map[string]any{"name": "task"})
	if out["json_schema"] == nil || out["fields"] == nil || out["example"] == nil {
		t.Fatalf("template schema = %v", out)
	}
}

func TestMCPCreateFromTemplate(t *testing.T) {
	h := newMCP(t, false)
	task := map[string]any{
		"summary": "Verify MCP task", "objective": "Test end-to-end creation.",
		"implementation_steps": []string{"Call tool"}, "verification_steps": []string{"Check key ENG-99"},
	}
	res, out := h.call(t, "jira_create_from_template", map[string]any{"name": "task", "data": task, "dry_run": true})
	if res.IsError || out["dry_run"] != true || !strings.Contains(out["rendered_markdown"].(string), "Test end-to-end") {
		t.Fatalf("dry run = %+v %v", res, out)
	}
	if n := len(h.fj.find(http.MethodPost, "/rest/api/3/issue")); n != 0 {
		t.Fatalf("dry run sent %d creates", n)
	}
	res, out = h.call(t, "jira_create_from_template", map[string]any{"name": "task", "data": task, "labels": []string{"mcp"}})
	if res.IsError || out["key"] != "ENG-99" {
		t.Fatalf("create = %+v %v", res, out)
	}
	comment := map[string]any{"summary": "Status", "details": "Work is on track."}
	res, out = h.call(t, "jira_create_from_template", map[string]any{"name": "comment", "data": comment, "issue_key": "ENG-1"})
	if res.IsError || out["comment_id"] != "7" || len(h.fj.find(http.MethodPost, "/rest/api/3/issue/ENG-1/comment")) != 1 {
		t.Fatalf("comment template = %+v %v", res, out)
	}
	res, out = h.call(t, "jira_create_from_template", map[string]any{"name": "task", "data": map[string]any{"summary": "x"}})
	if !res.IsError || out["errors"] == nil || !strings.Contains(mustJSON(t, out), "objective") {
		t.Fatalf("validation = %+v %v", res, out)
	}
	task["objective"] = "Hide the SECRET value."
	res, out = h.call(t, "jira_create_from_template", map[string]any{"name": "task", "data": task})
	if !res.IsError || out["blocked"] != true || out["sarif"] == nil {
		t.Fatalf("blocked = %+v %v", res, out)
	}
	if n := len(h.fj.find(http.MethodPost, "/rest/api/3/issue")); n != 1 {
		t.Fatalf("create count = %d, want 1", n)
	}
}

func mustJSON(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestMCPWriteGuardsAndPolicy(t *testing.T) {
	h := newMCP(t, false, "Story", "comment")
	if res, _ := h.call(t, "jira_assign_issue", map[string]any{"key": "ENG-1"}); !res.IsError {
		t.Fatal("assign without account_id or unassign must fail")
	}
	if res, _ := h.call(t, "jira_assign_issue", map[string]any{"key": "ENG-1", "account_id": "abc", "unassign": true}); !res.IsError {
		t.Fatal("assign with both account_id and unassign must fail")
	}
	if res, _ := h.call(t, "jira_assign_issue", map[string]any{"key": "ENG-1", "unassign": true}); res.IsError {
		t.Fatalf("unassign failed: %+v", res)
	}
	if reqs := h.fj.find(http.MethodPut, "/rest/api/3/issue/ENG-1/assignee"); len(reqs) != 1 || !strings.Contains(reqs[0].Body, `"accountId":null`) {
		t.Fatalf("unassign requests = %v", reqs)
	}
	res, _ := h.call(t, "jira_create_issue", map[string]any{"issue_type": "Story", "summary": "Plain"})
	if !res.IsError || !strings.Contains(res.Content[0].(*mcp.TextContent).Text, "jira_create_from_template") {
		t.Fatalf("policy create = %+v", res)
	}
	if res, _ := h.call(t, "jira_add_comment", map[string]any{"key": "ENG-1", "markdown_body": "hi"}); !res.IsError {
		t.Fatal("policy comment must fail")
	}
	res, out := h.call(t, "jira_create_issue", map[string]any{"summary": "Task", "description_markdown": "A SECRET value"})
	if !res.IsError || out["sarif"] == nil {
		t.Fatalf("blocked create = %+v %v", res, out)
	}
	if res, _ := h.call(t, "jira_update_issue", map[string]any{"key": "ENG-1", "summary": "New", "clear": []string{"assignee", "due_date"}}); res.IsError {
		t.Fatalf("update failed: %+v", res)
	}
	reqs := h.fj.find(http.MethodPut, "/rest/api/3/issue/ENG-1")
	if len(reqs) != 1 || !strings.Contains(reqs[0].Body, `"duedate":null`) || strings.Contains(reqs[0].Body, "priority") {
		t.Fatalf("update requests = %v", reqs)
	}
	if res, _ := h.call(t, "jira_update_comment", map[string]any{"key": "ENG-1", "comment_id": "7", "markdown_body": "Edited."}); res.IsError {
		t.Fatalf("update comment failed: %+v", res)
	}
	if res, _ := h.call(t, "jira_move_issues_to_backlog", map[string]any{"issue_keys": []string{"ENG-1"}}); res.IsError {
		t.Fatalf("backlog move failed: %+v", res)
	}
	if n := len(h.fj.find(http.MethodPost, "/rest/agile/1.0/backlog/issue")); n != 1 {
		t.Fatalf("backlog POST count = %d", n)
	}
}

func TestMCPStdioFramingClean(t *testing.T) {
	cli, _ := newTestJiraClient(t)
	eng, err := templates.New("")
	if err != nil {
		t.Fatalf("templates.New failed: %v", err)
	}
	var errLogs bytes.Buffer
	srv, err := New(Options{
		Client:    cli,
		Templates: eng,
		ReadOnly:  true,
		Logger:    slog.New(slog.NewJSONHandler(&errLogs, nil)),
	})
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}
	c2sR, c2sW := io.Pipe()
	s2cR, s2cW := io.Pipe()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	done := make(chan error, 1)
	go func() {
		done <- srv.Run(ctx, &mcp.IOTransport{Reader: c2sR, Writer: s2cW})
	}()

	discoverReq := "{\"jsonrpc\":\"2.0\",\"id\":1,\"method\":\"server/discover\",\"params\":{\"_meta\":{\"" + mcp.MetaKeyProtocolVersion + "\":\"2026-07-28\",\"io.modelcontextprotocol/clientCapabilities\":{}}}}\n"
	if _, err := io.WriteString(c2sW, discoverReq); err != nil {
		t.Fatalf("write discover failed: %v", err)
	}
	buf := make([]byte, 8192)
	n, err := s2cR.Read(buf)
	if err != nil {
		t.Fatalf("read discover response failed: %v", err)
	}
	line := string(buf[:n])
	if !strings.HasPrefix(line, "{") || !strings.Contains(line, `"jsonrpc":"2.0"`) || !strings.Contains(line, "gojira") || !strings.Contains(line, "2026-07-28") {
		t.Fatalf("unexpected stdio discover frame: %q", line)
	}
	_ = c2sW.Close()
	cancel()
	<-done
}

func TestBlockedAdvice(t *testing.T) {
	if got := blockedAdvice(contentcheck.Report{Errors: []string{"whac not found"}}); got != toolFailureAdvice {
		t.Fatalf("tool failure advice = %q", got)
	}
	if got := blockedAdvice(contentcheck.Report{}); !strings.HasPrefix(got, "Rewrite the flagged lines") {
		t.Fatalf("findings advice = %q", got)
	}
}
