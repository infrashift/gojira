package contentcheck

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func fixture(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatalf("read fixture %s: %v", name, err)
	}
	return data
}

// reply is the canned answer of fakeRunner for one tool.
type reply struct {
	fixture string
	exit    int
	err     error
	block   bool
}

// fakeRunner answers by tool name. It records each command.
type fakeRunner struct {
	t       *testing.T
	replies map[string]reply
	mu      sync.Mutex
	calls   []Command
}

func (f *fakeRunner) Run(ctx context.Context, cmd Command) (Output, error) {
	f.mu.Lock()
	f.calls = append(f.calls, cmd)
	f.mu.Unlock()
	r, ok := f.replies[cmd.Bin]
	if !ok {
		return Output{}, fmt.Errorf("%w: %s", ErrToolNotFound, cmd.Bin)
	}
	if r.block {
		<-ctx.Done()
		return Output{}, contextError(ctx.Err())
	}
	if r.err != nil {
		return Output{}, r.err
	}
	out := Output{ExitCode: r.exit}
	if r.fixture != "" {
		out.Stdout = fixture(f.t, r.fixture)
	}
	return out, nil
}

var (
	whacSecret = reply{fixture: "whac-secret.sarif", exit: 1}
	whacClean  = reply{fixture: "whac-clean.sarif"}
	lexStyle   = reply{fixture: "lexiscope-style.sarif", exit: 1}
	lexClean   = reply{fixture: "lexiscope-clean.sarif"}
)

func sample() Content {
	return Content{
		Kind:     KindIssue,
		Target:   "jira:issue/SCRUM-1/description",
		Summary:  "Fix the login page",
		Markdown: "Do the test.\n",
	}
}

type checkCase struct {
	name      string
	whacMode  Mode
	lexMode   Mode
	whac      *reply
	lex       *reply
	blocked   bool
	blockErr  bool
	decision  string
	secrets   int
	style     int
	errors    []string
	warnings  []string
	runs      int
	wantCalls int
}

const (
	whacMissing = "whac (whac-a-leak secret scanner) not found: no whac in PATH. Install it from " +
		"https://infrashift.github.io/whac-a-leak/, set integrations.whac.bin to its path, or set integrations.whac.enabled = false"
	lexMissing = "lexiscope (ASD-STE100 checker) not found: no lexiscope in PATH. Install it from " +
		"https://github.com/infrashift/lexiscope, set integrations.lexiscope.bin to its path, or set integrations.lexiscope.enabled = false"
)

func checkCases() []checkCase {
	return []checkCase{
		{name: "clean", whac: &whacClean, lex: &lexClean, decision: DecisionClean, runs: 2, wantCalls: 2},
		{name: "secret block", whac: &whacSecret, lex: &lexClean, blocked: true,
			decision: DecisionBlocked, secrets: 1, runs: 2, wantCalls: 2},
		{name: "secret warn", whacMode: ModeWarn, whac: &whacSecret, lex: &lexClean,
			decision: DecisionWarned, secrets: 1, runs: 2, wantCalls: 2},
		{name: "style warn", whac: &whacClean, lex: &lexStyle, decision: DecisionWarned,
			style: 3, runs: 2, wantCalls: 2},
		{name: "style block", lexMode: ModeBlock, whac: &whacClean, lex: &lexStyle, blocked: true,
			decision: DecisionBlocked, style: 3, runs: 2, wantCalls: 2},
		{name: "both off", whacMode: ModeOff, lexMode: ModeOff, whac: &whacSecret, lex: &lexStyle,
			decision: DecisionUnchecked, runs: 0, wantCalls: 0},
		{name: "whac off", whacMode: ModeOff, whac: &whacSecret, lex: &lexClean,
			decision: DecisionClean, runs: 1, wantCalls: 1},
		{name: "whac missing block", lex: &lexClean, blocked: true, blockErr: true,
			decision: DecisionBlocked, errors: []string{whacMissing}, runs: 1, wantCalls: 2},
		{name: "whac missing warn", whacMode: ModeWarn, lex: &lexClean, decision: DecisionWarned,
			warnings: []string{whacMissing}, runs: 1, wantCalls: 2},
		{name: "lexiscope missing warn", whac: &whacClean, decision: DecisionWarned,
			warnings: []string{lexMissing}, runs: 1, wantCalls: 2},
		{name: "lexiscope missing block", lexMode: ModeBlock, whac: &whacClean, blocked: true, blockErr: true,
			decision: DecisionBlocked, errors: []string{lexMissing}, runs: 1, wantCalls: 2},
		{name: "both missing block", lexMode: ModeBlock, blocked: true, blockErr: true,
			decision: DecisionBlocked, errors: []string{whacMissing, lexMissing}, runs: 0, wantCalls: 2},
		{name: "whac exit 2 block", whac: &reply{exit: 2}, lex: &lexClean, blocked: true, blockErr: true,
			decision: DecisionBlocked, errors: []string{"whac failed with exit status 2"}, runs: 1, wantCalls: 2},
		{name: "lexiscope exit 2 block", lexMode: ModeBlock, whac: &whacClean, lex: &reply{exit: 2}, blocked: true,
			blockErr: true, decision: DecisionBlocked, errors: []string{"lexiscope failed with exit status 2"},
			runs: 1, wantCalls: 2},
		{name: "lexiscope exit 2 warn", whac: &whacClean, lex: &reply{exit: 2}, decision: DecisionWarned,
			warnings: []string{"lexiscope failed with exit status 2"}, runs: 1, wantCalls: 2},
		{name: "whac timeout block", whac: &reply{block: true}, lex: &lexClean, blocked: true, blockErr: true,
			decision: DecisionBlocked, errors: []string{"whac timed out after 50ms"}, runs: 1, wantCalls: 2},
		{name: "whac timeout warn", whacMode: ModeWarn, whac: &reply{block: true}, lex: &lexClean,
			decision: DecisionWarned, warnings: []string{"whac timed out after 50ms"}, runs: 1, wantCalls: 2},
		{name: "whac output limit", whac: &reply{err: ErrOutputLimit}, lex: &lexClean, blocked: true,
			blockErr: true, decision: DecisionBlocked, errors: []string{"whac output exceeds"}, runs: 1, wantCalls: 2},
		{name: "whac bad SARIF", whac: &reply{fixture: "fake-whac", exit: 1}, lex: &lexClean, blocked: true,
			blockErr: true, decision: DecisionBlocked, errors: []string{"whac wrote a bad SARIF report"},
			runs: 1, wantCalls: 2},
	}
}

func (tc checkCase) config() Config {
	cfg := DefaultConfig()
	cfg.Timeout = 50 * time.Millisecond
	if tc.whacMode != "" {
		cfg.WhacMode = tc.whacMode
	}
	if tc.lexMode != "" {
		cfg.LexiscopeMode = tc.lexMode
	}
	return cfg
}

func (tc checkCase) runner(t *testing.T) *fakeRunner {
	f := &fakeRunner{t: t, replies: map[string]reply{}}
	if tc.whac != nil {
		f.replies[ToolWhac] = *tc.whac
	}
	if tc.lex != nil {
		f.replies[ToolLexiscope] = *tc.lex
	}
	return f
}

func TestCheckTable(t *testing.T) {
	for _, tc := range checkCases() {
		t.Run(tc.name, func(t *testing.T) {
			fr := tc.runner(t)
			k, err := NewWithRunner(tc.config(), fr)
			if err != nil {
				t.Fatalf("new: %v", err)
			}
			rep, err := k.Check(context.Background(), sample())
			if IsBlocked(err) != tc.blockErr {
				t.Fatalf("blocked error = %v, want %v", err, tc.blockErr)
			}
			if err != nil && !tc.blockErr {
				t.Fatalf("check: %v", err)
			}
			verifyReport(t, tc, rep)
			if len(fr.calls) != tc.wantCalls {
				t.Fatalf("calls = %d, want %d", len(fr.calls), tc.wantCalls)
			}
			if tc.blockErr {
				var be *BlockedError
				if !errors.As(err, &be) || !be.Report.Blocked || be.Reason == "" {
					t.Fatalf("blocked error must carry the report: %+v", be)
				}
			}
		})
	}
}

func verifyReport(t *testing.T, tc checkCase, rep Report) {
	t.Helper()
	if rep.Blocked != tc.blocked || rep.Decision != tc.decision {
		t.Fatalf("blocked=%v decision=%q, want %v %q", rep.Blocked, rep.Decision, tc.blocked, tc.decision)
	}
	if len(rep.Secrets) != tc.secrets || len(rep.Style) != tc.style {
		t.Fatalf("secrets=%d style=%d, want %d %d", len(rep.Secrets), len(rep.Style), tc.secrets, tc.style)
	}
	verifyPrefixes(t, "errors", rep.Errors, tc.errors)
	verifyPrefixes(t, "warnings", rep.Warnings, tc.warnings)
	if len(rep.SARIF.Runs) != tc.runs || rep.SARIF.Version != "2.1.0" {
		t.Fatalf("runs = %d, want %d", len(rep.SARIF.Runs), tc.runs)
	}
	for _, run := range rep.SARIF.Runs {
		if run.Properties[PropOverall] != tc.decision || run.Properties[PropMode] == "" {
			t.Fatalf("run properties = %v", run.Properties)
		}
	}
}

func verifyPrefixes(t *testing.T, what string, got, want []string) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("%s = %q, want %q", what, got, want)
	}
	for i, w := range want {
		if !strings.HasPrefix(got[i], w) {
			t.Fatalf("%s %d = %q, want prefix %q", what, i, got[i], w)
		}
	}
}

func TestCheckBlockedReasonJoinsErrors(t *testing.T) {
	cfg := DefaultConfig()
	cfg.LexiscopeMode = ModeBlock
	k, err := NewWithRunner(cfg, &fakeRunner{t: t, replies: map[string]reply{}})
	if err != nil {
		t.Fatalf("new: %v", err)
	}
	_, err = k.Check(context.Background(), sample())
	var be *BlockedError
	if !errors.As(err, &be) || be.Reason != whacMissing+"; "+lexMissing {
		t.Fatalf("reason = %v", err)
	}
	if len(be.Report.Tools) != 2 || be.Report.Tools[0] != ToolWhac {
		t.Fatalf("tools = %q", be.Report.Tools)
	}
}

func TestNotFoundError(t *testing.T) {
	err := fmt.Errorf("wrap: %w", &NotFoundError{Detail: "x is not executable"})
	if !errors.Is(err, ErrToolNotFound) || errors.Is(err, ErrTimeout) {
		t.Fatal("NotFoundError must match only ErrToolNotFound")
	}
	if got := describeFailure(ToolLexiscope, err, DefaultConfig()); !strings.HasPrefix(got,
		"lexiscope (ASD-STE100 checker) not found: x is not executable. Install it from") {
		t.Fatalf("text = %q", got)
	}
}

func TestCheckRunProperties(t *testing.T) {
	fr := &fakeRunner{t: t, replies: map[string]reply{ToolWhac: whacSecret, ToolLexiscope: lexStyle}}
	k, err := NewWithRunner(DefaultConfig(), fr)
	if err != nil {
		t.Fatalf("new: %v", err)
	}
	rep, err := k.Check(context.Background(), sample())
	if err != nil {
		t.Fatalf("check: %v", err)
	}
	want := map[string][2]string{
		ToolWhac:      {string(ModeBlock), DecisionBlocked},
		ToolLexiscope: {string(ModeWarn), DecisionWarned},
	}
	for _, run := range rep.SARIF.Runs {
		w := want[run.Tool.Driver.Name]
		if run.Properties[PropMode] != w[0] || run.Properties[PropDecision] != w[1] {
			t.Fatalf("%s properties = %v", run.Tool.Driver.Name, run.Properties)
		}
	}
	f := rep.Secrets[0]
	if f.Tool != ToolWhac || f.RuleID != "AWS_ACCESS_KEY_ID" || f.Line != 3 || f.Level != "error" {
		t.Fatalf("secret finding = %+v", f)
	}
}

func TestCheckRewritesURI(t *testing.T) {
	fr := &fakeRunner{t: t, replies: map[string]reply{ToolWhac: whacSecret, ToolLexiscope: lexStyle}}
	k, err := NewWithRunner(DefaultConfig(), fr)
	if err != nil {
		t.Fatalf("new: %v", err)
	}
	c := sample()
	c.Target = "jira:draft/comment"
	rep, err := k.Check(context.Background(), c)
	if err != nil {
		t.Fatalf("check: %v", err)
	}
	data, err := json.Marshal(rep.SARIF)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if strings.Contains(string(data), contentFile) || strings.Contains(string(data), os.TempDir()) {
		t.Fatalf("SARIF keeps a temp path: %s", data)
	}
	if n := strings.Count(string(data), `"uri":"jira:draft/comment"`); n != 4 {
		t.Fatalf("target URI count = %d, want 4", n)
	}
	if strings.Contains(string(data), "AKIAIOSF") {
		t.Fatal("SARIF must not hold the secret")
	}
}

func TestCheckArgs(t *testing.T) {
	fr := &fakeRunner{t: t, replies: map[string]reply{ToolWhac: whacClean, "/opt/lex": lexClean}}
	cfg := DefaultConfig()
	cfg.LexiscopeBin = "/opt/lex"
	cfg.AllowTerms = []string{"Jira", "-odd"}
	k, err := NewWithRunner(cfg, fr)
	if err != nil {
		t.Fatalf("new: %v", err)
	}
	if _, err := k.Check(context.Background(), sample()); err != nil {
		t.Fatalf("check: %v", err)
	}
	joined := map[string]string{}
	for _, c := range fr.calls {
		joined[c.Bin] = strings.Join(c.Args, " ")
		if c.Dir == "" || c.MaxOutput != DefaultMaxOutputBytes {
			t.Fatalf("command = %+v", c)
		}
	}
	w := joined[ToolWhac]
	if !strings.Contains(w, "--format sarif --severity-threshold LOW --config-dir ") ||
		!strings.HasSuffix(w, " content.md") || strings.Contains(w, "no-redact") {
		t.Fatalf("whac args = %q", w)
	}
	l := joined["/opt/lex"]
	if !strings.Contains(l, "--sarif-version 2.1.0 --fail-on warning --ruleset ste-100 --allow-term=Jira --allow-term=-odd content.md") {
		t.Fatalf("lexiscope args = %q", l)
	}
}

func TestCheckCanceled(t *testing.T) {
	fr := &fakeRunner{t: t, replies: map[string]reply{ToolWhac: {block: true}, ToolLexiscope: {block: true}}}
	k, err := NewWithRunner(DefaultConfig(), fr)
	if err != nil {
		t.Fatalf("new: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err = k.Check(ctx, sample())
	if !errors.Is(err, context.Canceled) || IsBlocked(err) {
		t.Fatalf("err = %v, want context.Canceled", err)
	}
}

func TestContentValidate(t *testing.T) {
	cases := map[string]Content{
		"kind":      {Kind: "page", Target: "jira:draft/issue"},
		"no target": {Kind: KindIssue},
		"newline":   {Kind: KindIssue, Target: "jira:x\n"},
		"summary":   {Kind: KindIssue, Target: "jira:x", Summary: "a\nb"},
		"too large": {Kind: KindComment, Target: "jira:x", Markdown: strings.Repeat("a", MaxContentBytes+1)},
	}
	k, err := NewWithRunner(DefaultConfig(), &fakeRunner{t: t})
	if err != nil {
		t.Fatalf("new: %v", err)
	}
	for name, c := range cases {
		if _, err := k.Check(context.Background(), c); !errors.Is(err, ErrBadContent) {
			t.Fatalf("%s: err = %v", name, err)
		}
	}
}

func TestDocument(t *testing.T) {
	c := Content{Kind: KindComment, Target: "jira:x", Markdown: "text"}
	if got := string(c.document()); got != "text\n" {
		t.Fatalf("comment document = %q", got)
	}
	if got := string(sample().document()); got != "# Fix the login page\n\nDo the test.\n" {
		t.Fatalf("issue document = %q", got)
	}
}

func TestConfig(t *testing.T) {
	bad := []func(*Config){
		func(c *Config) { c.WhacMode = "loud" },
		func(c *Config) { c.LexiscopeMode = "x" },
		func(c *Config) { c.WhacThreshold = "low" },
		func(c *Config) { c.LexiscopeFailOn = "fatal" },
		func(c *Config) { c.AllowTerms = []string{"a,b"} },
		func(c *Config) { c.AllowTerms = []string{""} },
		func(c *Config) { c.AllowTerms = make([]string, MaxAllowTerms+1) },
		func(c *Config) { c.Timeout = -time.Second },
		func(c *Config) { c.MaxOutputBytes = -1 },
		func(c *Config) { c.WhacBin = "whac\n" },
	}
	for i, mut := range bad {
		cfg := DefaultConfig()
		mut(&cfg)
		if _, err := New(cfg); !errors.Is(err, ErrBadConfig) {
			t.Fatalf("case %d: err = %v", i, err)
		}
	}
	k, err := New(Config{})
	if err != nil {
		t.Fatalf("zero config: %v", err)
	}
	if k.cfg.WhacMode != ModeBlock || k.cfg.LexiscopeMode != ModeWarn || k.cfg.Timeout != DefaultTimeout {
		t.Fatalf("defaults = %+v", k.cfg)
	}
}

func TestParseMode(t *testing.T) {
	for in, want := range map[string]Mode{"block": ModeBlock, "WARN": ModeWarn, "off": ModeOff} {
		got, err := ParseMode(in)
		if err != nil || got != want {
			t.Fatalf("ParseMode(%q) = %q, %v", in, got, err)
		}
	}
	if _, err := ParseMode("maybe"); !errors.Is(err, ErrBadConfig) {
		t.Fatalf("err = %v", err)
	}
}

func TestDefaultConfigTerms(t *testing.T) {
	cfg := DefaultConfig()
	have := strings.Join(cfg.AllowTerms, " ")
	for _, term := range []string{"Development", "Resolution", "Epic", "Sprint", "Backlog", "Story", "Subtask", "JQL", "Jira"} {
		if !strings.Contains(have, term) {
			t.Fatalf("default terms lack %s", term)
		}
	}
}

func TestIsBlocked(t *testing.T) {
	be := &BlockedError{Reason: "whac not found"}
	if !IsBlocked(fmt.Errorf("wrap: %w", be)) || IsBlocked(errors.New("x")) || IsBlocked(nil) {
		t.Fatal("IsBlocked must match only a wrapped *BlockedError")
	}
	if be.Error() != "content check blocked: whac not found" {
		t.Fatalf("text = %q", be.Error())
	}
}
