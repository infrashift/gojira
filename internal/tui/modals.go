package tui

import (
	"encoding/json"
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/infrashift/mcp-jira/internal/assert"
	"github.com/infrashift/mcp-jira/internal/sanitize"
)

func (m Model) onKey(k tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	assert.That(m.tab >= 0 && m.tab < tabCount, "tab must stay in bounds")
	if k.String() == "ctrl+c" {
		return m, tea.Quit
	}
	assert.That(m.overlay >= overlayNone && m.overlay <= overlayHelp, "overlay must stay valid")
	switch m.overlay {
	case overlayHelp:
		m.overlay = overlayNone
		return m, nil
	case overlayTheme:
		return m.pickerKey(k)
	case overlayDetail:
		if k.String() == "esc" || k.String() == "q" || k.String() == "enter" {
			m.overlay = overlayNone
		}
		return m, nil
	case overlayTransition:
		return m.transitionKey(k)
	case overlayWorklog, overlayComment, overlaySearch:
		return m.inputModalKey(k)
	default:
		return m.globalKey(k)
	}
}

func (m Model) globalKey(k tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	assert.That(m.overlay == overlayNone, "globalKey requires no active overlay")
	s := k.String()
	switch s {
	case "q":
		return m, tea.Quit
	case "?":
		m.overlay = overlayHelp
		return m, nil
	case "1", "2", "3", "4":
		m.tab = int(s[0] - '1')
		return m, nil
	case "tab":
		m.tab = (m.tab + 1) % tabCount
		return m, nil
	case "shift+tab":
		m.tab = (m.tab + tabCount - 1) % tabCount
		return m, nil
	case "T":
		return m.openPicker()
	case "t":
		return m.cycleTheme()
	case "r":
		m.statusText = "Refreshed Jira views"
		m.statusErr = false
		return m, tea.Batch(m.cmdMyWork(), m.cmdSprint(), m.cmdBacklog())
	default:
		assert.That(s != "q", "quit key already handled")
		return m.listActionKey(s)
	}
}

func (m Model) listActionKey(s string) (tea.Model, tea.Cmd) {
	assert.That(m.tab >= 0 && m.tab < tabCount, "tab index must stay in bounds")
	items := m.issuesForTab(m.tab)
	switch s {
	case "j", "down":
		if len(items) > 0 {
			m.cursors[m.tab] = min(len(items)-1, m.cursors[m.tab]+1)
		}
		return m, nil
	case "k", "up":
		if len(items) > 0 {
			m.cursors[m.tab] = max(0, m.cursors[m.tab]-1)
		}
		return m, nil
	case "enter":
		return m.openDetailCmd()
	case "s":
		return m.openTransitionCmd()
	case "w":
		return m.openInputModal(overlayWorklog, "Time spent (example: 1h 30m): ")
	case "c":
		return m.openInputModal(overlayComment, "Comment update summary: ")
	case "/":
		return m.openInputModal(overlaySearch, "JQL: ")
	case "y":
		if iss, ok := m.selectedIssue(); ok {
			m.statusText = "Branch: " + BranchSlug(iss.Key, iss.Fields.Summary)
			m.statusErr = false
		}
		return m, nil
	default:
		assert.That(m.cursors[m.tab] >= 0, "cursor must stay non-negative")
		return m, nil
	}
}

func (m Model) openDetailCmd() (tea.Model, tea.Cmd) {
	assert.That(m.svc != nil && m.ctx != nil, "service and context must stay valid")
	iss, ok := m.selectedIssue()
	if !ok {
		return m, nil
	}
	ctx, svc, key := m.ctx, m.svc, iss.Key
	assert.That(key != "", "selected issue key must not be empty")
	return m, func() tea.Msg {
		full, err := svc.GetIssue(ctx, key)
		return detailMsg{issue: full, err: err}
	}
}

func (m Model) openTransitionCmd() (tea.Model, tea.Cmd) {
	assert.That(m.svc != nil && m.ctx != nil, "service and context must stay valid")
	iss, ok := m.selectedIssue()
	if !ok {
		return m, nil
	}
	ctx, svc, key := m.ctx, m.svc, iss.Key
	assert.That(key != "", "selected issue key must not be empty")
	return m, func() tea.Msg {
		trs, err := svc.ListTransitions(ctx, key)
		return transitionsMsg{items: trs, err: err}
	}
}

func (m Model) openInputModal(ov int, prompt string) (tea.Model, tea.Cmd) {
	assert.That(ov == overlayWorklog || ov == overlayComment || ov == overlaySearch, "modal overlay must be an input modal")
	assert.That(prompt != "", "modal prompt must not be empty")
	if ov != overlaySearch {
		if _, ok := m.selectedIssue(); !ok {
			return m, nil
		}
	}
	m.overlay = ov
	m.input.Prompt = prompt
	m.input.SetValue("")
	return m, m.input.Focus()
}

func (m Model) transitionKey(k tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	assert.That(m.overlay == overlayTransition, "transitionKey requires transition overlay")
	switch k.String() {
	case "esc":
		m.overlay = overlayNone
		return m, nil
	case "j", "down":
		if len(m.transitions) > 0 {
			m.transCursor = (m.transCursor + 1) % len(m.transitions)
		}
		return m, nil
	case "k", "up":
		if len(m.transitions) > 0 {
			m.transCursor = (m.transCursor - 1 + len(m.transitions)) % len(m.transitions)
		}
		return m, nil
	case "enter":
		return m.submitTransition()
	default:
		assert.That(m.transCursor >= 0, "transition cursor must stay non-negative")
		return m, nil
	}
}

func (m Model) submitTransition() (tea.Model, tea.Cmd) {
	assert.That(m.svc != nil && m.ctx != nil, "service and context must stay valid")
	m.overlay = overlayNone
	iss, ok := m.selectedIssue()
	if !ok || m.transCursor < 0 || m.transCursor >= len(m.transitions) {
		return m, nil
	}
	tr := m.transitions[m.transCursor]
	ctx, svc := m.ctx, m.svc
	assert.That(tr.ID != "", "chosen transition ID must not be empty")
	return m, func() tea.Msg {
		err := svc.TransitionIssue(ctx, iss.Key, tr.ID)
		return actionDoneMsg{text: fmt.Sprintf("Moved %s -> %s", iss.Key, tr.Name), err: err}
	}
}

func (m Model) inputModalKey(k tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	assert.That(m.overlay == overlayWorklog || m.overlay == overlayComment || m.overlay == overlaySearch, "active overlay must be input modal")
	if k.String() == "esc" {
		m.overlay = overlayNone
		m.input.Blur()
		return m, nil
	}
	if k.String() == "enter" {
		val := strings.TrimSpace(m.input.Value())
		ov := m.overlay
		m.overlay = overlayNone
		m.input.Blur()
		assert.That(m.overlay == overlayNone, "overlay must close on submit")
		return m.submitInputModal(ov, val)
	}
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(k)
	assert.That(m.overlay != overlayNone, "overlay stays open while typing")
	return m, cmd
}

func (m Model) submitInputModal(ov int, val string) (tea.Model, tea.Cmd) {
	assert.That(m.svc != nil && m.ctx != nil, "service and context must stay valid")
	if val == "" {
		return m, nil
	}
	ctx, svc := m.ctx, m.svc
	if ov == overlaySearch {
		m.tab = tabSearch
		return m, func() tea.Msg {
			res, err := svc.SearchJQL(ctx, val, 0, 50)
			return searchDataMsg{issues: res.Issues, err: err}
		}
	}
	iss, ok := m.selectedIssue()
	if !ok {
		return m, nil
	}
	if ov == overlayWorklog {
		return m, func() tea.Msg {
			_, err := svc.AddWorklog(ctx, iss.Key, val, "")
			return actionDoneMsg{text: "Logged " + val + " on " + iss.Key, err: err}
		}
	}
	eng := m.eng
	assert.That(ov == overlayComment, "remaining input modal must be comment")
	return m, func() tea.Msg {
		body := val
		if eng != nil {
			payload, merr := json.Marshal(map[string]any{"kind": "status-update", "summary": val, "details": val})
			if merr == nil {
				if rendered, rerr := eng.Render("comment", payload); rerr == nil {
					body = rendered.Markdown
				}
			}
		}
		_, err := svc.AddComment(ctx, iss.Key, body)
		return actionDoneMsg{text: "Posted comment on " + sanitize.SingleLine(iss.Key), err: err}
	}
}
