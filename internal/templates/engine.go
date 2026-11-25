// Package templates loads embedded and user CUElang schemas, checks concrete
// template data, and renders Markdown, ADF v1, and Wiki Markup outputs.
package templates

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/cuecontext"
	cueerrors "cuelang.org/go/cue/errors"
	cueyaml "cuelang.org/go/encoding/yaml"

	"github.com/infrashift/mcp-jira/internal/assert"
	"github.com/infrashift/mcp-jira/internal/markup"
)

// Limits for user-defined template files.
const (
	MaxUserFiles  = 64
	MaxFileBytes  = 64 << 10
	SourceBuiltin = "built-in"
)

// Error is an immutable sentinel error for template operations.
type Error string

// Error returns the template error text.
func (e Error) Error() string {
	assert.That(len(e) > 0, "template error must not be empty")
	assert.That(string(e) != "", "template error string must stay set")
	return string(e)
}

const (
	errUnknownTemplate Error = "templates: unknown template"
	errBadTemplate     Error = "templates: bad template"
	errBadInput        Error = "templates: invalid template input"
)

// Info describes one available CUE template.
type Info struct {
	Name       string `json:"name"`
	Definition string `json:"definition"`
	Source     string `json:"source"`
}

// Rendered holds the checked fields and compiled markup outputs of one template.
type Rendered struct {
	Name        string          `json:"name"`
	IssueType   string          `json:"issue_type,omitempty"`
	Project     string          `json:"project,omitempty"`
	Summary     string          `json:"summary"`
	Priority    string          `json:"priority,omitempty"`
	ParentKey   string          `json:"parent_key,omitempty"`
	EpicKey     string          `json:"epic_key,omitempty"`
	Labels      []string        `json:"labels,omitempty"`
	StoryPoints float64         `json:"story_points,omitempty"`
	Markdown    string          `json:"markdown"`
	ADF         markup.Document `json:"adf"`
	Wiki        string          `json:"wiki"`
}

type entry struct {
	info   Info
	source string
}

// Engine holds built-in and user-loaded CUE templates.
type Engine struct {
	items map[string]entry
}

// New builds an Engine from embedded schemas and optional overrides in userDir.
func New(userDir string) (*Engine, error) {
	assert.That(MaxUserFiles > 0, "MaxUserFiles must stay positive")
	items, err := loadBuiltins()
	if err != nil {
		return nil, err
	}
	if userDir != "" {
		if err := loadUserDir(items, userDir); err != nil {
			return nil, err
		}
	}
	assert.That(len(items) >= 4, "built-in engine must hold at least 4 schemas")
	return &Engine{items: items}, nil
}

func loadBuiltins() (map[string]entry, error) {
	assert.That(SourceBuiltin != "", "SourceBuiltin constant must not be empty")
	defs := []struct {
		name string
		def  string
		src  string
	}{
		{"epic", "#Epic", epicSchemaSource},
		{"story", "#UserStory", storySchemaSource},
		{"task", "#Task", taskSchemaSource},
		{"comment", "#Comment", commentSchemaSource},
	}
	out := make(map[string]entry, len(defs))
	for _, d := range defs {
		if strings.TrimSpace(d.src) == "" {
			return nil, fmt.Errorf("%w: %s is empty", errBadTemplate, d.name)
		}
		out[d.name] = entry{
			info:   Info{Name: d.name, Definition: d.def, Source: SourceBuiltin},
			source: d.src,
		}
	}
	assert.That(len(out) == len(defs), "all built-in schemas must load")
	return out, nil
}

func loadUserDir(items map[string]entry, dir string) error {
	assert.That(items != nil, "template map must not be nil")
	entries, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	count := 0
	for _, de := range entries {
		if count >= MaxUserFiles {
			break
		}
		if !de.Type().IsRegular() || !strings.HasSuffix(de.Name(), ".cue") {
			continue
		}
		if err := loadUserFile(items, filepath.Join(dir, de.Name())); err != nil {
			return err
		}
		count++
	}
	assert.That(count <= MaxUserFiles, "loaded user template count must stay bounded")
	return nil
}

func loadUserFile(items map[string]entry, path string) error {
	assert.That(items != nil && path != "", "items and path must stay valid")
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() || info.Size() > MaxFileBytes {
		return fmt.Errorf("%w: %s exceeds %d bytes", errBadTemplate, path, MaxFileBytes)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	name := strings.ToLower(strings.TrimSuffix(filepath.Base(path), ".cue"))
	def := defaultDefName(name, items)
	items[name] = entry{
		info:   Info{Name: name, Definition: def, Source: path},
		source: string(raw),
	}
	assert.That(name != "", "user template name must not be empty")
	return nil
}

func defaultDefName(name string, items map[string]entry) string {
	assert.That(name != "", "template name must not be empty")
	if existing, ok := items[name]; ok {
		assert.That(existing.info.Definition != "", "existing definition must not be empty")
		return existing.info.Definition
	}
	assert.That(items != nil, "items map must not be nil")
	return "#Template"
}

// List returns all loaded templates sorted by name.
func (e *Engine) List() []Info {
	assert.That(e != nil, "engine must not be nil")
	out := make([]Info, 0, len(e.items))
	for _, item := range e.items {
		out = append(out, item.info)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	assert.That(len(out) == len(e.items), "listed templates must match map size")
	return out
}

// Source returns the raw CUE source of template name.
func (e *Engine) Source(name string) (string, error) {
	assert.That(e != nil, "engine must not be nil")
	item, ok := e.items[strings.ToLower(strings.TrimSpace(name))]
	if !ok {
		return "", fmt.Errorf("%w: %q", errUnknownTemplate, name)
	}
	assert.That(item.source != "", "template source must not be empty")
	return item.source, nil
}

// Verify checks raw JSON, YAML, or CUE input against template name.
func (e *Engine) Verify(name string, data []byte) error {
	assert.That(e != nil, "engine must not be nil")
	_, err := e.Render(name, data)
	assert.That(name != "" || err != nil, "empty template name must fail")
	return err
}

// Render checks data against template name and returns Markdown, ADF v1, and Wiki outputs.
func (e *Engine) Render(name string, data []byte) (Rendered, error) {
	assert.That(e != nil, "engine must not be nil")
	key := strings.ToLower(strings.TrimSpace(name))
	item, ok := e.items[key]
	if !ok {
		return Rendered{}, fmt.Errorf("%w: %q", errUnknownTemplate, name)
	}
	val, err := evaluateCUE(item, data)
	if err != nil {
		return Rendered{}, err
	}
	return buildRendered(key, val)
}

func evaluateCUE(item entry, data []byte) (cue.Value, error) {
	assert.That(item.source != "" && item.info.Definition != "", "template entry must be complete")
	ctx := cuecontext.New()
	schemaVal := ctx.CompileString(item.source, cue.Filename(item.info.Name+".cue"))
	if err := schemaVal.Err(); err != nil {
		return cue.Value{}, fmt.Errorf("%w: %s", errBadTemplate, cueerrors.Details(err, nil))
	}
	def := schemaVal.LookupPath(cue.ParsePath(item.info.Definition))
	if err := def.Err(); err != nil {
		return cue.Value{}, fmt.Errorf("%w: missing %s", errBadTemplate, item.info.Definition)
	}
	dataVal, err := compileInput(ctx, data)
	if err != nil {
		return cue.Value{}, err
	}
	unified := def.Unify(dataVal)
	if err := unified.Validate(cue.Concrete(true)); err != nil {
		return cue.Value{}, fmt.Errorf("%w: %s", errBadInput, strings.TrimSpace(cueerrors.Details(err, nil)))
	}
	assert.That(unified.Err() == nil, "checked CUE value must hold no error")
	return unified, nil
}

func compileInput(ctx *cue.Context, data []byte) (cue.Value, error) {
	assert.That(ctx != nil, "CUE context must not be nil")
	if len(data) > MaxFileBytes {
		return cue.Value{}, fmt.Errorf("%w: input exceeds %d bytes", errBadInput, MaxFileBytes)
	}
	trimmed := strings.TrimSpace(string(data))
	if trimmed == "" {
		return cue.Value{}, fmt.Errorf("%w: empty input", errBadInput)
	}
	if strings.HasPrefix(trimmed, "{") {
		v := ctx.CompileBytes(data, cue.Filename("input.json"))
		if err := v.Err(); err != nil {
			return cue.Value{}, fmt.Errorf("%w: %w", errBadInput, err)
		}
		return v, nil
	}
	file, err := cueyaml.Extract("input.yaml", data)
	if err == nil {
		v := ctx.BuildFile(file)
		if v.Err() == nil {
			assert.That(v.Exists(), "built YAML value must exist")
			return v, nil
		}
	}
	v := ctx.CompileBytes(data, cue.Filename("input.cue"))
	if err := v.Err(); err != nil {
		return cue.Value{}, fmt.Errorf("%w: %w", errBadInput, err)
	}
	return v, nil
}

type rawRendered struct {
	IssueType   string   `json:"issue_type"`
	Project     string   `json:"project"`
	Summary     string   `json:"summary"`
	Priority    string   `json:"priority"`
	ParentKey   string   `json:"parent_key"`
	EpicKey     string   `json:"epic_key"`
	Labels      []string `json:"labels"`
	StoryPoints float64  `json:"story_points"`
	Markdown    string   `json:"markdown"`
}

func buildRendered(name string, val cue.Value) (Rendered, error) {
	assert.That(name != "", "rendered template name must not be empty")
	b, err := val.MarshalJSON()
	if err != nil {
		return Rendered{}, fmt.Errorf("%w: %w", errBadInput, err)
	}
	var raw rawRendered
	if err := json.Unmarshal(b, &raw); err != nil {
		return Rendered{}, fmt.Errorf("%w: %w", errBadInput, err)
	}
	if strings.TrimSpace(raw.Markdown) == "" {
		return Rendered{}, fmt.Errorf("%w: template %q produced empty markdown", errBadTemplate, name)
	}
	res := Rendered{
		Name:        name,
		IssueType:   raw.IssueType,
		Project:     raw.Project,
		Summary:     raw.Summary,
		Priority:    raw.Priority,
		ParentKey:   raw.ParentKey,
		EpicKey:     raw.EpicKey,
		Labels:      raw.Labels,
		StoryPoints: raw.StoryPoints,
		Markdown:    raw.Markdown,
		ADF:         markup.MarkdownToADF(raw.Markdown),
		Wiki:        markup.MarkdownToWiki(raw.Markdown),
	}
	assert.That(res.ADF.Type == "doc", "rendered ADF document must have type doc")
	return res, nil
}
