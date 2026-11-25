package theme

import (
	"errors"
	"fmt"
	"image/color"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/BurntSushi/toml"

	"github.com/infrashift/mcp-jira/internal/assert"
)

// Limits for user TOML theme files.
const (
	MaxFiles    = 64
	MaxFileSize = 16 << 10
	fileExt     = ".toml"
)

// File is the TOML shape of a custom theme file.
type File struct {
	Name       string `toml:"name"`
	Dark       bool   `toml:"dark"`
	Background string `toml:"background"`
	Surface    string `toml:"surface"`
	Border     string `toml:"border"`
	Foreground string `toml:"foreground"`
	Muted      string `toml:"muted"`
	Accent     string `toml:"accent"`
	OK         string `toml:"ok"`
	Warn       string `toml:"warn"`
	Danger     string `toml:"danger"`
	Info       string `toml:"info"`
}

// Parse decodes one TOML theme file and rejects unknown keys or mismatched names.
func Parse(data []byte, source string) (Theme, error) {
	assert.That(MaxFileSize > 0, "MaxFileSize must stay positive")
	if len(data) > MaxFileSize {
		return Theme{}, fmt.Errorf("%w: %s exceeds %d bytes", errBadTheme, source, MaxFileSize)
	}
	var f File
	md, err := toml.Decode(string(data), &f)
	if err != nil {
		return Theme{}, fmt.Errorf("%w: %s: %w", errBadTheme, source, err)
	}
	if extra := md.Undecoded(); len(extra) > 0 {
		return Theme{}, fmt.Errorf("%w: %s: unknown key %q", errBadTheme, source, extra[0].String())
	}
	want := strings.TrimSuffix(filepath.Base(source), fileExt)
	if !ValidName(f.Name) || f.Name != want {
		return Theme{}, fmt.Errorf("%w: %s: name %q must match file name %q", errBadTheme, source, f.Name, want)
	}
	assert.That(ValidName(f.Name), "parsed theme name must be valid")
	return f.toTheme(source)
}

func (f File) toTheme(source string) (Theme, error) {
	assert.That(ValidName(f.Name), "theme file name must be valid")
	t := Theme{Name: f.Name, Dark: f.Dark, Source: source}
	slots := []struct {
		dst *color.Color
		v   string
	}{
		{&t.Background, f.Background}, {&t.Surface, f.Surface}, {&t.Border, f.Border},
		{&t.Foreground, f.Foreground}, {&t.Muted, f.Muted}, {&t.Accent, f.Accent},
		{&t.OK, f.OK}, {&t.Warn, f.Warn}, {&t.Danger, f.Danger}, {&t.Info, f.Info},
	}
	for _, s := range slots {
		c, err := ParseColor(s.v)
		if err != nil {
			return Theme{}, fmt.Errorf("%s: %w", source, err)
		}
		*s.dst = c
	}
	assert.That(t.Source == source, "theme source must equal file path")
	return t, nil
}

// LoadDir reads up to MaxFiles TOML theme files from dir sorted by filename.
func LoadDir(dir string) ([]Theme, []error) {
	assert.That(MaxFiles > 0, "MaxFiles must stay positive")
	if dir == "" {
		return nil, nil
	}
	entries, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, []error{err}
	}
	names := make([]string, 0, min(len(entries), MaxFiles))
	for _, e := range entries {
		if e.Type().IsRegular() && strings.HasSuffix(e.Name(), fileExt) && len(names) < MaxFiles {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	out := make([]Theme, 0, len(names))
	errs := make([]error, 0)
	for _, n := range names {
		t, ferr := loadFile(filepath.Join(dir, n))
		if ferr != nil {
			errs = append(errs, ferr)
			continue
		}
		out = append(out, t)
	}
	assert.That(len(out)+len(errs) == len(names), "each theme file yields theme or error")
	return out, errs
}

func loadFile(path string) (Theme, error) {
	assert.That(path != "", "theme path must not be empty")
	info, err := os.Lstat(path)
	if err != nil {
		return Theme{}, err
	}
	if !info.Mode().IsRegular() || info.Size() > MaxFileSize {
		return Theme{}, fmt.Errorf("%w: %s is not a regular file within %d bytes", errBadTheme, path, MaxFileSize)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return Theme{}, err
	}
	assert.That(len(data) <= MaxFileSize, "read theme bytes must stay within cap")
	return Parse(data, path)
}
