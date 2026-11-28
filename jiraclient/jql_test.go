package jiraclient

import "testing"

func TestFilterJQL(t *testing.T) {
	cases := []struct {
		name string
		f    IssueFilter
		want string
	}{
		{"empty", IssueFilter{}, "ORDER BY updated DESC"},
		{"me active sprint", IssueFilter{Project: "SCRUM", Assignee: "me", Sprint: "active"},
			`project = "SCRUM" AND assignee = currentUser() AND sprint in openSprints() ORDER BY updated DESC`},
		{"statuses and types", IssueFilter{Statuses: []string{"To Do", "In Review"}, Types: []string{"Story"}, OrderBy: "rank"},
			`status in ("To Do", "In Review") AND issuetype in ("Story") ORDER BY rank`},
		{"backlog unassigned", IssueFilter{Base: "statusCategory != Done", Assignee: "none", Sprint: "backlog"},
			`(statusCategory != Done) AND assignee is EMPTY AND sprint is EMPTY ORDER BY updated DESC`},
		{"sprint id epic text", IssueFilter{Sprint: "2", Epic: "SCRUM-7", Text: `say "hi"`},
			`sprint = 2 AND parent = "SCRUM-7" AND text ~ "say \"hi\"" ORDER BY updated DESC`},
		{"account id", IssueFilter{Assignee: "712020:abc"}, `assignee = "712020:abc" ORDER BY updated DESC`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.f.JQL(); got != tc.want {
				t.Fatalf("JQL()\n got %s\nwant %s", got, tc.want)
			}
		})
	}
	f := IssueFilter{Project: "P", Assignee: "me", Statuses: []string{"Done"}}
	if !f.Active() || len(f.Chips()) != 2 || (IssueFilter{Project: "P"}).Active() {
		t.Fatalf("Active/Chips = %v %v", f.Active(), f.Chips())
	}
	if Quote("a\\b") != `"a\\b"` {
		t.Fatalf("Quote = %s", Quote("a\\b"))
	}
}
