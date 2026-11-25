package templates

// The built-in CUE schemas. Each constant must agree with the file of the
// same name in the schemas directory. TestBuiltinSchemasMatchDisk examines this.

const epicSchemaSource = `package schemas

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
`

const storySchemaSource = `package schemas

import "strings"

#UserStory: {
	issue_type:          "Story"
	project:             string & =~"^[A-Z][A-Z0-9_]{1,15}$"                         @form(label="Project", widget=line, help="Jira project key, for example ENG.")
	summary:             string & strings.MinRunes(1) & strings.MaxRunes(255)         @form(label="Summary", widget=line, help="One-line title of the story.")
	as_a:                string & strings.MinRunes(1)                                 @form(label="As a", widget=line, help="The user role that wants the change.")
	i_want:              string & strings.MinRunes(1)                                 @form(label="I want", widget=area, help="The capability that the user wants.")
	so_that:             string & strings.MinRunes(1)                                 @form(label="So that", widget=area, help="The benefit to the user.")
	context:             string | *""                                                 @form(label="Context", widget=area, help="Background for the story in Markdown.")
	acceptance_criteria: [string & strings.MinRunes(1), ...string & strings.MinRunes(1)] @form(label="Acceptance criteria", help="Conditions that must be true to close the story. Add one item or more.")
	technical_notes:     string | *""                                                 @form(label="Technical notes", widget=area, help="Notes for the developers in Markdown.")
	epic_key:            string | *""                                                 @form(label="Epic key", widget=line, help="Key of the parent epic, for example ENG-12.")
	story_points:        number & >=0 | *0                                            @form(label="Story points", help="Estimate of the work size.")
	labels:              [...string] | *[]                                            @form(label="Labels", help="Jira labels to add to the issue.")
	priority:            "Highest" | "High" | "Medium" | "Low" | "Lowest" | *"Medium" @form(label="Priority", help="Jira priority of the issue.")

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
	project:              string & =~"^[A-Z][A-Z0-9_]{1,15}$"                         @form(label="Project", widget=line, help="Jira project key, for example ENG.")
	summary:              string & strings.MinRunes(1) & strings.MaxRunes(255)         @form(label="Summary", widget=line, help="One-line title of the task.")
	objective:            string & strings.MinRunes(1)                                 @form(label="Objective", widget=area, help="The result that the task gives.")
	implementation_steps: [string & strings.MinRunes(1), ...string & strings.MinRunes(1)] @form(label="Implementation steps", help="Steps to do the work. Add one step or more.")
	verification_steps:   [string & strings.MinRunes(1), ...string & strings.MinRunes(1)] @form(label="Verification steps", help="Steps to examine the work. Add one step or more.")
	parent_key:           string | *""                                                 @form(label="Parent key", widget=line, help="Key of the parent issue, for example ENG-12.")
	dependencies:         [...string] | *[]                                            @form(label="Dependencies", help="Issues, teams, or systems that the task needs.")
	labels:               [...string] | *[]                                            @form(label="Labels", help="Jira labels to add to the issue.")
	priority:             "Highest" | "High" | "Medium" | "Low" | "Lowest" | *"Medium" @form(label="Priority", help="Jira priority of the issue.")
	markdown_notes:       string | *""                                                 @form(label="Notes", widget=area, help="More notes in Markdown.")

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
	owner?: string                       @form(label="Owner", widget=line, help="Person or team that owns the item.")
	item:   string & strings.MinRunes(1) @form(label="Item", widget=line, help="The work to do.")
	done:   bool | *false                @form(label="Done", help="Set when the item is complete.")
}

#Comment: {
	issue_type:   ""
	kind:         "status-update" | "review-feedback" | "blocker" | "resolution" | "general" | *"general" @form(label="Kind", help="Type of comment. A blocker or a resolution adds a callout.")
	summary:      string & strings.MinRunes(1) & strings.MaxRunes(255)                                   @form(label="Summary", widget=line, help="One-line headline of the comment.")
	details:      string & strings.MinRunes(1)                                                           @form(label="Details", widget=area, help="Body of the comment in Markdown.")
	action_items: [...#ActionItem] | *[]                                                                 @form(label="Action items", help="Tasks with an optional owner.")
	references:   [...string] | *[]                                                                      @form(label="References", help="Issue keys or links that relate to the comment.")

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
