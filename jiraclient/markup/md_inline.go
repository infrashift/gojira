package markup

import (
	"strings"
	"unicode/utf8"

	"github.com/infrashift/gojira/jiraclient/internal/assert"
)

// asciiPunct lists the characters that a backslash can escape.
const asciiPunct = "!\"#$%&'()*+,-./:;<=>?@[\\]^_`{|}~"

// asciiSpace lists the ASCII space characters.
const asciiSpace = " \t\n\r\v\f"

// openMark is an inline mark that the parser opened and did not close yet.
type openMark struct {
	mark  Mark
	delim string
}

// inlineParser keeps the state of one inline parse.
type inlineParser struct {
	src      string
	nodes    []Node
	plain    strings.Builder
	open     []openMark
	last     map[string]int
	budget   int
	linkMid  int
	linkNext int
}

// parseInlines converts one line of inline Markdown into ADF inline nodes.
// It never returns a text node that has no text.
func parseInlines(s string) []Node {
	assert.That(maxLineChars > 0, "maxLineChars must stay positive")
	src := truncateUTF8(s, maxLineChars)
	if src == "" {
		return nil
	}
	p := newInlineParser(src)
	i := 0
	for step := 0; step < len(src) && i < len(src); step++ {
		i = p.step(i)
	}
	p.flush()
	assert.That(len(p.nodes) <= len(src), "inline node count must not exceed input bytes")
	return p.nodes
}

func newInlineParser(src string) *inlineParser {
	assert.That(src != "", "inline source must not be empty")
	p := &inlineParser{src: src, linkMid: -1, last: map[string]int{}, budget: 4 * len(src)}
	delims := []string{"*", "**", "_", "__", "~~", "](", ")"}
	for _, d := range delims {
		p.last[d] = strings.LastIndex(src, d)
	}
	assert.That(len(p.last) == len(delims), "every delimiter must have a last index")
	return p
}

func (p *inlineParser) step(i int) int {
	assert.That(i >= 0 && i < len(p.src), "inline index must stay in bounds")
	if p.linkMid >= 0 && i > p.linkMid {
		p.dropLink()
	}
	c := p.src[i]
	next := i + 1
	switch {
	case c == '\\':
		next = p.escape(i)
	case c == '`':
		next = p.codeSpan(i)
	case c == '*' || c == '_':
		next = p.emphasis(i)
	case c == '~':
		next = p.strike(i)
	case c == '[':
		next = p.linkOpen(i)
	case c == ']' && i == p.linkMid:
		next = p.linkClose()
	default:
		p.plain.WriteByte(c)
	}
	assert.That(next > i, "inline parser must advance")
	return next
}

func (p *inlineParser) escape(i int) int {
	assert.That(p.src[i] == '\\', "escape must start with a backslash")
	if i+1 < len(p.src) && strings.IndexByte(asciiPunct, p.src[i+1]) >= 0 {
		p.plain.WriteByte(p.src[i+1])
		return i + 2
	}
	p.plain.WriteByte('\\')
	assert.That(i < len(p.src), "escape index must stay in bounds")
	return i + 1
}

func (p *inlineParser) codeSpan(i int) int {
	assert.That(p.src[i] == '`', "code span must start with a backtick")
	run := countRun(p.src, i, '`')
	end := findCodeClose(p.src, i+run, run)
	if end < 0 {
		p.plain.WriteString(p.src[i : i+run])
		return i + run
	}
	body := trimCodePad(strings.ReplaceAll(p.src[i+run:end], "\n", " "))
	p.flush()
	if body != "" {
		p.nodes = append(p.nodes, TextNode(body, p.codeMarks()...))
	}
	assert.That(end+run > i, "code span must advance")
	return end + run
}

// findCodeClose returns the start of the next backtick run with length run.
func findCodeClose(s string, from, run int) int {
	assert.That(run > 0, "backtick run must be positive")
	pos := from
	for step := 0; step < len(s) && pos < len(s); step++ {
		rel := strings.IndexByte(s[pos:], '`')
		if rel < 0 {
			return -1
		}
		start := pos + rel
		r := countRun(s, start, '`')
		if r == run {
			return start
		}
		pos = start + r
	}
	assert.That(pos >= from, "code close search must move forward")
	return -1
}

// trimCodePad removes one space at each end when both ends have a space.
func trimCodePad(body string) string {
	assert.That(maxLineChars > 0, "maxLineChars must stay positive")
	if len(body) >= 2 && body[0] == ' ' && body[len(body)-1] == ' ' && strings.TrimSpace(body) != "" {
		body = body[1 : len(body)-1]
	}
	assert.That(len(body) <= maxLineChars, "code body must stay bounded")
	return body
}

// emphasis handles a run of * or _ characters. The run first closes open
// em and strong marks, then opens new marks. Other characters of the run stay text.
func (p *inlineParser) emphasis(i int) int {
	c := p.src[i]
	assert.That(c == '*' || c == '_', "emphasis must start with * or _")
	run := countRun(p.src, i, c)
	end := i + run
	used := 0
	if p.canClose(i, run) {
		used = p.closeRun(c, run, p.canOpen(i, run))
	}
	var opens []string
	if used < run && p.canOpen(i, run) {
		opens = p.planOpen(c, run-used, end)
	}
	opened := 0
	for _, d := range opens {
		opened += len(d)
	}
	p.plain.WriteString(p.src[i+used : end-opened])
	for _, d := range opens {
		typ := "em"
		if len(d) == 2 {
			typ = "strong"
		}
		p.flush()
		p.open = append(p.open, openMark{mark: Mark{Type: typ}, delim: d})
	}
	assert.That(used+opened <= run, "a run must not use more characters than it has")
	return end
}

// closeRun closes open em and strong marks of character c, from the innermost mark.
// It returns the number of run characters that it used.
func (p *inlineParser) closeRun(c byte, run int, both bool) int {
	assert.That(run > 0, "run must not be empty")
	used := 0
	for step := 0; step < 3 && used < run; step++ {
		k := len(p.open) - 1
		for k >= 0 && !p.closable(p.open[k].delim, c, run, run-used, both) {
			k--
		}
		if k < 0 {
			break
		}
		p.flush()
		used += len(p.open[k].delim)
		p.open = append(p.open[:k], p.open[k+1:]...)
	}
	assert.That(used <= run, "closed characters must fit the run")
	return used
}

// closable reports whether a run of c with left characters can close an opener with delim.
func (p *inlineParser) closable(delim string, c byte, run, left int, both bool) bool {
	assert.That(delim != "" && run > 0, "delimiter and run must not be empty")
	ok := delim[0] == c && len(delim) <= left && (!both || !ruleOfThree(len(delim), run))
	assert.That(!ok || left > 0, "a closable opener needs run characters")
	return ok
}

// ruleOfThree applies the CommonMark rule for a run that can open and close.
// Such a run does not close an opener when the sum of the two lengths is a multiple of three.
// This rule does not apply when both lengths are multiples of three.
func ruleOfThree(opener, run int) bool {
	assert.That(opener > 0 && run > 0, "delimiter lengths must be positive")
	blocked := (opener+run)%3 == 0 && (opener%3 != 0 || run%3 != 0)
	assert.That(!blocked || opener != run || opener%3 != 0, "equal multiples of three are not blocked")
	return blocked
}

// planOpen returns the delimiters that the rest of a run opens, outer delimiter first.
// A delimiter opens only when an applicable end delimiter follows.
func (p *inlineParser) planOpen(c byte, remaining, from int) []string {
	assert.That(remaining > 0, "remaining run must not be empty")
	double, single := string([]byte{c, c}), string([]byte{c})
	out := make([]string, 0, 2)
	if remaining >= 2 && p.openIndex("strong") < 0 && p.hasCloser(from, double) {
		out = append(out, double)
		remaining -= 2
	}
	if remaining >= 1 && p.openIndex("em") < 0 && p.hasCloser(from, single) {
		out = append(out, single)
	}
	assert.That(len(out) <= 2, "a run opens two marks or less")
	return out
}

func (p *inlineParser) strike(i int) int {
	assert.That(p.src[i] == '~', "strike must start with a tilde")
	if i+1 < len(p.src) && p.src[i+1] == '~' {
		return p.toggle(i, "~~", "strike")
	}
	p.plain.WriteByte('~')
	assert.That(i+1 <= len(p.src), "strike index must stay in bounds")
	return i + 1
}

// toggle opens or closes the mark typ for the delimiter delim at index i.
func (p *inlineParser) toggle(i int, delim, typ string) int {
	assert.That(delim != "" && typ != "", "delimiter and mark type must not be empty")
	next := i + len(delim)
	if k := p.openIndex(typ); k >= 0 {
		if p.open[k].delim == delim && p.canClose(i, len(delim)) {
			p.flush()
			p.open = append(p.open[:k], p.open[k+1:]...)
			return next
		}
		p.plain.WriteString(delim)
		return next
	}
	if p.canOpen(i, len(delim)) && p.hasCloser(next, delim) {
		p.flush()
		p.open = append(p.open, openMark{mark: Mark{Type: typ}, delim: delim})
		return next
	}
	p.plain.WriteString(delim)
	assert.That(next > i, "toggle must advance")
	return next
}

// hasCloser reports whether a valid end delimiter for delim follows index from.
// A run of the same character must fit the delimiter.
// A double delimiter needs two or more bytes. A single delimiter needs a length other than two.
// The scan budget keeps the total work linear in the input length.
func (p *inlineParser) hasCloser(from int, delim string) bool {
	assert.That(delim != "", "delimiter must not be empty")
	if p.last[delim] < from {
		return false
	}
	pos := from
	for step := 0; step < len(p.src) && pos < len(p.src) && p.budget > 0; step++ {
		rel := strings.Index(p.src[pos:], delim)
		if rel < 0 {
			return false
		}
		at := pos + rel
		if trailingBackslashes(p.src[:at])%2 == 1 {
			p.budget -= rel + 1
			pos = at + 1
			continue
		}
		run := countRun(p.src, at, delim[0])
		p.budget -= rel + run
		fits := (len(delim) == 2 && run >= 2) || (len(delim) == 1 && run != 2)
		if fits && p.canClose(at, run) {
			return true
		}
		pos = at + run
	}
	assert.That(pos >= from, "closer scan must move forward")
	return false
}

func (p *inlineParser) canOpen(i, n int) bool {
	assert.That(n > 0 && i+n <= len(p.src), "open delimiter must stay in bounds")
	if i+n >= len(p.src) || isSpaceByte(p.src[i+n]) {
		return false
	}
	ok := p.src[i] != '_' || i == 0 || !isWordByte(p.src[i-1])
	assert.That(i+n < len(p.src), "open check keeps a following byte")
	return ok
}

func (p *inlineParser) canClose(i, n int) bool {
	assert.That(n > 0 && i+n <= len(p.src), "close delimiter must stay in bounds")
	if i == 0 || isSpaceByte(p.src[i-1]) {
		return false
	}
	ok := p.src[i] != '_' || i+n >= len(p.src) || !isWordByte(p.src[i+n])
	assert.That(i > 0, "close check keeps a previous byte")
	return ok
}

func (p *inlineParser) openIndex(typ string) int {
	assert.That(typ != "", "mark type must not be empty")
	for k := range p.open {
		if p.open[k].mark.Type == typ {
			return k
		}
	}
	assert.That(len(p.open) <= maxMarks, "open marks must stay bounded")
	return -1
}

// codeCrosses reports whether a code span that starts in s[from:mid] ends at or after mid.
// A code span binds tighter than a link, so such a label is not a link label.
func codeCrosses(s string, from, mid int) bool {
	assert.That(from <= mid && mid <= len(s), "label bounds must stay in the string")
	pos := from
	for step := 0; step < mid-from && pos < mid; step++ {
		rel := strings.IndexByte(s[pos:mid], '`')
		if rel < 0 {
			return false
		}
		at := pos + rel
		if trailingBackslashes(s[:at])%2 == 1 {
			pos = at + 1
			continue
		}
		run := countRun(s, at, '`')
		end := findCodeClose(s, at+run, run)
		if end >= mid || (end < 0 && at+run > mid) {
			return true
		}
		pos = at + run
		if end >= 0 {
			pos = end + run
		}
	}
	assert.That(pos >= from, "code scan must move forward")
	return false
}

func (p *inlineParser) linkOpen(i int) int {
	assert.That(p.src[i] == '[', "link must start with [")
	if p.linkMid >= 0 || p.last["]("] <= i || p.last[")"] <= i {
		p.plain.WriteByte('[')
		return i + 1
	}
	rel := strings.Index(p.src[i+1:], "](")
	if rel <= 0 || strings.IndexByte(p.src[i+1:i+1+rel], ']') >= 0 || trailingBackslashes(p.src[:i+1+rel])%2 == 1 {
		p.plain.WriteByte('[')
		return i + 1
	}
	mid := i + 1 + rel
	closeRel := strings.IndexByte(p.src[mid+2:], ')')
	if closeRel < 0 || strings.TrimSpace(p.src[mid+2:mid+2+closeRel]) == "" || codeCrosses(p.src, i+1, mid) {
		p.plain.WriteByte('[')
		return i + 1
	}
	href := strings.TrimSpace(p.src[mid+2 : mid+2+closeRel])
	p.flush()
	link := Mark{Type: "link", Attrs: map[string]any{"href": href}}
	p.open = append(p.open, openMark{mark: link, delim: "]"})
	p.linkMid = mid
	p.linkNext = mid + 2 + closeRel + 1
	assert.That(p.linkNext > p.linkMid, "link end must follow link label")
	return i + 1
}

func (p *inlineParser) linkClose() int {
	assert.That(p.linkMid >= 0 && p.linkNext > p.linkMid, "link must be open")
	p.flush()
	p.removeOpen("link")
	next := p.linkNext
	p.linkMid = -1
	assert.That(p.openIndex("link") < 0, "closed link must leave the open list")
	return next
}

// dropLink closes a link that an earlier token skipped past.
func (p *inlineParser) dropLink() {
	assert.That(p.linkMid >= 0, "dropped link must be open")
	p.flush()
	p.removeOpen("link")
	p.linkMid = -1
	assert.That(p.openIndex("link") < 0, "dropped link must leave the open list")
}

func (p *inlineParser) removeOpen(typ string) {
	assert.That(typ != "", "mark type must not be empty")
	if k := p.openIndex(typ); k >= 0 {
		p.open = append(p.open[:k], p.open[k+1:]...)
	}
	assert.That(len(p.open) <= maxMarks, "open marks must stay bounded")
}

// marks returns a copy of the open marks.
func (p *inlineParser) marks() []Mark {
	assert.That(len(p.open) <= maxMarks, "open marks must stay bounded")
	if len(p.open) == 0 {
		return nil
	}
	out := make([]Mark, 0, len(p.open))
	for _, o := range p.open {
		out = append(out, o.mark)
	}
	assert.That(len(out) == len(p.open), "mark copy must match open marks")
	return out
}

// codeMarks returns the code mark plus an open link mark.
// ADF lets the code mark combine only with the link mark.
func (p *inlineParser) codeMarks() []Mark {
	assert.That(len(p.open) <= maxMarks, "open marks must stay bounded")
	out := []Mark{{Type: "code"}}
	if k := p.openIndex("link"); k >= 0 {
		out = append(out, p.open[k].mark)
	}
	assert.That(len(out) <= 2, "code marks must stay at two or less")
	return out
}

func (p *inlineParser) flush() {
	assert.That(len(p.open) <= maxMarks, "open marks must stay bounded")
	if p.plain.Len() == 0 {
		return
	}
	p.nodes = append(p.nodes, TextNode(p.plain.String(), p.marks()...))
	p.plain.Reset()
	assert.That(p.plain.Len() == 0, "plain buffer must be empty after flush")
}

// truncateUTF8 cuts s to at most n bytes on a rune boundary.
func truncateUTF8(s string, n int) string {
	assert.That(n > 0, "truncate limit must be positive")
	if len(s) <= n {
		return s
	}
	cut := n
	for k := 0; k < utf8.UTFMax && cut > 0 && !utf8.RuneStart(s[cut]); k++ {
		cut--
	}
	out := s[:cut]
	assert.That(len(out) <= n, "truncated text must fit the limit")
	return out
}

// countRun counts the bytes equal to c that start at index i.
func countRun(s string, i int, c byte) int {
	assert.That(i >= 0, "run start must not be negative")
	n := 0
	for k := i; k < len(s) && s[k] == c; k++ {
		n++
	}
	assert.That(n <= len(s), "run length must stay within the string")
	return n
}

func isSpaceByte(c byte) bool {
	assert.That(utf8.RuneSelf > ' ', "ASCII spaces must be single bytes")
	ok := c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '\v' || c == '\f'
	assert.That(!ok || c <= ' ', "space bytes must be control or space bytes")
	return ok
}

// isWordByte reports whether c is part of a word. Bytes of multibyte runes count as word bytes.
func isWordByte(c byte) bool {
	assert.That(utf8.RuneSelf == 0x80, "rune self must equal 0x80")
	ok := c >= utf8.RuneSelf || c == '_' || (c >= '0' && c <= '9') ||
		(c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
	assert.That(!ok || c > ' ', "word bytes must not be spaces")
	return ok
}
