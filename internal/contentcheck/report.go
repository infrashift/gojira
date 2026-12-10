package contentcheck

import (
	"path/filepath"
	"strings"

	"github.com/infrashift/gojira/internal/assert"
	"github.com/infrashift/gojira/internal/sarif"
)

// assemble builds the report from the tool outcomes. It returns a failure
// reason when a tool in block mode could not run.
func (k *Checker) assemble(outcomes [2]outcome, dir, target string) (Report, string) {
	assert.That(k != nil, "checker must not be nil")
	assert.That(dir != "" && target != "", "dir and target must not be empty")
	rep := Report{Tools: make([]string, 0, len(outcomes))}
	ran := make([]outcome, 0, len(outcomes))
	for i := range outcomes {
		o := outcomes[i]
		if o.mode == ModeOff {
			continue
		}
		rep.Tools = append(rep.Tools, o.tool)
		if o.failure != "" {
			if o.mode == ModeBlock {
				rep.Errors = append(rep.Errors, o.failure)
				rep.Blocked = true
			} else {
				rep.Warnings = append(rep.Warnings, o.failure)
			}
			continue
		}
		rewrite(&o.log, dir, target)
		rep = addFindings(rep, o)
		ran = append(ran, o)
	}
	rep.Decision = decide(rep)
	logs := make([]sarif.Log, 0, len(ran))
	for _, o := range ran {
		markRuns(o, rep.Decision)
		logs = append(logs, o.log)
	}
	rep.SARIF = sarif.Merge(logs...)
	failure := strings.Join(rep.Errors, "; ")
	assert.That(failure == "" || rep.Blocked, "a failure must block the report")
	return rep, failure
}

// rewrite replaces every form of the temp file path with the logical target.
func rewrite(lg *sarif.Log, dir, target string) {
	assert.That(lg != nil, "log must not be nil")
	assert.That(filepath.IsAbs(dir), "temp dir must be absolute")
	abs := filepath.Join(dir, contentFile)
	froms := [4]string{contentFile, "./" + contentFile, abs, "file://" + abs}
	for _, from := range froms {
		lg.RewriteURI(from, target)
	}
	assert.That(len(froms) == 4, "every path form must be rewritten")
}

func addFindings(rep Report, o outcome) Report {
	assert.That(o.mode != ModeOff, "an off tool has no findings")
	assert.That(o.failure == "", "a failed tool has no findings")
	if o.tripped && o.mode == ModeBlock {
		rep.Blocked = true
	}
	for _, run := range o.log.Runs {
		for _, r := range run.Results {
			f := toFinding(o.tool, r)
			if o.tool == ToolWhac {
				rep.Secrets = append(rep.Secrets, f)
			} else {
				rep.Style = append(rep.Style, f)
			}
		}
	}
	return rep
}

func toFinding(tool string, r sarif.Result) Finding {
	assert.That(tool == ToolWhac || tool == ToolLexiscope, "tool must be known")
	f := Finding{Tool: tool, RuleID: r.RuleID, Level: r.Level, Message: r.Message.Text}
	if f.Level == "" {
		f.Level = sarif.LevelWarning
	}
	if len(r.Locations) > 0 {
		f.Line = r.Locations[0].PhysicalLocation.Region.StartLine
	}
	assert.That(f.Level != "", "finding level must be set")
	return f
}

func decide(rep Report) string {
	assert.That(len(DecisionClean) > 0, "clean decision must stay set")
	d := DecisionClean
	switch {
	case len(rep.Tools) == 0:
		d = DecisionUnchecked
	case rep.Blocked:
		d = DecisionBlocked
	case len(rep.Secrets)+len(rep.Style)+len(rep.Warnings) > 0:
		d = DecisionWarned
	}
	assert.That(d != DecisionBlocked || rep.Blocked, "blocked decision needs a blocked report")
	return d
}

// markRuns writes the mode and the decisions of gojira into each run of o.
func markRuns(o outcome, overall string) {
	assert.That(overall != "", "overall decision must be set")
	assert.That(o.mode != ModeOff && o.failure == "", "only a tool that ran has runs")
	for i := range o.log.Runs {
		old := o.log.Runs[i].Properties
		props := make(map[string]any, len(old)+3)
		for key, v := range old {
			props[key] = v
		}
		props[PropMode] = string(o.mode)
		props[PropDecision] = runDecision(o)
		props[PropOverall] = overall
		o.log.Runs[i].Properties = props
	}
}

func runDecision(o outcome) string {
	assert.That(o.mode != "", "mode must be set")
	assert.That(len(DecisionWarned) > 0, "warned decision must stay set")
	if !o.tripped {
		return DecisionClean
	}
	if o.mode == ModeBlock {
		return DecisionBlocked
	}
	return DecisionWarned
}
