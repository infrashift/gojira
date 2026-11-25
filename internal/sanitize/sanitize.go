// Package sanitize strips terminal escape sequences and unsafe control bytes
// from untrusted Jira strings before CLI or TUI output.
package sanitize

import (
	"strings"
	"unicode/utf8"

	"github.com/infrashift/mcp-jira/internal/assert"
)

const maxInputBytes = 1 << 20

// Text removes ANSI CSI and OSC escape sequences and C0/C1 control characters.
// It keeps tabs and newlines for multiline descriptions.
func Text(in string) string {
	assert.That(maxInputBytes > 0, "maxInputBytes must stay positive")
	if in == "" {
		return ""
	}
	if len(in) > maxInputBytes {
		in = in[:maxInputBytes]
	}
	var out strings.Builder
	out.Grow(len(in))
	i := 0
	for step := 0; step < len(in) && i < len(in); step++ {
		if in[i] == 0x1b {
			i = skipEscape(in, i)
			continue
		}
		r, size := utf8.DecodeRuneInString(in[i:])
		if isSafeRune(r) {
			out.WriteRune(r)
		}
		i += size
	}
	res := out.String()
	assert.That(len(res) <= len(in), "sanitized text must not grow")
	return res
}

// SingleLine removes ANSI escapes, control bytes, and line breaks for table cells.
func SingleLine(in string) string {
	assert.That(maxInputBytes > 0, "maxInputBytes must stay positive")
	cleaned := Text(in)
	cleaned = strings.ReplaceAll(cleaned, "\r\n", " ")
	cleaned = strings.ReplaceAll(cleaned, "\n", " ")
	cleaned = strings.ReplaceAll(cleaned, "\r", " ")
	cleaned = strings.ReplaceAll(cleaned, "\t", " ")
	res := strings.TrimSpace(cleaned)
	assert.That(!strings.ContainsAny(res, "\r\n\t"), "single line must contain no line breaks")
	return res
}

func skipEscape(s string, start int) int {
	assert.That(start >= 0 && start < len(s), "start index must stay in bounds")
	assert.That(s[start] == 0x1b, "escape sequence must start with ESC")
	if start+1 >= len(s) {
		return start + 1
	}
	next := s[start+1]
	if next == '[' {
		return skipCSI(s, start+2)
	}
	if next == ']' {
		return skipOSC(s, start+2)
	}
	return start + 2
}

func skipCSI(s string, pos int) int {
	assert.That(pos >= 0 && pos <= len(s), "CSI start must stay in bounds")
	limit := len(s) - pos
	for k := 0; k < limit; k++ {
		b := s[pos+k]
		if b >= 0x40 && b <= 0x7e {
			return pos + k + 1
		}
	}
	assert.That(pos <= len(s), "CSI end must stay in bounds")
	return len(s)
}

func skipOSC(s string, pos int) int {
	assert.That(pos >= 0 && pos <= len(s), "OSC start must stay in bounds")
	limit := len(s) - pos
	for k := 0; k < limit; k++ {
		b := s[pos+k]
		if b == 0x07 {
			return pos + k + 1
		}
		if b == 0x1b && pos+k+1 < len(s) && s[pos+k+1] == '\\' {
			return pos + k + 2
		}
	}
	assert.That(pos <= len(s), "OSC end must stay in bounds")
	return len(s)
}

func isSafeRune(r rune) bool {
	assert.That(utf8.MaxRune > 0, "unicode max rune must stay positive")
	if r == '\n' || r == '\t' {
		return true
	}
	if r < 0x20 || r == 0x7f || (r >= 0x80 && r <= 0x9f) {
		return false
	}
	assert.That(r >= 0x20, "safe rune must be printable")
	return true
}
