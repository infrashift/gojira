package markup

import (
	"encoding/json"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestMarkdownToADFAndBack(t *testing.T) {
	md := strings.Join([]string{
		"## Overview",
		"",
		"Use **bold**, *italic*, ~~old~~, `code`, and [docs](https://example.test).",
		"",
		"- [x] Done step",
		"- [ ] Next step",
		"",
		"- Bullet one",
		"- Bullet two",
		"",
		"1. First",
		"2. Second",
		"",
		"> [!WARNING]",
		"> Watch rate limits.",
		"",
		"```go",
		"fmt.Println(\"hi\")",
		"```",
		"",
		"| Field | Value |",
		"| --- | --- |",
		"| Env | Prod |",
		"",
		"---",
	}, "\n")

	doc := MarkdownToADF(md)
	if doc.Type != "doc" || doc.Version != 1 {
		t.Fatalf("unexpected ADF root: %+v", doc)
	}
	raw, err := EncodeADF(doc)
	if err != nil {
		t.Fatalf("EncodeADF failed: %v", err)
	}
	decoded, err := DecodeADF(raw)
	if err != nil {
		t.Fatalf("DecodeADF failed: %v", err)
	}
	rendered := ADFToMarkdown(decoded)
	wants := []string{
		"## Overview",
		"**bold**",
		"*italic*",
		"~~old~~",
		"`code`",
		"[docs](https://example.test)",
		"- [x] Done step",
		"- [ ] Next step",
		"- Bullet one",
		"1. First",
		"> [!WARNING]",
		"```go",
		"| Field | Value |",
		"---",
	}
	for _, want := range wants {
		if !strings.Contains(rendered, want) {
			t.Fatalf("ADFToMarkdown missing %q in:\n%s", want, rendered)
		}
	}
}

func TestRawADFToMarkdownHandlesV3AndV2(t *testing.T) {
	adfJSON, err := EncodeADF(MarkdownToADF("# Cloud Ticket\n\nBody text"))
	if err != nil {
		t.Fatalf("EncodeADF failed: %v", err)
	}
	gotV3 := RawADFToMarkdown(json.RawMessage(adfJSON))
	if !strings.Contains(gotV3, "# Cloud Ticket") || !strings.Contains(gotV3, "Body text") {
		t.Fatalf("RawADFToMarkdown v3 = %q", gotV3)
	}

	v2JSON, err := json.Marshal("h2. Server Ticket\n\n* item one")
	if err != nil {
		t.Fatalf("Marshal failed: %v", err)
	}
	gotV2 := RawADFToMarkdown(json.RawMessage(v2JSON))
	if !strings.Contains(gotV2, "## Server Ticket") || !strings.Contains(gotV2, "- item one") {
		t.Fatalf("RawADFToMarkdown v2 = %q", gotV2)
	}
}

func TestMarkdownToWikiAndBack(t *testing.T) {
	md := "# Title\n\nUse **bold** and `code` with [Jira](https://jira.test).\n\n- Alpha\n1. One\n\n```go\nx := 1\n```"
	wiki := MarkdownToWiki(md)
	wants := []string{"h1. Title", "*bold*", "{{code}}", "[Jira|https://jira.test]", "* Alpha", "# One", "{code:go}", "{code}"}
	for _, w := range wants {
		if !strings.Contains(wiki, w) {
			t.Fatalf("MarkdownToWiki missing %q in:\n%s", w, wiki)
		}
	}
	back := WikiToMarkdown(wiki)
	if !strings.Contains(back, "# Title") || !strings.Contains(back, "```go") || !strings.Contains(back, "`code`") {
		t.Fatalf("WikiToMarkdown unexpected output:\n%s", back)
	}
}

func TestDecodeADFRejectsInvalid(t *testing.T) {
	if _, err := DecodeADF([]byte(`{"type":"paragraph","version":1}`)); err == nil {
		t.Fatal("expected error for wrong root type")
	}
	if _, err := DecodeADF([]byte(`{"type":"doc","version":2}`)); err == nil {
		t.Fatal("expected error for wrong version")
	}
}

// allNodes returns every node in doc. It uses an explicit stack.
func allNodes(doc Document) []Node {
	var out []Node
	stack := make([]Node, 0, len(doc.Content))
	for k := len(doc.Content) - 1; k >= 0; k-- {
		stack = append(stack, doc.Content[k])
	}
	for len(stack) > 0 {
		n := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		out = append(out, n)
		for k := len(n.Content) - 1; k >= 0; k-- {
			stack = append(stack, n.Content[k])
		}
	}
	return out
}

func emptyTextFound(doc Document) bool {
	for _, n := range allNodes(doc) {
		if n.Type == "text" && n.Text == "" {
			return true
		}
	}
	return false
}

func requireNoEmptyText(t *testing.T, doc Document) {
	t.Helper()
	if emptyTextFound(doc) {
		raw, err := EncodeADF(doc)
		t.Fatalf("ADF holds an empty text node: %s (%v)", raw, err)
	}
}

func firstOfType(doc Document, typ string) (Node, bool) {
	for _, n := range allNodes(doc) {
		if n.Type == typ {
			return n, true
		}
	}
	return Node{}, false
}

// inlineSig writes a short signature such as "strong+em(text)" for each inline node.
func inlineSig(nodes []Node) string {
	parts := make([]string, 0, len(nodes))
	for _, n := range nodes {
		if n.Type != "text" {
			parts = append(parts, n.Type)
			continue
		}
		marks := make([]string, 0, len(n.Marks))
		for _, m := range n.Marks {
			marks = append(marks, m.Type)
		}
		parts = append(parts, strings.Join(marks, "+")+"("+n.Text+")")
	}
	return strings.Join(parts, " ")
}

func TestMarkdownToADFNeverEmitsEmptyText(t *testing.T) {
	inputs := []string{
		"", "   ", "> [!NOTE]", ">", "- ", "-", "- [ ] ", "- [ ]", "1.", "#", "**", "``", "`` ``",
		"```\n```", "~~~\n~~~", "| a | b |\n| --- | --- |\n|  |  |", "[](x)", "a  \n", "\\",
	}
	for _, in := range inputs {
		doc := MarkdownToADF(in)
		requireNoEmptyText(t, doc)
		if _, err := EncodeADF(doc); err != nil {
			t.Fatalf("EncodeADF(%q) failed: %v", in, err)
		}
	}
}

func TestEmptyBlocksKeepValidShape(t *testing.T) {
	cell, ok := firstOfType(MarkdownToADF("| a | b |\n| --- | --- |\n|  | x |"), "tableCell")
	if !ok || len(cell.Content) != 1 || cell.Content[0].Type != "paragraph" || len(cell.Content[0].Content) != 0 {
		t.Fatalf("empty cell = %+v, want one empty paragraph", cell)
	}
	panel, ok := firstOfType(MarkdownToADF("> [!NOTE]"), "panel")
	if !ok || len(panel.Content) != 1 || panel.Content[0].Type != "paragraph" || len(panel.Content[0].Content) != 0 {
		t.Fatalf("empty panel = %+v, want one empty paragraph", panel)
	}
	code, ok := firstOfType(MarkdownToADF("```go\n```"), "codeBlock")
	if !ok || len(code.Content) != 0 || code.Attrs["language"] != "go" {
		t.Fatalf("empty code block = %+v, want no content", code)
	}
	raw, err := EncodeADF(MarkdownToADF("```\n```"))
	if err != nil || strings.Contains(string(raw), `"text":""`) {
		t.Fatalf("empty code block JSON = %s (%v)", raw, err)
	}
}

func TestTaskLocalIDsAreUniquePerDocument(t *testing.T) {
	doc := MarkdownToADF("- [ ] a\n- [x] b\n\nText\n\n- [ ] c\n  - [ ] d\n\n> [!TIP]\n> - [ ] e")
	seen := map[string]bool{}
	count := 0
	for _, n := range allNodes(doc) {
		id, ok := n.Attrs["localId"].(string)
		if !ok {
			continue
		}
		if seen[id] {
			t.Fatalf("duplicate localId %q", id)
		}
		seen[id] = true
		count++
	}
	if count != 9 {
		t.Fatalf("localId count = %d, want 9 (4 lists and 5 items)", count)
	}
}

func TestMarkdownInlineSyntax(t *testing.T) {
	cases := []struct{ in, want string }{
		{"_em_ and __strong__", "em(em) ( and ) strong(strong)"},
		{`\*a\* stays`, "(*a* stays)"},
		{"snake_case_name", "(snake_case_name)"},
		{"**b *c* d**", "strong(b ) strong+em(c) strong( d)"},
		{"a  \nb\\\nc", "(a) hardBreak (b) hardBreak (c)"},
		{"`a|b` and ``a`b``", "code(a|b) ( and ) code(a`b)"},
		{"[x **y**](http://u.test)", "link(x ) link+strong(y)"},
		{"~~s~~ ~ ~", "strike(s) ( ~ ~)"},
		{"2*3 and * b", "(2*3 and * b)"},
		{"[`c`](http://u.test)", "code+link(c)"},
	}
	for _, tc := range cases {
		doc := MarkdownToADF(tc.in)
		if len(doc.Content) != 1 || doc.Content[0].Type != "paragraph" {
			t.Fatalf("MarkdownToADF(%q) = %+v, want one paragraph", tc.in, doc.Content)
		}
		if got := inlineSig(doc.Content[0].Content); got != tc.want {
			t.Fatalf("MarkdownToADF(%q) inlines = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestMarkdownBlockSyntax(t *testing.T) {
	doc := MarkdownToADF("- a\n  - b\n    1. c\n- d\n\n~~~py\nprint(1)\n~~~\n\n| h |\n| --- |\n| x \\| y |")
	if len(doc.Content) != 3 {
		t.Fatalf("block count = %d, want 3", len(doc.Content))
	}
	list := doc.Content[0]
	inner := list.Content[0].Content[1]
	if list.Type != "bulletList" || len(list.Content) != 2 || inner.Type != "bulletList" {
		t.Fatalf("nested list = %+v", list)
	}
	if deepest := inner.Content[0].Content[1]; deepest.Type != "orderedList" {
		t.Fatalf("third level = %+v, want orderedList", deepest)
	}
	code := doc.Content[1]
	if code.Type != "codeBlock" || code.Attrs["language"] != "py" || code.Content[0].Text != "print(1)" {
		t.Fatalf("tilde fence = %+v", code)
	}
	cell := doc.Content[2].Content[1].Content[0].Content[0]
	if got := inlineSig(cell.Content); got != "(x | y)" {
		t.Fatalf("escaped pipe cell = %q", got)
	}
}

func TestNestedListDepthIsBounded(t *testing.T) {
	doc := MarkdownToADF("- 1\n  - 2\n    - 3\n      - 4\n        - 5\n          - 6")
	type frame struct {
		n     Node
		depth int
	}
	stack := []frame{{n: doc.Content[0], depth: 1}}
	deepest := 0
	for len(stack) > 0 {
		f := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		deepest = max(deepest, f.depth)
		for _, c := range f.n.Content {
			d := f.depth
			if c.Type == "bulletList" {
				d++
			}
			stack = append(stack, frame{n: c, depth: d})
		}
	}
	if deepest != maxListDepth {
		t.Fatalf("list depth = %d, want %d", deepest, maxListDepth)
	}
	requireNoEmptyText(t, doc)
}

func TestMarkdownRoundTrip(t *testing.T) {
	cases := []string{
		"- a\n  - b\n    - c\n- d",
		"1. one\n2. two\n   - sub\n3. three",
		"3. start\n4. next",
		"| Field | Value |\n| --- | --- |\n| Env | Prod |\n|  | a \\| b |\n| x<br>y | `code` |",
		"- [ ] one\n  - [x] nested\n- [x] two",
		"```go\nfmt.Println(\"hi\")\n```",
		"````\n```\ninner\n```\n````",
		"```\n```",
		"> [!NOTE]\n> Body text.",
		"> [!WARNING]\n> - a\n> - b",
		"> [!TIP]",
		"> quote line\n>\n> second para",
		"*em* **strong** ~~gone~~ `code` [docs](https://example.test)",
		"\\*not em\\* and snake_case\\_ and \\_x",
		"line one  \nline two",
		"## Title",
		"Intro\n\n- item\n\n  more\n\n  ```sh\n  ls\n  ```\n- next",
		"\\- not a list\n\n1\\. not ordered\n\n\\# not a heading",
		"- a\n\n* b\n\n- c",
		"1. a\n\n1) b",
		"-\n  - nested",
		"a  \n\\\nb",
		"## Ends with \\#",
	}
	for _, md := range cases {
		doc := MarkdownToADF(md)
		requireNoEmptyText(t, doc)
		raw, err := EncodeADF(doc)
		if err != nil {
			t.Fatalf("EncodeADF failed: %v", err)
		}
		decoded, err := DecodeADF(raw)
		if err != nil {
			t.Fatalf("DecodeADF failed: %v", err)
		}
		if got := ADFToMarkdown(decoded); got != md {
			t.Fatalf("round trip changed Markdown\n--- in:\n%s\n--- out:\n%s\n--- adf: %s", md, got, raw)
		}
	}
}

const richADF = `{"version":1,"type":"doc","content":[
 {"type":"bulletList","content":[{"type":"listItem","content":[
  {"type":"paragraph","content":[{"type":"text","text":"parent"}]},
  {"type":"bulletList","content":[{"type":"listItem","content":[{"type":"paragraph","content":[{"type":"text","text":"child"}]}]}]},
  {"type":"codeBlock","attrs":{"language":"go"},"content":[{"type":"text","text":"x := 1"}]}]}]},
 {"type":"blockquote","content":[{"type":"paragraph","content":[{"type":"text","text":"q"}]},
  {"type":"orderedList","content":[{"type":"listItem","content":[{"type":"paragraph","content":[{"type":"text","text":"one"}]}]}]}]},
 {"type":"panel","attrs":{"panelType":"warning"},"content":[
  {"type":"heading","attrs":{"level":3},"content":[{"type":"text","text":"Head"}]},
  {"type":"bulletList","content":[{"type":"listItem","content":[{"type":"paragraph","content":[{"type":"text","text":"p1"}]}]}]}]},
 {"type":"expand","attrs":{"title":"More"},"content":[{"type":"paragraph","content":[{"type":"text","text":"hidden"}]}]},
 {"type":"paragraph","content":[
  {"type":"emoji","attrs":{"shortName":":smile:","text":"😄"}},{"type":"text","text":" "},
  {"type":"emoji","attrs":{"shortName":":tada:"}},{"type":"text","text":" "},
  {"type":"date","attrs":{"timestamp":"1582156800000"}},{"type":"text","text":" "},
  {"type":"mention","attrs":{"id":"abc","text":"@Ada"}},{"type":"text","text":" "},
  {"type":"inlineCard","attrs":{"url":"https://x.test/a"}},{"type":"text","text":" "},
  {"type":"status","attrs":{"text":"in progress","color":"blue"}}]},
 {"type":"mediaSingle","content":[{"type":"media","attrs":{"id":"1","type":"file"}}]},
 {"type":"table","content":[
  {"type":"tableRow","content":[{"type":"tableHeader","content":[{"type":"paragraph","content":[{"type":"text","text":"H"}]}]}]},
  {"type":"tableRow","content":[{"type":"tableCell","content":[
   {"type":"paragraph","content":[{"type":"text","text":"a|b"},{"type":"hardBreak"},{"type":"text","text":"c"}]},
   {"type":"bulletList","content":[{"type":"listItem","content":[{"type":"paragraph","content":[{"type":"text","text":"li"}]}]}]}]}]}]},
 {"type":"codeBlock","content":[{"type":"text","text":"a\n` + "```" + `\nb"}]},
 {"type":"unknownThing","content":[{"type":"paragraph","content":[{"type":"text","text":"kept"}]}]}
]}`

func TestADFToMarkdownRendersRichNodes(t *testing.T) {
	want := strings.Join([]string{
		"- parent", "  - child", "", "  ```go", "  x := 1", "  ```", "",
		"> q", ">", "> 1. one", "",
		"> [!WARNING]", "> ### Head", ">", "> - p1", "",
		"**More**", "", "hidden", "",
		"😄 :tada: 2020-02-20 @Ada [https://x.test/a](https://x.test/a) [IN PROGRESS]", "",
		"[attachment]", "",
		"| H |", "| --- |", "| a\\|b<br>c<br>li |", "",
		"````", "a", "```", "b", "````", "",
		"kept",
	}, "\n")
	md, lossy, err := ADFToMarkdownReport(json.RawMessage(richADF))
	if err != nil {
		t.Fatalf("ADFToMarkdownReport failed: %v", err)
	}
	if md != want {
		t.Fatalf("ADFToMarkdownReport output\n--- got:\n%s\n--- want:\n%s", md, want)
	}
	got := strings.Join(lossy, ",")
	for _, name := range []string{"date", "emoji", "expand", "inlineCard", "mediaSingle", "mention", "status", "tableCell:bulletList", "unknownThing"} {
		if !strings.Contains(","+got+",", ","+name+",") {
			t.Fatalf("lossy list %q does not hold %q", got, name)
		}
	}
	if RawADFToMarkdown(json.RawMessage(richADF)) != md {
		t.Fatal("RawADFToMarkdown must match ADFToMarkdownReport")
	}
}

func TestADFToMarkdownReportErrors(t *testing.T) {
	bad := []string{`{"type":"paragraph","version":1}`, `{"type":"doc"`, `"unterminated`, `[1,2]`}
	for _, in := range bad {
		md, _, err := ADFToMarkdownReport(json.RawMessage(in))
		if err == nil || md != "" {
			t.Fatalf("ADFToMarkdownReport(%s) = %q, %v; want an error", in, md, err)
		}
		if RawADFToMarkdown(json.RawMessage(in)) != "" {
			t.Fatalf("RawADFToMarkdown(%s) must return an empty string", in)
		}
	}
	for _, in := range []string{"", "null", "  "} {
		md, lossy, err := ADFToMarkdownReport(json.RawMessage(in))
		if err != nil || md != "" || lossy != nil {
			t.Fatalf("ADFToMarkdownReport(%q) = %q, %v, %v", in, md, lossy, err)
		}
	}
	md, lossy, err := ADFToMarkdownReport(json.RawMessage(`"h1. Wiki"`))
	if err != nil || md != "# Wiki" || lossy != nil {
		t.Fatalf("wiki string = %q, %v, %v", md, lossy, err)
	}
}

func TestMarksDegradeGracefully(t *testing.T) {
	marks := make([]Mark, 0, 24)
	for k := 0; k < 20; k++ {
		marks = append(marks, Mark{Type: "strong"})
	}
	marks = append(marks, Mark{Type: "underline"})
	doc := NewDocument([]Node{
		{Type: "paragraph", Content: []Node{{Type: "text", Text: "x", Marks: marks}}},
		{Type: "paragraph", Content: []Node{{Type: "text", Text: " pad ", Marks: []Mark{{Type: "strong"}, {Type: "underline"}}}}},
	})
	res := renderDocument(doc)
	if res.text != "**x**\n\n**pad**" {
		t.Fatalf("marked text = %q", res.text)
	}
	if got := strings.Join(res.lossy, ","); got != "mark:underline,marks:limit" {
		t.Fatalf("lossy = %q", got)
	}
}

func TestParseInlinesTruncatesOnRuneBoundary(t *testing.T) {
	for _, prefix := range []string{"", "a", "ab", "abc"} {
		nodes := parseInlines(prefix + strings.Repeat("é€", maxLineChars))
		if len(nodes) != 1 {
			t.Fatalf("node count = %d, want 1", len(nodes))
		}
		text := nodes[0].Text
		if !utf8.ValidString(text) || len(text) > maxLineChars || len(text) < maxLineChars-3 {
			t.Fatalf("truncated text is not valid UTF-8 or has length %d", len(text))
		}
	}
}

func TestWikiToMarkdownConstructs(t *testing.T) {
	cases := []struct{ in, want string }{
		{"*bold* and _em_ in snake_case_name", "**bold** and *em* in snake_case_name"},
		{"see [Docs|https://d.test] and [https://e.test]", "see [Docs](https://d.test) and [https://e.test](https://e.test)"},
		{"a * b * c", "a * b * c"},
		{"||H1||H2||\n|a|b|", "| H1 | H2 |\n| --- | --- |\n| a | b |"},
		{"|[x|https://u.test]|{{a|b}}|", "| [x](https://u.test) | `a\\|b` |\n| --- | --- |"},
		{"{noformat}\n*raw*\n{noformat}", "```\n*raw*\n```"},
		{"{quote}\nquoted *b*\n{quote}", "> quoted **b**"},
		{"{panel:title=Heads up|borderStyle=solid}\nbody\n{panel}", "> [!NOTE]\n> **Heads up**\n> body"},
		{"{code:title=Main.java}\nint x;\n{code}", "```\nint x;\n```"},
		{"{code:lang=go}\nx := 1\n{code}", "```go\nx := 1\n```"},
		{"{code:java|title=A}\nint y;\n{code}", "```java\nint y;\n```"},
		{"{code}\n```\n{code}", "````\n```\n````"},
		{"{info}\nnote\n{info}", "> [!NOTE]\n> note"},
		{"{warning}Careful{warning}", "> [!WARNING]\n> Careful"},
		{"* top\n** nested\n# one\n#* mixed", "- top\n  - nested\n1. one\n   - mixed"},
		{"* (/) done\n* ( ) todo", "- [x] done\n- [ ] todo"},
		{"h2. *Title*", "## **Title**"},
	}
	for _, tc := range cases {
		if got := WikiToMarkdown(tc.in); got != tc.want {
			t.Fatalf("WikiToMarkdown(%q)\n--- got:\n%s\n--- want:\n%s", tc.in, got, tc.want)
		}
	}
}

func TestMarkdownToWikiAlerts(t *testing.T) {
	cases := []struct{ in, want string }{
		{"> [!NOTE]\n> Info body", "{info}\nInfo body\n{info}"},
		{"> [!WARNING]\n> careful", "{warning}\ncareful\n{warning}"},
		{"> [!TIP]\n> try **it**", "{tip}\ntry *it*\n{tip}"},
		{"> single", "bq. single"},
		{"~~~go\nx\n~~~", "{code:go}\nx\n{code}"},
		{"| a | b |\n| --- | --- |\n| **x** | y |", "||a||b||\n|*x*|y|"},
	}
	for _, tc := range cases {
		if got := MarkdownToWiki(tc.in); got != tc.want {
			t.Fatalf("MarkdownToWiki(%q)\n--- got:\n%s\n--- want:\n%s", tc.in, got, tc.want)
		}
	}
	back := WikiToMarkdown(MarkdownToWiki("> [!TIP]\n> try it"))
	if back != "> [!TIP]\n> try it" {
		t.Fatalf("alert wiki round trip = %q", back)
	}
}

func FuzzMarkdownToADF(f *testing.F) {
	seeds := []string{
		"# T\n\n- a\n  - b\n\n> [!NOTE]\n> x", "| a |\n| --- |\n|  |", "```\n```", "~~~go\n~~~",
		"**a *b* c** _d_ __e__ \\*f\\*", "- [ ] a\n  - [x] b", "1. a\n   1. b", "a  \nb\\\nc",
		"> q\n>\n> - l", "[x](y) `z` ~~w~~", "\t- tab\n\t\t- tab2", "\f> odd", "-\n*\n+\n1.",
	}
	for _, s := range seeds {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, md string) {
		doc := MarkdownToADF(md)
		requireNoEmptyText(t, doc)
		if _, err := EncodeADF(doc); err != nil {
			t.Fatalf("EncodeADF failed: %v", err)
		}
		back := ADFToMarkdown(doc)
		requireNoEmptyText(t, MarkdownToADF(back))
		if wiki := MarkdownToWiki(md); len(wiki) > 8*len(md)+64 {
			t.Fatalf("wiki output grew too much: %d bytes from %d", len(wiki), len(md))
		}
	})
}

func FuzzRawADFToMarkdown(f *testing.F) {
	f.Add(richADF)
	f.Add(`{"version":1,"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"x","marks":[{"type":"em"},{"type":"link","attrs":{"href":"u"}}]}]}]}`)
	f.Add(`{"version":1,"type":"doc","content":[{"type":"taskList","content":[{"type":"taskItem","attrs":{"state":"DONE"},"content":[{"type":"text","text":"t"}]},{"type":"taskList","content":[]}]}]}`)
	f.Add(`{"version":1,"type":"doc","content":[{"type":"date","attrs":{"timestamp":1e300}},{"type":"heading","attrs":{"level":99}}]}`)
	f.Add(`"h1. wiki *b*"`)
	f.Add(`null`)
	f.Fuzz(func(t *testing.T, raw string) {
		md, lossy, err := ADFToMarkdownReport(json.RawMessage(raw))
		if err != nil && md != "" {
			t.Fatalf("error result must have empty Markdown: %v", err)
		}
		if len(lossy) > maxLossy {
			t.Fatalf("lossy list too long: %d", len(lossy))
		}
		if RawADFToMarkdown(json.RawMessage(raw)) != md {
			t.Fatal("RawADFToMarkdown must match ADFToMarkdownReport")
		}
		requireNoEmptyText(t, MarkdownToADF(md))
	})
}

func FuzzWikiToMarkdown(f *testing.F) {
	seeds := []string{
		"h1. T\n* a\n** b\n# c", "||a||b||\n|[x|u]|{{y|z}}|", "{code:title=x|lang=go}\na\n{code}",
		"{noformat}\nx", "{panel:title=T}\nb\n{panel}", "{quote}q{quote}", "*b* _e_ [~user]", "{info}\n{info}",
	}
	for _, s := range seeds {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, wiki string) {
		md := WikiToMarkdown(wiki)
		requireNoEmptyText(t, MarkdownToADF(md))
	})
}
