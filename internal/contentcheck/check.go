package contentcheck

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/infrashift/gojira/internal/assert"
	"github.com/infrashift/gojira/internal/sarif"
)

// Content kinds.
const (
	KindIssue   = "issue"
	KindComment = "comment"
)

// Tool names in findings and warnings.
const (
	ToolWhac      = "whac"
	ToolLexiscope = "lexiscope"
)

// Values for the result field of a Report and for the SARIF run properties.
const (
	DecisionBlocked   = "blocked"
	DecisionWarned    = "warned"
	DecisionClean     = "clean"
	DecisionUnchecked = "unchecked"
)

// SARIF run property keys that gojira sets.
const (
	PropDecision = "gojira.decision"
	PropMode     = "gojira.mode"
	PropOverall  = "gojira.overallDecision"
)

const contentFile = "content.md"

// Content is the Markdown that gojira wants to write to Jira.
// Target is a logical URI, for example "jira:issue/SCRUM-1/description".
type Content struct {
	Kind     string
	Target   string
	Summary  string
	Markdown string
}

// Finding is one result of a tool. Message holds the redacted text of the tool.
type Finding struct {
	Tool    string `json:"tool"`
	RuleID  string `json:"rule_id"`
	Level   string `json:"level"`
	Line    int    `json:"line"`
	Message string `json:"message"`
}

// Report holds the merged SARIF log and the result of gojira.
// Tools lists the tools that are not off. Errors holds the failures of tools
// in block mode. Warnings holds the failures of tools in warn mode.
// The result is "unchecked" when no tool is on.
type Report struct {
	SARIF    sarif.Log `json:"sarif"`
	Tools    []string  `json:"tools"`
	Secrets  []Finding `json:"secrets,omitempty"`
	Style    []Finding `json:"style,omitempty"`
	Blocked  bool      `json:"blocked"`
	Decision string    `json:"decision"`
	Errors   []string  `json:"errors,omitempty"`
	Warnings []string  `json:"warnings,omitempty"`
}

// BlockedError tells that a tool in block mode failed, so the check failed closed.
// The service layer also returns it for findings that block a write.
type BlockedError struct {
	Reason string
	Report Report
}

// Error returns the reason of the block.
func (e *BlockedError) Error() string {
	assert.That(e != nil, "blocked error must not be nil")
	assert.That(len(DecisionBlocked) > 0, "blocked decision must stay set")
	return "content check blocked: " + e.Reason
}

// IsBlocked reports whether err holds a *BlockedError.
func IsBlocked(err error) bool {
	assert.That(len(ErrBadContent) > 0, "content error must stay set")
	var be *BlockedError
	ok := errors.As(err, &be)
	assert.That(!ok || be != nil, "a matched blocked error must not be nil")
	return ok
}

// Checker runs whac and lexiscope on Content.
type Checker struct {
	cfg    Config
	runner Runner
}

// New returns a Checker that runs the tools as local processes.
func New(cfg Config) (*Checker, error) {
	assert.That(DefaultTimeout > 0, "default timeout must be positive")
	c, err := NewWithRunner(cfg, ExecRunner{})
	assert.That(err != nil || c != nil, "checker must be set without an error")
	return c, err
}

// NewWithRunner returns a Checker that starts the tools with r.
func NewWithRunner(cfg Config, r Runner) (*Checker, error) {
	assert.That(r != nil, "runner must not be nil")
	norm, err := cfg.normalize()
	if err != nil {
		return nil, err
	}
	assert.That(norm.Timeout > 0, "normalized timeout must be positive")
	return &Checker{cfg: norm, runner: r}, nil
}

// Check scans c with each tool that is not off.
// Findings of a tool in block mode set Report.Blocked and the error is nil.
// When a tool in block mode cannot run, Check returns a *BlockedError and
// the failure goes into Report.Errors. When a tool in warn mode cannot run,
// the failure goes into Report.Warnings. When all tools are off, Check runs
// nothing and the result is "unchecked".
func (k *Checker) Check(ctx context.Context, c Content) (Report, error) {
	assert.That(k != nil && k.runner != nil, "checker must be built with New")
	assert.That(ctx != nil, "context must not be nil")
	if err := c.validate(); err != nil {
		return Report{}, err
	}
	if k.cfg.WhacMode == ModeOff && k.cfg.LexiscopeMode == ModeOff {
		return Report{SARIF: sarif.Merge(), Tools: []string{}, Decision: DecisionUnchecked}, nil
	}
	dir, err := os.MkdirTemp("", "gojira-check-*")
	if err != nil {
		return Report{}, fmt.Errorf("contentcheck: make temp dir: %w", err)
	}
	defer removeDir(dir)
	whacDir, err := writeInputs(dir, k.cfg.WhacConfigDir, c)
	if err != nil {
		return Report{}, err
	}
	outcomes := k.runTools(ctx, dir, whacDir)
	if err := ctx.Err(); err != nil {
		return Report{}, fmt.Errorf("contentcheck: check canceled: %w", err)
	}
	rep, failure := k.assemble(outcomes, dir, c.Target)
	if failure != "" {
		return rep, &BlockedError{Reason: failure, Report: rep}
	}
	return rep, nil
}

func removeDir(dir string) {
	assert.That(dir != "", "temp dir must not be empty")
	assert.That(filepath.IsAbs(dir) || dir != "/", "temp dir must not be the root")
	if err := os.RemoveAll(dir); err != nil {
		fmt.Fprintf(os.Stderr, "contentcheck: remove temp dir: %v\n", err)
	}
}

func (c Content) validate() error {
	assert.That(MaxContentBytes > 0, "content limit must be positive")
	if c.Kind != KindIssue && c.Kind != KindComment {
		return fmt.Errorf("%w: unknown kind %q", ErrBadContent, c.Kind)
	}
	if c.Target == "" || len(c.Target) > MaxTargetBytes || strings.ContainsAny(c.Target, "\x00\r\n") {
		return fmt.Errorf("%w: bad target", ErrBadContent)
	}
	if len(c.Summary)+len(c.Markdown) > MaxContentBytes || strings.Contains(c.Summary, "\n") {
		return fmt.Errorf("%w: summary or Markdown too large or bad", ErrBadContent)
	}
	assert.That(c.Target != "", "valid content must have a target")
	return nil
}

// document returns the text that the tools scan.
func (c Content) document() []byte {
	assert.That(c.Target != "", "content must be valid")
	var b bytes.Buffer
	if c.Summary != "" {
		b.WriteString("# ")
		b.WriteString(c.Summary)
		b.WriteString("\n\n")
	}
	b.WriteString(c.Markdown)
	if !bytes.HasSuffix(b.Bytes(), []byte("\n")) {
		b.WriteByte('\n')
	}
	assert.That(b.Len() > 0, "document must not be empty")
	return b.Bytes()
}

// writeInputs writes the content file and returns the whac config directory.
func writeInputs(dir, whacDir string, c Content) (string, error) {
	assert.That(dir != "", "temp dir must not be empty")
	assert.That(c.Target != "", "content must be valid")
	path := filepath.Join(dir, contentFile)
	if err := os.WriteFile(path, c.document(), 0o600); err != nil {
		return "", fmt.Errorf("contentcheck: write content file: %w", err)
	}
	if whacDir != "" {
		return whacDir, nil
	}
	empty := filepath.Join(dir, "whac-config")
	if err := os.Mkdir(empty, 0o700); err != nil {
		return "", fmt.Errorf("contentcheck: make whac config dir: %w", err)
	}
	return empty, nil
}

// outcome holds the result of one tool.
type outcome struct {
	tool    string
	mode    Mode
	log     sarif.Log
	tripped bool
	failure string
}

func (k *Checker) runTools(ctx context.Context, dir, whacDir string) [2]outcome {
	assert.That(k != nil, "checker must not be nil")
	assert.That(dir != "" && whacDir != "", "dirs must not be empty")
	specs := [2]toolSpec{k.whacSpec(dir, whacDir), k.lexiscopeSpec(dir)}
	var res [2]outcome
	var wg sync.WaitGroup
	for i := range specs {
		res[i] = outcome{tool: specs[i].tool, mode: specs[i].mode}
		if specs[i].mode == ModeOff {
			continue
		}
		wg.Add(1)
		go k.runOne(ctx, specs[i], &res[i], &wg)
	}
	wg.Wait()
	assert.That(res[0].tool == ToolWhac && res[1].tool == ToolLexiscope, "outcomes must keep the tool order")
	return res
}

// toolSpec describes one tool run.
type toolSpec struct {
	tool string
	mode Mode
	cmd  Command
}

func (k *Checker) whacSpec(dir, whacDir string) toolSpec {
	assert.That(k != nil, "checker must not be nil")
	assert.That(whacDir != "", "whac config dir must not be empty")
	args := []string{
		"scan", "--format", "sarif",
		"--severity-threshold", k.cfg.WhacThreshold,
		"--config-dir", whacDir,
		contentFile,
	}
	bin := k.cfg.WhacBin
	if bin == "" {
		bin = ToolWhac
	}
	return toolSpec{tool: ToolWhac, mode: k.cfg.WhacMode, cmd: Command{
		Bin: bin, Args: args, Dir: dir, MaxOutput: k.cfg.MaxOutputBytes,
	}}
}

func (k *Checker) lexiscopeSpec(dir string) toolSpec {
	assert.That(k != nil, "checker must not be nil")
	assert.That(len(k.cfg.AllowTerms) <= MaxAllowTerms, "allow terms must fit the limit")
	args := make([]string, 0, 10+len(k.cfg.AllowTerms))
	args = append(args,
		"scan", "--format", "sarif", "--sarif-version", sarif.Version,
		"--fail-on", k.cfg.LexiscopeFailOn,
		"--ruleset", k.cfg.LexiscopeRuleset,
	)
	for _, t := range k.cfg.AllowTerms {
		args = append(args, "--allow-term="+t)
	}
	args = append(args, contentFile)
	bin := k.cfg.LexiscopeBin
	if bin == "" {
		bin = ToolLexiscope
	}
	return toolSpec{tool: ToolLexiscope, mode: k.cfg.LexiscopeMode, cmd: Command{
		Bin: bin, Args: args, Dir: dir, MaxOutput: k.cfg.MaxOutputBytes,
	}}
}

func (k *Checker) runOne(ctx context.Context, spec toolSpec, res *outcome, wg *sync.WaitGroup) {
	assert.That(res != nil && wg != nil, "outcome and wait group must not be nil")
	assert.That(spec.mode != ModeOff, "an off tool must not run")
	defer wg.Done()
	tctx, cancel := context.WithTimeout(ctx, k.cfg.Timeout)
	defer cancel()
	out, err := k.runner.Run(tctx, spec.cmd)
	if err != nil {
		res.failure = describeFailure(spec.tool, err, k.cfg)
		return
	}
	if out.ExitCode != 0 && out.ExitCode != 1 {
		res.failure = fmt.Sprintf("%s failed with exit status %d%s",
			spec.tool, out.ExitCode, stderrNote(spec.tool, out.Stderr))
		return
	}
	lg, err := sarif.Parse(bytes.NewReader(out.Stdout), k.cfg.MaxOutputBytes)
	if err != nil {
		res.failure = fmt.Sprintf("%s wrote a bad SARIF report: %v", spec.tool, err)
		return
	}
	res.log = lg
	res.tripped = out.ExitCode == 1 || lg.Count().Total() > 0
}

func describeFailure(tool string, err error, cfg Config) string {
	assert.That(err != nil, "failure must have an error")
	assert.That(tool != "", "tool name must not be empty")
	switch {
	case errors.Is(err, ErrToolNotFound):
		return notFoundText(tool, err)
	case errors.Is(err, ErrTimeout):
		return fmt.Sprintf("%s timed out after %s", tool, cfg.Timeout)
	case errors.Is(err, ErrOutputLimit):
		return fmt.Sprintf("%s output exceeds %d bytes", tool, cfg.MaxOutputBytes)
	default:
		return fmt.Sprintf("%s failed: %v", tool, err)
	}
}

// toolInfo returns the description and the home page of a tool.
func toolInfo(tool string) (string, string) {
	assert.That(tool != "", "tool name must not be empty")
	if tool == ToolWhac {
		return "whac-a-leak secret scanner", "https://infrashift.github.io/whac-a-leak/"
	}
	assert.That(tool == ToolLexiscope, "tool must be known")
	return "ASD-STE100 checker", "https://github.com/infrashift/lexiscope"
}

// notFoundText tells which tool is not there, where the runner looked for it,
// and how to fix the problem.
func notFoundText(tool string, err error) string {
	assert.That(tool != "" && err != nil, "tool and error must be set")
	desc, home := toolInfo(tool)
	detail := "no " + tool + " in PATH"
	var nf *NotFoundError
	if errors.As(err, &nf) && nf.Detail != "" {
		detail = nf.Detail
	}
	return fmt.Sprintf("%s (%s) not found: %s. Install it from %s, set integrations.%s.bin "+
		"to its path, or set integrations.%s.enabled = false",
		tool, desc, detail, home, tool, tool)
}

// stderrNote returns the first stderr line of lexiscope. It never returns
// whac stderr, so that no secret text can leak.
func stderrNote(tool string, stderr []byte) string {
	assert.That(tool != "", "tool name must not be empty")
	assert.That(maxStderrBytes > 0, "stderr limit must be positive")
	if tool != ToolLexiscope || len(bytes.TrimSpace(stderr)) == 0 {
		return ""
	}
	line := strings.TrimSpace(string(stderr))
	if idx := strings.IndexByte(line, '\n'); idx >= 0 {
		line = line[:idx]
	}
	if len(line) > maxStderrBytes {
		line = line[:maxStderrBytes]
	}
	return ": " + strings.Map(printable, line)
}

func printable(r rune) rune {
	assert.That(r >= -1, "rune must be valid")
	if r < 0x20 || r == 0x7f || (r >= 0x80 && r <= 0x9f) {
		return -1
	}
	assert.That(r >= 0x20, "kept rune must be printable")
	return r
}
