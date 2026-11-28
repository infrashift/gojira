package tui

import (
	"strconv"

	tea "charm.land/bubbletea/v2"

	"github.com/infrashift/gojira/internal/assert"
	"github.com/infrashift/gojira/jiraclient"
)

// boardMsg reports a board switch.
type boardMsg struct {
	board jiraclient.Board
	err   error
}

// cmdBoards lists the boards for the board chooser. A dot marks the current
// board: the board of the last switch, or else the board from the config.
func (m *Model) cmdBoards() tea.Cmd {
	assert.That(m != nil && m.be != nil, "model and backend must be set")
	assert.That(m.busy >= 0, "busy count must not be negative")
	m.busy++
	ctx, be, current := m.ctx, m.be, m.board.ID
	return func() tea.Msg {
		if current == 0 {
			if id, berr := be.Board(ctx); berr == nil {
				current = id
			}
		}
		boards, err := be.Boards(ctx)
		items := make([]choice, 0, len(boards))
		for _, b := range boards {
			label := san(b.Name)
			if b.ID == current {
				label = "● " + label
			}
			items = append(items, choice{label: label, hint: boardHint(b), value: strconv.Itoa(b.ID)})
		}
		return choicesMsg{purpose: chooseBoard, title: "Switch board", items: items, err: err}
	}
}

// boardHint returns the project and the type of a board.
func boardHint(b jiraclient.Board) string {
	assert.That(b.ID >= 0, "board ID must not be negative")
	out := "#" + strconv.Itoa(b.ID) + " " + san(b.Type)
	if p := b.ProjectKey(); p != "" {
		out = san(p) + " · " + out
	}
	assert.That(out != "", "board hint must not be empty")
	return out
}

// cmdSwitchBoard selects a board and its project for this session.
func (m *Model) cmdSwitchBoard(value string) tea.Cmd {
	assert.That(m != nil && m.be != nil, "model and backend must be set")
	id, err := strconv.Atoi(value)
	if err != nil || id <= 0 {
		return m.setStatus("Bad board ID "+value, true)
	}
	m.busy++
	ctx, be := m.ctx, m.be
	assert.That(id > 0, "board ID must be positive")
	return func() tea.Msg {
		b, err := be.SwitchBoard(ctx, id)
		return boardMsg{board: b, err: err}
	}
}

// onBoard clears the lists of the old board and loads the new board.
// The filters can name statuses and sprints of the old project, so they clear too.
func (m Model) onBoard(msg boardMsg) (tea.Model, tea.Cmd) {
	assert.That(m.busy >= 0, "busy count must not be negative")
	m.busy = max(0, m.busy-1)
	if msg.err != nil {
		m.setErr("switch board", msg.err)
		return m, nil
	}
	m.board, m.sprint, m.stack = msg.board, jiraclient.Sprint{}, m.stack[:0]
	for i := range m.lists {
		l := &m.lists[i]
		l.issues, l.next, l.last, l.filter, l.quick, l.progress = nil, "", false, jiraclient.IssueFilter{}, "", nil
		m.rebuild(i)
	}
	text := "Switched to board " + san(msg.board.Name)
	if p := msg.board.ProjectKey(); p != "" {
		text += " (" + san(p) + ")"
	}
	assert.That(len(m.stack) == 0, "a board switch must close the detail screens")
	return m, tea.Batch(m.setStatus(text, false), m.cmdPrepare())
}
