package tui

import (
	"charm.land/bubbles/v2/key"

	"github.com/infrashift/mcp-jira/internal/assert"
)

// KeyMap holds the keys of the TUI. The help line and the help overlay read it.
type KeyMap struct {
	Quit, Help, Tabs, Next, Prev, Refresh, Theme, CycleTheme key.Binding
	Up, Down, Top, Bottom, Open, Back, More                  key.Binding
	Filter, ClearFilter, Quick, JQL, Saved                   key.Binding
	Copy, Browser, Glow, Board                               key.Binding
	NextComment, PrevComment                                 key.Binding
	// Write keys. Read-only mode turns them off.
	New, Edit, Comment, EditComment, DeleteComment key.Binding
	Transition, Assign, AssignMe, Sprint, Parent   key.Binding
	Worklog, Delete                                key.Binding
}

// newKeyMap returns the keys. readOnly turns the write keys off.
func newKeyMap(readOnly bool) KeyMap {
	b := key.NewBinding
	k := KeyMap{
		Quit: b(key.WithKeys("q", "ctrl+c"), key.WithHelp("q", "quit")), Help: b(key.WithKeys("?"), key.WithHelp("?", "help")),
		Tabs: b(key.WithKeys("1", "2", "3", "4", "5"), key.WithHelp("1-5", "views")),
		Next: b(key.WithKeys("tab"), key.WithHelp("tab", "next view")), Prev: b(key.WithKeys("shift+tab"), key.WithHelp("shift+tab", "previous view")),
		Refresh: b(key.WithKeys("r"), key.WithHelp("r", "refresh")), Theme: b(key.WithKeys("T"), key.WithHelp("T", "themes")),
		CycleTheme: b(key.WithKeys("t"), key.WithHelp("t", "next theme")),
		Up:         b(key.WithKeys("up", "k"), key.WithHelp("↑/k", "up")), Down: b(key.WithKeys("down", "j"), key.WithHelp("↓/j", "down")),
		Top: b(key.WithKeys("g", "home"), key.WithHelp("g", "top")), Bottom: b(key.WithKeys("G", "end"), key.WithHelp("G", "bottom")),
		Open: b(key.WithKeys("enter"), key.WithHelp("enter", "open")), Back: b(key.WithKeys("esc", "backspace"), key.WithHelp("esc", "back")),
		More:   b(key.WithKeys("L"), key.WithHelp("L", "load more")),
		Filter: b(key.WithKeys("f"), key.WithHelp("f", "filter")), ClearFilter: b(key.WithKeys("F"), key.WithHelp("F", "clear filter")),
		Quick: b(key.WithKeys("/"), key.WithHelp("/", "find")), JQL: b(key.WithKeys(":"), key.WithHelp(":", "JQL")),
		Saved: b(key.WithKeys("S"), key.WithHelp("S", "saved queries")),
		Copy:  b(key.WithKeys("y"), key.WithHelp("y", "copy")), Browser: b(key.WithKeys("o"), key.WithHelp("o", "browser")),
		Glow: b(key.WithKeys("v"), key.WithHelp("v", "view in glow")), Board: b(key.WithKeys("b"), key.WithHelp("b", "switch board")),
		NextComment: b(key.WithKeys("]"), key.WithHelp("]", "next comment")), PrevComment: b(key.WithKeys("["), key.WithHelp("[", "prev comment")),
		New: b(key.WithKeys("n"), key.WithHelp("n", "new")), Edit: b(key.WithKeys("e"), key.WithHelp("e", "edit")),
		Comment: b(key.WithKeys("c"), key.WithHelp("c", "comment")), EditComment: b(key.WithKeys("E"), key.WithHelp("E", "edit comment")),
		DeleteComment: b(key.WithKeys("x"), key.WithHelp("x", "delete comment")),
		Transition:    b(key.WithKeys("s"), key.WithHelp("s", "status")), Assign: b(key.WithKeys("a"), key.WithHelp("a", "assign")),
		AssignMe: b(key.WithKeys("m"), key.WithHelp("m", "assign me")), Sprint: b(key.WithKeys("p"), key.WithHelp("p", "sprint")),
		Parent:  b(key.WithKeys("P"), key.WithHelp("P", "parent epic")),
		Worklog: b(key.WithKeys("w"), key.WithHelp("w", "log work")), Delete: b(key.WithKeys("D"), key.WithHelp("D", "delete")),
	}
	if readOnly {
		for _, w := range k.writeKeys() {
			w.SetEnabled(false)
		}
	}
	assert.That(k.Quit.Enabled(), "quit must stay on")
	assert.That(!readOnly || !k.New.Enabled(), "read-only mode must turn off writes")
	return k
}

func (k *KeyMap) writeKeys() []*key.Binding {
	assert.That(k != nil, "key map must not be nil")
	out := []*key.Binding{&k.New, &k.Edit, &k.Comment, &k.EditComment, &k.DeleteComment,
		&k.Transition, &k.Assign, &k.AssignMe, &k.Sprint, &k.Parent, &k.Worklog, &k.Delete}
	assert.That(len(out) == 12, "there must be 12 write keys")
	return out
}

// helpKeys is the help.KeyMap of one screen.
type helpKeys struct {
	short []key.Binding
	full  [][]key.Binding
}

// ShortHelp returns the keys of the help line.
func (h helpKeys) ShortHelp() []key.Binding {
	assert.That(len(h.short) < 64, "short help must stay bounded")
	assert.That(len(h.full) < 16, "full help must stay bounded")
	return h.short
}

// FullHelp returns the keys of the help overlay.
func (h helpKeys) FullHelp() [][]key.Binding {
	assert.That(len(h.full) < 16, "full help must stay bounded")
	assert.That(len(h.short) < 64, "short help must stay bounded")
	return h.full
}

// listHelp returns the help of a list tab.
func (k KeyMap) listHelp() helpKeys {
	assert.That(k.Quit.Enabled(), "quit must stay on")
	nav := []key.Binding{k.Up, k.Down, k.Top, k.Bottom, k.Open, k.More, k.Tabs, k.Next, k.Prev}
	find := []key.Binding{k.Filter, k.ClearFilter, k.Quick, k.JQL, k.Saved, k.Refresh}
	acts := []key.Binding{k.New, k.Edit, k.Comment, k.Transition, k.Assign, k.AssignMe, k.Sprint, k.Parent, k.Worklog, k.Delete}
	misc := []key.Binding{k.Copy, k.Browser, k.Board, k.Theme, k.CycleTheme, k.Help, k.Quit}
	short := []key.Binding{k.Open, k.New, k.Edit, k.Comment, k.Transition, k.Filter, k.Quick, k.Help, k.Quit}
	assert.That(len(short) == 9, "short help must hold 9 keys")
	return helpKeys{short: short, full: [][]key.Binding{nav, find, acts, misc}}
}

// detailHelp returns the help of the issue detail screen.
func (k KeyMap) detailHelp() helpKeys {
	assert.That(k.Back.Enabled(), "back must stay on")
	nav := []key.Binding{k.Up, k.Down, k.Top, k.Bottom, k.NextComment, k.PrevComment, k.Open, k.Back}
	acts := []key.Binding{k.Edit, k.Comment, k.EditComment, k.DeleteComment, k.Transition, k.Assign, k.AssignMe, k.Sprint, k.Parent, k.Worklog, k.New, k.Delete}
	misc := []key.Binding{k.Glow, k.Copy, k.Browser, k.Board, k.Refresh, k.Help, k.Quit}
	short := []key.Binding{k.Back, k.Edit, k.Comment, k.NextComment, k.EditComment, k.Transition, k.Glow, k.Help}
	assert.That(len(short) == 8, "short help must hold 8 keys")
	return helpKeys{short: short, full: [][]key.Binding{nav, acts, misc}}
}
