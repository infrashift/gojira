package jira

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/infrashift/mcp-jira/internal/config"
)

type recorded struct {
	Method string
	Path   string
	Query  string
	Body   map[string]any
}

type recorder struct {
	mu   sync.Mutex
	reqs []recorded
}

func (r *recorder) add(req *http.Request) recorded {
	body, _ := io.ReadAll(req.Body)
	rec := recorded{Method: req.Method, Path: req.URL.Path, Query: req.URL.RawQuery}
	if len(body) > 0 {
		_ = json.Unmarshal(body, &rec.Body)
	}
	r.mu.Lock()
	r.reqs = append(r.reqs, rec)
	r.mu.Unlock()
	return rec
}

func (r *recorder) all() []recorded {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]recorded(nil), r.reqs...)
}

func newTestClient(t *testing.T, h http.HandlerFunc, mutate func(*Config)) *Client {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	cfg := Config{
		BaseURL: srv.URL, Email: "ada@acme.test", APIToken: "synthetic-token",
		AuthMode: config.AuthBasic, APIVersion: config.APIVersion3, RetryDelay: time.Millisecond,
	}
	if mutate != nil {
		mutate(&cfg)
	}
	c, err := New(cfg)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return c
}

func TestSearchCloudFollowsNextPageToken(t *testing.T) {
	rec := &recorder{}
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		got := rec.add(r)
		if got.Path != "/rest/api/3/search/jql" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		if got.Body["nextPageToken"] == nil {
			_, _ = w.Write([]byte(`{"nextPageToken":"p2","issues":[{"key":"A-1","fields":{"summary":"one","customfield_10016":3}},{"key":"A-2","fields":{"summary":"two"}}]}`))
			return
		}
		_, _ = w.Write([]byte(`{"isLast":true,"issues":[{"key":"A-3","fields":{"summary":"three","customfield_10020":[{"id":2,"name":"Sprint 0","state":"active"}]}}]}`))
	}, nil)
	issues, err := c.SearchAll(context.Background(), "project = A", 10)
	if err != nil || len(issues) != 3 {
		t.Fatalf("SearchAll = %d issues, %v", len(issues), err)
	}
	if issues[0].Fields.StoryPoints != 3 {
		t.Fatalf("story points = %v, want 3", issues[0].Fields.StoryPoints)
	}
	if len(issues[2].Fields.Sprints) != 1 || issues[2].Fields.Sprints[0].Name != "Sprint 0" {
		t.Fatalf("sprints = %+v", issues[2].Fields.Sprints)
	}
	reqs := rec.all()
	if len(reqs) != 2 || reqs[1].Body["nextPageToken"] != "p2" {
		t.Fatalf("requests = %+v", reqs)
	}
	if _, err := c.Search(context.Background(), "  ", SearchPage{}); err == nil {
		t.Fatal("empty JQL must fail")
	}
}

func TestServerModeUsesStartAtAndUserNames(t *testing.T) {
	rec := &recorder{}
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		got := rec.add(r)
		switch got.Path {
		case "/rest/api/2/search":
			_, _ = w.Write([]byte(`{"total":1,"issues":[{"key":"S-1","fields":{"summary":"x"}}]}`))
		case "/rest/api/2/user/search":
			_, _ = w.Write([]byte(`[{"name":"ada"}]`))
		default:
			w.WriteHeader(http.StatusNoContent)
		}
	}, func(cfg *Config) { cfg.APIVersion = config.APIVersion2 })
	if c.Cloud() {
		t.Fatal("v2 on a local host must select server mode")
	}
	ctx := context.Background()
	if _, err := c.SearchAll(ctx, "project = S", 5); err != nil {
		t.Fatal(err)
	}
	if _, err := c.SearchUsers(ctx, "ada", 5); err != nil {
		t.Fatal(err)
	}
	if err := c.AssignIssue(ctx, " S-1 ", "ada"); err != nil {
		t.Fatal(err)
	}
	reqs := rec.all()
	if reqs[0].Body["startAt"] == nil || !strings.Contains(reqs[1].Query, "username=ada") {
		t.Fatalf("server requests = %+v", reqs)
	}
	if reqs[2].Path != "/rest/api/2/issue/S-1/assignee" || reqs[2].Body["name"] != "ada" {
		t.Fatalf("assign request = %+v", reqs[2])
	}
}

func TestDiscoverFieldsHonorsOverrides(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`[{"id":"customfield_10028","name":"Story Points","custom":true},
			{"id":"customfield_10016","name":"Story point estimate","custom":true},
			{"id":"customfield_10099","name":"Sprint","custom":true}]`))
	}, nil)
	got, err := c.DiscoverFields(context.Background(), FieldMap{})
	if err != nil || got.StoryPoints != "customfield_10016" || got.Sprint != "customfield_10099" {
		t.Fatalf("DiscoverFields = %+v, %v", got, err)
	}
	got, err = c.DiscoverFields(context.Background(), FieldMap{StoryPoints: "customfield_10028"})
	if err != nil || got.StoryPoints != "customfield_10028" {
		t.Fatalf("override = %+v, %v", got, err)
	}
}

func TestUpdateIssuePayloadSetsAndClears(t *testing.T) {
	rec := &recorder{}
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		rec.add(r)
		w.WriteHeader(http.StatusNoContent)
	}, nil)
	err := c.UpdateIssue(context.Background(), " A-1 ", UpdateIssueInput{
		Summary:           Ptr("New"),
		AssigneeAccountID: Ptr(""),
		ParentKey:         Ptr("A-9"),
		StoryPoints:       Ptr(5.0),
		DueDate:           Ptr(""),
		AddLabels:         []string{"x"},
		RemoveLabels:      []string{"y"},
	})
	if err != nil {
		t.Fatal(err)
	}
	got := rec.all()[0]
	fields, _ := got.Body["fields"].(map[string]any)
	if got.Path != "/rest/api/3/issue/A-1" || fields["summary"] != "New" || fields["customfield_10016"] != 5.0 {
		t.Fatalf("update = %+v", got)
	}
	if a, ok := fields["assignee"].(map[string]any); !ok || a["accountId"] != nil {
		t.Fatalf("assignee must clear with accountId null: %+v", fields["assignee"])
	}
	if v, ok := fields["duedate"]; !ok || v != nil {
		t.Fatalf("duedate must clear: %+v", fields)
	}
	ops, _ := got.Body["update"].(map[string]any)["labels"].([]any)
	if len(ops) != 2 {
		t.Fatalf("label ops = %+v", got.Body["update"])
	}
	if err := c.UpdateIssue(context.Background(), "A-1", UpdateIssueInput{}); err == nil {
		t.Fatal("empty update must fail")
	}
}

func TestCommentEditAndTransitionOptions(t *testing.T) {
	rec := &recorder{}
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		got := rec.add(r)
		switch {
		case got.Method == http.MethodGet && strings.HasSuffix(got.Path, "/transitions"):
			_, _ = w.Write([]byte(`{"transitions":[{"id":"11","name":"Done","to":{"name":"In Review"}},{"id":"21","name":"Review","to":{"name":"Done"}}]}`))
		case got.Method == http.MethodPut:
			_, _ = w.Write([]byte(`{"id":"10001"}`))
		default:
			w.WriteHeader(http.StatusNoContent)
		}
	}, nil)
	ctx := context.Background()
	if _, err := c.UpdateComment(ctx, "A-1", "10001", "Edited **text**"); err != nil {
		t.Fatal(err)
	}
	if err := c.TransitionIssueWith(ctx, "A-1", "Done", TransitionOptions{Resolution: "Fixed", CommentMarkdown: "Closed"}); err != nil {
		t.Fatal(err)
	}
	reqs := rec.all()
	if reqs[0].Path != "/rest/api/3/issue/A-1/comment/10001" || reqs[0].Body["body"] == nil {
		t.Fatalf("comment edit = %+v", reqs[0])
	}
	if !strings.Contains(reqs[1].Query, "expand=transitions.fields") {
		t.Fatalf("transitions must expand fields: %q", reqs[1].Query)
	}
	post := reqs[2].Body
	if post["transition"].(map[string]any)["id"] != "11" || post["fields"] == nil || post["update"] == nil {
		t.Fatalf("transition must prefer the transition name and carry options: %+v", post)
	}
}

func TestRetryMatrix(t *testing.T) {
	cases := []struct {
		name   string
		method string
		status int
		want   int32
	}{
		{"get 502 retries", http.MethodGet, http.StatusBadGateway, maxRetries + 1},
		{"post 503 does not retry", http.MethodPost, http.StatusServiceUnavailable, 1},
		{"post 429 retries", http.MethodPost, http.StatusTooManyRequests, maxRetries + 1},
		{"get 404 does not retry", http.MethodGet, http.StatusNotFound, 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var calls atomic.Int32
			c := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
				calls.Add(1)
				w.WriteHeader(tc.status)
			}, nil)
			_, _, err := c.RawRequest(context.Background(), tc.method, "/rest/api/3/x", nil, nil)
			var apiErr *APIError
			if !errors.As(err, &apiErr) || apiErr.StatusCode != tc.status {
				t.Fatalf("err = %v", err)
			}
			if calls.Load() != tc.want {
				t.Fatalf("calls = %d, want %d", calls.Load(), tc.want)
			}
		})
	}
}

func TestRedirectAndEmptyBodiesReturnErrors(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/A-304") {
			w.WriteHeader(http.StatusNotModified)
			return
		}
		_, _ = w.Write([]byte(`{}`))
	}, nil)
	if _, err := c.GetIssue(context.Background(), "A-304"); err == nil {
		t.Fatal("304 must return an error, not panic")
	}
	if _, err := c.GetIssue(context.Background(), "A-1"); !errors.Is(err, errBadResponse) {
		t.Fatalf("empty issue must fail with errBadResponse, got %v", err)
	}
}

func TestResponseLimit(t *testing.T) {
	big := strings.Repeat("a", maxResponseBytes+1)
	c := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(big))
	}, nil)
	_, _, err := c.RawRequest(context.Background(), http.MethodGet, "/rest/api/3/x", nil, nil)
	if !errors.Is(err, errResponseLimit) {
		t.Fatalf("err = %v, want errResponseLimit", err)
	}
}

func TestMoveIssuesInBatches(t *testing.T) {
	rec := &recorder{}
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		rec.add(r)
		w.WriteHeader(http.StatusNoContent)
	}, nil)
	keys := make([]string, 120)
	for i := range keys {
		keys[i] = "A-" + strings.Repeat("1", 1+i%3)
	}
	if err := c.MoveIssuesToSprint(context.Background(), 2, keys); err != nil {
		t.Fatal(err)
	}
	reqs := rec.all()
	if len(reqs) != 3 || len(reqs[2].Body["issues"].([]any)) != 20 {
		t.Fatalf("batches = %d", len(reqs))
	}
}

func TestHelpers(t *testing.T) {
	if got := truncateUTF8("héllo", 2); got != "h" {
		t.Fatalf("truncateUTF8 = %q", got)
	}
	now := time.Date(2026, 11, 25, 0, 0, 0, 0, time.UTC)
	if d, ok := parseRetryAfter(now.Add(10*time.Second).Format(http.TimeFormat), now); !ok || d != 10*time.Second {
		t.Fatalf("http date Retry-After = %v %v", d, ok)
	}
	if d, ok := parseRetryAfter("600", now); !ok || d != maxRetryDelay {
		t.Fatalf("capped Retry-After = %v %v", d, ok)
	}
	e := &APIError{StatusCode: 400, Errors: map[string]string{"b": "2", "a": "1"}}
	if e.Error() != "jira HTTP 400: a: 1; b: 2" {
		t.Fatalf("APIError = %q", e.Error())
	}
	if matchTransitionID([]Transition{{ID: "1", Name: "Start", To: Status{Name: "Done"}}, {ID: "2", Name: "Done"}}, "Done") != "2" {
		t.Fatal("transition name must win over target status")
	}
}

func TestListAllBoardsFollowsPages(t *testing.T) {
	var starts []string
	var mu sync.Mutex
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		starts = append(starts, r.URL.Query().Get("startAt"))
		mu.Unlock()
		if r.URL.Query().Get("startAt") == "" {
			vals := make([]string, 0, maxAgileBatch)
			for i := 1; i <= maxAgileBatch; i++ {
				vals = append(vals, fmt.Sprintf(`{"id":%d,"name":"B%d"}`, i, i))
			}
			_, _ = w.Write([]byte(`{"isLast":false,"values":[` + strings.Join(vals, ",") + `]}`))
			return
		}
		_, _ = w.Write([]byte(`{"isLast":true,"values":[{"id":99,"name":"Last","location":{"projectKey":"OPS"}}]}`))
	}, nil)
	boards, err := c.ListAllBoards(context.Background(), "")
	if err != nil || len(boards) != maxAgileBatch+1 {
		t.Fatalf("ListAllBoards = %d boards, %v", len(boards), err)
	}
	if boards[len(boards)-1].ProjectKey() != "OPS" || boards[0].ProjectKey() != "" {
		t.Fatal("ProjectKey must read the board location")
	}
	if len(starts) != 2 || starts[1] != "50" {
		t.Fatalf("startAt values = %v", starts)
	}
}
