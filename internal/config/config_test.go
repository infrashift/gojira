package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type mapEnv map[string]string

func (m mapEnv) Lookup(key string) (string, bool) {
	v, ok := m[key]
	return v, ok
}

func TestLoadAbsentAndSaveThemeAtomic(t *testing.T) {
	dir := t.TempDir()
	paths := PathsIn(dir)
	f, err := Load(paths.File)
	if err != nil {
		t.Fatalf("Load absent failed: %v", err)
	}
	if f.Theme != "" {
		t.Fatalf("absent theme = %q, want empty", f.Theme)
	}

	initial := File{
		ActiveProfile: "work",
		ThemeDark:     "tokyonight",
		Profiles: map[string]Profile{
			"work": {
				BaseURL:        "https://acme.atlassian.net",
				Email:          "dev@acme.test",
				AuthMode:       AuthBasic,
				APIVersion:     APIVersion3,
				DefaultProject: "ENG",
				DefaultBoardID: 12,
			},
		},
	}
	if err := SaveFile(paths.File, initial); err != nil {
		t.Fatalf("SaveFile failed: %v", err)
	}
	if err := SaveTheme(paths.File, "catppuccin"); err != nil {
		t.Fatalf("SaveTheme failed: %v", err)
	}
	info, err := os.Stat(paths.File)
	if err != nil {
		t.Fatalf("Stat failed: %v", err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("mode = %o, want 0600", info.Mode().Perm())
	}
	loaded, err := Load(paths.File)
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	if loaded.Theme != "catppuccin" || loaded.ActiveProfile != "work" {
		t.Fatalf("loaded = %+v, want theme catppuccin and active_profile work", loaded)
	}
}

func TestResolveProfileAndEnvPrecedence(t *testing.T) {
	f := File{
		ActiveProfile: "cloud",
		Theme:         "kanagawa",
		Profiles: map[string]Profile{
			"cloud": {
				BaseURL:        "https://cloud.atlassian.net/",
				Email:          "user@cloud.test",
				APIVersion:     APIVersion3,
				DefaultProject: "CORE",
				DefaultBoardID: 5,
			},
		},
	}
	env := mapEnv{
		EnvAPIToken: "synthetic-token-for-unit-test",
		EnvProject:  "OPS",
		EnvBoardID:  "9",
		EnvNoColor:  "1",
	}
	got, err := Resolve(f, "", env)
	if err != nil {
		t.Fatalf("Resolve failed: %v", err)
	}
	if got.BaseURL != "https://cloud.atlassian.net" {
		t.Fatalf("BaseURL = %q, want trimmed URL", got.BaseURL)
	}
	if got.DefaultProject != "OPS" || got.DefaultBoardID != 9 || !got.NoColor {
		t.Fatalf("Resolve env overrides not applied: %+v", got)
	}
}

func TestLoadRejectsUnknownKey(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.toml")
	if err := os.WriteFile(path, []byte("typo_key = true\n"), 0o600); err != nil {
		t.Fatalf("write failed: %v", err)
	}
	if _, err := Load(path); err == nil {
		t.Fatal("Load accepted unknown key, want error")
	}
}

func TestResolveRejectsBadValues(t *testing.T) {
	_, err := Resolve(File{}, "missing", mapEnv{})
	if err == nil {
		t.Fatal("expected error for unknown profile")
	}
	_, err = Resolve(File{}, "", mapEnv{EnvAuthMode: "oauth-invalid"})
	if err == nil {
		t.Fatal("expected error for invalid auth mode")
	}
	_, err = Resolve(File{}, "", mapEnv{EnvAPIVersion: "99"})
	if err == nil {
		t.Fatal("expected error for invalid api version")
	}
	_, err = Resolve(File{}, "", mapEnv{EnvBoardID: "not-a-num"})
	if err == nil {
		t.Fatal("expected error for invalid board id")
	}
}

func TestTUIMouseOn(t *testing.T) {
	on, off := true, false
	cases := []struct {
		in   TUI
		want bool
	}{{TUI{}, true}, {TUI{Mouse: &on}, true}, {TUI{Mouse: &off}, false}}
	for _, c := range cases {
		if got := c.in.MouseOn(); got != c.want {
			t.Fatalf("MouseOn(%v) = %v, want %v", c.in.Mouse, got, c.want)
		}
	}
}

func TestLoadRejectsMovedCheckKey(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.toml")
	if err := os.WriteFile(path, []byte("[checks]\nwhac_bin = \"/opt/whac\"\n"), 0o600); err != nil {
		t.Fatalf("write failed: %v", err)
	}
	_, err := Load(path)
	if err == nil || !strings.Contains(err.Error(), `key "checks.whac_bin" moved to integrations.whac.bin`) {
		t.Fatalf("err = %v", err)
	}
}

func TestLoadIntegrations(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.toml")
	data := "[integrations.whac]\nenabled = true\nbin = \"/opt/whac\"\n\n" +
		"[integrations.lexiscope]\nenabled = false\nmode = \"block\"\nallow_terms = [\"Kubernetes\"]\n"
	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		t.Fatalf("write failed: %v", err)
	}
	f, err := Load(path)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	r, err := Resolve(f, "", mapEnv{})
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}
	w, l := r.Integrations.Whac, r.Integrations.Lexiscope
	if !w.On() || w.Bin != "/opt/whac" || l.On() || l.Mode != "block" || len(l.AllowTerms) != 1 {
		t.Fatalf("integrations = %+v", r.Integrations)
	}
	if (Integrations{}).Whac.On() || (Integrations{}).Lexiscope.On() {
		t.Fatal("an absent integration must be off")
	}
}

func TestResolveIntegrationErrors(t *testing.T) {
	on := true
	cases := map[string]File{
		"settings without enabled": {Integrations: Integrations{Whac: WhacIntegration{Bin: "/opt/whac"}}},
		"bad mode":                 {Integrations: Integrations{Lexiscope: LexiscopeIntegration{Enabled: &on, Mode: "off"}}},
		"terms without enabled":    {Integrations: Integrations{Lexiscope: LexiscopeIntegration{AllowTerms: []string{"x"}}}},
	}
	for name, f := range cases {
		if _, err := Resolve(f, "", mapEnv{}); err == nil {
			t.Fatalf("%s: Resolve accepted the config", name)
		}
	}
	if _, err := Resolve(File{}, "", mapEnv{EnvCheckWhac: "loud"}); err == nil {
		t.Fatal("bad GOJIRA_CHECK_WHAC must fail")
	}
}

func TestResolveCheckEnv(t *testing.T) {
	on := true
	f := File{Integrations: Integrations{Whac: WhacIntegration{Enabled: &on, Bin: "/opt/whac"}}}
	r, err := Resolve(f, "", mapEnv{EnvCheckWhac: "off", EnvCheckLexis: "Block"})
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}
	if r.Integrations.Whac.On() || !r.Integrations.Lexiscope.On() || r.Integrations.Lexiscope.Mode != CheckBlock {
		t.Fatalf("integrations = %+v", r.Integrations)
	}
	if !f.Integrations.Whac.On() {
		t.Fatal("Resolve must not change the File")
	}
}
