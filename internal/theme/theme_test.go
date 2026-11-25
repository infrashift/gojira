package theme

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadDirAndResolvePrecedence(t *testing.T) {
	dir := t.TempDir()
	good := "name = \"solar-jira\"\ndark = true\naccent = \"#268bd2\"\nok = \"green\"\n"
	if err := os.WriteFile(filepath.Join(dir, "solar-jira.toml"), []byte(good), 0o600); err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "bad.toml"), []byte("name = \"wrong\"\n"), 0o600); err != nil {
		t.Fatalf("WriteFile bad failed: %v", err)
	}
	files, errs := LoadDir(dir)
	if len(files) != 1 || len(errs) != 1 {
		t.Fatalf("LoadDir = (%d files, %d errs), want (1, 1)", len(files), len(errs))
	}
	set := NewSet(files)

	got, _, err := set.Resolve(Choice{Flag: "solar-jira", Dark: true})
	if err != nil || got.Name != "solar-jira" {
		t.Fatalf("Resolve flag = (%+v, %v)", got, err)
	}
	got, _, err = set.Resolve(Choice{NoColor: true, Flag: "solar-jira"})
	if err != nil || !got.Mono() {
		t.Fatalf("Resolve NO_COLOR = (%+v, %v)", got, err)
	}
	got, warn, err := set.Resolve(Choice{Config: "missing-theme", Dark: false})
	if err != nil || warn == "" || got.Name != DefaultLight {
		t.Fatalf("Resolve fallback = (%+v, warn=%q, err=%v)", got, warn, err)
	}
	if _, _, err := set.Resolve(Choice{Flag: "missing-theme"}); err == nil {
		t.Fatal("expected error for unknown --theme flag")
	}
}
