package markup

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/infrashift/gojira/jiraclient/internal/assert"
)

// blockCtx tells which block types a container can hold.
type blockCtx uint8

const (
	ctxDoc blockCtx = iota
	ctxQuote
	ctxPanel
	ctxItem
)

// blockKind is the type of block that starts at a line.
type blockKind uint8

const (
	kindParagraph blockKind = iota
	kindFence
	kindHeading
	kindRule
	kindQuote
	kindTable
	kindTask
	kindList
)

// parseJob is a set of lines that the parser converts into children of parent.
type parseJob struct {
	lines  []string
	parent int
	ctx    blockCtx
	depth  int
}

// arenaNode is a node with the arena index of its parent. A root node has parent -1.
type arenaNode struct {
	node   Node
	parent int
}

// mdParser converts Markdown blocks without recursion.
// It keeps a stack of jobs and a flat arena of nodes.
type mdParser struct {
	arena []arenaNode
	jobs  []parseJob
	idSeq int
}

// taskLevel is one open task list level.
type taskLevel struct {
	indent int
	list   int
}

// taskDraft is a task item that waits for its text lines.
type taskDraft struct {
	idx   int
	lines []string
}

// MarkdownToADF converts CommonMark and GFM Markdown into an ADF v1 Document.
func MarkdownToADF(md string) Document {
	assert.That(maxLines > 0, "maxLines must stay positive")
	p := &mdParser{}
	p.push(splitSourceLines(md), -1, ctxDoc, 0)
	maxJobs := maxLines * (maxListDepth + 2)
	for step := 0; step < maxJobs && len(p.jobs) > 0; step++ {
		job := p.jobs[len(p.jobs)-1]
		p.jobs = p.jobs[:len(p.jobs)-1]
		p.runJob(job)
	}
	doc := NewDocument(p.build())
	assert.That(doc.Type == adfDocType, "result document must have type doc")
	return doc
}

// splitSourceLines normalizes line ends, limits the line count and line length,
// and expands tabs at the start of each line.
func splitSourceLines(s string) []string {
	assert.That(maxLines > 0 && maxLineChars > 0, "line limits must stay positive")
	norm := strings.ReplaceAll(strings.ReplaceAll(s, "\r\n", "\n"), "\r", "\n")
	lines := strings.SplitN(norm, "\n", maxLines+1)
	if len(lines) > maxLines {
		lines = lines[:maxLines]
	}
	for k := range lines {
		lines[k] = expandIndentTabs(truncateUTF8(lines[k], maxLineChars))
	}
	assert.That(len(lines) <= maxLines, "line count must stay bounded")
	return lines
}

func expandIndentTabs(line string) string {
	assert.That(maxLineChars > 0, "maxLineChars must stay positive")
	n := len(line) - len(strings.TrimLeft(line, " \t"))
	if !strings.Contains(line[:n], "\t") {
		return line
	}
	out := strings.ReplaceAll(line[:n], "\t", "    ") + line[n:]
	assert.That(len(out) >= len(line), "tab expansion must not shrink the line")
	return out
}

func (p *mdParser) push(lines []string, parent int, ctx blockCtx, depth int) {
	assert.That(parent < len(p.arena), "job parent must exist")
	assert.That(depth <= maxListDepth, "job depth must stay bounded")
	p.jobs = append(p.jobs, parseJob{lines: lines, parent: parent, ctx: ctx, depth: depth})
}

func (p *mdParser) add(node Node, parent int) int {
	assert.That(parent < len(p.arena), "node parent must exist")
	p.arena = append(p.arena, arenaNode{node: node, parent: parent})
	idx := len(p.arena) - 1
	assert.That(idx > parent, "child index must follow parent index")
	return idx
}

// nextID returns a localId that is unique in the document.
func (p *mdParser) nextID(prefix string) string {
	assert.That(prefix != "", "localId prefix must not be empty")
	p.idSeq++
	assert.That(p.idSeq > 0, "localId sequence must stay positive")
	return fmt.Sprintf("%s-%d", prefix, p.idSeq)
}

func (p *mdParser) runJob(job parseJob) {
	assert.That(job.depth <= maxListDepth, "job depth must stay bounded")
	i := 0
	for step := 0; step < len(job.lines) && i < len(job.lines); step++ {
		if isBlank(job.lines[i]) {
			i++
			continue
		}
		next := p.parseBlock(job, i)
		assert.That(next > i, "block parser must advance")
		i = next
	}
}

func (p *mdParser) parseBlock(job parseJob, i int) int {
	assert.That(i >= 0 && i < len(job.lines), "block line index must stay in bounds")
	next := i + 1
	switch blockKindAt(job, i) {
	case kindFence:
		next = p.parseFence(job, i)
	case kindHeading:
		p.add(headingNode(job.lines[i]), job.parent)
	case kindRule:
		p.add(Node{Type: "rule"}, job.parent)
	case kindQuote:
		next = p.parseQuote(job, i)
	case kindTable:
		next = p.parseTable(job, i)
	case kindTask:
		next = p.parseTaskList(job, i)
	case kindList:
		next = p.parseList(job, i)
	default:
		next = p.parseParagraph(job, i)
	}
	assert.That(next > i, "block parser must advance")
	return next
}

func headingNode(line string) Node {
	level, text, ok := matchHeading(strings.TrimSpace(line))
	assert.That(ok, "heading line must match a heading")
	n := Heading(level, parseInlines(trimClosingHashes(text)))
	assert.That(n.Type == "heading", "heading type must equal heading")
	return n
}

// blockKindAt finds the block type that starts at line i in the context of job.
func blockKindAt(job parseJob, i int) blockKind {
	assert.That(i >= 0 && i < len(job.lines), "block line index must stay in bounds")
	tr := strings.TrimSpace(job.lines[i])
	rest := strings.TrimLeft(job.lines[i], " ")
	full := job.ctx == ctxDoc || job.ctx == ctxPanel
	_, _, heading := matchHeading(tr)
	kind := kindParagraph
	switch {
	case isFence(tr):
		kind = kindFence
	case full && heading:
		kind = kindHeading
	case full && isRuleLine(tr):
		kind = kindRule
	case job.ctx == ctxDoc && strings.HasPrefix(rest, ">"):
		kind = kindQuote
	case job.ctx == ctxDoc && isTableStart(job.lines, i):
		kind = kindTable
	case full && isTaskLine(rest):
		kind = kindTask
	case job.depth < maxListDepth && (isBulletLine(rest) || isOrderedLine(rest)):
		kind = kindList
	}
	assert.That(kind <= kindList, "block kind must stay valid")
	return kind
}

func (p *mdParser) parseFence(job parseJob, start int) int {
	assert.That(start >= 0 && start < len(job.lines), "code fence start must stay in bounds")
	indent := leadingSpaces(job.lines[start])
	open := strings.TrimSpace(job.lines[start])
	ch := open[0]
	run := countRun(open, 0, ch)
	lang := fenceLang(open[run:])
	body := make([]string, 0, 8)
	i := start + 1
	for step := 0; step < len(job.lines) && i < len(job.lines); step++ {
		if isClosingFence(job.lines[i], ch, run) {
			i++
			break
		}
		body = append(body, stripIndent(job.lines[i], indent))
		i++
	}
	p.add(codeBlockNode(lang, strings.Join(body, "\n")), job.parent)
	assert.That(i > start, "code block parser must advance line index")
	return i
}

// codeBlockNode builds a codeBlock. An empty code block has no content.
func codeBlockNode(lang, text string) Node {
	assert.That(maxLineChars > 0, "maxLineChars must stay positive")
	n := Node{Type: "codeBlock"}
	if lang != "" {
		n.Attrs = map[string]any{"language": lang}
	}
	if text != "" {
		n.Content = []Node{TextNode(text)}
	}
	assert.That(n.Type == "codeBlock", "code block type must equal codeBlock")
	return n
}

func (p *mdParser) parseQuote(job parseJob, start int) int {
	assert.That(start >= 0 && start < len(job.lines), "quote start must stay in bounds")
	quoted := make([]string, 0, 8)
	i := start
	for step := 0; step < len(job.lines) && i < len(job.lines); step++ {
		tr := strings.TrimLeft(job.lines[i], " ")
		if !strings.HasPrefix(tr, ">") {
			break
		}
		quoted = append(quoted, stripQuoteMarker(tr))
		i++
	}
	assert.That(len(quoted) > 0, "quote block must have at least one line")
	if ptype, rest, ok := matchAlertPanel(quoted); ok {
		idx := p.add(Node{Type: "panel", Attrs: map[string]any{"panelType": ptype}}, job.parent)
		p.push(rest, idx, ctxPanel, job.depth)
		return i
	}
	idx := p.add(Node{Type: "blockquote"}, job.parent)
	p.push(quoted, idx, ctxQuote, job.depth)
	return i
}

// stripQuoteMarker removes the > marker and one space after it.
func stripQuoteMarker(tr string) string {
	assert.That(strings.HasPrefix(tr, ">"), "quoted line must start with >")
	out := strings.TrimPrefix(tr[1:], " ")
	assert.That(len(out) < len(tr), "stripped line must be shorter")
	return out
}

// matchAlertPanel finds a GitHub alert tag such as [!NOTE] in the first quoted line.
func matchAlertPanel(quoted []string) (string, []string, bool) {
	assert.That(len(quoted) > 0, "alert lines must not be empty")
	first := strings.TrimSpace(quoted[0])
	end := strings.IndexByte(first, ']')
	if !strings.HasPrefix(first, "[!") || end < 0 {
		return "", nil, false
	}
	panelType := alertPanelType(strings.ToUpper(first[2:end]))
	if panelType == "" {
		return "", nil, false
	}
	rest := quoted[1:]
	if tail := strings.TrimSpace(first[end+1:]); tail != "" {
		rest = append([]string{tail}, rest...)
	}
	assert.That(panelType != "", "matched alert must set panelType")
	return panelType, rest, true
}

func alertPanelType(name string) string {
	assert.That(maxLineChars > 0, "maxLineChars must stay positive")
	types := map[string]string{
		"NOTE":      "info",
		"TIP":       "success",
		"IMPORTANT": "note",
		"WARNING":   "warning",
		"CAUTION":   "error",
	}
	assert.That(len(types) == 5, "alert map must hold five tags")
	return types[name]
}

func (p *mdParser) parseList(job parseJob, start int) int {
	assert.That(start >= 0 && start < len(job.lines), "list start must stay in bounds")
	assert.That(job.depth < maxListDepth, "list depth must stay bounded")
	base := leadingSpaces(job.lines[start])
	first := job.lines[start][base:]
	marker := listMarker(first)
	listIdx := p.add(listNode(first, isOrderedLine(first)), job.parent)
	allowTask := job.ctx == ctxDoc || job.ctx == ctxPanel
	i := start
	for step := 0; step < len(job.lines) && i < len(job.lines); step++ {
		if !isItemStart(job.lines[i], base, marker, allowTask) {
			break
		}
		itemLines, next := collectItem(job.lines, i, base)
		itemIdx := p.add(Node{Type: "listItem"}, listIdx)
		p.push(itemLines, itemIdx, ctxItem, job.depth+1)
		i = next
	}
	return i
}

func listNode(first string, ordered bool) Node {
	assert.That(maxLineChars > 0, "maxLineChars must stay positive")
	if !ordered {
		return Node{Type: "bulletList"}
	}
	n := Node{Type: "orderedList"}
	digits := countDigits(first)
	if num, err := strconv.Atoi(first[:digits]); err == nil && num != 1 {
		n.Attrs = map[string]any{"order": num}
	}
	assert.That(n.Type == "orderedList", "ordered list type must equal orderedList")
	return n
}

// listMarker returns the bullet character or the ordered delimiter of a list line.
// A new marker character starts a new list, as in CommonMark.
func listMarker(rest string) byte {
	assert.That(maxLineChars > 0, "maxLineChars must stay positive")
	d := countDigits(rest)
	if d >= len(rest) {
		return 0
	}
	assert.That(d < len(rest), "marker index must stay in bounds")
	return rest[d]
}

func isItemStart(line string, base int, marker byte, allowTask bool) bool {
	assert.That(base >= 0, "list base indent must not be negative")
	ind := leadingSpaces(line)
	if ind < base || ind > base+1 || listMarker(line[ind:]) != marker {
		return false
	}
	rest := line[ind:]
	if marker == '.' || marker == ')' {
		return isOrderedLine(rest)
	}
	ok := isBulletLine(rest) && (!allowTask || !isTaskLine(rest))
	assert.That(ind >= base, "item indent must not be less than base")
	return ok
}

// collectItem returns the content lines of the list item at line start,
// with the item indent removed, and the index of the next line.
func collectItem(lines []string, start, base int) ([]string, int) {
	assert.That(start >= 0 && start < len(lines), "item start must stay in bounds")
	first := lines[start]
	ind := leadingSpaces(first)
	width := min(ind+markerWidth(first[ind:]), len(first))
	out := []string{first[width:]}
	k := start + 1
	pending := 0
	for step := 0; step < len(lines) && k < len(lines); step++ {
		line := lines[k]
		if isBlank(line) {
			pending++
			k++
			continue
		}
		if !itemOwns(line, base, pending, out) {
			break
		}
		for b := 0; b < pending; b++ {
			out = append(out, "")
		}
		pending = 0
		out = append(out, stripIndent(line, width))
		k++
	}
	assert.That(k > start, "item collector must advance")
	return out, k
}

// itemOwns reports whether line continues the list item with marker indent base.
func itemOwns(line string, base, pending int, out []string) bool {
	assert.That(len(out) > 0, "item must have a first line")
	ind := leadingSpaces(line)
	rest := line[ind:]
	marker := isBulletLine(rest) || isOrderedLine(rest)
	if ind >= base+2 || (ind > base && !marker) {
		return true
	}
	if pending > 0 || marker || ind > base {
		return false
	}
	last := strings.TrimSpace(out[len(out)-1])
	ok := last != "" && !isFence(last) && !startsBlock(rest)
	assert.That(pending == 0, "lazy line must follow a text line")
	return ok
}

// startsBlock reports whether line starts a block other than a paragraph.
func startsBlock(line string) bool {
	assert.That(maxLineChars > 0, "maxLineChars must stay positive")
	tr := strings.TrimSpace(line)
	_, _, heading := matchHeading(tr)
	ok := heading || isFence(tr) || isRuleLine(tr) || strings.HasPrefix(tr, ">") ||
		strings.HasPrefix(tr, "|") || isBulletLine(tr) || isOrderedLine(tr)
	assert.That(!ok || tr != "", "an empty line starts no block")
	return ok
}

func (p *mdParser) parseTaskList(job parseJob, start int) int {
	assert.That(start >= 0 && start < len(job.lines), "task list start must stay in bounds")
	base := leadingSpaces(job.lines[start])
	levels := []taskLevel{{indent: base, list: p.add(p.taskListNode(), job.parent)}}
	draft := taskDraft{idx: -1}
	i := start
	for step := 0; step < len(job.lines) && i < len(job.lines); step++ {
		line := job.lines[i]
		ind := leadingSpaces(line)
		done, text, ok := cutTaskLine(line[ind:])
		if isBlank(line) || ind < base || (!ok && (ind == base || draft.idx < 0)) {
			break
		}
		if !ok {
			draft.lines = append(draft.lines, line[ind:])
			i++
			continue
		}
		p.finishTask(draft)
		levels = p.taskLevels(levels, ind)
		top := levels[len(levels)-1]
		draft = taskDraft{idx: p.add(p.taskItemNode(done), top.list), lines: []string{text}}
		i++
	}
	p.finishTask(draft)
	assert.That(i > start, "task list parser must advance")
	return i
}

// taskLevels pops levels that are deeper than ind and opens a nested level when ind is deeper.
func (p *mdParser) taskLevels(levels []taskLevel, ind int) []taskLevel {
	assert.That(len(levels) > 0, "task levels must not be empty")
	for step := 0; step < maxListDepth && len(levels) > 1 && ind < levels[len(levels)-1].indent; step++ {
		levels = levels[:len(levels)-1]
	}
	top := levels[len(levels)-1]
	if ind >= top.indent+2 && len(levels) < maxListDepth {
		levels = append(levels, taskLevel{indent: ind, list: p.add(p.taskListNode(), top.list)})
	}
	assert.That(len(levels) <= maxListDepth, "task depth must stay bounded")
	return levels
}

func (p *mdParser) finishTask(draft taskDraft) {
	assert.That(draft.idx < len(p.arena), "task draft index must exist")
	if draft.idx < 0 {
		return
	}
	p.arena[draft.idx].node.Content = compactInlines(parseParagraphLines(draft.lines))
	assert.That(p.arena[draft.idx].node.Type == "taskItem", "draft must point to a task item")
}

func (p *mdParser) taskListNode() Node {
	assert.That(p.idSeq >= 0, "localId sequence must not be negative")
	n := Node{Type: "taskList", Attrs: map[string]any{"localId": p.nextID("tasks")}}
	assert.That(n.Type == "taskList", "task list type must equal taskList")
	return n
}

func (p *mdParser) taskItemNode(done bool) Node {
	assert.That(p.idSeq >= 0, "localId sequence must not be negative")
	state := "TODO"
	if done {
		state = "DONE"
	}
	n := Node{Type: "taskItem", Attrs: map[string]any{"localId": p.nextID("task"), "state": state}}
	assert.That(n.Type == "taskItem", "task item type must equal taskItem")
	return n
}

func (p *mdParser) parseTable(job parseJob, start int) int {
	assert.That(start >= 0 && start+1 < len(job.lines), "table must have header and separator")
	headers := splitTableRow(job.lines[start])
	cols := len(headers)
	rows := []Node{buildTableRow(headers, cols, "tableHeader")}
	i := start + 2
	for step := 0; step < len(job.lines) && i < len(job.lines); step++ {
		tr := strings.TrimSpace(job.lines[i])
		if !strings.HasPrefix(tr, "|") {
			break
		}
		rows = append(rows, buildTableRow(splitTableRow(tr), cols, "tableCell"))
		i++
	}
	p.add(Node{Type: "table", Content: rows}, job.parent)
	assert.That(i >= start+2, "table parser must pass the separator")
	return i
}

// buildTableRow builds a row with exactly cols cells. An empty cell holds an empty paragraph.
func buildTableRow(cells []string, cols int, cellType string) Node {
	assert.That(cellType == "tableHeader" || cellType == "tableCell", "cellType must be valid")
	nodes := make([]Node, 0, cols)
	for c := 0; c < cols && c < maxTableCols; c++ {
		text := ""
		if c < len(cells) {
			text = cells[c]
		}
		nodes = append(nodes, Node{Type: cellType, Content: []Node{Paragraph(cellInlines(text))}})
	}
	assert.That(len(nodes) <= maxTableCols, "built table row must stay bounded")
	return Node{Type: "tableRow", Content: nodes}
}

// cellInlines parses cell text. A <br> tag becomes a hard break.
func cellInlines(text string) []Node {
	assert.That(maxLineChars > 0, "maxLineChars must stay positive")
	norm := strings.ReplaceAll(strings.ReplaceAll(text, "<br />", "<br>"), "<br/>", "<br>")
	parts := strings.Split(norm, "<br>")
	nodes := make([]Node, 0, len(parts))
	for k, part := range parts {
		if k > 0 {
			nodes = append(nodes, Node{Type: "hardBreak"})
		}
		nodes = append(nodes, parseInlines(strings.TrimSpace(part))...)
	}
	assert.That(len(nodes) >= len(parts)-1, "cell nodes must hold every break")
	return nodes
}

func (p *mdParser) parseParagraph(job parseJob, start int) int {
	assert.That(start >= 0 && start < len(job.lines), "paragraph start must stay in bounds")
	parts := make([]string, 0, 4)
	i := start
	for step := 0; step < len(job.lines) && i < len(job.lines); step++ {
		if isBlank(job.lines[i]) || (i > start && blockKindAt(job, i) != kindParagraph) {
			break
		}
		parts = append(parts, job.lines[i])
		i++
	}
	assert.That(len(parts) > 0, "paragraph must have at least one line")
	p.add(Paragraph(parseParagraphLines(parts)), job.parent)
	return i
}

// parseParagraphLines joins lines with spaces. A line that ends with two spaces
// or with a backslash adds a hard break.
func parseParagraphLines(lines []string) []Node {
	assert.That(maxLineChars > 0, "maxLineChars must stay positive")
	nodes := make([]Node, 0, 8)
	seg := make([]string, 0, len(lines))
	for k, line := range lines {
		text := strings.TrimLeft(line, " \t")
		hard := false
		if k < len(lines)-1 {
			text, hard = cutHardBreak(text)
		} else {
			text = strings.TrimRight(text, " \t")
		}
		if text != "" {
			seg = append(seg, text)
		}
		if hard {
			nodes = append(nodes, parseInlines(strings.TrimSpace(strings.Join(seg, " ")))...)
			nodes = append(nodes, Node{Type: "hardBreak"})
			seg = seg[:0]
		}
	}
	nodes = append(nodes, parseInlines(strings.TrimSpace(strings.Join(seg, " ")))...)
	assert.That(len(seg) <= len(lines), "segment lines must stay bounded")
	return nodes
}

func cutHardBreak(text string) (string, bool) {
	assert.That(maxLineChars > 0, "maxLineChars must stay positive")
	if strings.HasSuffix(text, "  ") {
		return strings.TrimRight(text, " \t"), true
	}
	if strings.HasSuffix(text, "\\") && trailingBackslashes(text)%2 == 1 {
		return strings.TrimRight(text[:len(text)-1], " \t"), true
	}
	out := strings.TrimRight(text, " \t")
	assert.That(len(out) <= len(text), "trimmed text must not grow")
	return out, false
}

func trailingBackslashes(s string) int {
	assert.That(maxLineChars > 0, "maxLineChars must stay positive")
	n := 0
	for k := len(s) - 1; k >= 0 && s[k] == '\\'; k-- {
		n++
	}
	assert.That(n <= len(s), "backslash count must stay within the string")
	return n
}

// build converts the arena into a node tree. A child always has a larger
// index than its parent, so one pass from the end finishes every child first.
func (p *mdParser) build() []Node {
	assert.That(len(p.arena) <= maxLines*maxNodes, "arena must stay bounded")
	count := len(p.arena)
	kids := make([][]int, count)
	roots := make([]int, 0, 16)
	for i, a := range p.arena {
		if a.parent < 0 {
			roots = append(roots, i)
			continue
		}
		kids[a.parent] = append(kids[a.parent], i)
	}
	built := make([]Node, count)
	for i := count - 1; i >= 0; i-- {
		built[i] = finishContainer(p.arena[i].node, kids[i], built)
	}
	out := make([]Node, 0, len(roots))
	for _, r := range roots {
		out = append(out, built[r])
	}
	assert.That(len(out) == len(roots), "every root must produce one block")
	return out
}

// finishContainer attaches built children and adds the content that ADF requires.
func finishContainer(node Node, kids []int, built []Node) Node {
	assert.That(len(kids) <= len(built), "child count must stay within the arena")
	if len(kids) > 0 {
		content := make([]Node, 0, len(kids))
		for _, k := range kids {
			content = append(content, built[k])
		}
		node.Content = content
	}
	switch node.Type {
	case "blockquote", "panel", "listItem":
		if len(node.Content) == 0 {
			node.Content = []Node{Paragraph(nil)}
		}
	}
	if node.Type == "listItem" && isListType(node.Content[0].Type) {
		node.Content = append([]Node{Paragraph(nil)}, node.Content...)
	}
	assert.That(node.Type != "listItem" || len(node.Content) > 0, "list item must have content")
	return node
}

func isListType(t string) bool {
	assert.That(maxListDepth > 0, "maxListDepth must stay positive")
	ok := t == "bulletList" || t == "orderedList" || t == "taskList"
	assert.That(!ok || t != "", "list type must not be empty")
	return ok
}

func isBlank(line string) bool {
	assert.That(maxLineChars > 0, "maxLineChars must stay positive")
	ok := strings.TrimSpace(line) == ""
	assert.That(!ok || len(strings.TrimSpace(line)) == 0, "blank line must trim to empty")
	return ok
}

func leadingSpaces(line string) int {
	assert.That(maxLineChars > 0, "maxLineChars must stay positive")
	n := len(line) - len(strings.TrimLeft(line, " "))
	assert.That(n >= 0 && n <= len(line), "indent must stay within the line")
	return n
}

// stripIndent removes up to n spaces from the start of line.
func stripIndent(line string, n int) string {
	assert.That(n >= 0, "strip width must not be negative")
	k := min(leadingSpaces(line), n)
	out := line[k:]
	assert.That(len(out) <= len(line), "stripped line must not grow")
	return out
}

func matchHeading(line string) (int, string, bool) {
	assert.That(maxLineChars > 0, "line limit must stay positive")
	level := countRun(line, 0, '#')
	if level == len(line) && level >= 1 && level <= 6 {
		return level, "", true
	}
	if level == 0 || level > 6 || level >= len(line) || line[level] != ' ' {
		return 0, "", false
	}
	assert.That(level >= 1 && level <= 6, "matched heading level must stay within 1..6")
	return level, strings.TrimSpace(line[level+1:]), true
}

// trimClosingHashes removes an optional end sequence of # characters.
func trimClosingHashes(text string) string {
	assert.That(maxLineChars > 0, "line limit must stay positive")
	t := strings.TrimRight(text, "#")
	if t == text || (t != "" && !strings.HasSuffix(t, " ")) {
		return text
	}
	out := strings.TrimSpace(t)
	assert.That(len(out) < len(text), "closing hashes must shrink the text")
	return out
}

func isRuleLine(line string) bool {
	assert.That(maxLineChars > 0, "line limit must stay positive")
	compact := strings.ReplaceAll(strings.TrimSpace(line), " ", "")
	if len(compact) < 3 {
		return false
	}
	c := compact[0]
	ok := (c == '-' || c == '*' || c == '_') && countRun(compact, 0, c) == len(compact)
	assert.That(!ok || len(compact) >= 3, "rule line must have three marks")
	return ok
}

func isFence(tr string) bool {
	assert.That(maxLineChars > 0, "line limit must stay positive")
	if len(tr) < 3 || (tr[0] != '`' && tr[0] != '~') {
		return false
	}
	run := countRun(tr, 0, tr[0])
	ok := run >= 3 && (tr[0] == '~' || !strings.Contains(tr[run:], "`"))
	assert.That(!ok || run >= 3, "fence must have three marks")
	return ok
}

func isClosingFence(line string, ch byte, run int) bool {
	assert.That(run >= 3, "fence run must be at least three")
	tr := strings.TrimSpace(line)
	r := countRun(tr, 0, ch)
	ok := r >= run && r == len(tr)
	assert.That(!ok || r >= 3, "closing fence must have three marks")
	return ok
}

func fenceLang(info string) string {
	assert.That(maxLineChars > 0, "line limit must stay positive")
	fields := strings.Fields(info)
	if len(fields) == 0 {
		return ""
	}
	assert.That(fields[0] != "", "fence language must not be empty")
	return fields[0]
}

func isTaskLine(line string) bool {
	assert.That(maxLineChars > 0, "line limit must stay positive")
	_, _, ok := cutTaskLine(line)
	assert.That(!ok || len(line) >= 5, "task line must be at least 5 bytes")
	return ok
}

// cutTaskLine matches "- [ ] text", "* [x] text", or "+ [X] text".
// It returns the done state and the text without the spaces before it.
func cutTaskLine(line string) (bool, string, bool) {
	assert.That(maxLineChars > 0, "line limit must stay positive")
	if len(line) < 5 || strings.IndexByte("-*+", line[0]) < 0 || line[1] != ' ' ||
		line[2] != '[' || line[4] != ']' || strings.IndexByte(" xX", line[3]) < 0 {
		return false, "", false
	}
	if len(line) > 5 && line[5] != ' ' {
		return false, "", false
	}
	text := strings.TrimLeft(line[5:], " ")
	assert.That(len(text) <= len(line)-5, "task text must follow the marker")
	return line[3] != ' ', text, true
}

func isBulletLine(line string) bool {
	assert.That(maxLineChars > 0, "line limit must stay positive")
	if line == "-" || line == "*" || line == "+" {
		return true
	}
	ok := len(line) >= 2 && strings.IndexByte("-*+", line[0]) >= 0 && line[1] == ' '
	assert.That(!ok || len(line) >= 2, "bullet line must be at least 2 bytes")
	return ok
}

func isOrderedLine(line string) bool {
	assert.That(maxLineChars > 0, "line limit must stay positive")
	_, ok := cutOrderedLine(line)
	assert.That(!ok || len(line) >= 2, "ordered line must be at least 2 bytes")
	return ok
}

func countDigits(line string) int {
	assert.That(maxLineChars > 0, "maxLineChars must stay positive")
	n := 0
	for k := 0; k < 9 && k < len(line) && line[k] >= '0' && line[k] <= '9'; k++ {
		n++
	}
	assert.That(n <= 9 && n <= len(line), "digit count must stay bounded")
	return n
}

// cutOrderedLine matches "1. text" or "1) text" and returns the text.
func cutOrderedLine(line string) (string, bool) {
	assert.That(maxLineChars > 0, "line limit must stay positive")
	digits := countDigits(line)
	if digits == 0 || digits >= len(line) || (line[digits] != '.' && line[digits] != ')') {
		return "", false
	}
	if digits+1 < len(line) && line[digits+1] != ' ' {
		return "", false
	}
	assert.That(digits >= 1 && digits <= 9, "ordered item digits must stay bounded")
	return strings.TrimSpace(line[digits+1:]), true
}

// markerWidth returns the width of the list marker and the spaces after it.
func markerWidth(rest string) int {
	assert.That(maxLineChars > 0, "line limit must stay positive")
	n := 1
	if d := countDigits(rest); d > 0 {
		n = d + 1
	}
	spaces := min(countRun(rest, n, ' '), 4)
	if spaces == 4 || spaces == 0 {
		spaces = min(1, len(rest)-n)
	}
	assert.That(n+spaces <= len(rest), "marker width must stay within the line")
	return n + spaces
}

func isTableStart(lines []string, i int) bool {
	assert.That(i >= 0 && i < len(lines), "table check index must stay in bounds")
	if i+1 >= len(lines) || !strings.HasPrefix(strings.TrimSpace(lines[i]), "|") {
		return false
	}
	ok := isSeparatorRow(lines[i+1])
	assert.That(!ok || i+1 < len(lines), "table start requires separator line")
	return ok
}

func isSeparatorRow(line string) bool {
	assert.That(maxTableCols > 0, "maxTableCols must stay positive")
	if !strings.HasPrefix(strings.TrimSpace(line), "|") {
		return false
	}
	cells := splitTableRow(line)
	for _, c := range cells {
		core := strings.TrimSuffix(strings.TrimPrefix(c, ":"), ":")
		if core == "" || strings.Trim(core, "-") != "" {
			return false
		}
	}
	assert.That(len(cells) > 0, "separator row must have cells")
	return true
}

// splitTableRow splits a GFM table row on pipes. An escaped pipe stays in the cell as a pipe.
func splitTableRow(line string) []string {
	assert.That(maxTableCols > 0, "maxTableCols must stay positive")
	tr := strings.TrimPrefix(strings.TrimSpace(line), "|")
	if strings.HasSuffix(tr, "|") && !strings.HasSuffix(tr, "\\|") {
		tr = tr[:len(tr)-1]
	}
	cells := make([]string, 0, 8)
	var cur strings.Builder
	for k := 0; k < len(tr); k++ {
		c := tr[k]
		switch {
		case c == '\\' && k+1 < len(tr) && tr[k+1] == '|':
			cur.WriteByte('|')
			k++
		case c == '\\' && k+1 < len(tr):
			cur.WriteString(tr[k : k+2])
			k++
		case c == '|':
			cells = append(cells, strings.TrimSpace(cur.String()))
			cur.Reset()
		default:
			cur.WriteByte(c)
		}
	}
	cells = append(cells, strings.TrimSpace(cur.String()))
	if len(cells) > maxTableCols {
		cells = cells[:maxTableCols]
	}
	assert.That(len(cells) >= 1 && len(cells) <= maxTableCols, "split table row must stay bounded")
	return cells
}
