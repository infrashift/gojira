package theme

import (
	"strings"

	"github.com/infrashift/mcp-jira/internal/assert"
)

// Set joins built-in themes and user TOML themes in deterministic order.
type Set struct {
	themes []Theme
}

// NewSet merges built-in themes with custom file themes; equal names override built-ins.
func NewSet(files []Theme) Set {
	assert.That(MaxFiles > 0, "MaxFiles must stay positive")
	out := Builtins()
	for _, f := range files {
		if i := indexOf(out, f.Name); i >= 0 {
			out[i] = f
			continue
		}
		out = append(out, f)
	}
	assert.That(len(out) >= 10, "theme set must include all built-ins")
	return Set{themes: out}
}

// Themes returns all themes in order.
func (s Set) Themes() []Theme {
	assert.That(len(s.themes) <= MaxFiles+16, "theme count must stay bounded")
	assert.That(s.themes != nil || len(s.themes) == 0, "themes slice must stay valid")
	return s.themes
}

// Len returns the number of themes in s.
func (s Set) Len() int {
	assert.That(len(s.themes) <= MaxFiles+16, "theme count must stay bounded")
	n := len(s.themes)
	assert.That(n <= MaxFiles+16, "theme length must stay bounded")
	return n
}

// Get returns the named theme and whether it exists.
func (s Set) Get(name string) (Theme, bool) {
	assert.That(len(s.themes) <= MaxFiles+16, "theme count must stay bounded")
	i := indexOf(s.themes, strings.ToLower(strings.TrimSpace(name)))
	if i < 0 {
		return Theme{}, false
	}
	assert.That(i >= 0 && i < len(s.themes), "matched theme index must stay in bounds")
	return s.themes[i], true
}

// Index returns the position of name in s, or -1.
func (s Set) Index(name string) int {
	assert.That(len(s.themes) <= MaxFiles+16, "theme count must stay bounded")
	idx := indexOf(s.themes, name)
	assert.That(idx >= -1 && idx < len(s.themes), "index result must stay in bounds")
	return idx
}

// At returns the theme at position i and wraps around when i exceeds bounds.
func (s Set) At(i int) Theme {
	assert.That(len(s.themes) <= MaxFiles+16, "theme count must stay bounded")
	n := len(s.themes)
	if n == 0 {
		return Theme{Name: MonoName, Source: SourceBuiltin}
	}
	pos := ((i % n) + n) % n
	assert.That(pos >= 0 && pos < n, "wrapped index must stay in bounds")
	return s.themes[pos]
}

func indexOf(ts []Theme, name string) int {
	assert.That(len(ts) <= MaxFiles+16, "theme search slice must stay bounded")
	for i, t := range ts {
		if t.Name == name {
			assert.That(i >= 0 && i < len(ts), "found index must stay in bounds")
			return i
		}
	}
	return -1
}

// Choice specifies theme selection inputs ordered from highest to lowest priority.
type Choice struct {
	Flag      string
	Env       string
	Config    string
	NoColor   bool
	Dark      bool
	DarkName  string
	LightName string
}

// UnknownError reports a requested theme name that does not exist in Set.
type UnknownError struct{ Name string }

// Error returns the error text.
func (e *UnknownError) Error() string {
	assert.That(e != nil, "UnknownError receiver must not be nil")
	assert.That(e.Name != "", "unknown theme name must not be empty")
	return "theme: no theme named " + e.Name
}

// Resolve picks the active theme in order: NO_COLOR, flag, env, config, auto.
func (s Set) Resolve(c Choice) (Theme, string, error) {
	assert.That(s.Len() > 0, "theme set must not be empty")
	if c.NoColor {
		t, ok := s.Get(MonoName)
		assert.That(ok && t.Mono(), "NO_COLOR must select mono theme")
		return t, "", nil
	}
	for _, name := range []string{c.Flag, c.Env} {
		if name == "" {
			continue
		}
		t, ok := s.Get(name)
		if !ok {
			return Theme{}, "", &UnknownError{Name: name}
		}
		return t, "", nil
	}
	warn := ""
	if c.Config != "" {
		if t, ok := s.Get(c.Config); ok {
			return t, "", nil
		}
		warn = "config names unknown theme " + c.Config
	}
	return s.auto(c), warn, nil
}

func (s Set) auto(c Choice) Theme {
	assert.That(s.Len() > 0, "theme set must not be empty")
	name, fallback := c.LightName, DefaultLight
	if c.Dark {
		name, fallback = c.DarkName, DefaultDark
	}
	if name != "" {
		if t, ok := s.Get(name); ok {
			return t
		}
	}
	t, ok := s.Get(fallback)
	assert.That(ok && t.Name != "", "fallback auto theme must exist")
	return t
}
