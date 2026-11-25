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
	"sync"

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
// Kind and IssueType stay empty when the schema of the template is not valid.
type Info struct {
	Name       string `json:"name"`
	Definition string `json:"definition"`
	Source     string `json:"source"`
	Kind       string `json:"kind,omitempty"`
	IssueType  string `json:"issue_type,omitempty"`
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
// The Engine compiles each template one time and keeps the result.
// A mutex serializes all CUE operations, so an Engine is safe for concurrent use.
type Engine struct {
	items map[string]entry
	mu    sync.Mutex
	ctx   *cue.Context
	cache map[string]cue.Value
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
	return &Engine{
		items: items,
		ctx:   cuecontext.New(),
		cache: make(map[string]cue.Value, len(items)),
	}, nil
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

// templateKey normalizes a template name into its map key.
func templateKey(name string) string {
	key := strings.ToLower(strings.TrimSpace(name))
	assert.That(len(key) <= len(name), "template key must not grow")
	assert.That(key == strings.TrimSpace(key), "template key must hold no outer space")
	return key
}

// lookup returns the entry of template name.
func (e *Engine) lookup(name string) (string, entry, error) {
	assert.That(e != nil, "engine must not be nil")
	key := templateKey(name)
	item, ok := e.items[key]
	if !ok {
		return "", entry{}, fmt.Errorf("%w: %q", errUnknownTemplate, name)
	}
	assert.That(item.source != "", "template source must not be empty")
	return key, item, nil
}

// List returns all loaded templates sorted by name.
func (e *Engine) List() []Info {
	assert.That(e != nil, "engine must not be nil")
	out := make([]Info, 0, len(e.items))
	for key, item := range e.items {
		info := item.info
		if s, err := e.Schema(key); err == nil {
			info.Kind = s.Kind
			info.IssueType = s.IssueType
		}
		out = append(out, info)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	assert.That(len(out) == len(e.items), "listed templates must match map size")
	return out
}

// Source returns the raw CUE source of template name.
func (e *Engine) Source(name string) (string, error) {
	assert.That(e != nil, "engine must not be nil")
	_, item, err := e.lookup(name)
	if err != nil {
		return "", err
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
	key, item, err := e.lookup(name)
	if err != nil {
		return Rendered{}, err
	}
	raw, err := e.evaluate(key, item, data)
	if err != nil {
		return Rendered{}, err
	}
	assert.That(key != "", "rendered template key must not be empty")
	return buildRendered(key, raw)
}

// definition returns the compiled CUE definition of a template.
// The caller must hold e.mu.
func (e *Engine) definition(key string, item entry) (cue.Value, error) {
	assert.That(e.cache != nil && e.ctx != nil, "engine must come from New")
	if def, ok := e.cache[key]; ok {
		return def, nil
	}
	schemaVal := e.ctx.CompileString(item.source, cue.Filename(item.info.Name+".cue"))
	if err := schemaVal.Err(); err != nil {
		return cue.Value{}, fmt.Errorf("%w: %s", errBadTemplate, cueerrors.Details(err, nil))
	}
	def := schemaVal.LookupPath(cue.ParsePath(item.info.Definition))
	if err := def.Err(); err != nil {
		return cue.Value{}, fmt.Errorf("%w: missing %s", errBadTemplate, item.info.Definition)
	}
	e.cache[key] = def
	assert.That(def.Exists(), "cached definition must exist")
	return def, nil
}

// evaluate unifies data with the cached definition and decodes the result.
func (e *Engine) evaluate(key string, item entry, data []byte) (rawRendered, error) {
	assert.That(item.source != "" && item.info.Definition != "", "template entry must be complete")
	e.mu.Lock()
	defer e.mu.Unlock()
	def, err := e.definition(key, item)
	if err != nil {
		return rawRendered{}, err
	}
	dataVal, err := compileInput(e.ctx, data)
	if err != nil {
		return rawRendered{}, err
	}
	unified := def.Unify(dataVal)
	if err := unified.Validate(cue.Concrete(true)); err != nil {
		return rawRendered{}, newInputError(err)
	}
	assert.That(unified.Err() == nil, "checked CUE value must hold no error")
	b, err := unified.MarshalJSON()
	if err != nil {
		return rawRendered{}, fmt.Errorf("%w: %w", errBadInput, err)
	}
	var raw rawRendered
	if err := json.Unmarshal(b, &raw); err != nil {
		return rawRendered{}, fmt.Errorf("%w: %w", errBadInput, err)
	}
	return raw, nil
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

func buildRendered(name string, raw rawRendered) (Rendered, error) {
	assert.That(name != "", "rendered template name must not be empty")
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
