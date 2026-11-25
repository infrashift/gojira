package schemas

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
