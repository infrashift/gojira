package jira

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/infrashift/mcp-jira/internal/config"
	"github.com/infrashift/mcp-jira/internal/markup"
)

func TestCloudV3ClientIssuesSearchAndAgile(t *testing.T) {
	var gotAuth string
	var gotCreateDesc map[string]any
	var gotAttachmentHeader string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/rest/api/3/myself":
			_, _ = w.Write([]byte(`{"accountId":"acc-1","displayName":"Ada"}`))
		case r.Method == http.MethodPost && r.URL.Path == "/rest/api/3/issue":
			var body map[string]map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			gotCreateDesc, _ = body["fields"]["description"].(map[string]any)
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"id":"100","key":"ENG-42"}`))
		case r.Method == http.MethodGet && r.URL.Path == "/rest/api/3/issue/ENG-42":
			adf, _ := markup.EncodeADF(markup.MarkdownToADF("## Goal\n\nShip **fast**."))
			_, _ = w.Write([]byte(`{"id":"100","key":"ENG-42","fields":{"summary":"Ship","description":` + string(adf) + `}}`))
		case r.Method == http.MethodGet && r.URL.Path == "/rest/api/3/issue/ENG-42/transitions":
			_, _ = w.Write([]byte(`{"transitions":[{"id":"31","name":"In Progress","to":{"name":"In Progress"}}]}`))
		case r.Method == http.MethodPost && r.URL.Path == "/rest/api/3/issue/ENG-42/transitions":
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodPost && r.URL.Path == "/rest/api/3/issue/ENG-42/attachments":
			gotAttachmentHeader = r.Header.Get("X-Atlassian-Token")
			_, _ = w.Write([]byte(`[{"id":"att-1","filename":"log.txt"}]`))
		case r.Method == http.MethodPost && r.URL.Path == "/rest/api/3/search/jql":
			_, _ = w.Write([]byte(`{"total":1,"issues":[{"key":"ENG-42","fields":{"summary":"Ship"}}]}`))
		case r.Method == http.MethodGet && r.URL.Path == "/rest/agile/1.0/board":
			_, _ = w.Write([]byte(`{"values":[{"id":7,"name":"Core Scrum","type":"scrum"}]}`))
		case r.Method == http.MethodGet && r.URL.Path == "/rest/agile/1.0/board/7/sprint":
			_, _ = w.Write([]byte(`{"values":[{"id":15,"name":"Sprint 15","state":"active"}]}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	cli, err := New(Config{
		BaseURL:    srv.URL,
		Email:      "ada@acme.test",
		APIToken:   "synthetic-cloud-token",
		AuthMode:   config.AuthBasic,
		APIVersion: config.APIVersion3,
		RetryDelay: time.Millisecond,
	})
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}
	ctx := context.Background()

	me, err := cli.GetMyself(ctx)
	if err != nil || me.DisplayName != "Ada" {
		t.Fatalf("GetMyself = (%+v, %v)", me, err)
	}
	if !strings.HasPrefix(gotAuth, "Basic ") {
		t.Fatalf("auth header = %q, want Basic", gotAuth)
	}

	created, err := cli.CreateIssue(ctx, CreateIssueInput{
		ProjectKey:          "ENG",
		IssueType:           "Story",
		Summary:             "Ship",
		DescriptionMarkdown: "## Goal\n\nShip **fast**.",
	})
	if err != nil || created.Key != "ENG-42" {
		t.Fatalf("CreateIssue = (%+v, %v)", created, err)
	}
	if gotCreateDesc["type"] != "doc" {
		t.Fatalf("v3 create did not send ADF doc: %+v", gotCreateDesc)
	}

	got, err := cli.GetIssue(ctx, "ENG-42")
	if err != nil {
		t.Fatalf("GetIssue failed: %v", err)
	}
	if !strings.Contains(got.DescriptionMarkdown(), "## Goal") {
		t.Fatalf("DescriptionMarkdown = %q", got.DescriptionMarkdown())
	}

	if err := cli.TransitionIssue(ctx, "ENG-42", "In Progress"); err != nil {
		t.Fatalf("TransitionIssue failed: %v", err)
	}

	atts, err := cli.UploadAttachment(ctx, "ENG-42", "log.txt", []byte("ok"))
	if err != nil || len(atts) != 1 || gotAttachmentHeader != "no-check" {
		t.Fatalf("UploadAttachment = (%+v, %v, hdr=%q)", atts, err, gotAttachmentHeader)
	}

	sr, err := cli.SearchJQL(ctx, "project = ENG", 0, 25)
	if err != nil || len(sr.Issues) != 1 {
		t.Fatalf("SearchJQL = (%+v, %v)", sr, err)
	}

	boards, err := cli.ListBoards(ctx, "ENG", 0, 10)
	if err != nil || len(boards.Values) != 1 || boards.Values[0].ID != 7 {
		t.Fatalf("ListBoards = (%+v, %v)", boards, err)
	}
	sprints, err := cli.ListBoardSprints(ctx, 7, "active")
	if err != nil || len(sprints.Values) != 1 || sprints.Values[0].ID != 15 {
		t.Fatalf("ListBoardSprints = (%+v, %v)", sprints, err)
	}
}

func TestServerV2PATAndRetry429(t *testing.T) {
	var attempts atomic.Int32
	var gotDesc string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer synthetic-pat-token" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		if r.URL.Path == "/rest/api/2/issue" {
			if attempts.Add(1) == 1 {
				w.Header().Set("Retry-After", "0")
				w.WriteHeader(http.StatusTooManyRequests)
				_, _ = w.Write([]byte(`{"errorMessages":["rate limited"]}`))
				return
			}
			var body map[string]map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			gotDesc, _ = body["fields"]["description"].(string)
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"key":"SRV-9"}`))
			return
		}
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"errorMessages":["bad field"]}`))
	}))
	defer srv.Close()

	cli, err := New(Config{
		BaseURL:    srv.URL,
		PAT:        "synthetic-pat-token",
		AuthMode:   config.AuthPAT,
		APIVersion: config.APIVersion2,
		RetryDelay: time.Millisecond,
	})
	if err != nil {
		t.Fatalf("New v2 failed: %v", err)
	}
	issue, err := cli.CreateIssue(context.Background(), CreateIssueInput{
		ProjectKey:          "SRV",
		Summary:             "Patch",
		DescriptionMarkdown: "# Heading\n\n**bold**",
	})
	if err != nil || issue.Key != "SRV-9" {
		t.Fatalf("CreateIssue v2 = (%+v, %v)", issue, err)
	}
	if attempts.Load() != 2 {
		t.Fatalf("attempts = %d, want 2", attempts.Load())
	}
	if !strings.Contains(gotDesc, "h1. Heading") || !strings.Contains(gotDesc, "*bold*") {
		t.Fatalf("v2 wiki description = %q", gotDesc)
	}

	if _, _, err := cli.RawRequest(context.Background(), http.MethodGet, "/rest/api/2/bad", nil, nil); err == nil {
		t.Fatal("expected APIError on 400")
	}
}
