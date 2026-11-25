package form

import (
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/infrashift/mcp-jira/internal/assert"
)

// Texts of the form view.
const (
	// HintForm is the key hint of a full form.
	HintForm = "tab next · shift+tab prev · ctrl+s save · ctrl+e editor · ctrl+p preview · esc cancel"
	// HintPrompt is the key hint of a prompt form.
	HintPrompt = "enter save · esc cancel"
	// NoteDiscard is the note that the first esc shows when the form has changes.
	NoteDiscard = "Discard changes? Push esc again to discard."
	// maxErrLines is the maximum number of form-level error rows.
	maxErrLines = 3
)

// View returns the dialog. The dialog fits the size from SetSize. The body
// scrolls to keep the focused field visible.
func (f Form) View() string {
	assert.That(len(f.fields) > 0, "form must hold fields")
	inner := f.innerWidth()
	head := []string{clip(f.styles.Title.Render(f.title), inner), ""}
	foot := f.footer(inner)
	body, start, end := f.body(inner)
	if f.height > 0 {
		budget := f.height - f.styles.Dialog.GetVerticalFrameSize() - len(head) - len(foot)
		body = scroll(body, start, end, max(budget, 1))
	}
	lines := make([]string, 0, len(head)+len(body)+len(foot))
	lines = append(lines, head...)
	lines = append(lines, body...)
	lines = append(lines, foot...)
	out := f.styles.Dialog.Width(f.width).Render(strings.Join(lines, "\n"))
	assert.That(out != "", "form view must not be empty")
	return out
}

// body returns the rows of all fields and the row span of the focused field.
func (f Form) body(inner int) ([]string, int, int) {
	assert.That(inner >= minInnerWidth, "inner width must stay positive")
	lines := make([]string, 0, len(f.fields)*6)
	start, end := 0, 0
	for i := range f.fields {
		if i == f.focus {
			start = len(lines)
		}
		lines = append(lines, f.fieldLines(i, inner)...)
		if i == f.focus {
			end = len(lines)
		}
	}
	assert.That(start <= end && end <= len(lines), "focus span must stay in bounds")
	return lines, start, end
}

// fieldLines returns the label, help, widget, and error rows of field i.
func (f Form) fieldLines(i, inner int) []string {
	assert.That(i >= 0 && i < len(f.fields), "field index must stay in bounds")
	fld := f.fields[i]
	label := fld.Label()
	if fld.Required() {
		label += " *"
	}
	style, mark := f.styles.Label, "  "
	if i == f.focus {
		style, mark = f.styles.Focused, "› "
	}
	out := []string{clip(style.Render(mark+label), inner)}
	if h := fld.Help(); h != "" {
		out = append(out, wrapLines(f.styles.Help, h, inner)...)
	}
	out = append(out, clipLines(fld.View(), inner)...)
	if e := fld.Err(); e != "" {
		out = append(out, wrapLines(f.styles.Error, "✗ "+e, inner)...)
	}
	out = append(out, "")
	assert.That(len(out) >= 3, "a field must give three rows or more")
	return out
}

// footer returns the note, the form-level error, and the key hint rows.
func (f Form) footer(inner int) []string {
	assert.That(inner >= minInnerWidth, "inner width must stay positive")
	out := make([]string, 0, maxErrLines+3)
	if f.confirm {
		out = append(out, clip(f.styles.Error.Render(NoteDiscard), inner))
	}
	if f.formErr != "" {
		errs := wrapLines(f.styles.Error, f.formErr, inner)
		out = append(out, errs[:min(len(errs), maxErrLines)]...)
	}
	hint := HintForm
	if f.prompt {
		hint = HintPrompt
	}
	hints := wrapLines(f.styles.Muted, hint, inner)
	out = append(out, hints[:min(len(hints), 2)]...)
	assert.That(len(out) <= maxErrLines+3, "footer must stay bounded")
	return out
}

// scroll returns a window of budget rows that holds the rows start to end.
// When the span is taller than the window, the window starts at start.
func scroll(lines []string, start, end, budget int) []string {
	assert.That(budget > 0, "row budget must be positive")
	assert.That(start <= end && end <= len(lines), "focus span must stay in bounds")
	if len(lines) <= budget {
		return lines
	}
	off := 0
	if end > budget {
		off = min(start, end-budget)
	}
	off = min(off, len(lines)-budget)
	return lines[off : off+budget]
}

// clip cuts each row of s to w cells.
func clip(s string, w int) string {
	assert.That(w > 0, "clip width must be positive")
	out := lipgloss.NewStyle().MaxWidth(w).Render(s)
	assert.That(lipgloss.Width(out) <= w, "clipped text must fit")
	return out
}

// clipLines splits s into rows and cuts each row to w cells.
func clipLines(s string, w int) []string {
	assert.That(w > 0, "clip width must be positive")
	rows := strings.Split(s, "\n")
	for i := range rows {
		rows[i] = clip(rows[i], w)
	}
	assert.That(len(rows) >= 1, "split must give one row or more")
	return rows
}

// wrapLines wraps text to w cells with style and returns the rows.
func wrapLines(style lipgloss.Style, text string, w int) []string {
	assert.That(w > 0, "wrap width must be positive")
	rows := clipLines(style.Width(w).Render(text), w)
	assert.That(len(rows) >= 1, "wrap must give one row or more")
	return rows
}
