package schemas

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
