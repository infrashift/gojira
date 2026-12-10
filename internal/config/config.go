// Package config loads and saves gojira XDG TOML settings and resolves
// Jira profiles with environment variable overrides.
package config

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/BurntSushi/toml"

	"github.com/infrashift/gojira/internal/assert"
	"github.com/infrashift/gojira/jiraclient"
)

// Application directory and file limits.
const (
	AppDir       = "gojira"
	FileName     = "config.toml"
	ThemeDir     = "themes"
	TemplateDir  = "templates"
	AuthBasic    = jiraclient.AuthBasic
	AuthPAT      = jiraclient.AuthPAT
	APIVersion3  = jiraclient.APIVersion3
	APIVersion2  = jiraclient.APIVersion2
	maxFileBytes = 64 << 10
)

// Environment variable names.
const (
	EnvBaseURL    = "JIRA_BASE_URL"
	EnvEmail      = "JIRA_EMAIL"
	EnvAPIToken   = "JIRA_API_TOKEN" //nolint:gosec // environment variable name, not a secret
	EnvPAT        = "JIRA_PAT"
	EnvAuthMode   = "JIRA_AUTH_MODE"
	EnvAPIVersion = "JIRA_API_VERSION"
	EnvProject    = "JIRA_PROJECT"
	EnvBoardID    = "JIRA_BOARD_ID"
	EnvProfile    = "JIRA_PROFILE"
	EnvDeployment = "JIRA_DEPLOYMENT"
	EnvTheme      = "GOJIRA_THEME"
	EnvNoColor    = "NO_COLOR"
	EnvCheckWhac  = "GOJIRA_CHECK_WHAC"
	EnvCheckLexis = "GOJIRA_CHECK_LEXISCOPE"
)

// Content check modes for whac and lexiscope. An integration accepts block
// or warn. The GOJIRA_CHECK_* variables also accept off.
const (
	CheckBlock = "block"
	CheckWarn  = "warn"
	CheckOff   = "off"
)

// movedKey returns the new place of an old [checks] key.
func movedKey(key string) (string, bool) {
	assert.That(len(key) < 1<<10, "key must stay short")
	to := ""
	switch key {
	case "checks.whac":
		to = "integrations.whac.enabled and integrations.whac.mode"
	case "checks.lexiscope":
		to = "integrations.lexiscope.enabled and integrations.lexiscope.mode"
	case "checks.whac_bin":
		to = "integrations.whac.bin"
	case "checks.lexiscope_bin":
		to = "integrations.lexiscope.bin"
	case "checks.whac_threshold":
		to = "integrations.whac.threshold"
	case "checks.whac_config_dir":
		to = "integrations.whac.config_dir"
	case "checks.lexiscope_fail_on":
		to = "integrations.lexiscope.fail_on"
	case "checks.lexiscope_ruleset":
		to = "integrations.lexiscope.ruleset"
	case "checks.allow_terms":
		to = "integrations.lexiscope.allow_terms"
	}
	assert.That(to == "" || strings.HasPrefix(to, "integrations."), "a new key must be an integration key")
	return to, to != ""
}

// Error is an immutable sentinel error for config failures.
type Error string

// Error returns the config error text.
func (e Error) Error() string {
	assert.That(len(e) > 0, "config error text must not be empty")
	assert.That(string(e) != "", "config error string must stay set")
	return string(e)
}

const errBadConfig Error = "config: bad config file"

// File stores persistent user settings in config.toml.
type File struct {
	ActiveProfile string             `toml:"active_profile,omitempty"`
	Theme         string             `toml:"theme,omitempty"`
	ThemeDark     string             `toml:"theme_dark,omitempty"`
	ThemeLight    string             `toml:"theme_light,omitempty"`
	Profiles      map[string]Profile `toml:"profiles,omitempty"`
	Checks        Checks             `toml:"checks,omitempty"`
	Integrations  Integrations       `toml:"integrations,omitempty"`
	TUI           TUI                `toml:"tui,omitempty"`
	Templates     Templates          `toml:"templates,omitempty"`
}

// Checks configures the content checks that apply to all integrations.
type Checks struct {
	SARIFDir      string `toml:"sarif_dir,omitempty"`
	AllowOverride bool   `toml:"allow_override,omitempty"`
}

// Integrations configures the optional content check tools. A tool runs
// only when its table sets enabled = true.
type Integrations struct {
	Whac      WhacIntegration      `toml:"whac,omitempty"`
	Lexiscope LexiscopeIntegration `toml:"lexiscope,omitempty"`
}

// WhacIntegration configures the whac secret scan. Mode is block (the default) or warn.
type WhacIntegration struct {
	Enabled   *bool  `toml:"enabled,omitempty"`
	Mode      string `toml:"mode,omitempty"`
	Bin       string `toml:"bin,omitempty"`
	Threshold string `toml:"threshold,omitempty"`
	ConfigDir string `toml:"config_dir,omitempty"`
}

// On reports whether the config enables the whac integration.
func (w WhacIntegration) On() bool {
	on := w.Enabled != nil && *w.Enabled
	assert.That(!on || w.Enabled != nil, "an enabled integration must say so")
	assert.That(on || w.Enabled == nil || !*w.Enabled, "a disabled integration must not be on")
	return on
}

// LexiscopeIntegration configures the lexiscope ASD-STE100 check. Mode is warn (the default) or block.
type LexiscopeIntegration struct {
	Enabled    *bool    `toml:"enabled,omitempty"`
	Mode       string   `toml:"mode,omitempty"`
	Bin        string   `toml:"bin,omitempty"`
	FailOn     string   `toml:"fail_on,omitempty"`
	Ruleset    string   `toml:"ruleset,omitempty"`
	AllowTerms []string `toml:"allow_terms,omitempty"`
}

// On reports whether the config enables the lexiscope integration.
func (l LexiscopeIntegration) On() bool {
	on := l.Enabled != nil && *l.Enabled
	assert.That(!on || l.Enabled != nil, "an enabled integration must say so")
	assert.That(on || l.Enabled == nil || !*l.Enabled, "a disabled integration must not be on")
	return on
}

// TUI configures the terminal interface.
type TUI struct {
	RefreshSeconds int `toml:"refresh_seconds,omitempty"`
	// Mouse turns mouse clicks and the wheel on or off. With no value, the mouse is on.
	Mouse *bool `toml:"mouse,omitempty"`
}

// MouseOn reports whether the TUI reads the mouse. The default is on.
func (t TUI) MouseOn() bool {
	on := t.Mouse == nil || *t.Mouse
	assert.That(on != (t.Mouse != nil && !*t.Mouse), "on must be the inverse of an explicit off")
	assert.That(on || t.Mouse != nil, "the mouse is off only when the config says so")
	return on
}

// Templates configures template policy for writes.
type Templates struct {
	// Require lists issue types (such as "Story") and "comment" that writes
	// must create from a CUE template.
	Require []string `toml:"require,omitempty"`
}

// Profile holds non-secret connection settings for one Jira tenant.
type Profile struct {
	BaseURL        string `toml:"base_url,omitempty"`
	Email          string `toml:"email,omitempty"`
	AuthMode       string `toml:"auth_mode,omitempty"`
	APIVersion     string `toml:"api_version,omitempty"`
	DefaultProject string `toml:"default_project,omitempty"`
	DefaultBoardID int    `toml:"default_board_id,omitempty"`
	// Set "cloud" or "server". Nothing selects the site type from the URL and API version.
	Deployment string `toml:"deployment,omitempty"`
	// StoryPointsField and SprintField override the discovered custom field IDs.
	StoryPointsField string `toml:"story_points_field,omitempty"`
	SprintField      string `toml:"sprint_field,omitempty"`
}

// Resolved holds effective runtime settings after profile and environment merge.
type Resolved struct {
	ProfileName      string
	BaseURL          string
	Email            string
	APIToken         string
	PAT              string
	AuthMode         string
	APIVersion       string
	DefaultProject   string
	DefaultBoardID   int
	Deployment       string
	StoryPointsField string
	SprintField      string
	Theme            string
	ThemeEnv         string
	ThemeDark        string
	ThemeLight       string
	NoColor          bool
	Checks           Checks
	Integrations     Integrations
	TUI              TUI
	Templates        Templates
}

// Paths holds the XDG config paths for gojira.
type Paths struct {
	Dir       string
	File      string
	Themes    string
	Templates string
}

// EnvReader reads environment variables for deterministic unit tests.
type EnvReader interface {
	Lookup(key string) (string, bool)
}

// OSEnv reads variables from the process environment.
type OSEnv struct{}

// Lookup returns the process environment value for key.
func (OSEnv) Lookup(key string) (string, bool) {
	assert.That(key != "", "env key must not be empty")
	val, ok := os.LookupEnv(key)
	assert.That(ok || val == "", "absent env key must have empty value")
	return val, ok
}

// PathsIn builds Paths under base.
func PathsIn(base string) Paths {
	assert.That(base != "", "base config path must not be empty")
	dir := filepath.Join(base, AppDir)
	p := Paths{
		Dir:       dir,
		File:      filepath.Join(dir, FileName),
		Themes:    filepath.Join(dir, ThemeDir),
		Templates: filepath.Join(dir, TemplateDir),
	}
	assert.That(p.File != "" && p.Themes != "", "derived paths must not be empty")
	return p
}

// DefaultPaths returns Paths under os.UserConfigDir.
func DefaultPaths() (Paths, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return Paths{}, err
	}
	assert.That(base != "", "user config dir must not be empty")
	paths := PathsIn(base)
	assert.That(paths.Dir != "", "app config dir must not be empty")
	return paths, nil
}

// Load reads and decodes config.toml at path. An absent file returns an empty File.
func Load(path string) (File, error) {
	assert.That(path != "", "config path must not be empty")
	assert.That(maxFileBytes > 0, "maxFileBytes must stay positive")
	var f File
	info, err := os.Stat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return f, nil
	}
	if err != nil {
		return f, err
	}
	if !info.Mode().IsRegular() || info.Size() > maxFileBytes {
		return f, fmt.Errorf("%w: %s exceeds %d bytes or is not a regular file", errBadConfig, path, maxFileBytes)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return f, err
	}
	return decodeFile(path, data)
}

func decodeFile(path string, data []byte) (File, error) {
	assert.That(path != "", "path must not be empty")
	assert.That(maxFileBytes > 0, "config size cap must stay positive")
	if len(data) > maxFileBytes {
		return File{}, fmt.Errorf("%w: %s exceeds %d bytes", errBadConfig, path, maxFileBytes)
	}
	var f File
	md, err := toml.Decode(string(data), &f)
	if err != nil {
		return File{}, fmt.Errorf("%w: %s: %w", errBadConfig, path, err)
	}
	if extra := md.Undecoded(); len(extra) > 0 {
		key := extra[0].String()
		if to, ok := movedKey(key); ok {
			return File{}, fmt.Errorf("%w: %s: key %q moved to %s", errBadConfig, path, key, to)
		}
		return File{}, fmt.Errorf("%w: %s: unknown key %q", errBadConfig, path, key)
	}
	return f, nil
}

// SaveFile writes f atomically to path with mode 0600.
func SaveFile(path string, f File) error {
	assert.That(path != "", "save path must not be empty")
	var buf bytes.Buffer
	buf.WriteString("# gojira settings. Keep secrets in environment variables.\n")
	if err := toml.NewEncoder(&buf).Encode(f); err != nil {
		return err
	}
	assert.That(buf.Len() > 0, "encoded config buffer must not be empty")
	return writeAtomic(path, buf.Bytes())
}

// SaveTheme updates the theme field in path and keeps all other fields.
func SaveTheme(path, name string) error {
	assert.That(path != "", "theme save path must not be empty")
	assert.That(name != "", "theme name must not be empty")
	f, err := Load(path)
	if err != nil {
		return err
	}
	f.Theme = name
	return SaveFile(path, f)
}

func writeAtomic(path string, data []byte) error {
	assert.That(path != "", "atomic write path must not be empty")
	assert.That(len(data) <= maxFileBytes, "atomic write data must stay within limit")
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".config-*.toml")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	_, werr := tmp.Write(data)
	cerr := tmp.Close()
	if err := errors.Join(werr, cerr, os.Chmod(tmpName, 0o600)); err != nil {
		return errors.Join(err, os.Remove(tmpName))
	}
	if err := os.Rename(tmpName, path); err != nil {
		return errors.Join(err, os.Remove(tmpName))
	}
	return nil
}

// Resolve merges a File, a selected profile name, and environment overrides.
func Resolve(f File, profileOverride string, env EnvReader) (Resolved, error) {
	assert.That(env != nil, "env reader must not be nil")
	assert.That(APIVersion3 == "3", "default API version constant must stay 3")
	r := Resolved{
		AuthMode:     AuthBasic,
		APIVersion:   APIVersion3,
		Theme:        f.Theme,
		ThemeDark:    f.ThemeDark,
		ThemeLight:   f.ThemeLight,
		Checks:       f.Checks,
		Integrations: f.Integrations,
		TUI:          f.TUI,
		Templates:    f.Templates,
	}
	name := pickProfileName(f.ActiveProfile, profileOverride, env)
	r.ProfileName = name
	if name != "" {
		if err := applyProfile(&r, f.Profiles, name); err != nil {
			return Resolved{}, err
		}
	}
	if err := applyEnv(&r, env); err != nil {
		return Resolved{}, err
	}
	return finalizeResolved(r)
}

func pickProfileName(fileActive, override string, env EnvReader) string {
	assert.That(env != nil, "env reader must not be nil")
	if override != "" {
		return override
	}
	if v, ok := env.Lookup(EnvProfile); ok && strings.TrimSpace(v) != "" {
		return strings.TrimSpace(v)
	}
	assert.That(override == "", "override was empty when checking file active profile")
	return strings.TrimSpace(fileActive)
}

func applyProfile(r *Resolved, profiles map[string]Profile, name string) error {
	assert.That(r != nil, "resolved config pointer must not be nil")
	assert.That(name != "", "profile name must not be empty")
	p, ok := profiles[name]
	if !ok {
		return fmt.Errorf("%w: unknown profile %q", errBadConfig, name)
	}
	r.BaseURL = strings.TrimSpace(p.BaseURL)
	r.Email = strings.TrimSpace(p.Email)
	if p.AuthMode != "" {
		r.AuthMode = strings.ToLower(strings.TrimSpace(p.AuthMode))
	}
	if p.APIVersion != "" {
		r.APIVersion = strings.TrimSpace(p.APIVersion)
	}
	r.DefaultProject = strings.TrimSpace(p.DefaultProject)
	r.DefaultBoardID = p.DefaultBoardID
	r.Deployment = strings.ToLower(strings.TrimSpace(p.Deployment))
	r.StoryPointsField = strings.TrimSpace(p.StoryPointsField)
	r.SprintField = strings.TrimSpace(p.SprintField)
	return nil
}

func applyEnv(r *Resolved, env EnvReader) error {
	assert.That(r != nil, "resolved pointer must not be nil")
	assert.That(env != nil, "env reader must not be nil")
	applyStringEnv(&r.BaseURL, env, EnvBaseURL)
	applyStringEnv(&r.Email, env, EnvEmail)
	applyStringEnv(&r.APIToken, env, EnvAPIToken)
	applyStringEnv(&r.PAT, env, EnvPAT)
	applyStringEnv(&r.AuthMode, env, EnvAuthMode)
	applyStringEnv(&r.APIVersion, env, EnvAPIVersion)
	applyStringEnv(&r.DefaultProject, env, EnvProject)
	applyStringEnv(&r.Deployment, env, EnvDeployment)
	applyStringEnv(&r.ThemeEnv, env, EnvTheme)
	if err := applyIntegrationEnv(r, env); err != nil {
		return err
	}
	if v, ok := env.Lookup(EnvNoColor); ok && v != "" {
		r.NoColor = true
	}
	if v, ok := env.Lookup(EnvBoardID); ok && strings.TrimSpace(v) != "" {
		id, err := strconv.Atoi(strings.TrimSpace(v))
		if err != nil || id < 0 {
			return fmt.Errorf("%w: %s must be a non-negative integer", errBadConfig, EnvBoardID)
		}
		r.DefaultBoardID = id
	}
	return nil
}

func applyStringEnv(dst *string, env EnvReader, key string) {
	assert.That(dst != nil, "destination string pointer must not be nil")
	assert.That(env != nil && key != "", "env and key must be valid")
	if v, ok := env.Lookup(key); ok && strings.TrimSpace(v) != "" {
		*dst = strings.TrimSpace(v)
	}
}

// applyIntegrationEnv applies GOJIRA_CHECK_WHAC and GOJIRA_CHECK_LEXISCOPE.
func applyIntegrationEnv(r *Resolved, env EnvReader) error {
	assert.That(r != nil, "resolved pointer must not be nil")
	assert.That(env != nil, "env reader must not be nil")
	on, mode, err := checkEnv(env, EnvCheckWhac)
	if err != nil {
		return err
	}
	if on != nil {
		r.Integrations.Whac.Enabled = on
		r.Integrations.Whac.Mode = cmpOr(mode, r.Integrations.Whac.Mode)
	}
	on, mode, err = checkEnv(env, EnvCheckLexis)
	if err != nil {
		return err
	}
	if on != nil {
		r.Integrations.Lexiscope.Enabled = on
		r.Integrations.Lexiscope.Mode = cmpOr(mode, r.Integrations.Lexiscope.Mode)
	}
	return nil
}

// cmpOr returns a when it is not empty, and b otherwise.
func cmpOr(a, b string) string {
	assert.That(len(a) < 1<<10 && len(b) < 1<<10, "values must stay short")
	if a != "" {
		return a
	}
	assert.That(a == "", "a must be empty here")
	return b
}

// checkEnv reads a GOJIRA_CHECK_* variable. The value block or warn enables
// the integration with that mode. The value off disables it. A nil result
// means that the variable is not set.
func checkEnv(env EnvReader, key string) (*bool, string, error) {
	assert.That(env != nil && key != "", "env and key must be valid")
	v, ok := env.Lookup(key)
	v = strings.ToLower(strings.TrimSpace(v))
	if !ok || v == "" {
		return nil, "", nil
	}
	on := true
	switch v {
	case CheckBlock, CheckWarn:
		return &on, v, nil
	case CheckOff:
		on = false
		return &on, "", nil
	}
	assert.That(v != CheckOff, "off must return above")
	return nil, "", fmt.Errorf("%w: %s %q must be block, warn, or off", errBadConfig, key, v)
}

func finalizeResolved(r Resolved) (Resolved, error) {
	r.BaseURL = strings.TrimRight(r.BaseURL, "/")
	r.AuthMode = strings.ToLower(r.AuthMode)
	if r.AuthMode == "" {
		r.AuthMode = AuthBasic
	}
	if r.AuthMode != AuthBasic && r.AuthMode != AuthPAT {
		return Resolved{}, fmt.Errorf("%w: auth_mode %q must be basic or pat", errBadConfig, r.AuthMode)
	}
	if r.APIVersion == "" {
		r.APIVersion = APIVersion3
	}
	if r.APIVersion != APIVersion3 && r.APIVersion != APIVersion2 {
		return Resolved{}, fmt.Errorf("%w: api_version %q must be 2 or 3", errBadConfig, r.APIVersion)
	}
	r.Deployment = strings.ToLower(r.Deployment)
	if r.Deployment != "" && r.Deployment != "cloud" && r.Deployment != "server" {
		return Resolved{}, fmt.Errorf("%w: deployment %q must be cloud or server", errBadConfig, r.Deployment)
	}
	if err := checkIntegrations(r.Integrations); err != nil {
		return Resolved{}, err
	}
	assert.That(r.AuthMode == AuthBasic || r.AuthMode == AuthPAT, "auth mode must be valid")
	assert.That(r.APIVersion == APIVersion3 || r.APIVersion == APIVersion2, "api version must be valid")
	return r, nil
}

// checkIntegrations checks the mode of each integration. A table with
// settings must also set enabled, so that no integration is on or off by accident.
func checkIntegrations(in Integrations) error {
	assert.That(CheckBlock != CheckWarn, "check modes must differ")
	w, l := in.Whac, in.Lexiscope
	items := [2]struct {
		name, mode string
		enabled    *bool
		settings   bool
	}{
		{"whac", w.Mode, w.Enabled, w.Mode+w.Bin+w.Threshold+w.ConfigDir != ""},
		{"lexiscope", l.Mode, l.Enabled, l.Mode+l.Bin+l.FailOn+l.Ruleset != "" || len(l.AllowTerms) > 0},
	}
	for _, it := range items {
		v := strings.ToLower(strings.TrimSpace(it.mode))
		if v != "" && v != CheckBlock && v != CheckWarn {
			return fmt.Errorf("%w: integrations.%s.mode %q must be block or warn", errBadConfig, it.name, it.mode)
		}
		if it.enabled == nil && it.settings {
			return fmt.Errorf("%w: [integrations.%s] in config.toml has settings but no enabled key; set enabled = true or enabled = false",
				errBadConfig, it.name)
		}
	}
	assert.That(len(items) == 2, "both integrations must be checked")
	return nil
}
