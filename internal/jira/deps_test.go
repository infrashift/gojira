package jira

import (
	"os/exec"
	"slices"
	"strings"
	"testing"
)

// allowedDeps are the packages outside the standard library that the client
// can import. ADR-0015 moves the client to a module that imports only the
// standard library and its own packages.
var allowedDeps = []string{
	"github.com/infrashift/gojira/internal/assert",
	"github.com/infrashift/gojira/internal/jira",
	"github.com/infrashift/gojira/internal/markup",
}

// TestOnlyStandardLibraryDeps fails when the client imports a package that
// is not in the standard library or in allowedDeps.
func TestOnlyStandardLibraryDeps(t *testing.T) {
	goTool, err := exec.LookPath("go")
	if err != nil {
		t.Fatalf("the go tool is not on PATH: %v", err)
	}
	out, err := exec.CommandContext(t.Context(), goTool, "list", "-deps",
		"-f", "{{if not .Standard}}{{.ImportPath}}{{end}}", ".").Output()
	if err != nil {
		t.Fatalf("go list: %v", err)
	}
	deps := strings.Fields(string(out))
	if len(deps) == 0 {
		t.Fatal("go list returned no packages")
	}
	for _, dep := range deps {
		if !slices.Contains(allowedDeps, dep) {
			t.Errorf("the Jira client imports %s; ADR-0015 allows only the standard library and %v", dep, allowedDeps)
		}
	}
}
