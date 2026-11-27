package jiraclient_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"

	"github.com/infrashift/gojira/jiraclient"
)

// fakeJira answers the requests of the examples like Jira Cloud.
func fakeJira() *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/rest/api/3/issue" && strings.Contains(string(body), "Lowest"):
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"errors":{"priority":"The priority selected is invalid."}}`))
		case r.Method == http.MethodPost && r.URL.Path == "/rest/api/3/issue":
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"id":"10001","key":"OPS-1"}`))
		case r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/transitions"):
			_, _ = w.Write([]byte(`{"transitions":[{"id":"31","name":"Finish","to":{"name":"Done","statusCategory":{"key":"done"}}}]}`))
		default:
			w.WriteHeader(http.StatusNoContent)
		}
	}))
}

func newClient(base string) *jiraclient.Client {
	c, err := jiraclient.New(jiraclient.Config{BaseURL: base, Email: "bot@example.com", APIToken: "example", UserAgent: "example"})
	if err != nil {
		panic(err)
	}
	return c
}

// Create an issue from Markdown, and move it to a status of the category
// done.
func Example() {
	srv := fakeJira()
	defer srv.Close()
	c, ctx := newClient(srv.URL), context.Background()
	issue, err := c.CreateIssue(ctx, jiraclient.CreateIssueInput{
		ProjectKey: "OPS", IssueType: "Task", Summary: "Upgrade example.com/mod",
		DescriptionMarkdown: "Run `go get example.com/mod@v1.2.4`.",
		Priority:            "High", Labels: []string{"dependency-drift"}, DueDate: "2026-12-31",
	})
	if err != nil {
		fmt.Println(err)
		return
	}
	tr, err := c.TransitionToCategory(ctx, issue.Key, jiraclient.CategoryDone)
	fmt.Println(issue.Key, tr.Name, err)
	// Output: OPS-1 Finish <nil>
}

// Add and remove labels one by one. A label that a person added stays.
func ExampleClient_UpdateIssue() {
	srv := fakeJira()
	defer srv.Close()
	err := newClient(srv.URL).UpdateIssue(context.Background(), "OPS-1", jiraclient.UpdateIssueInput{
		Priority:     jiraclient.Ptr("Medium"),
		AddLabels:    []string{"priority:P2"},
		RemoveLabels: []string{"priority:P1"},
	})
	fmt.Println(err)
	// Output: <nil>
}

// Read the fields that Jira refused from an *APIError.
func ExampleAPIError() {
	srv := fakeJira()
	defer srv.Close()
	_, err := newClient(srv.URL).CreateIssue(context.Background(), jiraclient.CreateIssueInput{
		ProjectKey: "OPS", IssueType: "Task", Summary: "x", Priority: "Lowest",
	})
	if apiErr, ok := errors.AsType[*jiraclient.APIError](err); ok {
		fmt.Println(apiErr.StatusCode, apiErr.Errors["priority"])
	}
	// Output: 400 The priority selected is invalid.
}

// A workflow with no transition to the category gives ErrNoTransition.
func ExampleClient_TransitionToCategory() {
	srv := fakeJira()
	defer srv.Close()
	_, err := newClient(srv.URL).TransitionToCategory(context.Background(), "OPS-1", jiraclient.CategoryToDo)
	fmt.Println(errors.Is(err, jiraclient.ErrNoTransition))
	// Output: true
}
