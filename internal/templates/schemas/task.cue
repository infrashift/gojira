package schemas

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
