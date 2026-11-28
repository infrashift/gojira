package markup

import (
	"bytes"
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/infrashift/gojira/jiraclient/internal/assert"
)

// renderKind is the type of one render task.
type renderKind uint8

const (
	taskNode renderKind = iota
	taskSep
	taskLine
)

// sepMode tells which separator goes between sibling blocks.
type sepMode uint8

const (
	sepBlank sepMode = iota
	sepItem
	sepNone
)

// renderTask is one unit of work on the render stack.
// first is the prefix of the first output line. rest is the prefix of all other lines.
type renderTask struct {
	node  Node
	first string
	rest  string
	text  string
	kind  renderKind
	depth int
	alt   bool
}

// mdRenderer converts an ADF tree to Markdown with an explicit stack and no recursion.
type mdRenderer struct {
	lines  []string
	stack  []renderTask
	lossy  map[string]struct{}
	budget int
}

// mdResult is the Markdown text and the sorted list of lossy ADF types.
type mdResult struct {
	text  string
	lossy []string
}

const maxOutLines = maxLines * 4

// ADFToMarkdown renders an ADF v1 Document as clean Markdown.
func ADFToMarkdown(doc Document) string {
	assert.That(maxNodes > 0, "maxNodes must stay positive")
	res := renderDocument(doc)
	assert.That(len(res.lossy) <= maxLossy, "lossy list must stay bounded")
	return res.text
}

// RawADFToMarkdown decodes a Jira REST v3 ADF object or REST v2 string into Markdown.
// It returns an empty string when the payload does not decode.
func RawADFToMarkdown(raw json.RawMessage) string {
	assert.That(maxNodes > 0, "maxNodes must stay positive")
	md, lossy, err := ADFToMarkdownReport(raw)
	if err != nil {
		return ""
	}
	assert.That(len(lossy) <= maxLossy, "lossy list must stay bounded")
	return md
}

// ADFToMarkdownReport decodes a Jira REST v3 ADF object or REST v2 wiki string into Markdown.
// It returns the decode error. lossy lists the ADF node and mark types that Markdown
// cannot show without loss, for example unknown types and types that become placeholders.
func ADFToMarkdownReport(raw json.RawMessage) (md string, lossy []string, err error) {
	assert.That(maxNodes > 0, "maxNodes must stay positive")
	tr := bytes.TrimSpace(raw)
	if len(tr) == 0 || string(tr) == "null" {
		return "", nil, nil
	}
	if tr[0] == '"' {
		var s string
		if uerr := json.Unmarshal(tr, &s); uerr != nil {
			return "", nil, fmt.Errorf("%w: %w", errBadADF, uerr)
		}
		return WikiToMarkdown(s), nil, nil
	}
	doc, derr := DecodeADF(tr)
	if derr != nil {
		return "", nil, derr
	}
	res := renderDocument(doc)
	assert.That(len(res.lossy) <= maxLossy, "lossy list must stay bounded")
	return res.text, res.lossy, nil
}

func renderDocument(doc Document) mdResult {
	assert.That(maxNodes > 0, "maxNodes must stay positive")
	r := &mdRenderer{lossy: map[string]struct{}{}, budget: maxNodes}
	r.pushChildren(doc.Content, "", "", 0, sepBlank)
	maxSteps := maxNodes * 4
	for step := 0; step < maxSteps && len(r.stack) > 0; step++ {
		t := r.stack[len(r.stack)-1]
		r.stack = r.stack[:len(r.stack)-1]
		r.run(t)
	}
	if len(r.stack) > 0 {
		r.addLossy("truncated")
	}
	res := mdResult{text: strings.Join(r.lines, "\n"), lossy: r.lossyList()}
	assert.That(len(r.lines) <= maxOutLines, "output lines must stay bounded")
	return res
}

func (r *mdRenderer) run(t renderTask) {
	assert.That(t.kind <= taskLine, "render task kind must stay valid")
	switch t.kind {
	case taskSep:
		r.emitLine(strings.TrimRight(t.rest, " "))
	case taskLine:
		r.emitBlock(t.first, t.rest, t.text)
	default:
		r.renderNode(t)
	}
	assert.That(len(r.lines) <= maxOutLines, "output lines must stay bounded")
}

func (r *mdRenderer) renderNode(t renderTask) {
	assert.That(t.kind == taskNode, "task must hold a node")
	n := t.node
	if t.depth > maxRenderDepth {
		r.addLossy("depth")
		return
	}
	r.noteBlockMarks(n)
	switch n.Type {
	case "paragraph":
		r.emitBlock(t.first, t.rest, r.paragraphText(n.Content))
	case "heading":
		r.emitBlock(t.first, t.rest, r.headingText(n))
	case "codeBlock":
		r.emitBlock(t.first, t.rest, codeBlockText(n))
	case "rule":
		r.emitBlock(t.first, t.rest, "---")
	case "table":
		r.renderTable(t)
	case "blockquote":
		r.renderQuote(t)
	case "panel":
		r.renderPanel(t)
	case "bulletList", "orderedList":
		r.renderList(t)
	case "taskList", "decisionList":
		r.renderTaskList(t)
	case "listItem", "taskItem", "decisionItem":
		r.renderItem(t)
	case "expand", "nestedExpand":
		r.renderExpand(t)
	default:
		r.renderOther(t)
	}
	assert.That(t.depth <= maxRenderDepth, "render depth must stay bounded")
}

// noteBlockMarks records marks on block nodes as lossy.
func (r *mdRenderer) noteBlockMarks(n Node) {
	assert.That(maxMarks > 0, "maxMarks must stay positive")
	if n.Type == "text" {
		return
	}
	limit := min(len(n.Marks), maxMarks)
	for k := 0; k < limit; k++ {
		r.addLossy("mark:" + n.Marks[k].Type)
	}
	assert.That(limit <= maxMarks, "block mark loop must stay bounded")
}

// pushChildren pushes the non-empty children of a container in reverse order.
// It returns the number of pushed children.
func (r *mdRenderer) pushChildren(children []Node, first, rest string, depth int, mode sepMode) int {
	assert.That(mode <= sepNone, "separator mode must stay valid")
	kept := r.keepChildren(children)
	alt := altMarkers(kept)
	for k := len(kept) - 1; k >= 0; k-- {
		prefix := rest
		if k == 0 {
			prefix = first
		}
		r.stack = append(r.stack, renderTask{node: kept[k], first: prefix, rest: rest, depth: depth, alt: alt[k]})
		if k > 0 && needSep(mode, kept[k]) {
			r.stack = append(r.stack, renderTask{kind: taskSep, rest: rest})
		}
	}
	assert.That(len(kept) <= len(children), "kept children must not exceed children")
	return len(kept)
}

// altMarkers marks each list that follows a sibling list of the same type.
// Such a list uses a different marker character, so that Markdown keeps the two lists apart.
func altMarkers(nodes []Node) []bool {
	assert.That(maxNodes > 0, "maxNodes must stay positive")
	alt := make([]bool, len(nodes))
	for k := 1; k < len(nodes); k++ {
		same := nodes[k].Type == nodes[k-1].Type
		alt[k] = same && (nodes[k].Type == "bulletList" || nodes[k].Type == "orderedList") && !alt[k-1]
	}
	assert.That(len(alt) == len(nodes), "marker flags must match nodes")
	return alt
}

// keepChildren drops empty paragraphs and applies the node budget.
func (r *mdRenderer) keepChildren(children []Node) []Node {
	assert.That(r.budget >= 0, "node budget must not be negative")
	kept := make([]Node, 0, min(len(children), maxNodes))
	for k := 0; k < len(children) && k < maxNodes; k++ {
		if isEmptyParagraph(children[k]) {
			continue
		}
		if r.budget == 0 {
			r.addLossy("truncated")
			break
		}
		r.budget--
		kept = append(kept, children[k])
	}
	assert.That(len(kept) <= maxNodes, "kept children must stay bounded")
	return kept
}

func needSep(mode sepMode, next Node) bool {
	assert.That(mode <= sepNone, "separator mode must stay valid")
	ok := mode == sepBlank || (mode == sepItem && !isListType(next.Type) && next.Type != "decisionList")
	assert.That(!ok || mode != sepNone, "no separator in sepNone mode")
	return ok
}

func isEmptyParagraph(n Node) bool {
	assert.That(maxNodes > 0, "maxNodes must stay positive")
	if n.Type != "paragraph" {
		return false
	}
	for _, c := range n.Content {
		if c.Type != "text" || strings.Trim(c.Text, asciiSpace) != "" || markSetOf(c.Marks).code {
			return false
		}
	}
	assert.That(n.Type == "paragraph", "only paragraphs can be empty")
	return true
}

func (r *mdRenderer) emitLine(line string) {
	assert.That(maxOutLines > 0, "output line limit must stay positive")
	if len(r.lines) >= maxOutLines {
		r.addLossy("truncated")
		return
	}
	r.lines = append(r.lines, line)
	assert.That(len(r.lines) <= maxOutLines, "output lines must stay bounded")
}

// emitBlock writes text with first on the first line and rest on all other lines.
func (r *mdRenderer) emitBlock(first, rest, text string) {
	assert.That(maxOutLines > 0, "output line limit must stay positive")
	parts := strings.Split(text, "\n")
	for k, part := range parts {
		prefix := rest
		if k == 0 {
			prefix = first
		}
		if part == "" {
			r.emitLine(strings.TrimRight(prefix, " "))
			continue
		}
		r.emitLine(prefix + part)
	}
	assert.That(len(parts) >= 1, "split text must have one part")
}

func (r *mdRenderer) renderQuote(t renderTask) {
	assert.That(t.node.Type == "blockquote", "node must have type blockquote")
	pushed := r.pushChildren(t.node.Content, t.first+"> ", t.rest+"> ", t.depth+1, sepBlank)
	if pushed == 0 {
		r.emitLine(strings.TrimRight(t.first, " ") + ">")
	}
	assert.That(pushed >= 0, "pushed count must not be negative")
}

func (r *mdRenderer) renderPanel(t renderTask) {
	assert.That(t.node.Type == "panel", "node must have type panel")
	tag, known := panelTag(t.node)
	if !known {
		r.addLossy("panel:custom")
	}
	pushed := r.pushChildren(t.node.Content, t.rest+"> ", t.rest+"> ", t.depth+1, sepBlank)
	r.stack = append(r.stack, renderTask{kind: taskLine, first: t.first + "> ", rest: t.rest + "> ", text: tag})
	assert.That(pushed >= 0, "pushed count must not be negative")
}

func panelTag(n Node) (string, bool) {
	assert.That(n.Type == "panel", "node must have type panel")
	pt, _ := n.Attrs["panelType"].(string)
	tags := map[string]string{
		"info":    "[!NOTE]",
		"note":    "[!IMPORTANT]",
		"warning": "[!WARNING]",
		"error":   "[!CAUTION]",
		"success": "[!TIP]",
	}
	tag, ok := tags[pt]
	if !ok {
		tag = "[!NOTE]"
	}
	assert.That(strings.HasPrefix(tag, "[!"), "panel tag must start with [!")
	return tag, ok
}

func (r *mdRenderer) renderList(t renderTask) {
	n := t.node
	assert.That(n.Type == "bulletList" || n.Type == "orderedList", "node must be a list")
	items := r.keepChildren(n.Content)
	start := orderStart(n)
	for k := len(items) - 1; k >= 0; k-- {
		marker := listMarkerText(n.Type == "orderedList", t.alt, min(start+k, 999999999))
		first := t.rest + marker
		if k == 0 {
			first = t.first + marker
		}
		rest := t.rest + strings.Repeat(" ", len(marker))
		r.stack = append(r.stack, renderTask{node: items[k], first: first, rest: rest, depth: t.depth + 1})
	}
	assert.That(len(items) <= len(n.Content), "list items must not exceed content")
}

// listMarkerText returns the marker and one space. alt selects "*" or ")".
func listMarkerText(ordered, alt bool, num int) string {
	assert.That(num >= 0, "item number must not be negative")
	out := "- "
	switch {
	case ordered && alt:
		out = fmt.Sprintf("%d) ", num)
	case ordered:
		out = fmt.Sprintf("%d. ", num)
	case alt:
		out = "* "
	}
	assert.That(strings.HasSuffix(out, " "), "marker must end with a space")
	return out
}

func orderStart(n Node) int {
	assert.That(n.Type != "", "node type must be set")
	start := 1
	switch v := n.Attrs["order"].(type) {
	case float64:
		if v >= 0 && v <= 1e9 {
			start = int(v)
		}
	case int:
		if v >= 0 && v <= 1e9 {
			start = v
		}
	}
	assert.That(start >= 0 && start <= 1e9, "list start must stay bounded")
	return start
}

func (r *mdRenderer) renderTaskList(t renderTask) {
	n := t.node
	assert.That(n.Type == "taskList" || n.Type == "decisionList", "node must be a task list")
	if n.Type == "decisionList" {
		r.addLossy("decisionList")
	}
	items := r.keepChildren(n.Content)
	for k := len(items) - 1; k >= 0; k-- {
		first, rest := taskPrefixes(t, items[k], k == 0)
		r.stack = append(r.stack, renderTask{node: items[k], first: first, rest: rest, depth: t.depth + 1})
	}
	assert.That(len(items) <= len(n.Content), "task items must not exceed content")
}

// taskPrefixes returns the prefixes for one child of a task list.
func taskPrefixes(t renderTask, item Node, isFirst bool) (string, string) {
	assert.That(t.kind == taskNode, "task must hold a node")
	lead := t.rest
	if isFirst {
		lead = t.first
	}
	if item.Type == "taskList" || item.Type == "decisionList" {
		return lead + "  ", t.rest + "  "
	}
	marker := "- "
	if item.Type == "taskItem" {
		marker = "- [ ] "
		if st, _ := item.Attrs["state"].(string); st == "DONE" {
			marker = "- [x] "
		}
	}
	assert.That(marker != "", "task marker must be set")
	return lead + marker, t.rest + "  "
}

func (r *mdRenderer) renderItem(t renderTask) {
	n := t.node
	assert.That(n.Type == "listItem" || n.Type == "taskItem" || n.Type == "decisionItem", "node must be an item")
	if len(n.Content) == 0 || isInlineType(n.Content[0].Type) {
		r.emitBlock(t.first, t.rest, r.paragraphText(n.Content))
		return
	}
	if lead := firstNonEmpty(n.Content); isListType(lead.Type) || lead.Type == "decisionList" {
		// The marker goes on its own line. "- - -" on one line is a rule.
		r.pushChildren(n.Content, t.rest, t.rest, t.depth+1, sepItem)
		r.stack = append(r.stack, renderTask{kind: taskLine, first: t.first, rest: t.rest})
		return
	}
	pushed := r.pushChildren(n.Content, t.first, t.rest, t.depth+1, sepItem)
	if pushed == 0 {
		r.emitLine(strings.TrimRight(t.first, " "))
	}
	assert.That(pushed >= 0, "pushed count must not be negative")
}

// firstNonEmpty returns the first child that is not an empty paragraph.
func firstNonEmpty(nodes []Node) Node {
	assert.That(maxNodes > 0, "maxNodes must stay positive")
	for k := 0; k < len(nodes) && k < maxNodes; k++ {
		if !isEmptyParagraph(nodes[k]) {
			return nodes[k]
		}
	}
	assert.That(maxNodes > 0, "maxNodes must stay positive")
	return Node{}
}

func (r *mdRenderer) renderExpand(t renderTask) {
	n := t.node
	assert.That(n.Type == "expand" || n.Type == "nestedExpand", "node must be an expand")
	r.addLossy(n.Type)
	title, _ := n.Attrs["title"].(string)
	title = strings.TrimSpace(strings.ReplaceAll(title, "\n", " "))
	if title == "" {
		r.pushChildren(n.Content, t.first, t.rest, t.depth+1, sepBlank)
		return
	}
	pushed := r.pushChildren(n.Content, t.rest, t.rest, t.depth+1, sepBlank)
	if pushed > 0 {
		r.stack = append(r.stack, renderTask{kind: taskSep, rest: t.rest})
	}
	line := "**" + escapeText(title) + "**"
	r.stack = append(r.stack, renderTask{kind: taskLine, first: t.first, rest: t.rest, text: line})
	assert.That(title != "", "expand title must be set")
}

func (r *mdRenderer) renderTable(t renderTask) {
	assert.That(t.node.Type == "table", "node must have type table")
	text := r.tableText(t.node)
	if text == "" {
		r.addLossy("table:empty")
		return
	}
	r.emitBlock(t.first, t.rest, text)
	assert.That(text != "", "table text must not be empty")
}

func (r *mdRenderer) renderOther(t renderTask) {
	n := t.node
	assert.That(t.kind == taskNode, "task must hold a node")
	switch {
	case isInlineType(n.Type):
		r.emitBlock(t.first, t.rest, r.paragraphText([]Node{n}))
	case n.Type == "mediaSingle" || n.Type == "mediaGroup" || n.Type == "media":
		r.addLossy(n.Type)
		r.emitBlock(t.first, t.rest, mediaPlaceholder(n))
	case n.Type == "blockCard" || n.Type == "embedCard":
		r.addLossy(n.Type)
		r.emitBlock(t.first, t.rest, cardLink(n))
	case n.Type == "extension":
		r.addLossy(n.Type)
		r.emitBlock(t.first, t.rest, "[extension]")
	case len(n.Content) > 0 && isInlineType(n.Content[0].Type):
		r.addLossy(n.Type)
		r.emitBlock(t.first, t.rest, r.paragraphText(n.Content))
	case len(n.Content) > 0:
		r.addLossy(n.Type)
		r.pushChildren(n.Content, t.first, t.rest, t.depth+1, sepBlank)
	default:
		r.addLossy(n.Type)
		if n.Text != "" {
			r.emitBlock(t.first, t.rest, escapeText(n.Text))
		}
	}
	assert.That(t.depth <= maxRenderDepth, "render depth must stay bounded")
}

func mediaPlaceholder(n Node) string {
	assert.That(maxNodes > 0, "maxNodes must stay positive")
	count := 1
	if n.Type == "mediaGroup" && len(n.Content) > 1 {
		count = min(len(n.Content), maxTableCols)
	}
	out := strings.TrimSpace(strings.Repeat("[attachment] ", count))
	assert.That(strings.HasPrefix(out, "[attachment]"), "placeholder must name an attachment")
	return out
}

func cardLink(n Node) string {
	assert.That(n.Type != "", "node type must be set")
	u, _ := n.Attrs["url"].(string)
	if u == "" {
		return "[link]"
	}
	out := "[" + escapeText(u) + "](" + escapeHref(u) + ")"
	assert.That(strings.HasPrefix(out, "["), "card link must start with [")
	return out
}

func (r *mdRenderer) headingText(n Node) string {
	assert.That(n.Type == "heading", "node must have type heading")
	level := 1
	switch v := n.Attrs["level"].(type) {
	case float64:
		if v >= 1 && v <= 6 {
			level = int(v)
		}
	case int:
		level = min(max(v, 1), 6)
	}
	assert.That(level >= 1 && level <= 6, "heading level must stay in 1..6")
	text := strings.TrimRight(r.inlineText(n.Content, inlineHeading), " ")
	if strings.HasSuffix(text, "#") {
		text = text[:len(text)-1] + "\\#"
	}
	return strings.TrimRight(strings.Repeat("#", level)+" "+text, " ")
}

func codeBlockText(n Node) string {
	assert.That(n.Type == "codeBlock", "node must have type codeBlock")
	lang, _ := n.Attrs["language"].(string)
	lang = strings.ReplaceAll(fenceLang(lang), "`", "")
	var b strings.Builder
	for _, c := range n.Content {
		if c.Type == "hardBreak" {
			b.WriteString("\n")
			continue
		}
		b.WriteString(c.Text)
	}
	body := b.String()
	fence := strings.Repeat("`", max(3, longestRun(body, '`')+1))
	out := fence + lang + "\n" + body + "\n" + fence
	if body == "" {
		out = fence + lang + "\n" + fence
	}
	assert.That(strings.HasPrefix(out, fence), "code block must start with a fence")
	return out
}

// longestRun returns the length of the longest run of c in s.
func longestRun(s string, c byte) int {
	assert.That(c != 0, "run byte must not be zero")
	best, cur := 0, 0
	for k := 0; k < len(s); k++ {
		if s[k] != c {
			cur = 0
			continue
		}
		cur++
		best = max(best, cur)
	}
	assert.That(best <= len(s), "run length must stay within the string")
	return best
}

func (r *mdRenderer) tableText(n Node) string {
	assert.That(n.Type == "table", "node must have type table")
	rows := min(len(n.Content), maxLines)
	grid := make([][]string, 0, rows)
	cols := 0
	for k := 0; k < rows; k++ {
		cells := r.rowCells(n.Content[k])
		cols = max(cols, len(cells))
		grid = append(grid, cells)
	}
	if cols == 0 {
		return ""
	}
	lines := make([]string, 0, rows+1)
	for k, cells := range grid {
		lines = append(lines, tableLine(cells, cols))
		if k == 0 {
			lines = append(lines, tableLine(nil, -cols))
		}
	}
	assert.That(len(lines) == len(grid)+1, "table must have one separator line")
	return strings.Join(lines, "\n")
}

func (r *mdRenderer) rowCells(row Node) []string {
	assert.That(maxTableCols > 0, "maxTableCols must stay positive")
	limit := min(len(row.Content), maxTableCols)
	if len(row.Content) > maxTableCols {
		r.addLossy("table:columns")
	}
	cells := make([]string, 0, limit)
	for c := 0; c < limit; c++ {
		cell := row.Content[c]
		if spanOver(cell, "colspan") || spanOver(cell, "rowspan") {
			r.addLossy("tableCell:span")
		}
		cells = append(cells, r.cellText(cell))
	}
	assert.That(len(cells) == limit, "cell count must match limit")
	return cells
}

func spanOver(cell Node, key string) bool {
	assert.That(key != "", "span key must not be empty")
	v, ok := cell.Attrs[key].(float64)
	res := ok && v > 1
	assert.That(!res || ok, "span check needs a number")
	return res
}

// tableLine builds one table row. A negative cols builds the separator row.
func tableLine(cells []string, cols int) string {
	assert.That(cols != 0, "table must have columns")
	width := cols
	if cols < 0 {
		width = -cols
	}
	parts := make([]string, width)
	for c := 0; c < width; c++ {
		switch {
		case cols < 0:
			parts[c] = "---"
		case c < len(cells):
			parts[c] = cells[c]
		}
	}
	out := strings.TrimRight("| "+strings.Join(parts, " | "), " ") + " |"
	assert.That(strings.HasPrefix(out, "|"), "table line must start with a pipe")
	return out
}

// cellText flattens the blocks of a table cell into one line.
// A <br> tag joins the blocks, and a backslash escapes each pipe.
func (r *mdRenderer) cellText(cell Node) string {
	assert.That(maxNodes > 0, "maxNodes must stay positive")
	pieces := make([]string, 0, 2)
	stack := appendReversed(nil, cell.Content)
	for step := 0; step < maxNodes && len(stack) > 0; step++ {
		n := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		piece := r.cellPiece(n)
		if piece != "" {
			pieces = append(pieces, piece)
		}
		if piece == "" && !isInlineType(n.Type) && len(stack) < maxNodes {
			stack = appendReversed(stack, n.Content)
		}
	}
	text := strings.ReplaceAll(strings.Join(pieces, "<br>"), "\n", " ")
	text = strings.ReplaceAll(text, "|", "\\|")
	assert.That(!strings.Contains(text, "\n"), "cell text must be one line")
	return text
}

// cellPiece renders a text block in a cell. Other blocks return "" so that
// cellText visits their children.
func (r *mdRenderer) cellPiece(n Node) string {
	assert.That(maxNodes > 0, "maxNodes must stay positive")
	switch {
	case n.Type == "paragraph" || n.Type == "heading":
		return r.inlineText(n.Content, inlineCell)
	case n.Type == "codeBlock":
		r.addLossy("tableCell:codeBlock")
		return codeSpan(plainText(n.Content))
	case isInlineType(n.Type):
		return r.inlineText([]Node{n}, inlineCell)
	case n.Type == "mediaSingle" || n.Type == "mediaGroup" || n.Type == "media":
		r.addLossy(n.Type)
		return mediaPlaceholder(n)
	}
	if n.Type != "tableCell" && n.Type != "tableHeader" {
		r.addLossy("tableCell:" + n.Type)
	}
	assert.That(n.Type != "paragraph", "paragraphs return text")
	return ""
}

// appendReversed appends nodes to stack in reverse order.
func appendReversed(stack, nodes []Node) []Node {
	assert.That(maxNodes > 0, "maxNodes must stay positive")
	limit := min(len(nodes), maxNodes)
	for k := limit - 1; k >= 0; k-- {
		stack = append(stack, nodes[k])
	}
	assert.That(len(stack) >= limit, "stack must hold the new nodes")
	return stack
}

func plainText(nodes []Node) string {
	assert.That(maxNodes > 0, "maxNodes must stay positive")
	var b strings.Builder
	limit := min(len(nodes), maxNodes)
	for k := 0; k < limit; k++ {
		b.WriteString(nodes[k].Text)
	}
	assert.That(limit <= len(nodes), "text loop must stay within the slice")
	return b.String()
}

func (r *mdRenderer) addLossy(name string) {
	assert.That(maxLossy > 0, "maxLossy must stay positive")
	if name == "" {
		name = "unknown"
	}
	if len(r.lossy) >= maxLossy {
		return
	}
	r.lossy[truncateUTF8(name, 64)] = struct{}{}
	assert.That(len(r.lossy) <= maxLossy, "lossy set must stay bounded")
}

func (r *mdRenderer) lossyList() []string {
	assert.That(len(r.lossy) <= maxLossy, "lossy set must stay bounded")
	if len(r.lossy) == 0 {
		return nil
	}
	out := make([]string, 0, len(r.lossy))
	for k := range r.lossy {
		out = append(out, k)
	}
	sort.Strings(out)
	assert.That(len(out) == len(r.lossy), "lossy list must match the set")
	return out
}
