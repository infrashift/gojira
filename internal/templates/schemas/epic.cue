package schemas

import "strings"

#Priority: "Highest" | "High" | "Medium" | "Low" | "Lowest"

#Milestone: {
	name:         string & strings.MinRunes(1)
	target_date?: string
	criteria:     string & strings.MinRunes(1)
}

#Epic: {
	issue_type:          "Epic"
	project:             string & =~"^[A-Z][A-Z0-9_]{1,15}$"
	summary:             string & strings.MinRunes(1) & strings.MaxRunes(255)
	business_goal:       string & strings.MinRunes(1)
	problem_statement:   string & strings.MinRunes(1)
	in_scope:            [string & strings.MinRunes(1), ...string & strings.MinRunes(1)]
	out_of_scope:        [...string] | *[]
	milestones:          [...#Milestone] | *[]
	acceptance_criteria: [string & strings.MinRunes(1), ...string & strings.MinRunes(1)]
	dependencies:        [...string] | *[]
	labels:              [...string] | *[]
	priority:            #Priority | *"Medium"
	markdown_notes:      string | *""

	_inScopeLines: strings.Join([for s in in_scope {"- \(s)"}], "\n")
	_outScopeLines: strings.Join([for s in out_of_scope {"- \(s)"}], "\n")
	_acLines: strings.Join([for c in acceptance_criteria {"- [ ] \(c)"}], "\n")
	_depLines: strings.Join([for d in dependencies {"- \(d)"}], "\n")
	_msLines: strings.Join([for m in milestones {
		if m.target_date != _|_ {
			"| \(m.name) | \(m.target_date) | \(m.criteria) |"
		}
		if m.target_date == _|_ {
			"| \(m.name) | TBD | \(m.criteria) |"
		}
	}], "\n")

	_sections: [
		"## Business Goal\n\n\(business_goal)",
		"## Problem Statement\n\n\(problem_statement)",
		"## In Scope\n\n\(_inScopeLines)",
		if len(out_of_scope) > 0 {
			"## Out of Scope\n\n\(_outScopeLines)"
		},
		if len(milestones) > 0 {
			"## Milestones\n\n| Milestone | Target Date | Exit Criteria |\n| --- | --- | --- |\n\(_msLines)"
		},
		"## Acceptance Criteria\n\n\(_acLines)",
		if len(dependencies) > 0 {
			"## Dependencies\n\n\(_depLines)"
		},
		if markdown_notes != "" {
			"## Notes\n\n\(markdown_notes)"
		},
	]

	markdown: strings.Join(_sections, "\n\n")
}
