package contentcheck

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// execConfig points the checker at the fake scripts in testdata.
func execConfig(t *testing.T) Config {
	t.Helper()
	dir, err := filepath.Abs("testdata")
	if err != nil {
		t.Fatalf("abs: %v", err)
	}
	cfg := DefaultConfig()
	cfg.WhacBin = filepath.Join(dir, "fake-whac")
	cfg.LexiscopeBin = filepath.Join(dir, "fake-lexiscope")
	cfg.Timeout = 5 * time.Second
	return cfg
}

func setFake(t *testing.T, prefix string, vars map[string]string) {
	t.Helper()
	for key, v := range vars {
		if key == "SARIF" {
			abs, err := filepath.Abs(filepath.Join("testdata", v))
			if err != nil {
				t.Fatalf("abs: %v", err)
			}
			v = abs
		}
		t.Setenv("FAKE_"+prefix+"_"+key, v)
	}
}

func execCheck(t *testing.T, cfg Config, c Content) (Report, error) {
	t.Helper()
	k, err := New(cfg)
	if err != nil {
		t.Fatalf("new: %v", err)
	}
	return k.Check(context.Background(), c)
}

func TestExecClean(t *testing.T) {
	setFake(t, "WHAC", map[string]string{"SARIF": "whac-clean.sarif"})
	setFake(t, "LEX", map[string]string{"SARIF": "lexiscope-clean.sarif"})
	rep, err := execCheck(t, execConfig(t), sample())
	if err != nil || rep.Decision != DecisionClean || len(rep.SARIF.Runs) != 2 {
		t.Fatalf("rep=%+v err=%v", rep.Decision, err)
	}
}

func TestExecSecretBlockAndRewrite(t *testing.T) {
	copyPath := filepath.Join(t.TempDir(), "copy.md")
	setFake(t, "WHAC", map[string]string{"SARIF": "whac-secret.sarif", "EXIT": "1", "ABS": "1", "COPY": copyPath})
	setFake(t, "LEX", map[string]string{"SARIF": "lexiscope-style.sarif", "EXIT": "1"})
	rep, err := execCheck(t, execConfig(t), sample())
	if err != nil {
		t.Fatalf("check: %v", err)
	}
	if !rep.Blocked || len(rep.Secrets) != 1 || len(rep.Style) != 3 {
		t.Fatalf("blocked=%v secrets=%d style=%d", rep.Blocked, len(rep.Secrets), len(rep.Style))
	}
	data, err := json.Marshal(rep.SARIF)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	tmpDir := strings.TrimSpace(readFile(t, copyPath+".dir"))
	if strings.Contains(string(data), tmpDir) || strings.Contains(string(data), contentFile) {
		t.Fatalf("SARIF keeps the temp path %s", tmpDir)
	}
	if strings.Count(string(data), sample().Target) != 4 {
		t.Fatalf("SARIF = %s", data)
	}
	verifyInputFile(t, copyPath, tmpDir)
}

func verifyInputFile(t *testing.T, copyPath, tmpDir string) {
	t.Helper()
	if got := readFile(t, copyPath); got != "# Fix the login page\n\nDo the test.\n" {
		t.Fatalf("input file = %q", got)
	}
	if got := strings.TrimSpace(readFile(t, copyPath+".mode")); got != "600" {
		t.Fatalf("input file mode = %s", got)
	}
	if got := strings.TrimSpace(readFile(t, copyPath+".dirmode")); got != "700" {
		t.Fatalf("temp dir mode = %s", got)
	}
	if _, err := os.Stat(tmpDir); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("temp dir must be gone: %v", err)
	}
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return string(data)
}

func TestExecFailures(t *testing.T) {
	cases := []struct {
		name     string
		whac     map[string]string
		mutate   func(*Config)
		blockErr bool
		warning  string
	}{
		{"exit 2 block", map[string]string{"EXIT": "2", "STDERR": "whac: bad AKIA" + "IOSFODNN7EXAMPLE"}, nil, true,
			"whac failed with exit status 2"},
		{"exit 2 warn", map[string]string{"EXIT": "2"}, func(c *Config) { c.WhacMode = ModeWarn }, false,
			"whac failed with exit status 2"},
		{"timeout", map[string]string{"SLEEP": "30"}, func(c *Config) { c.Timeout = 200 * time.Millisecond }, true,
			"whac timed out after 200ms"},
		{"output limit", map[string]string{"FLOOD": "1"}, func(c *Config) { c.MaxOutputBytes = 10000 }, true,
			"whac output exceeds 10000 bytes"},
		{"missing path", nil, func(c *Config) { c.WhacBin = "/nonexistent/whac" }, true,
			"whac (whac-a-leak secret scanner) not found: /nonexistent/whac does not exist. Install it from"},
		{"missing path warn", nil, func(c *Config) { c.WhacBin = "/nonexistent/whac"; c.WhacMode = ModeWarn },
			false, "whac (whac-a-leak secret scanner) not found: /nonexistent/whac does not exist. Install it from"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			setFake(t, "WHAC", tc.whac)
			setFake(t, "LEX", map[string]string{"SARIF": "lexiscope-clean.sarif"})
			cfg := execConfig(t)
			if tc.mutate != nil {
				tc.mutate(&cfg)
			}
			start := time.Now()
			rep, err := execCheck(t, cfg, sample())
			if IsBlocked(err) != tc.blockErr {
				t.Fatalf("err = %v, want blocked=%v", err, tc.blockErr)
			}
			msgs := rep.Warnings
			if tc.blockErr {
				msgs = rep.Errors
			}
			if len(msgs) != 1 || !strings.HasPrefix(msgs[0], tc.warning) {
				t.Fatalf("errors = %q, warnings = %q, want %q", rep.Errors, rep.Warnings, tc.warning)
			}
			if err != nil && strings.Contains(err.Error(), "AKIA") {
				t.Fatal("error must not hold whac stderr")
			}
			if time.Since(start) > 4*time.Second {
				t.Fatalf("check took %s", time.Since(start))
			}
		})
	}
}

func TestExecLexiscopeStderr(t *testing.T) {
	setFake(t, "WHAC", map[string]string{"SARIF": "whac-clean.sarif"})
	setFake(t, "LEX", map[string]string{"EXIT": "2", "STDERR": "lexiscope: bad\x1b[31m ruleset"})
	rep, err := execCheck(t, execConfig(t), sample())
	if err != nil {
		t.Fatalf("lexiscope failure must not fail the check: %v", err)
	}
	want := "lexiscope failed with exit status 2: lexiscope: bad[31m ruleset"
	if len(rep.Warnings) != 1 || rep.Warnings[0] != want || rep.Decision != DecisionWarned {
		t.Fatalf("warnings = %q", rep.Warnings)
	}
}

func TestExecLookup(t *testing.T) {
	home := t.TempDir()
	t.Setenv("PATH", t.TempDir()+":/usr/bin:/bin")
	t.Setenv("HOME", home)
	setFake(t, "WHAC", map[string]string{"SARIF": "whac-clean.sarif"})
	cfg := DefaultConfig()
	cfg.LexiscopeMode = ModeOff
	_, err := execCheck(t, cfg, sample())
	if !IsBlocked(err) || !strings.Contains(err.Error(), "no whac in PATH or in "+filepath.Join(home, ".local", "bin")) {
		t.Fatalf("err = %v", err)
	}
	bin := filepath.Join(home, ".local", "bin")
	if err := os.MkdirAll(bin, 0o700); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	src, err := filepath.Abs("testdata")
	if err != nil {
		t.Fatalf("abs: %v", err)
	}
	if err := os.Symlink(filepath.Join(src, "fake-whac"), filepath.Join(bin, "whac")); err != nil {
		t.Fatalf("symlink: %v", err)
	}
	if err := os.Symlink(filepath.Join(src, "fake-tool.sh"), filepath.Join(bin, "fake-tool.sh")); err != nil {
		t.Fatalf("symlink: %v", err)
	}
	rep, err := execCheck(t, cfg, sample())
	if err != nil || rep.Decision != DecisionClean {
		t.Fatalf("home lookup: decision=%q err=%v", rep.Decision, err)
	}
}

func TestExecRunnerNotExecutable(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tool")
	if err := os.WriteFile(path, []byte("x"), 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}
	_, err := ExecRunner{}.Run(context.Background(), Command{Bin: path, MaxOutput: 1})
	if !errors.Is(err, ErrToolNotFound) {
		t.Fatalf("err = %v", err)
	}
}

// TestRealTools runs the installed whac and lexiscope when both exist.
func TestRealTools(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Skip("no home directory")
	}
	cfg := DefaultConfig()
	cfg.WhacBin = filepath.Join(home, ".local", "bin", "whac")
	cfg.LexiscopeBin = filepath.Join(home, ".local", "bin", "lexiscope")
	for _, b := range []string{cfg.WhacBin, cfg.LexiscopeBin} {
		if _, err := exec.LookPath(b); err != nil {
			t.Skipf("%s not installed", b)
		}
	}
	// Build the AWS documentation example key at run time, so that the
	// secrets gate does not flag this file.
	key := "AKIA" + "IOSFODNN7" + "EXAMPLE"
	c := Content{Kind: KindComment, Target: "jira:draft/comment",
		Markdown: "Use key " + key + " now.\n\nThe file should be opened by the user.\n"}
	rep, err := execCheck(t, cfg, c)
	if err != nil {
		t.Fatalf("check: %v", err)
	}
	if !rep.Blocked || len(rep.Secrets) == 0 || len(rep.Style) == 0 {
		t.Fatalf("decision=%q secrets=%d style=%d warnings=%q", rep.Decision, len(rep.Secrets), len(rep.Style), rep.Warnings)
	}
	data, err := json.Marshal(rep)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if strings.Contains(string(data), key) || strings.Contains(string(data), contentFile) {
		t.Fatalf("report leaks the key or the temp path: %s", data)
	}
}
