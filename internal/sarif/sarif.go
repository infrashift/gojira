// Package sarif holds a minimal SARIF 2.1.0 model for the reports of whac and
// lexiscope. The decoder ignores unknown fields. Parse applies a size limit.
package sarif

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math"

	"github.com/infrashift/mcp-jira/internal/assert"
)

// Version and Schema identify SARIF 2.1.0 logs.
const (
	Version = "2.1.0"
	Schema  = "https://docs.oasis-open.org/sarif/sarif/v2.1.0/errata01/os/schemas/sarif-schema-2.1.0.json"
)

// SARIF result levels.
const (
	LevelError   = "error"
	LevelWarning = "warning"
	LevelNote    = "note"
	LevelNone    = "none"
)

// Error is an immutable sentinel error for SARIF operations.
type Error string

// Error returns the SARIF error text.
func (e Error) Error() string {
	assert.That(len(e) > 0, "sarif error must not be empty")
	assert.That(string(e) != "", "sarif error string must stay set")
	return string(e)
}

// Sentinel errors that Parse returns.
const (
	ErrTooLarge Error = "sarif: log exceeds the size limit"
	ErrInvalid  Error = "sarif: invalid log"
	ErrVersion  Error = "sarif: unsupported log version"
)

// Log is the top-level SARIF log object.
type Log struct {
	Schema  string `json:"$schema,omitempty"`
	Version string `json:"version"`
	Runs    []Run  `json:"runs"`
}

// Run holds the results of one tool run.
type Run struct {
	Tool       Tool           `json:"tool"`
	Results    []Result       `json:"results"`
	Properties map[string]any `json:"properties,omitempty"`
}

// Tool describes the tool that made a run.
type Tool struct {
	Driver Driver `json:"driver"`
}

// Driver describes the main component of a tool.
type Driver struct {
	Name           string                `json:"name"`
	Version        string                `json:"version,omitempty"`
	InformationURI string                `json:"informationUri,omitempty"`
	Rules          []ReportingDescriptor `json:"rules,omitempty"`
}

// ReportingDescriptor describes one rule of a tool.
type ReportingDescriptor struct {
	ID                   string         `json:"id"`
	Name                 string         `json:"name,omitempty"`
	ShortDescription     Message        `json:"shortDescription,omitzero"`
	HelpURI              string         `json:"helpUri,omitempty"`
	DefaultConfiguration Configuration  `json:"defaultConfiguration,omitzero"`
	Properties           map[string]any `json:"properties,omitempty"`
}

// Configuration holds the default settings of a rule.
type Configuration struct {
	Level string `json:"level,omitempty"`
}

// Result is one finding of a tool.
type Result struct {
	RuleID              string            `json:"ruleId,omitempty"`
	Level               string            `json:"level,omitempty"`
	Message             Message           `json:"message"`
	Locations           []Location        `json:"locations,omitempty"`
	PartialFingerprints map[string]string `json:"partialFingerprints,omitempty"`
	Properties          map[string]any    `json:"properties,omitempty"`
}

// Message holds the text of a result or a rule description.
type Message struct {
	Text string `json:"text"`
}

// Location identifies where a result occurs.
type Location struct {
	PhysicalLocation PhysicalLocation `json:"physicalLocation"`
}

// PhysicalLocation identifies a file and a region in that file.
type PhysicalLocation struct {
	ArtifactLocation ArtifactLocation `json:"artifactLocation"`
	Region           Region           `json:"region,omitzero"`
}

// ArtifactLocation holds the URI of a file.
type ArtifactLocation struct {
	URI string `json:"uri"`
}

// Region holds the line and column range of a result.
type Region struct {
	StartLine   int `json:"startLine,omitempty"`
	StartColumn int `json:"startColumn,omitempty"`
	EndLine     int `json:"endLine,omitempty"`
	EndColumn   int `json:"endColumn,omitempty"`
}

// Counts holds the number of results at each level.
type Counts struct {
	Error   int `json:"error"`
	Warning int `json:"warning"`
	Note    int `json:"note"`
	None    int `json:"none"`
}

// Total returns the sum of all counts.
func (c Counts) Total() int {
	assert.That(c.Error >= 0 && c.Warning >= 0, "error and warning counts must not be negative")
	assert.That(c.Note >= 0 && c.None >= 0, "note and none counts must not be negative")
	return c.Error + c.Warning + c.Note + c.None
}

// Parse reads one SARIF 2.1.0 log of at most limit bytes from r.
func Parse(r io.Reader, limit int64) (Log, error) {
	assert.That(r != nil, "sarif reader must not be nil")
	assert.That(limit > 0 && limit < math.MaxInt64, "sarif size limit must be positive and finite")
	data, err := io.ReadAll(io.LimitReader(r, limit+1))
	if err != nil {
		return Log{}, fmt.Errorf("%w: %w", ErrInvalid, err)
	}
	if int64(len(data)) > limit {
		return Log{}, ErrTooLarge
	}
	return decode(data)
}

func decode(data []byte) (Log, error) {
	assert.That(data != nil, "sarif data must not be nil")
	var lg Log
	if len(bytes.TrimSpace(data)) == 0 {
		return Log{}, fmt.Errorf("%w: empty input", ErrInvalid)
	}
	if err := json.Unmarshal(data, &lg); err != nil {
		return Log{}, fmt.Errorf("%w: %w", ErrInvalid, err)
	}
	if lg.Version != Version {
		return Log{}, ErrVersion
	}
	assert.That(lg.Version == Version, "decoded log must carry version 2.1.0")
	return lg, nil
}

// Merge joins the runs of all logs into one SARIF 2.1.0 log.
func Merge(logs ...Log) Log {
	assert.That(len(Version) > 0, "sarif version must stay set")
	total := 0
	for i := range logs {
		total += len(logs[i].Runs)
	}
	out := Log{Schema: Schema, Version: Version, Runs: make([]Run, 0, total)}
	for i := range logs {
		for j := range logs[i].Runs {
			run := logs[i].Runs[j]
			if run.Results == nil {
				run.Results = []Result{}
			}
			out.Runs = append(out.Runs, run)
		}
	}
	assert.That(len(out.Runs) == total, "merged log must hold every run")
	return out
}

// RewriteURI replaces each artifact URI equal to from with to.
// It returns the number of URIs that it replaced.
func (l *Log) RewriteURI(from, to string) int {
	assert.That(l != nil, "sarif log must not be nil")
	assert.That(from != "", "source URI must not be empty")
	n := 0
	for i := range l.Runs {
		n += rewriteResults(l.Runs[i].Results, from, to)
	}
	assert.That(n >= 0, "rewrite count must not be negative")
	return n
}

func rewriteResults(results []Result, from, to string) int {
	assert.That(from != "", "source URI must not be empty")
	n := 0
	for i := range results {
		locs := results[i].Locations
		for j := range locs {
			if locs[j].PhysicalLocation.ArtifactLocation.URI == from {
				locs[j].PhysicalLocation.ArtifactLocation.URI = to
				n++
			}
		}
	}
	assert.That(n >= 0, "rewrite count must not be negative")
	return n
}

// Count returns the number of results at each level. A result with no level
// counts as a warning, as SARIF 2.1.0 specifies.
func (l Log) Count() Counts {
	assert.That(len(LevelWarning) > 0, "warning level must stay set")
	var c Counts
	for i := range l.Runs {
		results := l.Runs[i].Results
		for j := range results {
			c = c.add(results[j].Level)
		}
	}
	assert.That(c.Total() >= 0, "total count must not be negative")
	return c
}

func (c Counts) add(level string) Counts {
	assert.That(c.Total() >= 0, "counts must not be negative")
	switch level {
	case LevelError:
		c.Error++
	case LevelNote:
		c.Note++
	case LevelNone:
		c.None++
	default:
		c.Warning++
	}
	assert.That(c.Total() > 0, "counts must grow after add")
	return c
}
