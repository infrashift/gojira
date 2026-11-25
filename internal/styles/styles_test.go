package styles

import (
	"testing"

	"github.com/infrashift/mcp-jira/internal/theme"
)

func TestNewAllBuiltinsAndSemantics(t *testing.T) {
	for _, th := range theme.Builtins() {
		st := New(th)
		if !st.Selected.GetBold() || !st.Danger.GetBold() {
			t.Fatalf("theme %s lost bold accessibility invariant", th.Name)
		}
		_ = st.StatusStyle("done", "Done").Render("Done")
		_ = st.StatusStyle("indeterminate", "In Progress").Render("In Progress")
		_ = st.StatusStyle("new", "Blocked").Render("Blocked")
		_ = st.PriorityStyle("High").Render("High")
	}
}
