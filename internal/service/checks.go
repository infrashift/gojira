package service

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/infrashift/gojira/internal/assert"
	"github.com/infrashift/gojira/internal/config"
	"github.com/infrashift/gojira/internal/contentcheck"
)

// Checker checks Markdown before a write. *contentcheck.Checker satisfies it.
type Checker interface {
	Check(ctx context.Context, c contentcheck.Content) (contentcheck.Report, error)
}

const errOverride Error = "service: content check override is off; set checks.allow_override = true"

// CheckConfig converts the integration settings to a contentcheck.Config.
// A tool that is not enabled gets mode off.
func CheckConfig(in config.Integrations) (contentcheck.Config, error) {
	w, l := in.Whac, in.Lexiscope
	assert.That(len(l.AllowTerms) <= contentcheck.MaxAllowTerms*4, "allow terms must stay bounded")
	out := contentcheck.DefaultConfig()
	out.WhacMode, out.LexiscopeMode = contentcheck.ModeOff, contentcheck.ModeOff
	if w.On() {
		out.WhacMode = contentcheck.ModeBlock
		if err := setMode(&out.WhacMode, w.Mode); err != nil {
			return out, err
		}
	}
	if l.On() {
		out.LexiscopeMode = contentcheck.ModeWarn
		if err := setMode(&out.LexiscopeMode, l.Mode); err != nil {
			return out, err
		}
	}
	setText(&out.WhacBin, w.Bin)
	setText(&out.LexiscopeBin, l.Bin)
	setText(&out.WhacThreshold, w.Threshold)
	setText(&out.WhacConfigDir, w.ConfigDir)
	setText(&out.LexiscopeFailOn, l.FailOn)
	setText(&out.LexiscopeRuleset, l.Ruleset)
	out.AllowTerms = append(out.AllowTerms, l.AllowTerms...)
	assert.That(out.WhacMode != "" && out.LexiscopeMode != "", "modes must be set")
	return out, nil
}

func setMode(dst *contentcheck.Mode, v string) error {
	assert.That(dst != nil, "mode pointer must not be nil")
	if strings.TrimSpace(v) == "" {
		return nil
	}
	m, err := contentcheck.ParseMode(v)
	if err != nil {
		return err
	}
	*dst = m
	assert.That(dst.Valid(), "mode must be valid")
	return nil
}

func setText(dst *string, v string) {
	assert.That(dst != nil, "text pointer must not be nil")
	if clean := strings.TrimSpace(v); clean != "" {
		*dst = clean
	}
	assert.That(dst != nil, "text pointer must stay set")
}

// NewChecker builds a content checker from settings. An override of "warn"
// or "off" sets each enabled tool and needs checks.allow_override.
// An override never enables a tool.
func NewChecker(c config.Checks, in config.Integrations, override string) (*contentcheck.Checker, error) {
	assert.That(len(override) < 64, "override must stay short")
	cfg, err := CheckConfig(in)
	if err != nil {
		return nil, err
	}
	switch strings.ToLower(strings.TrimSpace(override)) {
	case "", "default":
	case config.CheckWarn, config.CheckOff:
		if !c.AllowOverride {
			return nil, errOverride
		}
		m := contentcheck.Mode(strings.ToLower(strings.TrimSpace(override)))
		for _, dst := range []*contentcheck.Mode{&cfg.WhacMode, &cfg.LexiscopeMode} {
			if *dst != contentcheck.ModeOff {
				*dst = m
			}
		}
	default:
		return nil, fmt.Errorf("%w: --checks must be default, warn, or off", errBadInput)
	}
	k, err := contentcheck.New(cfg)
	assert.That(err != nil || k != nil, "a good config must build a checker")
	return k, err
}

// CheckInput is the content of one write.
type CheckInput struct {
	Kind     string
	Target   string
	Summary  string
	Markdown string
}

// Check runs the content checks. It returns a *contentcheck.BlockedError when
// a finding or a tool failure blocks the write. With no checker it returns an
// unchecked report.
func (s *Service) Check(ctx context.Context, in CheckInput) (contentcheck.Report, error) {
	assert.That(s != nil && ctx != nil, "service and context must not be nil")
	if s.checker == nil {
		return contentcheck.Report{Tools: []string{}, Decision: contentcheck.DecisionUnchecked}, nil
	}
	rep, err := s.checker.Check(ctx, contentcheck.Content{
		Kind: in.Kind, Target: in.Target, Summary: in.Summary, Markdown: in.Markdown,
	})
	s.saveSARIF(in.Target, rep)
	if err != nil {
		return rep, err
	}
	if rep.Blocked {
		return rep, &contentcheck.BlockedError{Reason: blockReason(rep), Report: rep}
	}
	assert.That(!rep.Blocked, "a returned report must not be blocked")
	return rep, nil
}

func blockReason(rep contentcheck.Report) string {
	assert.That(rep.Blocked, "reason needs a blocked report")
	if len(rep.Secrets) > 0 {
		return fmt.Sprintf("whac found %d possible secret(s); remove them and write again", len(rep.Secrets))
	}
	assert.That(len(rep.Style) > 0 || len(rep.Secrets) == 0, "a blocked report needs findings")
	return fmt.Sprintf("lexiscope found %d ASD-STE100 issue(s); fix them and write again", len(rep.Style))
}

// saveSARIF writes the report to checks.sarif_dir when the config holds a directory.
func (s *Service) saveSARIF(target string, rep contentcheck.Report) {
	assert.That(s != nil, "service must not be nil")
	dir := strings.TrimSpace(s.cfg.Checks.SARIFDir)
	if dir == "" || len(rep.SARIF.Runs) == 0 {
		return
	}
	data, err := json.MarshalIndent(rep.SARIF, "", "  ")
	if err != nil || os.MkdirAll(dir, 0o700) != nil {
		return
	}
	name := time.Now().UTC().Format("20060102T150405.000Z") + "-" + safeName(target) + ".sarif"
	if err := os.WriteFile(filepath.Join(dir, name), data, 0o600); err != nil {
		return
	}
	assert.That(name != "", "report name must not be empty")
}

func safeName(s string) string {
	assert.That(len(s) <= contentcheck.MaxTargetBytes*2, "target must stay bounded")
	b := []rune(strings.TrimPrefix(s, "jira:"))
	for i, r := range b {
		ok := r == '-' || r == '_' || (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9')
		if !ok {
			b[i] = '_'
		}
	}
	assert.That(len(b) <= len([]rune(s)), "safe name must not grow")
	return string(b)
}
