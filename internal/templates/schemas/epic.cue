package schemas

import "strings"

#Priority: "Highest" | "High" | "Medium" | "Low" | "Lowest"

#Milestone: {
	name:         string & strings.MinRunes(1) @form(label="Name", widget=line, help="Short name of the milestone.")
	target_date?: string                       @form(label="Target date", widget=line, help="Target date in YYYY-MM-DD format.")
	criteria:     string & strings.MinRunes(1) @form(label="Exit criteria", widget=area, help="Conditions that close the milestone.")
}

#Epic: {
	issue_type:          "Epic"
	project:             string & =~"^[A-Z][A-Z0-9_]{1,15}$"                         @form(label="Project", widget=line, help="Jira project key, for example ENG.")
	summary:             string & strings.MinRunes(1) & strings.MaxRunes(255)         @form(label="Summary", widget=line, help="One-line title of the epic.")
	business_goal:       string & strings.MinRunes(1)                                 @form(label="Business goal", widget=area, help="The business result that the epic gives.")
	problem_statement:   string & strings.MinRunes(1)                                 @form(label="Problem statement", widget=area, help="The problem that the epic solves.")
	in_scope:            [string & strings.MinRunes(1), ...string & strings.MinRunes(1)] @form(label="In scope", help="Work that the epic includes. Add one item or more.")
	out_of_scope:        [...string] | *[]                                            @form(label="Out of scope", help="Work that the epic does not include.")
	milestones:          [...#Milestone] | *[]                                        @form(label="Milestones", help="Checkpoints with a target date and exit criteria.")
	acceptance_criteria: [string & strings.MinRunes(1), ...string & strings.MinRunes(1)] @form(label="Acceptance criteria", help="Conditions that must be true to close the epic. Add one item or more.")
	dependencies:        [...string] | *[]                                            @form(label="Dependencies", help="Issues, teams, or systems that the epic needs.")
	labels:              [...string] | *[]                                            @form(label="Labels", help="Jira labels to add to the issue.")
	priority:            #Priority | *"Medium"                                        @form(label="Priority", help="Jira priority of the issue.")
	markdown_notes:      string | *""                                                 @form(label="Notes", widget=area, help="More notes in Markdown.")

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
