package theme

import (
	"image/color"

	"github.com/infrashift/mcp-jira/internal/assert"
)

// Built-in theme names and source constants.
const (
	MonoName      = "mono"
	DefaultDark   = "tokyonight"
	DefaultLight  = "tokyonight-day"
	SourceBuiltin = "built-in"
)

type palette struct {
	name                           string
	dark                           bool
	bg, surface, border, fg, muted string
	accent, ok, warn, danger, info string
}

func palettes() []palette {
	assert.That(DefaultDark == "tokyonight", "default dark theme must equal tokyonight")
	ps := []palette{
		{"tokyonight", true, "#1a1b26", "#292e42", "#3b4261", "#c0caf5", "#565f89", "#7aa2f7", "#9ece6a", "#e0af68", "#f7768e", "#7dcfff"},
		{"tokyonight-day", false, "#e1e2e7", "#c4c8da", "#a8aecb", "#3760bf", "#6172b0", "#2e7de9", "#587539", "#8c6c3e", "#c64343", "#007197"},
		{"catppuccin", true, "#1e1e2e", "#313244", "#45475a", "#cdd6f4", "#6c7086", "#89b4fa", "#a6e3a1", "#f9e2af", "#f38ba8", "#94e2d5"},
		{"catppuccin-latte", false, "#eff1f5", "#ccd0da", "#bcc0cc", "#4c4f69", "#6c6f85", "#1e66f5", "#40a02b", "#df8e1d", "#d20f39", "#179299"},
		{"kanagawa", true, "#1f1f28", "#2a2a37", "#363646", "#dcd7ba", "#727169", "#7e9cd8", "#98bb6c", "#e6c384", "#e82424", "#7fb4ca"},
		{"kanagawa-lotus", false, "#f2ecbc", "#e5ddb0", "#d5cea3", "#545464", "#8a8980", "#4d699b", "#6f894e", "#77713f", "#c84053", "#597b75"},
		{"nightfox", true, "#192330", "#29394f", "#39506d", "#cdcecf", "#71839b", "#719cd6", "#81b29a", "#dbc074", "#c94f6d", "#63cdcf"},
		{"dayfox", false, "#f6f2ee", "#e7d2be", "#d3c1ae", "#3d2b5a", "#6e6a86", "#2848a9", "#396847", "#ac5402", "#a5222f", "#287980"},
		{"high-contrast", true, "#000000", "#303030", "#ffffff", "#ffffff", "#bcbcbc", "#00d7ff", "#00ff5f", "#ffff00", "#ff3030", "#ff87ff"},
	}
	assert.That(len(ps) == 9, "built-in palette count must equal 9")
	return ps
}

// Builtins returns a fresh slice of built-in themes with mono last.
func Builtins() []Theme {
	ps := palettes()
	out := make([]Theme, 0, len(ps)+1)
	for _, p := range ps {
		out = append(out, fromPalette(p))
	}
	out = append(out, Theme{Name: MonoName, Dark: true, Source: SourceBuiltin})
	assert.That(len(out) == len(ps)+1, "built-ins must include mono theme")
	assert.That(out[len(out)-1].Name == MonoName, "last built-in theme must be mono")
	return out
}

func mustHex(s string) color.Color {
	c, err := parseHex(s)
	assert.That(err == nil, "built-in palette hex color must parse")
	assert.That(c != nil, "built-in palette hex color must not be nil")
	return c
}

func fromPalette(p palette) Theme {
	assert.That(ValidName(p.name), "built-in palette name must be valid")
	t := Theme{
		Name: p.name, Dark: p.dark, Source: SourceBuiltin,
		Background: mustHex(p.bg), Surface: mustHex(p.surface), Border: mustHex(p.border),
		Foreground: mustHex(p.fg), Muted: mustHex(p.muted), Accent: mustHex(p.accent),
		OK: mustHex(p.ok), Warn: mustHex(p.warn), Danger: mustHex(p.danger), Info: mustHex(p.info),
	}
	assert.That(t.Accent != nil && t.Danger != nil, "built-in color palette must parse")
	return t
}
