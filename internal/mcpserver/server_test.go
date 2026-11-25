package mcpserver

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/infrashift/mcp-jira/internal/config"
	"github.com/infrashift/mcp-jira/internal/jira"
	"github.com/infrashift/mcp-jira/internal/markup"
	"github.com/infrashift/mcp-jira/internal/templates"
)

func newTestJiraClient(t *testing.T) (*jira.Client, func()) {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/rest/api/3/issue/ENG-1":
			adf, _ := markup.EncodeADF(markup.MarkdownToADF("## Goal\n\nVerify MCP v2."))
			_, _ = w.Write([]byte(`{"key":"ENG-1","fields":{"summary":"MCP test","status":{"name":"In Progress"},"issuetype":{"name":"Story"},"description":` + string(adf) + `}}`))
		case r.Method == http.MethodPost && r.URL.Path == "/rest/api/3/search/jql":
			_, _ = w.Write([]byte(`{"total":1,"issues":[{"key":"ENG-1","fields":{"summary":"MCP test","status":{"name":"In Progress"},"issuetype":{"name":"Story"}}}]}`))
		case r.Method == http.MethodPost && r.URL.Path == "/rest/api/3/issue":
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"id":"200","key":"ENG-99"}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	cli, err := jira.New(jira.Config{
		BaseURL:    srv.URL,
		Email:      "agent@acme.test",
		APIToken:   "synthetic-mcp-token",
		AuthMode:   config.AuthBasic,
		APIVersion: config.APIVersion3,
		RetryDelay: time.Millisecond,
	})
	if err != nil {
		srv.Close()
		t.Fatalf("jira.New failed: %v", err)
	}
	return cli, srv.Close
}

func TestMCPServerV2ToolsResourcesPromptsAndReadOnly(t *testing.T) {
	cli, cleanup := newTestJiraClient(t)
	defer cleanup()
	eng, err := templates.New("")
	if err != nil {
		t.Fatalf("templates.New failed: %v", err)
	}

	var stderrBuf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&stderrBuf, nil))

	// 1. Read-only mode omits all write tools.
	roSrv, err := New(Options{Client: cli, Templates: eng, ReadOnly: true, Logger: logger})
	if err != nil {
		t.Fatalf("New read-only failed: %v", err)
	}
	ctx := context.Background()
	st, ct := mcp.NewInMemoryTransports()
	ss, err := roSrv.Connect(ctx, st, nil)
	if err != nil {
		t.Fatalf("server Connect failed: %v", err)
	}
	defer func() { _ = ss.Close() }()

	mc := mcp.NewClient(&mcp.Implementation{Name: "test-client", Version: "1.0.0"}, nil)
	cs, err := mc.Connect(ctx, ct, nil)
	if err != nil {
		t.Fatalf("client Connect failed: %v", err)
	}
	defer func() { _ = cs.Close() }()

	toolsRes, err := cs.ListTools(ctx, nil)
	if err != nil {
		t.Fatalf("ListTools failed: %v", err)
	}
	for _, tool := range toolsRes.Tools {
		if tool.Name == "jira_create_issue" || tool.Name == "jira_add_comment" {
			t.Fatalf("read-only mode exposed write tool %q", tool.Name)
		}
	}

	// Read resource jira://templates/story and jira://issue/ENG-1.
	resTpl, err := cs.ReadResource(ctx, &mcp.ReadResourceParams{URI: "jira://templates/story"})
	if err != nil || len(resTpl.Contents) != 1 || !strings.Contains(resTpl.Contents[0].Text, "#UserStory") {
		t.Fatalf("ReadResource template = (%+v, %v)", resTpl, err)
	}
	resIssue, err := cs.ReadResource(ctx, &mcp.ReadResourceParams{URI: "jira://issue/ENG-1"})
	if err != nil || len(resIssue.Contents) != 1 || !strings.Contains(resIssue.Contents[0].Text, "## Goal") {
		t.Fatalf("ReadResource issue = (%+v, %v)", resIssue, err)
	}

	// Call prompt draft_user_story.
	pr, err := cs.GetPrompt(ctx, &mcp.GetPromptParams{Name: "draft_user_story"})
	if err != nil || len(pr.Messages) != 1 {
		t.Fatalf("GetPrompt = (%+v, %v)", pr, err)
	}

	// 2. Full mode creates issues from CUE templates.
	rwSrv, err := New(Options{Client: cli, Templates: eng, ReadOnly: false, Logger: logger})
	if err != nil {
		t.Fatalf("New read-write failed: %v", err)
	}
	st2, ct2 := mcp.NewInMemoryTransports()
	ss2, err := rwSrv.Connect(ctx, st2, nil)
	if err != nil {
		t.Fatalf("rw server Connect failed: %v", err)
	}
	defer func() { _ = ss2.Close() }()
	cs2, err := mc.Connect(ctx, ct2, nil)
	if err != nil {
		t.Fatalf("rw client Connect failed: %v", err)
	}
	defer func() { _ = cs2.Close() }()

	callRes, err := cs2.CallTool(ctx, &mcp.CallToolParams{
		Name: "jira_create_from_template",
		Arguments: map[string]any{
			"name": "task",
			"data": map[string]any{
				"project":              "ENG",
				"summary":              "Verify MCP task",
				"objective":            "Test end-to-end creation.",
				"implementation_steps": []string{"Call tool"},
				"verification_steps":   []string{"Check key ENG-99"},
			},
		},
	})
	if err != nil || callRes.IsError {
		t.Fatalf("CallTool jira_create_from_template = (%+v, %v)", callRes, err)
	}
}

func TestMCPStdioFramingClean(t *testing.T) {
	cli, cleanup := newTestJiraClient(t)
	defer cleanup()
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
	if !strings.HasPrefix(line, "{") || !strings.Contains(line, `"jsonrpc":"2.0"`) || !strings.Contains(line, "mcp-jira") || !strings.Contains(line, "2026-07-28") {
		t.Fatalf("unexpected stdio discover frame: %q", line)
	}
	_ = c2sW.Close()
	cancel()
	<-done
}
