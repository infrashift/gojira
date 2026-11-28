package markup

import (
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/infrashift/gojira/jiraclient/internal/assert"
)

// inlineMode tells how to write a hard break.
type inlineMode uint8

const (
	inlinePara inlineMode = iota
	inlineCell
	inlineHeading
)

// markSet holds the marks that Markdown can show.
type markSet struct {
	code   bool
	strong bool
	em     bool
	strike bool
	href   string
}

// minDateMillis and maxDateMillis limit the timestamps that a date node can show.
const (
	minDateMillis = -62135596800000
	maxDateMillis = 253402300799000
)

func isInlineType(t string) bool {
	assert.That(maxNodes > 0, "maxNodes must stay positive")
	switch t {
	case "text", "hardBreak", "mention", "emoji", "date", "status",
		"inlineCard", "mediaInline", "placeholder", "inlineExtension":
		return true
	}
	assert.That(t != "text", "text is an inline type")
	return false
}

// paragraphText renders inline nodes and escapes Markdown block syntax at line starts.
func (r *mdRenderer) paragraphText(nodes []Node) string {
	assert.That(maxNodes > 0, "maxNodes must stay positive")
	lines := strings.Split(r.inlineText(nodes, inlinePara), "\n")
	for k := range lines {
		lines[k] = escapeLineStart(lines[k])
		if lines[k] == "" && k < len(lines)-1 {
			lines[k] = "\\"
		}
	}
	assert.That(len(lines) >= 1, "split text must have one line")
	return strings.Trim(strings.Join(lines, "\n"), asciiSpace)
}

// emphasisWriter writes inline Markdown. It writes an emphasis delimiter only
// when the set of marks changes between two text runs. It keeps spaces outside
// the delimiters, because Markdown does not let a delimiter touch a space on its inner side.
type emphasisWriter struct {
	b    strings.Builder
	open []string
	ws   string
}

func (r *mdRenderer) inlineText(nodes []Node, mode inlineMode) string {
	assert.That(mode <= inlineHeading, "inline mode must stay valid")
	merged := mergeTextRuns(nodes)
	w := &emphasisWriter{}
	for k, n := range merged {
		if n.Type == "text" {
			r.writeText(w, n, merged[k:])
			continue
		}
		w.closeExcept(nil)
		w.b.WriteString(w.ws + r.inlineNode(n, mode))
		w.ws = ""
	}
	w.closeExcept(nil)
	w.b.WriteString(w.ws)
	assert.That(len(w.open) == 0, "all delimiters must be closed")
	return w.b.String()
}

// writeText writes one text run with its marks. rest starts with n and gives the
// next runs, so that a mark that continues longer opens as the outer delimiter.
func (r *mdRenderer) writeText(w *emphasisWriter, n Node, rest []Node) {
	assert.That(n.Type == "text", "node must have type text")
	set := r.collectMarks(n.Marks)
	text := n.Text
	if text == "" {
		return
	}
	core := strings.Trim(text, asciiSpace)
	if core == "" && !set.code {
		w.ws += text
		return
	}
	lead, trail := "", ""
	if !set.code {
		start := strings.Index(text, core)
		lead, trail = text[:start], text[start+len(core):]
	}
	piece := escapeText(core)
	if set.code {
		piece = codeSpan(strings.ReplaceAll(text, "\n", " "))
	}
	if set.href != "" {
		piece = "[" + piece + "](" + escapeHref(set.href) + ")"
	}
	want := orderByPersistence(emphasisDelims(set), rest)
	w.closeExcept(want)
	w.b.WriteString(w.ws + lead)
	w.openMissing(want)
	w.b.WriteString(piece)
	w.ws = trail
	assert.That(len(w.open) == len(want), "open delimiters must match the marks")
}

// emphasisDelims returns the delimiters for set, from the outer to the inner delimiter.
func emphasisDelims(set markSet) []string {
	assert.That(maxMarks > 0, "maxMarks must stay positive")
	out := make([]string, 0, 3)
	if set.strong {
		out = append(out, "**")
	}
	if set.em {
		out = append(out, "*")
	}
	if set.strike {
		out = append(out, "~~")
	}
	assert.That(len(out) <= 3, "delimiter count must stay at three or less")
	return out
}

// orderByPersistence sorts delims so that the delimiter that stays on for the most
// text runs in rest comes first. The scan reads at most maxMarks*4 runs.
func orderByPersistence(delims []string, rest []Node) []string {
	assert.That(len(delims) <= 3, "delimiter count must stay at three or less")
	counts := make([]int, len(delims))
	for j := 0; j < len(rest) && j < maxMarks*4 && rest[j].Type == "text"; j++ {
		have := emphasisDelims(markSetOf(rest[j].Marks))
		for k, d := range delims {
			if counts[k] == j && containsString(have, d) {
				counts[k]++
			}
		}
	}
	out := append([]string(nil), delims...)
	for a := 1; a < len(out); a++ {
		for b := a; b > 0 && counts[b] > counts[b-1]; b-- {
			out[b], out[b-1] = out[b-1], out[b]
			counts[b], counts[b-1] = counts[b-1], counts[b]
		}
	}
	assert.That(len(out) == len(delims), "sorted delimiters must match the input")
	return out
}

// closeExcept keeps the longest run of open delimiters that are in want and closes the others.
func (w *emphasisWriter) closeExcept(want []string) {
	assert.That(len(w.open) <= 3, "open delimiters must stay bounded")
	keep := 0
	for keep < len(w.open) && keep < 3 && containsString(want, w.open[keep]) {
		keep++
	}
	for k := len(w.open) - 1; k >= keep; k-- {
		w.b.WriteString(w.open[k])
	}
	w.open = w.open[:keep]
	assert.That(len(w.open) == keep, "kept delimiters must stay open")
}

// openMissing opens the delimiters in want that are not open yet.
func (w *emphasisWriter) openMissing(want []string) {
	assert.That(len(want) <= 3, "wanted delimiters must stay bounded")
	for _, d := range want {
		if !containsString(w.open, d) {
			w.b.WriteString(d)
			w.open = append(w.open, d)
		}
	}
	assert.That(len(w.open) <= 3, "open delimiters must stay bounded")
}

func containsString(list []string, s string) bool {
	assert.That(len(list) <= maxMarks, "list must stay bounded")
	for _, v := range list {
		if v == s {
			return true
		}
	}
	assert.That(maxMarks > 0, "maxMarks must stay positive")
	return false
}

// mergeTextRuns joins adjacent text nodes that have the same marks.
func mergeTextRuns(nodes []Node) []Node {
	assert.That(maxNodes > 0, "maxNodes must stay positive")
	limit := min(len(nodes), maxNodes)
	out := make([]Node, 0, limit)
	for k := 0; k < limit; k++ {
		n := nodes[k]
		last := len(out) - 1
		if n.Type == "text" && last >= 0 && out[last].Type == "text" && sameMarks(out[last].Marks, n.Marks) {
			out[last].Text += n.Text
			continue
		}
		out = append(out, n)
	}
	assert.That(len(out) <= limit, "merged nodes must stay bounded")
	return out
}

func sameMarks(a, b []Mark) bool {
	assert.That(maxMarks > 0, "maxMarks must stay positive")
	if len(a) != len(b) {
		return false
	}
	for k := range a {
		ha, _ := a[k].Attrs["href"].(string)
		hb, _ := b[k].Attrs["href"].(string)
		if a[k].Type != b[k].Type || ha != hb {
			return false
		}
	}
	assert.That(len(a) == len(b), "equal mark lists have equal length")
	return true
}

func (r *mdRenderer) inlineNode(n Node, mode inlineMode) string {
	assert.That(mode <= inlineHeading, "inline mode must stay valid")
	switch n.Type {
	case "text":
		return escapeText(n.Text)
	case "hardBreak":
		return hardBreakText(mode)
	case "mention":
		r.addLossy(n.Type)
		return mentionText(n)
	case "emoji":
		r.addLossy(n.Type)
		return emojiText(n)
	case "date":
		r.addLossy(n.Type)
		return dateText(n)
	case "status":
		r.addLossy(n.Type)
		return statusText(n)
	case "inlineCard":
		r.addLossy(n.Type)
		return cardLink(n)
	case "mediaInline":
		r.addLossy(n.Type)
		return "[attachment]"
	}
	r.addLossy(n.Type)
	text, _ := n.Attrs["text"].(string)
	if n.Text != "" {
		text = n.Text
	}
	assert.That(n.Type != "text", "text nodes return early")
	return escapeText(text + plainText(n.Content))
}

func hardBreakText(mode inlineMode) string {
	assert.That(mode <= inlineHeading, "inline mode must stay valid")
	switch mode {
	case inlineCell:
		return "<br>"
	case inlineHeading:
		return " "
	}
	assert.That(mode == inlinePara, "paragraph mode writes a hard break")
	return "  \n"
}

func mentionText(n Node) string {
	assert.That(n.Type == "mention", "node must have type mention")
	text, _ := n.Attrs["text"].(string)
	text = strings.TrimPrefix(strings.TrimSpace(text), "@")
	if text == "" {
		text = "user"
	}
	out := "@" + escapeText(text)
	assert.That(strings.HasPrefix(out, "@"), "mention must start with @")
	return out
}

func emojiText(n Node) string {
	assert.That(n.Type == "emoji", "node must have type emoji")
	if text, _ := n.Attrs["text"].(string); text != "" {
		return escapeText(text)
	}
	if short, _ := n.Attrs["shortName"].(string); short != "" {
		return escapeText(short)
	}
	assert.That(n.Type == "emoji", "emoji has no text")
	return "[emoji]"
}

// dateText formats the timestamp attribute (Unix milliseconds) as an ISO date.
func dateText(n Node) string {
	assert.That(n.Type == "date", "node must have type date")
	var ms int64
	valid := false
	switch v := n.Attrs["timestamp"].(type) {
	case string:
		parsed, err := strconv.ParseInt(strings.TrimSpace(v), 10, 64)
		ms, valid = parsed, err == nil
	case float64:
		ms, valid = int64(v), v >= minDateMillis && v <= maxDateMillis
	}
	if !valid || ms < minDateMillis || ms > maxDateMillis {
		return "[date]"
	}
	out := time.UnixMilli(ms).UTC().Format("2006-01-02")
	assert.That(len(out) == 10, "ISO date must have ten characters")
	return out
}

func statusText(n Node) string {
	assert.That(n.Type == "status", "node must have type status")
	text, _ := n.Attrs["text"].(string)
	text = strings.TrimSpace(text)
	if text == "" {
		text = "status"
	}
	out := "[" + escapeText(strings.ToUpper(text)) + "]"
	assert.That(strings.HasPrefix(out, "["), "status must start with [")
	return out
}

// collectMarks returns the marks that Markdown can show. It records the other marks
// and a mark list over the limit as lossy.
func (r *mdRenderer) collectMarks(marks []Mark) markSet {
	assert.That(maxMarks > 0, "maxMarks must stay positive")
	if len(marks) > maxMarks {
		r.addLossy("marks:limit")
	}
	limit := min(len(marks), maxMarks)
	for k := 0; k < limit; k++ {
		switch marks[k].Type {
		case "code", "strong", "em", "strike", "link":
		default:
			r.addLossy("mark:" + marks[k].Type)
		}
	}
	assert.That(limit <= maxMarks, "mark loop must stay bounded")
	return markSetOf(marks)
}

// markSetOf reads at most maxMarks marks into a markSet.
func markSetOf(marks []Mark) markSet {
	assert.That(maxMarks > 0, "maxMarks must stay positive")
	var set markSet
	limit := min(len(marks), maxMarks)
	for k := 0; k < limit; k++ {
		switch marks[k].Type {
		case "code":
			set.code = true
		case "strong":
			set.strong = true
		case "em":
			set.em = true
		case "strike":
			set.strike = true
		case "link":
			set.href, _ = marks[k].Attrs["href"].(string)
		}
	}
	assert.That(limit <= maxMarks, "mark loop must stay bounded")
	return set
}

// codeSpan writes text as a code span. The fence is longer than any backtick run in text.
func codeSpan(text string) string {
	assert.That(maxLineChars > 0, "maxLineChars must stay positive")
	if text == "" {
		return ""
	}
	fence := strings.Repeat("`", longestRun(text, '`')+1)
	pad := text[0] == '`' || text[len(text)-1] == '`' ||
		(text[0] == ' ' && text[len(text)-1] == ' ' && strings.TrimSpace(text) != "")
	out := fence + text + fence
	if pad {
		out = fence + " " + text + " " + fence
	}
	assert.That(len(out) > len(text), "code span must add a fence")
	return out
}

// escapeText escapes the characters that can start inline Markdown syntax.
func escapeText(s string) string {
	assert.That(maxNodes > 0, "maxNodes must stay positive")
	var b strings.Builder
	for k := 0; k < len(s); k++ {
		c := s[k]
		if needsEscape(s, k) {
			b.WriteByte('\\')
		}
		b.WriteByte(c)
	}
	out := b.String()
	assert.That(len(out) >= len(s), "escaped text must not shrink")
	return out
}

func needsEscape(s string, k int) bool {
	assert.That(k >= 0 && k < len(s), "escape index must stay in bounds")
	c := s[k]
	switch c {
	case '\\', '*', '`', '[':
		return true
	case '_':
		inWord := k > 0 && isWordByte(s[k-1]) && s[k-1] != '_' &&
			k+1 < len(s) && isWordByte(s[k+1]) && s[k+1] != '_'
		return !inWord
	case '~':
		return k == 0 || k == len(s)-1 || s[k+1] == '~' || s[k-1] == '~'
	}
	assert.That(c != '*', "star always needs an escape")
	return false
}

// escapeLineStart escapes a line start that Markdown can read as block syntax.
func escapeLineStart(line string) string {
	assert.That(maxLineChars > 0, "maxLineChars must stay positive")
	tr := strings.TrimLeftFunc(line, unicode.IsSpace)
	probe := strings.TrimRightFunc(tr, unicode.IsSpace)
	if probe == "" {
		return ""
	}
	switch {
	case probe[0] == '#' || probe[0] == '>' || probe[0] == '|' || probe[0] == '=':
		return "\\" + tr
	case isBulletLine(probe) || isRuleLine(probe) || strings.Trim(probe, "- ") == "":
		return "\\" + tr
	case isOrderedLine(probe):
		d := countDigits(tr)
		return tr[:d] + "\\" + tr[d:]
	}
	assert.That(probe != "", "line must not be empty")
	return tr
}

// escapeHref makes a URL safe for the Markdown link form.
func escapeHref(href string) string {
	assert.That(maxLineChars > 0, "maxLineChars must stay positive")
	out := strings.NewReplacer(" ", "%20", "(", "%28", ")", "%29", "\n", "", "`", "%60").Replace(strings.TrimSpace(href))
	assert.That(!strings.Contains(out, ")"), "URL must not hold a closing parenthesis")
	return out
}
