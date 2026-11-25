// Package assert checks runtime invariants for NASA Power of 10 rule 5.
package assert

// That panics with msg when cond is false.
func That(cond bool, msg string) {
	if !cond {
		panic("mcp-jira: assertion failed: " + msg)
	}
}
