package tui

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/infrashift/gojira/internal/assert"
	"github.com/infrashift/gojira/internal/sanitize"
	"github.com/infrashift/gojira/jiraclient"
)

const (
	maxLabel   = 512
	jiraLayout = "2006-01-02T15:04:05.000-0700"
)

// san strips escape sequences and line breaks from Jira text.
func san(s string) string {
	assert.That(len(s) < 1<<26, "text must stay bounded")
	out := sanitize.SingleLine(s)
	assert.That(!strings.Contains(out, "\n"), "single line text must not hold a line break")
	return out
}

// short cuts s to at most n runes and adds an ellipsis.
func short(s string, n int) string {
	assert.That(n < 1<<16, "width must stay bounded")
	if n <= 0 {
		return ""
	}
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	if n == 1 {
		return "…"
	}
	assert.That(n-1 < len(r), "cut must stay inside the text")
	return string(r[:n-1]) + "…"
}

// parseJiraTime reads a Jira timestamp. It returns the zero time on error.
func parseJiraTime(s string) time.Time {
	assert.That(len(s) < 64, "timestamp must stay short")
	clean := strings.TrimSpace(s)
	if t, err := time.Parse(jiraLayout, clean); err == nil {
		return t
	}
	if t, err := time.Parse(time.RFC3339, clean); err == nil {
		return t
	}
	assert.That(clean == strings.TrimSpace(s), "trim must be stable")
	return time.Time{}
}

// ago formats the time from then to now, such as "5m ago".
func ago(now, then time.Time) string {
	assert.That(!now.IsZero(), "now must be set")
	if then.IsZero() {
		return "never"
	}
	d := now.Sub(then)
	if d < 0 {
		d = 0
	}
	switch {
	case d < time.Minute:
		return fmt.Sprintf("%ds ago", int(d.Seconds()))
	case d < time.Hour:
		return fmt.Sprintf("%dm ago", int(d.Minutes()))
	case d < 48*time.Hour:
		return fmt.Sprintf("%dh ago", int(d.Hours()))
	default:
		assert.That(d >= 48*time.Hour, "long durations use days")
		return fmt.Sprintf("%dd ago", int(d.Hours()/24))
	}
}

// typeGlyph returns a short marker for an issue type.
func typeGlyph(name string) string {
	assert.That(len(name) < maxLabel, "type name must stay bounded")
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "epic":
		return "◆"
	case "story":
		return "▣"
	case "bug":
		return "✗"
	case "subtask", "sub-task":
		return "↳"
	default:
		assert.That(name != "epic", "epic has its own glyph")
		return "■"
	}
}

// priorityGlyph returns a short marker for a priority name.
func priorityGlyph(p *jiraclient.Priority) string {
	assert.That(maxLabel > 0, "label limit must stay positive")
	if p == nil {
		return "·"
	}
	switch strings.ToLower(strings.TrimSpace(p.Name)) {
	case "highest", "blocker", "critical":
		return "⇈"
	case "high":
		return "↑"
	case "low":
		return "↓"
	case "lowest":
		return "⇊"
	default:
		assert.That(p != nil, "priority must not be nil")
		return "="
	}
}

// progressBar draws done of total as a bar of w cells.
func progressBar(done, total, w int) string {
	assert.That(done >= 0 && total >= 0, "counts must not be negative")
	if w <= 0 {
		return ""
	}
	filled := 0
	if total > 0 {
		filled = min(w, done*w/total)
	}
	out := strings.Repeat("█", filled) + strings.Repeat("░", w-filled)
	assert.That(filled <= w, "bar must fit the width")
	return out
}

// points formats story points, or "-" for none.
func points(p float64) string {
	assert.That(!math.IsNaN(p), "points must be a number")
	if p == 0 {
		return "-"
	}
	out := fmt.Sprintf("%g", p)
	assert.That(out != "", "formatted points must not be empty")
	return out
}

// userName returns a short display name, or "—" for nil.
func userName(u *jiraclient.User) string {
	assert.That(maxLabel > 0, "label limit must stay positive")
	if u == nil {
		return "—"
	}
	for _, v := range []string{u.DisplayName, u.Name, u.EmailAddress} {
		if strings.TrimSpace(v) != "" {
			return san(v)
		}
	}
	assert.That(u != nil, "user must not be nil")
	return "?"
}

// BranchSlug returns a git-safe branch name derived from an issue key and summary.
func BranchSlug(key, summary string) string {
	assert.That(key != "", "branch slug key must not be empty")
	clean := strings.ToLower(sanitize.SingleLine(summary))
	var b strings.Builder
	b.WriteString("feature/")
	b.WriteString(strings.ToUpper(strings.TrimSpace(key)))
	b.WriteByte('-')
	wrote := 0
	for _, r := range clean {
		if wrote >= 36 {
			break
		}
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			wrote++
		} else if r == ' ' || r == '-' || r == '_' {
			b.WriteByte('-')
			wrote++
		}
	}
	out := strings.TrimRight(b.String(), "-")
	assert.That(strings.HasPrefix(out, "feature/"), "branch slug must start with feature/")
	return out
}
