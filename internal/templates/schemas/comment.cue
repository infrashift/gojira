package schemas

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
