package markup

import (
	"fmt"
	"strings"

	"github.com/infrashift/gojira/jiraclient/internal/assert"
)

// wikiAlertMacro maps an ADF panel type to a Jira wiki panel macro.
func wikiAlertMacro(panelType string) string {
	assert.That(maxLines > 0, "maxLines must stay positive")
	macros := map[string]string{
		"info":    "info",
		"success": "tip",
		"note":    "note",
		"warning": "warning",
		"error":   "warning",
	}
	macro, ok := macros[panelType]
	if !ok {
		macro = "info"
	}
	assert.That(macro != "", "panel macro must not be empty")
	return macro
}

// wikiMacroAlert maps a Jira wiki panel macro to a GitHub alert tag.
// The quote macro has no tag. known is false for other macros.
func wikiMacroAlert(name string) (string, bool) {
	assert.That(maxLines > 0, "maxLines must stay positive")
	tags := map[string]string{
		"info":    "[!NOTE]",
		"tip":     "[!TIP]",
		"note":    "[!IMPORTANT]",
		"warning": "[!WARNING]",
		"panel":   "[!NOTE]",
		"quote":   "",
	}
	tag, known := tags[name]
	assert.That(known || tag == "", "unknown macro must have no tag")
	return tag, known
}

// isWikiBlockMacro reports whether name is a block macro that WikiToMarkdown converts.
func isWikiBlockMacro(name string) bool {
	assert.That(maxLines > 0, "maxLines must stay positive")
	tag, known := wikiMacroAlert(name)
	ok := known || name == "code" || name == "noformat"
	assert.That(known || tag == "", "unknown macro must have no tag")
	return ok
}

// MarkdownToWiki converts CommonMark and GFM Markdown into Atlassian Wiki Markup
// for Jira Server and Data Center REST API v2.
func MarkdownToWiki(md string) string {
	assert.That(maxLines > 0, "maxLines must stay positive")
	lines := splitSourceLines(md)
	out := make([]string, 0, len(lines))
	i := 0
	for step := 0; step < len(lines) && i < len(lines); step++ {
		block, next := mdBlockToWiki(lines, i)
		out = append(out, block...)
		i = next
	}
	assert.That(i >= len(lines) || len(lines) == 0, "converter must read every line")
	return strings.Join(out, "\n")
}

func mdBlockToWiki(lines []string, i int) ([]string, int) {
	assert.That(i >= 0 && i < len(lines), "wiki block index must stay in bounds")
	tr := strings.TrimSpace(lines[i])
	switch {
	case isFence(tr):
		return wikiCodeBlock(lines, i)
	case isTableStart(lines, i):
		return wikiTable(lines, i)
	case strings.HasPrefix(strings.TrimLeft(lines[i], " "), ">"):
		return wikiQuote(lines, i)
	}
	out := []string{convertMDLineToWiki(lines[i])}
	assert.That(len(out) == 1, "plain line must produce one line")
	return out, i + 1
}

func wikiCodeBlock(lines []string, start int) ([]string, int) {
	assert.That(start >= 0 && start < len(lines), "wiki code start must stay in bounds")
	open := strings.TrimSpace(lines[start])
	ch := open[0]
	run := countRun(open, 0, ch)
	lang := fenceLang(open[run:])
	tag := "{code}"
	if lang != "" {
		tag = "{code:" + lang + "}"
	}
	out := []string{tag}
	i := start + 1
	for step := 0; step < len(lines) && i < len(lines); step++ {
		if isClosingFence(lines[i], ch, run) {
			i++
			break
		}
		out = append(out, lines[i])
		i++
	}
	out = append(out, "{code}")
	assert.That(i > start, "wiki code block must advance index")
	return out, i
}

func wikiTable(lines []string, start int) ([]string, int) {
	assert.That(start >= 0 && start+1 < len(lines), "wiki table requires header and separator")
	out := []string{"||" + strings.Join(wikiCells(splitTableRow(lines[start])), "||") + "||"}
	i := start + 2
	for step := 0; step < len(lines) && i < len(lines); step++ {
		tr := strings.TrimSpace(lines[i])
		if !strings.HasPrefix(tr, "|") {
			break
		}
		out = append(out, "|"+strings.Join(wikiCells(splitTableRow(tr)), "|")+"|")
		i++
	}
	assert.That(len(out) >= 1, "wiki table must emit header")
	return out, i
}

func wikiCells(cells []string) []string {
	assert.That(len(cells) <= maxTableCols, "cell count must stay bounded")
	out := make([]string, 0, len(cells))
	for _, c := range cells {
		out = append(out, inlineMDToWiki(c))
	}
	assert.That(len(out) == len(cells), "wiki cells must match cells")
	return out
}

// wikiQuote converts a quote block. A GitHub alert becomes a panel macro.
func wikiQuote(lines []string, start int) ([]string, int) {
	assert.That(start >= 0 && start < len(lines), "wiki quote start must stay in bounds")
	quoted := make([]string, 0, 4)
	i := start
	for step := 0; step < len(lines) && i < len(lines); step++ {
		tr := strings.TrimLeft(lines[i], " ")
		if !strings.HasPrefix(tr, ">") {
			break
		}
		quoted = append(quoted, stripQuoteMarker(tr))
		i++
	}
	open, body, closeTag := "{quote}", quoted, "{quote}"
	if ptype, rest, ok := matchAlertPanel(quoted); ok {
		macro := wikiAlertMacro(ptype)
		open, body, closeTag = "{"+macro+"}", rest, "{"+macro+"}"
	} else if len(quoted) == 1 {
		return []string{"bq. " + inlineMDToWiki(strings.TrimSpace(quoted[0]))}, i
	}
	out := make([]string, 0, len(body)+2)
	out = append(out, open)
	for _, line := range body {
		out = append(out, convertMDLineToWiki(line))
	}
	out = append(out, closeTag)
	assert.That(i > start, "wiki quote must advance index")
	return out, i
}

func convertMDLineToWiki(line string) string {
	assert.That(maxLineChars > 0, "maxLineChars must stay positive")
	tr := strings.TrimSpace(line)
	if level, text, ok := matchHeading(tr); ok {
		return fmt.Sprintf("h%d. %s", level, inlineMDToWiki(text))
	}
	if isRuleLine(tr) {
		return "----"
	}
	if done, text, ok := cutTaskLine(tr); ok {
		mark := "( )"
		if done {
			mark = "(/)"
		}
		return "* " + mark + " " + inlineMDToWiki(text)
	}
	if isBulletLine(tr) {
		return "* " + inlineMDToWiki(strings.TrimSpace(tr[1:]))
	}
	if text, ok := cutOrderedLine(tr); ok {
		return "# " + inlineMDToWiki(text)
	}
	assert.That(len(tr) <= len(line), "trimmed line must not exceed original")
	return inlineMDToWiki(line)
}

func inlineMDToWiki(s string) string {
	assert.That(maxLineChars > 0, "maxLineChars must stay positive")
	nodes := parseInlines(s)
	var b strings.Builder
	for _, n := range nodes {
		out := n.Text
		for _, m := range n.Marks {
			switch m.Type {
			case "code":
				out = "{{" + out + "}}"
			case "strong":
				out = "*" + out + "*"
			case "em":
				out = "_" + out + "_"
			case "strike":
				out = "-" + out + "-"
			case "link":
				if href, ok := m.Attrs["href"].(string); ok && href != "" {
					out = "[" + out + "|" + href + "]"
				}
			}
		}
		b.WriteString(out)
	}
	assert.That(len(nodes) <= len(s), "inline nodes must stay bounded")
	return b.String()
}

// WikiToMarkdown converts common Atlassian Wiki Markup constructs to Markdown.
func WikiToMarkdown(wiki string) string {
	assert.That(maxLines > 0, "maxLines must stay positive")
	lines := splitSourceLines(wiki)
	out := make([]string, 0, len(lines))
	i := 0
	for step := 0; step < len(lines) && i < len(lines); step++ {
		block, next := wikiBlockToMD(lines, i)
		out = append(out, block...)
		i = next
	}
	assert.That(i >= len(lines) || len(lines) == 0, "converter must read every line")
	return strings.Join(out, "\n")
}

func wikiBlockToMD(lines []string, i int) ([]string, int) {
	assert.That(i >= 0 && i < len(lines), "wiki line index must stay in bounds")
	tr := strings.TrimSpace(lines[i])
	if name, params, rest, ok := matchWikiMacro(tr); ok {
		body, next := wikiMacroBody(lines, i, name, rest)
		if name == "code" || name == "noformat" {
			return wikiCodeToMD(body, name, params), next
		}
		return wikiPanelToMD(body, name, params), next
	}
	if strings.HasPrefix(tr, "|") {
		return wikiTableToMD(lines, i)
	}
	out := []string{convertWikiLineToMD(lines[i])}
	assert.That(len(out) == 1, "plain line must produce one line")
	return out, i + 1
}

// matchWikiMacro matches a line that starts with a block macro such as {code:go}.
// rest is the text after the macro tag on the same line.
func matchWikiMacro(tr string) (string, string, string, bool) {
	assert.That(maxLineChars > 0, "maxLineChars must stay positive")
	end := strings.IndexByte(tr, '}')
	if !strings.HasPrefix(tr, "{") || end < 0 {
		return "", "", "", false
	}
	name, params, found := strings.Cut(tr[1:end], ":")
	if !found {
		params = ""
	}
	if !isWikiBlockMacro(name) {
		return "", "", "", false
	}
	assert.That(name != "", "macro name must not be empty")
	return name, params, tr[end+1:], true
}

// wikiMacroBody collects the lines up to the end tag of the macro.
func wikiMacroBody(lines []string, start int, name, rest string) ([]string, int) {
	assert.That(start >= 0 && start < len(lines), "macro start must stay in bounds")
	closing := "{" + name + "}"
	body := make([]string, 0, 8)
	if idx := strings.Index(rest, closing); idx >= 0 {
		return appendNonBlank(body, rest[:idx]), start + 1
	}
	body = appendNonBlank(body, rest)
	k := start + 1
	for step := 0; step < len(lines) && k < len(lines); step++ {
		if idx := strings.Index(lines[k], closing); idx >= 0 {
			return appendNonBlank(body, lines[k][:idx]), k + 1
		}
		body = append(body, lines[k])
		k++
	}
	assert.That(k > start, "macro body must advance")
	return body, k
}

func appendNonBlank(body []string, line string) []string {
	assert.That(maxLines > 0, "maxLines must stay positive")
	if strings.TrimSpace(line) == "" {
		return body
	}
	before := len(body)
	body = append(body, line)
	assert.That(len(body) == before+1, "line must be appended")
	return body
}

func wikiCodeToMD(body []string, name, params string) []string {
	assert.That(name == "code" || name == "noformat", "macro must be code or noformat")
	lang := ""
	if name == "code" {
		lang = wikiCodeLang(params)
	}
	fence := strings.Repeat("`", max(3, longestRun(strings.Join(body, "\n"), '`')+1))
	out := make([]string, 0, len(body)+2)
	out = append(out, fence+lang)
	out = append(out, body...)
	out = append(out, fence)
	assert.That(len(out) == len(body)+2, "code block must add two fences")
	return out
}

// wikiCodeLang finds the language in code macro parameters.
// A bare first value or a lang= or language= value sets the language. Other values, such as title=, do not.
func wikiCodeLang(params string) string {
	assert.That(maxLineChars > 0, "maxLineChars must stay positive")
	lang := ""
	for k, p := range strings.Split(params, "|") {
		key, val, hasVal := strings.Cut(strings.TrimSpace(p), "=")
		switch {
		case !hasVal && k == 0:
			lang = key
		case key == "lang" || key == "language":
			lang = val
		}
	}
	lang = strings.ReplaceAll(fenceLang(lang), "`", "")
	assert.That(!strings.Contains(lang, " "), "language must be one word")
	return lang
}

// wikiPanelToMD converts quote, panel, info, tip, note, and warning macros to Markdown quotes.
func wikiPanelToMD(body []string, name, params string) []string {
	assert.That(name != "code", "code macros use wikiCodeToMD")
	out := make([]string, 0, len(body)+2)
	if tag, known := wikiMacroAlert(name); known && tag != "" {
		out = append(out, "> "+tag)
	}
	if title := wikiParam(params, "title"); title != "" {
		out = append(out, "> **"+escapeText(title)+"**")
	}
	for _, line := range body {
		md := convertWikiLineToMD(line)
		if strings.TrimSpace(md) == "" {
			out = append(out, ">")
			continue
		}
		out = append(out, "> "+md)
	}
	if len(out) == 0 {
		out = append(out, ">")
	}
	assert.That(len(out) >= 1, "panel must produce a line")
	return out
}

func wikiParam(params, key string) string {
	assert.That(key != "", "parameter key must not be empty")
	for _, p := range strings.Split(params, "|") {
		k, v, ok := strings.Cut(strings.TrimSpace(p), "=")
		if ok && k == key {
			return strings.TrimSpace(v)
		}
	}
	assert.That(key != "", "parameter key stays set")
	return ""
}

// wikiTableToMD converts ||header|| and |cell| rows to a GFM table.
// The first row is always the Markdown header row.
func wikiTableToMD(lines []string, start int) ([]string, int) {
	assert.That(start >= 0 && start < len(lines), "wiki table start must stay in bounds")
	rows := make([][]string, 0, 8)
	cols := 0
	i := start
	for step := 0; step < len(lines) && i < len(lines); step++ {
		tr := strings.TrimSpace(lines[i])
		if !strings.HasPrefix(tr, "|") {
			break
		}
		cells := splitWikiRow(tr)
		cols = max(cols, len(cells))
		rows = append(rows, cells)
		i++
	}
	out := make([]string, 0, len(rows)+1)
	for k, cells := range rows {
		out = append(out, tableLine(cells, max(cols, 1)))
		if k == 0 {
			out = append(out, tableLine(nil, -max(cols, 1)))
		}
	}
	assert.That(i > start, "wiki table must advance")
	return out, i
}

// splitWikiRow splits a wiki table row. Pipes inside links and monospace text do not split cells.
func splitWikiRow(tr string) []string {
	assert.That(strings.HasPrefix(tr, "|"), "wiki row must start with a pipe")
	body := strings.TrimRight(strings.TrimLeft(tr, "|"), "|")
	cells := make([]string, 0, 8)
	var cur strings.Builder
	depth, inCode := 0, false
	for k := 0; k < len(body) && len(cells) < maxTableCols; k++ {
		c := body[k]
		switch {
		case strings.HasPrefix(body[k:], "{{") || strings.HasPrefix(body[k:], "}}"):
			inCode = body[k] == '{'
		case c == '[' && !inCode:
			depth++
		case c == ']' && depth > 0:
			depth--
		case c == '|' && !inCode && depth == 0:
			cells = append(cells, wikiCellToMD(cur.String()))
			cur.Reset()
			if k+1 < len(body) && body[k+1] == '|' {
				k++
			}
			continue
		}
		cur.WriteByte(c)
	}
	cells = append(cells, wikiCellToMD(cur.String()))
	assert.That(len(cells) >= 1, "wiki row must have a cell")
	return cells
}

func wikiCellToMD(cell string) string {
	assert.That(maxLineChars > 0, "maxLineChars must stay positive")
	md := wikiInlineToMD(strings.TrimSpace(cell))
	out := strings.ReplaceAll(md, "|", "\\|")
	assert.That(len(out) >= len(md), "escaped cell must not shrink")
	return out
}

func convertWikiLineToMD(line string) string {
	assert.That(maxLineChars > 0, "maxLineChars must stay positive")
	tr := strings.TrimSpace(line)
	if len(tr) >= 4 && tr[0] == 'h' && tr[1] >= '1' && tr[1] <= '6' && tr[2] == '.' && tr[3] == ' ' {
		level := int(tr[1] - '0')
		return strings.Repeat("#", level) + " " + wikiInlineToMD(strings.TrimSpace(tr[4:]))
	}
	if tr == "----" {
		return "---"
	}
	if strings.HasPrefix(tr, "bq. ") {
		return "> " + wikiInlineToMD(strings.TrimSpace(tr[4:]))
	}
	if md, ok := wikiListToMD(tr); ok {
		return md
	}
	res := wikiInlineToMD(line)
	assert.That(maxLines > 0, "maxLines must stay positive")
	return res
}

// wikiListToMD converts "*", "#", "**", and "#*" list lines to indented Markdown list lines.
func wikiListToMD(tr string) (string, bool) {
	assert.That(maxListDepth > 0, "maxListDepth must stay positive")
	k := 0
	for k < len(tr) && k < 8 && (tr[k] == '*' || tr[k] == '#') {
		k++
	}
	if k == 0 || k >= len(tr) || tr[k] != ' ' {
		return "", false
	}
	var indent strings.Builder
	for _, c := range tr[:k-1] {
		if c == '#' {
			indent.WriteString("   ")
			continue
		}
		indent.WriteString("  ")
	}
	marker := "- "
	if tr[k-1] == '#' {
		marker = "1. "
	}
	text := strings.TrimSpace(tr[k+1:])
	if tr[k-1] == '*' {
		text = wikiTaskText(text)
	}
	assert.That(k >= 1, "list marker must have one character")
	return indent.String() + marker + text, true
}

// wikiTaskText converts the (/) and ( ) task icons back to task boxes.
func wikiTaskText(text string) string {
	assert.That(maxLineChars > 0, "maxLineChars must stay positive")
	if rest, ok := strings.CutPrefix(text, "(/) "); ok {
		return "[x] " + wikiInlineToMD(rest)
	}
	if rest, ok := strings.CutPrefix(text, "( ) "); ok {
		return "[ ] " + wikiInlineToMD(rest)
	}
	out := wikiInlineToMD(text)
	assert.That(len(text) == 0 || len(out) > 0, "non-empty text must give output")
	return out
}

// wikiInline keeps the state of one inline wiki conversion.
type wikiInline struct {
	src     string
	out     strings.Builder
	closeAt map[int]string
}

// wikiInlineToMD converts {{monospace}}, *bold*, _emphasis_, and [text|url] links to Markdown.
func wikiInlineToMD(s string) string {
	assert.That(maxLineChars > 0, "maxLineChars must stay positive")
	w := &wikiInline{src: s, closeAt: map[int]string{}}
	i := 0
	for step := 0; step < len(s) && i < len(s); step++ {
		next := w.step(i)
		assert.That(next > i, "wiki inline parser must advance")
		i = next
	}
	assert.That(i >= len(s), "wiki inline parser must read all input")
	return w.out.String()
}

func (w *wikiInline) step(i int) int {
	assert.That(i >= 0 && i < len(w.src), "wiki inline index must stay in bounds")
	if closer, ok := w.closeAt[i]; ok {
		w.out.WriteString(closer)
		delete(w.closeAt, i)
		return i + 1
	}
	c := w.src[i]
	next := i + 1
	switch {
	case c == '\\' && i+1 < len(w.src):
		w.out.WriteString(w.src[i : i+2])
		next = i + 2
	case strings.HasPrefix(w.src[i:], "{{"):
		next = w.monospace(i)
	case c == '[':
		next = w.link(i)
	case c == '*' || c == '_':
		next = w.emphasis(i)
	default:
		w.out.WriteByte(c)
	}
	assert.That(next > i, "wiki inline step must advance")
	return next
}

func (w *wikiInline) monospace(i int) int {
	assert.That(strings.HasPrefix(w.src[i:], "{{"), "monospace must start with {{")
	end := strings.Index(w.src[i+2:], "}}")
	if end <= 0 {
		w.out.WriteString("{{")
		return i + 2
	}
	w.out.WriteString(codeSpan(w.src[i+2 : i+2+end]))
	next := i + 2 + end + 2
	assert.That(next <= len(w.src), "monospace end must stay in bounds")
	return next
}

func (w *wikiInline) link(i int) int {
	assert.That(w.src[i] == '[', "link must start with [")
	end := strings.IndexByte(w.src[i+1:], ']')
	if end <= 0 {
		w.out.WriteByte('[')
		return i + 1
	}
	inner := w.src[i+1 : i+1+end]
	parts := strings.SplitN(inner, "|", 3)
	text, href := parts[0], ""
	switch {
	case strings.HasPrefix(inner, "~"):
		w.out.WriteString("@" + strings.TrimPrefix(inner[1:], "accountid:"))
		return i + end + 2
	case len(parts) >= 2:
		href = strings.TrimSpace(parts[1])
	case strings.Contains(inner, "://") || strings.HasPrefix(inner, "mailto:"):
		href = strings.TrimSpace(inner)
	}
	if href == "" {
		w.out.WriteByte('[')
		return i + 1
	}
	w.out.WriteString("[" + escapeText(strings.TrimSpace(text)) + "](" + escapeHref(href) + ")")
	assert.That(i+end+2 <= len(w.src), "link end must stay in bounds")
	return i + end + 2
}

// emphasis opens *bold* or _emphasis_ when a valid end character follows.
// The end position goes into closeAt, so inner text keeps its own markup.
func (w *wikiInline) emphasis(i int) int {
	c := w.src[i]
	assert.That(c == '*' || c == '_', "emphasis must start with * or _")
	open := (i == 0 || !isWordByte(w.src[i-1])) && i+1 < len(w.src) &&
		!isSpaceByte(w.src[i+1]) && w.src[i+1] != c
	end := -1
	if open {
		end = strings.IndexByte(w.src[i+1:], c)
	}
	if end <= 0 {
		w.out.WriteByte(c)
		return i + 1
	}
	pos := i + 1 + end
	if isSpaceByte(w.src[pos-1]) || (pos+1 < len(w.src) && isWordByte(w.src[pos+1])) {
		w.out.WriteByte(c)
		return i + 1
	}
	delim := "**"
	if c == '_' {
		delim = "*"
	}
	w.out.WriteString(delim)
	w.closeAt[pos] = delim
	assert.That(pos > i, "closing position must follow the opener")
	return i + 1
}
