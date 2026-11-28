package jiraclient

import (
	"os/exec"
	"strings"
	"testing"
)

// modulePath is the path of this module. ADR-0015 lets the client import
// only the standard library and the packages of this module.
const modulePath = "github.com/infrashift/gojira/jiraclient"

// TestOnlyStandardLibraryDeps fails when the client imports a package that
// is not in the standard library or in this module.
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
		if dep != modulePath && !strings.HasPrefix(dep, modulePath+"/") {
			t.Errorf("the Jira client imports %s; ADR-0015 allows only the standard library and %s", dep, modulePath)
		}
	}
}
