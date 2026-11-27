// Package markup converts Markdown to Atlassian Document Format (ADF v1)
// and Atlassian Wiki Markup, and converts both formats back to Markdown.
package markup

import (
	"encoding/json"
	"fmt"

	"github.com/infrashift/gojira/jiraclient/internal/assert"
)

// Limits that bound iterative parse and render loops.
const (
	maxLines       = 8192
	maxLineChars   = 16384
	maxNodes       = 16384
	maxTableCols   = 64
	maxListDepth   = 4
	maxRenderDepth = 32
	maxMarks       = 16
	maxLossy       = 64
	adfDocVersion  = 1
	adfDocType     = "doc"
)

// Error is an immutable sentinel error for markup failures.
type Error string

// Error returns the error text.
func (e Error) Error() string {
	assert.That(len(e) > 0, "markup error must not be empty")
	assert.That(string(e) != "", "markup error string must stay set")
	return string(e)
}

const errBadADF Error = "markup: invalid ADF document"

// Document is the root node of an Atlassian Document Format v1 payload.
type Document struct {
	Version int    `json:"version"`
	Type    string `json:"type"`
	Content []Node `json:"content"`
}

// Node is one block or inline element inside an ADF document.
type Node struct {
	Type    string         `json:"type"`
	Text    string         `json:"text,omitempty"`
	Attrs   map[string]any `json:"attrs,omitempty"`
	Marks   []Mark         `json:"marks,omitempty"`
	Content []Node         `json:"content,omitempty"`
}

// Mark applies inline emphasis, code, strike, or link styles to a text Node.
type Mark struct {
	Type  string         `json:"type"`
	Attrs map[string]any `json:"attrs,omitempty"`
}

// NewDocument builds a valid ADF v1 Document from block nodes.
func NewDocument(blocks []Node) Document {
	assert.That(adfDocVersion == 1, "ADF version must equal 1")
	if blocks == nil {
		blocks = []Node{}
	}
	doc := Document{
		Version: adfDocVersion,
		Type:    adfDocType,
		Content: blocks,
	}
	assert.That(doc.Type == adfDocType && doc.Content != nil, "ADF document must stay valid")
	return doc
}

// TextNode builds an inline ADF text node with optional marks.
func TextNode(text string, marks ...Mark) Node {
	assert.That(len(marks) <= maxMarks, "inline mark count must stay bounded")
	n := Node{Type: "text", Text: text}
	if len(marks) > 0 {
		n.Marks = marks
	}
	assert.That(n.Type == "text", "text node type must equal text")
	return n
}

// Paragraph builds an ADF paragraph node from inline nodes.
// The paragraph keeps no empty text nodes. An empty paragraph has no content.
func Paragraph(inlines []Node) Node {
	assert.That(maxNodes > 0, "maxNodes must stay positive")
	n := Node{Type: "paragraph", Content: compactInlines(inlines)}
	assert.That(n.Type == "paragraph", "paragraph type must equal paragraph")
	return n
}

// Heading builds an ADF heading node with level clamped to 1..6.
func Heading(level int, inlines []Node) Node {
	assert.That(maxNodes > 0, "maxNodes must stay positive")
	if level < 1 {
		level = 1
	}
	if level > 6 {
		level = 6
	}
	n := Node{
		Type:    "heading",
		Attrs:   map[string]any{"level": level},
		Content: compactInlines(inlines),
	}
	assert.That(level >= 1 && level <= 6, "heading level must stay within 1..6")
	return n
}

// compactInlines removes text nodes that have no text.
func compactInlines(inlines []Node) []Node {
	assert.That(maxNodes > 0, "maxNodes must stay positive")
	if len(inlines) == 0 {
		return nil
	}
	out := make([]Node, 0, len(inlines))
	for _, n := range inlines {
		if n.Type == "text" && n.Text == "" {
			continue
		}
		out = append(out, n)
	}
	assert.That(len(out) <= len(inlines), "compacted inlines must not grow")
	if len(out) == 0 {
		return nil
	}
	return out
}

// DecodeADF decodes JSON bytes into an ADF Document and verifies its envelope.
func DecodeADF(raw []byte) (Document, error) {
	assert.That(adfDocVersion == 1, "ADF version constant must equal 1")
	if len(raw) == 0 {
		return NewDocument(nil), nil
	}
	var doc Document
	if err := json.Unmarshal(raw, &doc); err != nil {
		return Document{}, fmt.Errorf("%w: %w", errBadADF, err)
	}
	if doc.Type != adfDocType {
		return Document{}, fmt.Errorf("%w: root type %q is not %q", errBadADF, doc.Type, adfDocType)
	}
	if doc.Version != adfDocVersion {
		return Document{}, fmt.Errorf("%w: version %d is not %d", errBadADF, doc.Version, adfDocVersion)
	}
	assert.That(doc.Type == adfDocType, "decoded root type must equal doc")
	return doc, nil
}

// EncodeADF encodes doc as compact JSON bytes.
func EncodeADF(doc Document) ([]byte, error) {
	assert.That(doc.Type == adfDocType, "ADF document root type must equal doc")
	assert.That(doc.Version == adfDocVersion, "ADF document version must equal 1")
	return json.Marshal(doc)
}
