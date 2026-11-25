//go:build live

package jira

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/infrashift/mcp-jira/internal/config"
)

// Live tests run against a real Jira site. Run them with:
//
//	JIRA_BASE_URL=... JIRA_EMAIL=... JIRA_API_TOKEN=... UAT_PROJECT=SCRUM \
//	go test -tags live -run Live ./internal/jira
func liveClient(t *testing.T) (*Client, string) {
	t.Helper()
	project := os.Getenv("UAT_PROJECT")
	if os.Getenv("JIRA_BASE_URL") == "" || project == "" {
		t.Skip("set JIRA_BASE_URL, JIRA_EMAIL, JIRA_API_TOKEN, and UAT_PROJECT")
	}
	c, err := New(Config{
		BaseURL: os.Getenv("JIRA_BASE_URL"), Email: os.Getenv("JIRA_EMAIL"),
		APIToken: os.Getenv("JIRA_API_TOKEN"), AuthMode: config.AuthBasic, APIVersion: config.APIVersion3,
	})
	if err != nil {
		t.Fatal(err)
	}
	return c, project
}

func TestLiveReadPaths(t *testing.T) {
	c, project := liveClient(t)
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	fm, err := c.DiscoverFields(ctx, FieldMap{})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("fields: %+v", fm)
	first, err := c.Search(ctx, "project = "+project+" ORDER BY key", SearchPage{Max: 2})
	if err != nil {
		t.Fatal(err)
	}
	all, err := c.SearchAll(ctx, "project = "+project+" ORDER BY key", 500)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("first page %d (next %q), all %d", len(first.Issues), first.NextPageToken, len(all))
	if len(all) > 2 && first.NextPageToken == "" {
		t.Fatal("a 2-issue page must return a next page token")
	}
	statuses, err := c.ListProjectStatuses(ctx, project)
	if err != nil || len(statuses) == 0 {
		t.Fatalf("statuses = %v, %v", statuses, err)
	}
	types, err := c.ListCreateIssueTypes(ctx, project)
	if err != nil || len(types) == 0 {
		t.Fatalf("issue types = %v, %v", types, err)
	}
	users, err := c.SearchAssignableUsers(ctx, project, "", 10)
	if err != nil || len(users) == 0 {
		t.Fatalf("assignable users = %v, %v", users, err)
	}
	if len(all) > 0 {
		if _, err := c.GetEditMeta(ctx, all[0].Key); err != nil {
			t.Fatal(err)
		}
		trs, err := c.ListTransitions(ctx, all[0].Key)
		if err != nil || len(trs) == 0 {
			t.Fatalf("transitions = %v, %v", trs, err)
		}
	}
}

func TestLiveWriteRoundTrip(t *testing.T) {
	c, project := liveClient(t)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	if _, err := c.DiscoverFields(ctx, FieldMap{}); err != nil {
		t.Fatal(err)
	}
	me, err := c.GetMyself(ctx)
	if err != nil {
		t.Fatal(err)
	}
	epic, err := c.CreateIssue(ctx, CreateIssueInput{ProjectKey: project, IssueType: "Epic", Summary: "mcp-jira live epic", Labels: []string{"mcp-jira-uat"}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = c.DeleteIssue(context.Background(), epic.Key, true) })
	task, err := c.CreateIssue(ctx, CreateIssueInput{ProjectKey: project, IssueType: "Task", Summary: "mcp-jira live task", Labels: []string{"mcp-jira-uat"}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = c.DeleteIssue(context.Background(), task.Key, true) })

	set := UpdateIssueInput{
		ParentKey: Ptr(epic.Key), StoryPoints: Ptr(3.0), DueDate: Ptr("2026-12-31"),
		AssigneeAccountID: Ptr(me.AccountID), AddLabels: []string{"mcp-jira-live"},
	}
	if err := c.UpdateIssue(ctx, task.Key, set); err != nil {
		t.Fatalf("set: %v", err)
	}
	got, err := c.GetIssue(ctx, task.Key)
	if err != nil || got.Fields.Parent == nil || got.Fields.StoryPoints != 3 || got.Fields.Assignee == nil {
		t.Fatalf("after set: %+v %v", got.Fields, err)
	}
	clear := UpdateIssueInput{ParentKey: Ptr(""), ClearStoryPoints: true, DueDate: Ptr(""), AssigneeAccountID: Ptr(""), RemoveLabels: []string{"mcp-jira-live"}}
	if err := c.UpdateIssue(ctx, task.Key, clear); err != nil {
		t.Fatalf("clear: %v", err)
	}
	got, err = c.GetIssue(ctx, task.Key)
	if err != nil || got.Fields.Parent != nil || got.Fields.StoryPoints != 0 || got.Fields.Assignee != nil || got.Fields.DueDate != "" {
		t.Fatalf("after clear: parent=%v points=%v assignee=%v due=%q err=%v", got.Fields.Parent, got.Fields.StoryPoints, got.Fields.Assignee, got.Fields.DueDate, err)
	}
	cm, err := c.AddComment(ctx, task.Key, "First **draft**.")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.UpdateComment(ctx, task.Key, cm.ID, "Edited **text**."); err != nil {
		t.Fatalf("update comment: %v", err)
	}
	if err := c.DeleteComment(ctx, task.Key, cm.ID); err != nil {
		t.Fatal(err)
	}
	if err := c.TransitionIssueWith(ctx, task.Key, "In Progress", TransitionOptions{CommentMarkdown: "Started by the live test."}); err != nil {
		t.Fatalf("transition: %v", err)
	}
}
