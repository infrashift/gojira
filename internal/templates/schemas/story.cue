package schemas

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
