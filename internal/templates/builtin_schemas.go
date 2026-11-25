package templates

const epicSchemaSource = `package schemas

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
`

const storySchemaSource = `package schemas

import "strings"

#UserStory: {
	issue_type:          "Story"
	project:             string & =~"^[A-Z][A-Z0-9_]{1,15}$"
	summary:             string & strings.MinRunes(1) & strings.MaxRunes(255)
	as_a:                string & strings.MinRunes(1)
	i_want:              string & strings.MinRunes(1)
	so_that:             string & strings.MinRunes(1)
	context:             string | *""
	acceptance_criteria: [string & strings.MinRunes(1), ...string & strings.MinRunes(1)]
	technical_notes:     string | *""
	epic_key:            string | *""
	story_points:        number & >=0 | *0
	labels:              [...string] | *[]
	priority:            "Highest" | "High" | "Medium" | "Low" | "Lowest" | *"Medium"

	_acLines: strings.Join([for c in acceptance_criteria {"- [ ] \(c)"}], "\n")

	_sections: [
		"## User Story\n\n**As a** \(as_a), **I want** \(i_want), **so that** \(so_that).",
		if context != "" {
			"## Context\n\n\(context)"
		},
		"## Acceptance Criteria\n\n\(_acLines)",
		if technical_notes != "" {
			"## Technical Notes\n\n\(technical_notes)"
		},
	]

	markdown: strings.Join(_sections, "\n\n")
}
`

const taskSchemaSource = `package schemas

import "strings"

#Task: {
	issue_type:           "Task"
	project:              string & =~"^[A-Z][A-Z0-9_]{1,15}$"
	summary:              string & strings.MinRunes(1) & strings.MaxRunes(255)
	objective:            string & strings.MinRunes(1)
	implementation_steps: [string & strings.MinRunes(1), ...string & strings.MinRunes(1)]
	verification_steps:   [string & strings.MinRunes(1), ...string & strings.MinRunes(1)]
	parent_key:           string | *""
	dependencies:         [...string] | *[]
	labels:               [...string] | *[]
	priority:             "Highest" | "High" | "Medium" | "Low" | "Lowest" | *"Medium"
	markdown_notes:       string | *""

	_implLines: strings.Join([for s in implementation_steps {"- [ ] \(s)"}], "\n")
	_verifyLines: strings.Join([for s in verification_steps {"- [ ] \(s)"}], "\n")
	_depLines: strings.Join([for d in dependencies {"- \(d)"}], "\n")

	_sections: [
		"## Objective\n\n\(objective)",
		"## Steps\n\n\(_implLines)",
		"## Verification\n\n\(_verifyLines)",
		if len(dependencies) > 0 {
			"## Dependencies\n\n\(_depLines)"
		},
		if markdown_notes != "" {
			"## Notes\n\n\(markdown_notes)"
		},
	]

	markdown: strings.Join(_sections, "\n\n")
}
`

const commentSchemaSource = `package schemas

import "strings"

#ActionItem: {
	owner?: string
	item:   string & strings.MinRunes(1)
	done:   bool | *false
}

#Comment: {
	issue_type:   ""
	kind:         "status-update" | "review-feedback" | "blocker" | "resolution" | "general" | *"general"
	summary:      string & strings.MinRunes(1) & strings.MaxRunes(255)
	details:      string & strings.MinRunes(1)
	action_items: [...#ActionItem] | *[]
	references:   [...string] | *[]

	_actionLines: strings.Join([for a in action_items {
		_box: [if a.done {"x"}, " "][0]
		if a.owner != _|_ {
			"- [\(_box)] **\(a.owner):** \(a.item)"
		}
		if a.owner == _|_ {
			"- [\(_box)] \(a.item)"
		}
	}], "\n")

	_refLines: strings.Join([for r in references {"- \(r)"}], "\n")

	_header: [
		if kind == "blocker" {"> [!WARNING]\n> **Blocker:** \(summary)"},
		if kind == "resolution" {"> [!TIP]\n> **Resolution:** \(summary)"},
		"### \(summary)",
	][0]

	_sections: [
		_header,
		details,
		if len(action_items) > 0 {
			"#### Action Items\n\n\(_actionLines)"
		},
		if len(references) > 0 {
			"#### References\n\n\(_refLines)"
		},
	]

	markdown: strings.Join(_sections, "\n\n")
}
`
