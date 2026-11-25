package schemas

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
