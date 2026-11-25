// Package contentcheck scans ticket and comment Markdown for secrets with whac
// and for ASD-STE100 style with lexiscope before mcp-jira writes to Jira.
// It merges the SARIF 2.1.0 reports of the two tools into one log.
package contentcheck

import (
	"fmt"
	"strings"
	"time"

	"github.com/infrashift/mcp-jira/internal/assert"
)

// Error is an immutable sentinel error for content check operations.
type Error string

// Error returns the content check error text.
func (e Error) Error() string {
	assert.That(len(e) > 0, "contentcheck error must not be empty")
	assert.That(string(e) != "", "contentcheck error string must stay set")
	return string(e)
}

// Sentinel errors for config, content, and tool failures.
const (
	ErrBadConfig    Error = "contentcheck: invalid config"
	ErrBadContent   Error = "contentcheck: invalid content"
	ErrToolNotFound Error = "contentcheck: tool not found"
	ErrTimeout      Error = "contentcheck: tool timed out"
	ErrOutputLimit  Error = "contentcheck: tool output exceeds the limit"
)

// Mode sets what a tool finding does to a Jira write.
type Mode string

// Modes for each tool.
const (
	ModeBlock Mode = "block"
	ModeWarn  Mode = "warn"
	ModeOff   Mode = "off"
)

// Limits and defaults for the checker.
const (
	DefaultTimeout        = 10 * time.Second
	DefaultMaxOutputBytes = 4 << 20
	DefaultWhacThreshold  = "LOW"
	DefaultFailOn         = "warning"
	DefaultRuleset        = "ste-100"
	MaxContentBytes       = 1 << 20
	MaxTargetBytes        = 512
	MaxAllowTerms         = 256
	MaxTermBytes          = 64
	maxSettingBytes       = 4096
)

// ParseMode converts text to a Mode. It returns ErrBadConfig for an unknown mode.
func ParseMode(s string) (Mode, error) {
	assert.That(ModeBlock != ModeWarn, "modes must stay distinct")
	m := Mode(strings.ToLower(strings.TrimSpace(s)))
	if !m.Valid() {
		return "", fmt.Errorf("%w: unknown mode %q", ErrBadConfig, s)
	}
	assert.That(m.Valid(), "parsed mode must be valid")
	return m, nil
}

// Valid reports whether m is block, warn, or off.
func (m Mode) Valid() bool {
	assert.That(ModeWarn != ModeOff, "modes must stay distinct")
	ok := m == ModeBlock || m == ModeWarn || m == ModeOff
	assert.That(!ok || len(m) > 0, "a valid mode must not be empty")
	return ok
}

// Config sets the tools, modes, and limits of a Checker.
// An empty WhacBin or LexiscopeBin makes the checker search PATH and then
// $HOME/.local/bin.
type Config struct {
	WhacMode         Mode
	LexiscopeMode    Mode
	WhacBin          string
	LexiscopeBin     string
	WhacThreshold    string
	WhacConfigDir    string
	LexiscopeFailOn  string
	LexiscopeRuleset string
	AllowTerms       []string
	Timeout          time.Duration
	MaxOutputBytes   int64
}

// DefaultConfig returns a config that blocks on secrets and warns on style.
func DefaultConfig() Config {
	terms := []string{
		"Development", "Inception", "Elaboration", "Construction", "Transition",
		"authentication", "acceptance", "pagination", "Attachment", "Resolution",
		"Epic", "Sprint", "Backlog", "Story", "Subtask", "JQL", "Jira",
	}
	cfg := Config{
		WhacMode:         ModeBlock,
		LexiscopeMode:    ModeWarn,
		WhacThreshold:    DefaultWhacThreshold,
		LexiscopeFailOn:  DefaultFailOn,
		LexiscopeRuleset: DefaultRuleset,
		AllowTerms:       terms,
		Timeout:          DefaultTimeout,
		MaxOutputBytes:   DefaultMaxOutputBytes,
	}
	assert.That(cfg.WhacMode.Valid() && cfg.LexiscopeMode.Valid(), "default modes must be valid")
	assert.That(len(cfg.AllowTerms) <= MaxAllowTerms, "default terms must fit the limit")
	return cfg
}

// normalize fills empty fields with defaults and checks every field.
func (c Config) normalize() (Config, error) {
	assert.That(DefaultTimeout > 0, "default timeout must be positive")
	c = c.withDefaults()
	if !c.WhacMode.Valid() || !c.LexiscopeMode.Valid() {
		return Config{}, fmt.Errorf("%w: unknown mode", ErrBadConfig)
	}
	if c.Timeout < 0 || c.MaxOutputBytes < 0 || c.MaxOutputBytes > 1<<30 {
		return Config{}, fmt.Errorf("%w: negative or too large limit", ErrBadConfig)
	}
	if err := checkSettings(c); err != nil {
		return Config{}, err
	}
	if err := checkTerms(c.AllowTerms); err != nil {
		return Config{}, err
	}
	assert.That(c.Timeout > 0 && c.MaxOutputBytes > 0, "normalized limits must be positive")
	return c, nil
}

func (c Config) withDefaults() Config {
	assert.That(DefaultMaxOutputBytes > 0, "default output limit must be positive")
	if c.WhacMode == "" {
		c.WhacMode = ModeBlock
	}
	if c.LexiscopeMode == "" {
		c.LexiscopeMode = ModeWarn
	}
	if c.WhacThreshold == "" {
		c.WhacThreshold = DefaultWhacThreshold
	}
	if c.LexiscopeFailOn == "" {
		c.LexiscopeFailOn = DefaultFailOn
	}
	if c.LexiscopeRuleset == "" {
		c.LexiscopeRuleset = DefaultRuleset
	}
	if c.Timeout == 0 {
		c.Timeout = DefaultTimeout
	}
	if c.MaxOutputBytes == 0 {
		c.MaxOutputBytes = DefaultMaxOutputBytes
	}
	assert.That(c.WhacMode != "" && c.LexiscopeMode != "", "modes must be set after defaults")
	return c
}

func checkSettings(c Config) error {
	assert.That(c.WhacThreshold != "", "threshold must be set after defaults")
	switch c.WhacThreshold {
	case "LOW", "MEDIUM", "HIGH", "CRITICAL":
	default:
		return fmt.Errorf("%w: unknown whac threshold %q", ErrBadConfig, c.WhacThreshold)
	}
	switch c.LexiscopeFailOn {
	case "error", "warning", "note":
	default:
		return fmt.Errorf("%w: unknown lexiscope fail-on %q", ErrBadConfig, c.LexiscopeFailOn)
	}
	for _, s := range []string{c.WhacBin, c.LexiscopeBin, c.WhacConfigDir, c.LexiscopeRuleset} {
		if len(s) > maxSettingBytes || strings.ContainsAny(s, "\x00\r\n") {
			return fmt.Errorf("%w: bad path or ruleset value", ErrBadConfig)
		}
	}
	assert.That(c.LexiscopeFailOn != "", "fail-on must be set after defaults")
	return nil
}

func checkTerms(terms []string) error {
	assert.That(MaxAllowTerms > 0 && MaxTermBytes > 0, "term limits must be positive")
	if len(terms) > MaxAllowTerms {
		return fmt.Errorf("%w: more than %d allow terms", ErrBadConfig, MaxAllowTerms)
	}
	for _, t := range terms {
		if t == "" || len(t) > MaxTermBytes || strings.ContainsAny(t, ",\x00\r\n") {
			return fmt.Errorf("%w: bad allow term %q", ErrBadConfig, t)
		}
	}
	assert.That(len(terms) <= MaxAllowTerms, "terms must fit the limit")
	return nil
}
