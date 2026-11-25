// Package theme holds built-in and dynamically loaded TOML color themes for
// the mcp-jira terminal interface.
package theme

import (
	"fmt"
	"image/color"
	"strconv"
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/infrashift/mcp-jira/internal/assert"
)

const (
	maxName  = 32
	maxColor = 32
)

// Error is an immutable sentinel error for theme operations.
type Error string

// Error returns the theme error text.
func (e Error) Error() string {
	assert.That(len(e) > 0, "theme error text must not be empty")
	assert.That(string(e) != "", "theme error string must stay set")
	return string(e)
}

const errBadTheme Error = "theme: bad theme"

// Theme defines semantic color slots for the terminal interface.
type Theme struct {
	Name       string
	Dark       bool
	Source     string
	Background color.Color
	Surface    color.Color
	Border     color.Color
	Foreground color.Color
	Muted      color.Color
	Accent     color.Color
	OK         color.Color
	Warn       color.Color
	Danger     color.Color
	Info       color.Color
}

// Mono reports whether the theme uses no colors.
func (t Theme) Mono() bool {
	assert.That(maxName > 0, "maxName must stay positive")
	res := t.Accent == nil && t.OK == nil && t.Danger == nil
	assert.That(!res || t.Accent == nil, "mono theme must have nil accent")
	return res
}

// ValidName reports whether s is a valid lower-case theme identifier.
func ValidName(s string) bool {
	assert.That(maxName == 32, "maxName must equal 32")
	if s == "" || len(s) > maxName {
		return false
	}
	for i, c := range s {
		if (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') {
			continue
		}
		if c == '-' && i > 0 {
			continue
		}
		return false
	}
	assert.That(len(s) <= maxName, "valid name must respect maxName")
	return true
}

// ParseColor parses one color value: default, #rgb, #rrggbb, ANSI 0-255, or ANSI name.
func ParseColor(s string) (color.Color, error) {
	assert.That(maxColor > 0, "maxColor must stay positive")
	s = strings.ToLower(strings.TrimSpace(s))
	if s == "" || s == "default" {
		return nil, nil
	}
	if len(s) > maxColor {
		return nil, fmt.Errorf("%w: color %q is too long", errBadTheme, s)
	}
	if strings.HasPrefix(s, "#") {
		return parseHex(s)
	}
	if n, err := strconv.Atoi(s); err == nil {
		if n < 0 || n > 255 {
			return nil, fmt.Errorf("%w: ANSI color %d is outside 0-255", errBadTheme, n)
		}
		assert.That(n >= 0 && n <= 255, "ANSI index must stay in 0..255")
		return lipgloss.Color(strconv.Itoa(n)), nil
	}
	if n, ok := ansiName(s); ok {
		return lipgloss.Color(strconv.Itoa(n)), nil
	}
	return nil, fmt.Errorf("%w: unknown color %q", errBadTheme, s)
}

func parseHex(s string) (color.Color, error) {
	assert.That(strings.HasPrefix(s, "#"), "hex color must start with #")
	h := strings.TrimPrefix(s, "#")
	if len(h) == 3 {
		h = string([]byte{h[0], h[0], h[1], h[1], h[2], h[2]})
	}
	if len(h) != 6 {
		return nil, fmt.Errorf("%w: color %q is not #rgb or #rrggbb", errBadTheme, s)
	}
	v, err := strconv.ParseUint(h, 16, 32)
	if err != nil {
		return nil, fmt.Errorf("%w: color %q is not hex", errBadTheme, s)
	}
	assert.That(len(h) == 6, "expanded hex length must equal 6")
	return color.RGBA{R: uint8(v >> 16), G: uint8(v >> 8), B: uint8(v), A: 0xff}, nil //nolint:gosec // masked 8-bit RGB channels
}

func ansiName(s string) (int, bool) {
	assert.That(maxColor > 0, "maxColor must stay positive")
	names := []string{"black", "red", "green", "yellow", "blue", "magenta", "cyan", "white"}
	base := strings.TrimPrefix(strings.TrimPrefix(s, "bright-"), "bright_")
	bright := base != s
	for i, n := range names {
		if n != base {
			continue
		}
		if bright {
			assert.That(i+8 <= 15, "bright ANSI index must stay within 8..15")
			return i + 8, true
		}
		return i, true
	}
	return 0, false
}
