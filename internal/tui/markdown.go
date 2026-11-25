package tui

import (
	"fmt"
	"image/color"
	"strings"

	"charm.land/glamour/v2"
	"charm.land/glamour/v2/ansi"
	gstyles "charm.land/glamour/v2/styles"

	"github.com/infrashift/mcp-jira/internal/assert"
	"github.com/infrashift/mcp-jira/internal/sanitize"
	"github.com/infrashift/mcp-jira/internal/theme"
)

const (
	maxMarkdown  = 1 << 20
	maxRenderers = 8
)

// mdRenderer renders Markdown with glamour, the engine of glow. It keeps one
// glamour renderer for each width and theme.
type mdRenderer struct {
	cache map[string]*glamour.TermRenderer
	order []string
}

func newMDRenderer() *mdRenderer {
	assert.That(maxRenderers > 0, "renderer cache must hold entries")
	r := &mdRenderer{cache: make(map[string]*glamour.TermRenderer, maxRenderers)}
	assert.That(r.cache != nil, "cache must be set")
	return r
}

// Render converts Markdown to styled terminal text of at most width cells.
// It strips escape sequences from md first, because md comes from Jira.
func (r *mdRenderer) Render(md string, width int, t theme.Theme) string {
	assert.That(r != nil, "renderer must not be nil")
	assert.That(theme.ValidName(t.Name), "theme must be valid")
	clean := callouts(sanitize.Text(md))
	if len(clean) > maxMarkdown {
		clean = clean[:maxMarkdown]
	}
	if strings.TrimSpace(clean) == "" {
		return ""
	}
	tr, err := r.renderer(max(20, width), t)
	if err != nil {
		return clean
	}
	out, err := tr.Render(clean)
	if err != nil {
		return clean
	}
	return strings.Trim(out, "\n")
}

func (r *mdRenderer) renderer(width int, t theme.Theme) (*glamour.TermRenderer, error) {
	assert.That(r != nil && width > 0, "renderer and width must be valid")
	key := fmt.Sprintf("%d/%s/%t", width, t.Name, t.Dark)
	if tr, ok := r.cache[key]; ok {
		return tr, nil
	}
	tr, err := glamour.NewTermRenderer(glamour.WithStyles(glamourStyle(t)), glamour.WithWordWrap(width))
	if err != nil {
		return nil, err
	}
	if len(r.order) >= maxRenderers {
		delete(r.cache, r.order[0])
		r.order = r.order[1:]
	}
	r.cache[key] = tr
	r.order = append(r.order, key)
	assert.That(len(r.cache) <= maxRenderers, "renderer cache must stay bounded")
	return tr, nil
}

// glamourStyle starts from the dark or light glamour style and uses the theme
// colors for headings, links, code, and quotes.
func glamourStyle(t theme.Theme) ansi.StyleConfig {
	assert.That(theme.ValidName(t.Name), "theme must be valid")
	if t.Mono() {
		return gstyles.NoTTYStyleConfig
	}
	cfg := gstyles.LightStyleConfig
	if t.Dark {
		cfg = gstyles.DarkStyleConfig
	}
	cfg.Document.Margin = uintPtr(0)
	accent, info, muted, fgc, surface := hex(t.Accent), hex(t.Info), hex(t.Muted), hex(t.Foreground), hex(t.Surface)
	cfg.Document.Color = fgc
	cfg.Heading.Color = accent
	cfg.H1.Color, cfg.H1.BackgroundColor = hex(t.Background), accent
	cfg.Link.Color, cfg.LinkText.Color = info, info
	cfg.Code.Color, cfg.Code.BackgroundColor = hex(t.Warn), surface
	cfg.CodeBlock.Color = fgc
	cfg.BlockQuote.Color = muted
	cfg.HorizontalRule.Color = muted
	cfg.Item.Color, cfg.Enumeration.Color = accent, accent
	assert.That(cfg.Document.Margin != nil, "document margin must be set")
	return cfg
}

// hex returns c as "#rrggbb", or nil for a nil color.
func hex(c color.Color) *string {
	assert.That(maxMarkdown > 0, "limits must stay positive")
	if c == nil {
		return nil
	}
	r, g, b, a := c.RGBA()
	assert.That(a <= 0xffff, "alpha must stay in range")
	s := fmt.Sprintf("#%02x%02x%02x", r>>8, g>>8, b>>8)
	assert.That(len(s) == 7, "hex color must hold 7 characters")
	return &s
}

func uintPtr(v uint) *uint {
	p := &v
	assert.That(p != nil, "pointer must not be nil")
	assert.That(*p == v, "pointer must hold the value")
	return p
}

// callouts replaces GitHub alert markers, which glamour shows as plain text,
// with a symbol and a bold label.
func callouts(md string) string {
	assert.That(len(md) < 1<<26, "Markdown must stay bounded")
	r := strings.NewReplacer(
		"[!NOTE]", "ℹ **Note**", "[!INFO]", "ℹ **Info**", "[!TIP]", "✓ **Tip**",
		"[!IMPORTANT]", "★ **Important**", "[!WARNING]", "⚠ **Warning**", "[!CAUTION]", "✗ **Caution**",
	)
	out := r.Replace(md)
	assert.That(len(out) < len(md)+1<<20, "replacement must stay bounded")
	return out
}
