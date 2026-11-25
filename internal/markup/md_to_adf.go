package markup

import (
	"fmt"
	"strings"

	"github.com/infrashift/mcp-jira/internal/assert"
)

// MarkdownToADF converts CommonMark and GFM Markdown into an ADF v1 Document.
func MarkdownToADF(md string) Document {
	assert.That(maxLines > 0, "maxLines must stay positive")
	normalized := strings.ReplaceAll(md, "\r\n", "\n")
	lines := strings.Split(normalized, "\n")
	if len(lines) > maxLines {
		lines = lines[:maxLines]
	}
	blocks := make([]Node, 0, 16)
	i := 0
	for step := 0; step < len(lines) && i < len(lines); step++ {
		line := lines[i]
		if strings.TrimSpace(line) == "" {
			i++
			continue
		}
		block, next := parseBlock(lines, i)
		blocks = append(blocks, block)
		if next <= i {
			i++
		} else {
			i = next
		}
	}
	doc := NewDocument(blocks)
	assert.That(doc.Type == adfDocType, "result document must have type doc")
	return doc
}

func parseBlock(lines []string, i int) (Node, int) {
	assert.That(i >= 0 && i < len(lines), "block line index must stay in bounds")
	trimmed := strings.TrimSpace(lines[i])
	assert.That(trimmed != "", "block start line must not be empty")
	if strings.HasPrefix(trimmed, "```") {
		return parseCodeBlock(lines, i)
	}
	if level, text, ok := matchHeading(trimmed); ok {
		return Heading(level, parseInlines(text)), i + 1
	}
	if isRuleLine(trimmed) {
		return Node{Type: "rule"}, i + 1
	}
	if strings.HasPrefix(trimmed, ">") {
		return parseQuoteOrPanel(lines, i)
	}
	if isTaskLine(trimmed) {
		return parseTaskList(lines, i)
	}
	if isBulletLine(trimmed) {
		return parseBulletList(lines, i)
	}
	if isOrderedLine(trimmed) {
		return parseOrderedList(lines, i)
	}
	if isTableStart(lines, i) {
		return parseTable(lines, i)
	}
	return parseParagraph(lines, i)
}

func parseCodeBlock(lines []string, start int) (Node, int) {
	assert.That(start >= 0 && start < len(lines), "code fence start must stay in bounds")
	lang := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(lines[start]), "```"))
	var body []string
	i := start + 1
	for step := 0; step < len(lines)-start && i < len(lines); step++ {
		if strings.HasPrefix(strings.TrimSpace(lines[i]), "```") {
			i++
			break
		}
		body = append(body, lines[i])
		i++
	}
	attrs := map[string]any{}
	if lang != "" {
		attrs["language"] = lang
	}
	node := Node{
		Type:    "codeBlock",
		Attrs:   attrs,
		Content: []Node{TextNode(strings.Join(body, "\n"))},
	}
	assert.That(i > start, "code block parser must advance line index")
	return node, i
}

func parseQuoteOrPanel(lines []string, start int) (Node, int) {
	assert.That(start >= 0 && start < len(lines), "quote start must stay in bounds")
	var quoted []string
	i := start
	for step := 0; step < len(lines)-start && i < len(lines); step++ {
		tr := strings.TrimSpace(lines[i])
		if !strings.HasPrefix(tr, ">") {
			break
		}
		quoted = append(quoted, strings.TrimSpace(strings.TrimPrefix(tr, ">")))
		i++
	}
	assert.That(len(quoted) > 0, "quote block must have at least one line")
	if ptype, rest, ok := matchAlertPanel(quoted); ok {
		return Node{
			Type:    "panel",
			Attrs:   map[string]any{"panelType": ptype},
			Content: []Node{Paragraph(parseInlines(rest))},
		}, i
	}
	return Node{
		Type:    "blockquote",
		Content: []Node{Paragraph(parseInlines(strings.Join(quoted, " ")))},
	}, i
}

func matchAlertPanel(quoted []string) (string, string, bool) {
	assert.That(len(quoted) > 0, "alert lines must not be empty")
	first := strings.TrimSpace(quoted[0])
	panelType := ""
	switch first {
	case "[!NOTE]":
		panelType = "info"
	case "[!TIP]":
		panelType = "success"
	case "[!IMPORTANT]":
		panelType = "note"
	case "[!WARNING]":
		panelType = "warning"
	case "[!CAUTION]":
		panelType = "error"
	default:
		assert.That(panelType == "", "non-alert must keep empty panelType")
		return "", "", false
	}
	rest := strings.TrimSpace(strings.Join(quoted[1:], " "))
	assert.That(panelType != "", "matched alert must set panelType")
	return panelType, rest, true
}

func parseTaskList(lines []string, start int) (Node, int) {
	assert.That(start >= 0 && start < len(lines), "task list start must stay in bounds")
	items := make([]Node, 0, 8)
	i := start
	for step := 0; step < len(lines)-start && i < len(lines); step++ {
		tr := strings.TrimSpace(lines[i])
		done, text, ok := cutTaskLine(tr)
		if !ok {
			break
		}
		state := "TODO"
		if done {
			state = "DONE"
		}
		items = append(items, Node{
			Type:    "taskItem",
			Attrs:   map[string]any{"localId": fmt.Sprintf("task-%d", len(items)+1), "state": state},
			Content: parseInlines(text),
		})
		i++
	}
	assert.That(len(items) > 0, "task list must contain at least one item")
	return Node{
		Type:    "taskList",
		Attrs:   map[string]any{"localId": fmt.Sprintf("tasks-%d", start+1)},
		Content: items,
	}, i
}

func parseBulletList(lines []string, start int) (Node, int) {
	assert.That(start >= 0 && start < len(lines), "bullet list start must stay in bounds")
	items := make([]Node, 0, 8)
	i := start
	for step := 0; step < len(lines)-start && i < len(lines); step++ {
		tr := strings.TrimSpace(lines[i])
		if isTaskLine(tr) || !isBulletLine(tr) {
			break
		}
		text := strings.TrimSpace(tr[2:])
		items = append(items, Node{
			Type:    "listItem",
			Content: []Node{Paragraph(parseInlines(text))},
		})
		i++
	}
	assert.That(len(items) > 0, "bullet list must contain at least one item")
	return Node{Type: "bulletList", Content: items}, i
}

func parseOrderedList(lines []string, start int) (Node, int) {
	assert.That(start >= 0 && start < len(lines), "ordered list start must stay in bounds")
	items := make([]Node, 0, 8)
	i := start
	for step := 0; step < len(lines)-start && i < len(lines); step++ {
		tr := strings.TrimSpace(lines[i])
		text, ok := cutOrderedLine(tr)
		if !ok {
			break
		}
		items = append(items, Node{
			Type:    "listItem",
			Content: []Node{Paragraph(parseInlines(text))},
		})
		i++
	}
	assert.That(len(items) > 0, "ordered list must contain at least one item")
	return Node{Type: "orderedList", Content: items}, i
}

func parseTable(lines []string, start int) (Node, int) {
	assert.That(start >= 0 && start+1 < len(lines), "table must have header and separator")
	headers := splitTableRow(lines[start])
	rows := []Node{buildTableRow(headers, "tableHeader")}
	i := start + 2
	for step := 0; step < len(lines)-start && i < len(lines); step++ {
		tr := strings.TrimSpace(lines[i])
		if !strings.HasPrefix(tr, "|") {
			break
		}
		cells := splitTableRow(tr)
		rows = append(rows, buildTableRow(cells, "tableCell"))
		i++
	}
	assert.That(len(rows) >= 1, "table must contain at least a header row")
	return Node{Type: "table", Content: rows}, i
}

func buildTableRow(cells []string, cellType string) Node {
	assert.That(cellType == "tableHeader" || cellType == "tableCell", "cellType must be valid")
	limit := min(len(cells), maxTableCols)
	nodes := make([]Node, 0, limit)
	for c := 0; c < limit; c++ {
		nodes = append(nodes, Node{
			Type:    cellType,
			Content: []Node{Paragraph(parseInlines(cells[c]))},
		})
	}
	assert.That(len(nodes) == limit, "built table row must match column count")
	return Node{Type: "tableRow", Content: nodes}
}

func parseParagraph(lines []string, start int) (Node, int) {
	assert.That(start >= 0 && start < len(lines), "paragraph start must stay in bounds")
	var parts []string
	i := start
	for step := 0; step < len(lines)-start && i < len(lines); step++ {
		tr := strings.TrimSpace(lines[i])
		if tr == "" || (i > start && isBlockBoundary(lines, i)) {
			break
		}
		parts = append(parts, tr)
		i++
	}
	assert.That(len(parts) > 0, "paragraph must have at least one line")
	return Paragraph(parseInlines(strings.Join(parts, " "))), i
}

func isBlockBoundary(lines []string, i int) bool {
	assert.That(i >= 0 && i < len(lines), "boundary line index must stay in bounds")
	tr := strings.TrimSpace(lines[i])
	_, _, heading := matchHeading(tr)
	res := strings.HasPrefix(tr, "```") || heading || isRuleLine(tr) ||
		strings.HasPrefix(tr, ">") || isTaskLine(tr) || isBulletLine(tr) ||
		isOrderedLine(tr) || isTableStart(lines, i)
	assert.That(tr != "" || !res, "empty line is not a block boundary")
	return res
}

func parseInlines(s string) []Node {
	assert.That(maxLineChars > 0, "maxLineChars must stay positive")
	if len(s) > maxLineChars {
		s = s[:maxLineChars]
	}
	if s == "" {
		return []Node{TextNode("")}
	}
	nodes := make([]Node, 0, 8)
	var plain strings.Builder
	i := 0
	for step := 0; step < len(s) && i < len(s); step++ {
		node, next, ok := matchInlineToken(s, i)
		if ok {
			if plain.Len() > 0 {
				nodes = append(nodes, TextNode(plain.String()))
				plain.Reset()
			}
			nodes = append(nodes, node)
			i = next
			continue
		}
		plain.WriteByte(s[i])
		i++
	}
	if plain.Len() > 0 {
		nodes = append(nodes, TextNode(plain.String()))
	}
	assert.That(len(nodes) > 0, "non-empty inline string must yield nodes")
	return nodes
}

func matchInlineToken(s string, i int) (Node, int, bool) {
	assert.That(i >= 0 && i < len(s), "inline index must stay in bounds")
	rest := s[i:]
	if strings.HasPrefix(rest, "`") {
		return matchDelimited(s, i, "`", "code")
	}
	if strings.HasPrefix(rest, "**") {
		return matchDelimited(s, i, "**", "strong")
	}
	if strings.HasPrefix(rest, "~~") {
		return matchDelimited(s, i, "~~", "strike")
	}
	if strings.HasPrefix(rest, "*") {
		return matchDelimited(s, i, "*", "em")
	}
	if strings.HasPrefix(rest, "[") {
		return matchLink(s, i)
	}
	assert.That(i < len(s), "inline token check keeps index in bounds")
	return Node{}, i, false
}

func matchDelimited(s string, i int, delim, markType string) (Node, int, bool) {
	assert.That(delim != "" && markType != "", "delimiter and markType must not be empty")
	start := i + len(delim)
	if start >= len(s) {
		return Node{}, i, false
	}
	rel := strings.Index(s[start:], delim)
	if rel <= 0 {
		return Node{}, i, false
	}
	text := s[start : start+rel]
	next := start + rel + len(delim)
	assert.That(next > i && next <= len(s), "matched delimiter must advance index")
	return TextNode(text, Mark{Type: markType}), next, true
}

func matchLink(s string, i int) (Node, int, bool) {
	assert.That(i >= 0 && i < len(s) && s[i] == '[', "link must start with [")
	closeBracket := strings.Index(s[i+1:], "](")
	if closeBracket <= 0 {
		return Node{}, i, false
	}
	label := s[i+1 : i+1+closeBracket]
	urlStart := i + 1 + closeBracket + 2
	closeParen := strings.IndexByte(s[urlStart:], ')')
	if closeParen <= 0 {
		return Node{}, i, false
	}
	href := strings.TrimSpace(s[urlStart : urlStart+closeParen])
	next := urlStart + closeParen + 1
	assert.That(next > i && next <= len(s), "matched link must advance index")
	return TextNode(label, Mark{Type: "link", Attrs: map[string]any{"href": href}}), next, true
}

func matchHeading(line string) (int, string, bool) {
	assert.That(maxLineChars > 0, "line limit must stay positive")
	level := 0
	for k := 0; k < 6 && k < len(line); k++ {
		if line[k] != '#' {
			break
		}
		level++
	}
	if level == 0 || level >= len(line) || line[level] != ' ' {
		return 0, "", false
	}
	assert.That(level >= 1 && level <= 6, "matched heading level must stay within 1..6")
	return level, strings.TrimSpace(line[level+1:]), true
}

func isRuleLine(line string) bool {
	assert.That(maxLineChars > 0, "line limit must stay positive")
	ok := line == "---" || line == "***" || line == "___"
	assert.That(!ok || len(line) == 3, "rule line length must equal 3")
	return ok
}

func isTaskLine(line string) bool {
	assert.That(maxLineChars > 0, "line limit must stay positive")
	_, _, ok := cutTaskLine(line)
	assert.That(!ok || len(line) >= 6, "task line must be at least 6 bytes")
	return ok
}

func cutTaskLine(line string) (bool, string, bool) {
	assert.That(maxLineChars > 0, "line limit must stay positive")
	prefixes := []struct {
		p    string
		done bool
	}{
		{"- [ ] ", false},
		{"- [x] ", true},
		{"- [X] ", true},
		{"* [ ] ", false},
		{"* [x] ", true},
		{"* [X] ", true},
	}
	for _, item := range prefixes {
		if strings.HasPrefix(line, item.p) {
			assert.That(len(line) >= len(item.p), "task line must cover prefix")
			return item.done, strings.TrimSpace(line[len(item.p):]), true
		}
	}
	return false, "", false
}

func isBulletLine(line string) bool {
	assert.That(maxLineChars > 0, "line limit must stay positive")
	ok := strings.HasPrefix(line, "- ") || strings.HasPrefix(line, "* ")
	assert.That(!ok || len(line) >= 2, "bullet line must be at least 2 bytes")
	return ok
}

func isOrderedLine(line string) bool {
	assert.That(maxLineChars > 0, "line limit must stay positive")
	_, ok := cutOrderedLine(line)
	assert.That(!ok || len(line) >= 3, "ordered line must be at least 3 bytes")
	return ok
}

func cutOrderedLine(line string) (string, bool) {
	assert.That(maxLineChars > 0, "line limit must stay positive")
	digits := 0
	for k := 0; k < 6 && k < len(line); k++ {
		if line[k] < '0' || line[k] > '9' {
			break
		}
		digits++
	}
	if digits == 0 || digits+1 >= len(line) || line[digits] != '.' || line[digits+1] != ' ' {
		return "", false
	}
	assert.That(digits >= 1 && digits <= 6, "ordered item digits must stay bounded")
	return strings.TrimSpace(line[digits+2:]), true
}

func isTableStart(lines []string, i int) bool {
	assert.That(i >= 0 && i < len(lines), "table check index must stay in bounds")
	if i+1 >= len(lines) {
		return false
	}
	hdr := strings.TrimSpace(lines[i])
	sep := strings.TrimSpace(lines[i+1])
	ok := strings.HasPrefix(hdr, "|") && strings.HasPrefix(sep, "|") && strings.Contains(sep, "---")
	assert.That(!ok || i+1 < len(lines), "table start requires separator line")
	return ok
}

func splitTableRow(line string) []string {
	assert.That(maxTableCols > 0, "maxTableCols must stay positive")
	tr := strings.Trim(strings.TrimSpace(line), "|")
	raw := strings.Split(tr, "|")
	limit := min(len(raw), maxTableCols)
	cells := make([]string, 0, limit)
	for k := 0; k < limit; k++ {
		cells = append(cells, strings.TrimSpace(raw[k]))
	}
	assert.That(len(cells) == limit, "split table row length must match limit")
	return cells
}
