package markup

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/infrashift/mcp-jira/internal/assert"
)

// ADFToMarkdown renders an ADF v1 Document as clean Markdown.
func ADFToMarkdown(doc Document) string {
	assert.That(maxNodes > 0, "maxNodes must stay positive")
	if len(doc.Content) == 0 {
		return ""
	}
	limit := min(len(doc.Content), maxNodes)
	parts := make([]string, 0, limit)
	for i := 0; i < limit; i++ {
		rendered := renderBlockNode(doc.Content[i])
		if rendered != "" {
			parts = append(parts, rendered)
		}
	}
	out := strings.Join(parts, "\n\n")
	assert.That(len(parts) <= limit, "rendered block count must stay bounded")
	return out
}

// RawADFToMarkdown decodes a Jira REST v3 ADF object or REST v2 string into Markdown.
func RawADFToMarkdown(raw json.RawMessage) string {
	assert.That(maxNodes > 0, "maxNodes must stay positive")
	tr := strings.TrimSpace(string(raw))
	if tr == "" || tr == "null" {
		return ""
	}
	if strings.HasPrefix(tr, "\"") {
		var s string
		if err := json.Unmarshal(raw, &s); err == nil {
			return WikiToMarkdown(s)
		}
		return ""
	}
	doc, err := DecodeADF(raw)
	if err != nil {
		return ""
	}
	assert.That(doc.Type == adfDocType, "decoded raw ADF must have type doc")
	return ADFToMarkdown(doc)
}

func renderBlockNode(n Node) string {
	assert.That(maxNodes > 0, "maxNodes must stay positive")
	switch n.Type {
	case "heading":
		return renderHeading(n)
	case "paragraph":
		return renderInlineNodes(n.Content)
	case "codeBlock":
		return renderCodeBlock(n)
	case "blockquote":
		return renderBlockquote(n)
	case "panel":
		return renderPanel(n)
	case "bulletList":
		return renderList(n, false)
	case "orderedList":
		return renderList(n, true)
	case "taskList":
		return renderTaskList(n)
	case "table":
		return renderTable(n)
	case "rule":
		return "---"
	default:
		assert.That(n.Type != "rule", "rule case already handled")
		return renderInlineNodes(n.Content)
	}
}

func renderHeading(n Node) string {
	assert.That(n.Type == "heading", "node must have type heading")
	level := 1
	if v, ok := n.Attrs["level"]; ok {
		switch num := v.(type) {
		case int:
			level = num
		case float64:
			level = int(num)
		}
	}
	if level < 1 {
		level = 1
	}
	if level > 6 {
		level = 6
	}
	assert.That(level >= 1 && level <= 6, "heading level must stay in 1..6")
	return strings.Repeat("#", level) + " " + renderInlineNodes(n.Content)
}

func renderCodeBlock(n Node) string {
	assert.That(n.Type == "codeBlock", "node must have type codeBlock")
	lang, _ := n.Attrs["language"].(string)
	code := renderInlineNodes(n.Content)
	out := "```" + lang + "\n" + code + "\n```"
	assert.That(strings.HasPrefix(out, "```"), "code block must start with fence")
	return out
}

func renderBlockquote(n Node) string {
	assert.That(n.Type == "blockquote", "node must have type blockquote")
	text := renderChildBlocks(n.Content)
	lines := strings.Split(text, "\n")
	limit := min(len(lines), maxLines)
	out := make([]string, 0, limit)
	for i := 0; i < limit; i++ {
		out = append(out, "> "+lines[i])
	}
	assert.That(len(out) == limit, "quoted line count must match limit")
	return strings.Join(out, "\n")
}

func renderPanel(n Node) string {
	assert.That(n.Type == "panel", "node must have type panel")
	tag := "[!NOTE]"
	if pt, ok := n.Attrs["panelType"].(string); ok {
		switch pt {
		case "warning":
			tag = "[!WARNING]"
		case "error":
			tag = "[!CAUTION]"
		case "note":
			tag = "[!IMPORTANT]"
		case "success":
			tag = "[!TIP]"
		}
	}
	text := renderChildBlocks(n.Content)
	assert.That(strings.HasPrefix(tag, "[!"), "panel tag must start with [!")
	return "> " + tag + "\n> " + strings.ReplaceAll(text, "\n", "\n> ")
}

func renderList(n Node, ordered bool) string {
	assert.That(n.Type == "bulletList" || n.Type == "orderedList", "node must be a list")
	limit := min(len(n.Content), maxNodes)
	out := make([]string, 0, limit)
	for i := 0; i < limit; i++ {
		item := n.Content[i]
		text := renderChildBlocks(item.Content)
		if ordered {
			out = append(out, fmt.Sprintf("%d. %s", i+1, text))
		} else {
			out = append(out, "- "+text)
		}
	}
	assert.That(len(out) == limit, "rendered list item count must match limit")
	return strings.Join(out, "\n")
}

func renderTaskList(n Node) string {
	assert.That(n.Type == "taskList", "node must have type taskList")
	limit := min(len(n.Content), maxNodes)
	out := make([]string, 0, limit)
	for i := 0; i < limit; i++ {
		item := n.Content[i]
		mark := " "
		if st, ok := item.Attrs["state"].(string); ok && st == "DONE" {
			mark = "x"
		}
		out = append(out, fmt.Sprintf("- [%s] %s", mark, renderInlineNodes(item.Content)))
	}
	assert.That(len(out) == limit, "rendered task item count must match limit")
	return strings.Join(out, "\n")
}

func renderTable(n Node) string {
	assert.That(n.Type == "table", "node must have type table")
	if len(n.Content) == 0 {
		return ""
	}
	limit := min(len(n.Content), maxLines)
	lines := make([]string, 0, limit+1)
	for r := 0; r < limit; r++ {
		row := n.Content[r]
		cols := min(len(row.Content), maxTableCols)
		cells := make([]string, 0, cols)
		for c := 0; c < cols; c++ {
			cells = append(cells, renderChildBlocks(row.Content[c].Content))
		}
		lines = append(lines, "| "+strings.Join(cells, " | ")+" |")
		if r == 0 && cols > 0 {
			seps := make([]string, cols)
			for c := 0; c < cols; c++ {
				seps[c] = "---"
			}
			lines = append(lines, "| "+strings.Join(seps, " | ")+" |")
		}
	}
	assert.That(len(lines) >= 1, "non-empty table must emit lines")
	return strings.Join(lines, "\n")
}

func renderChildBlocks(nodes []Node) string {
	assert.That(maxNodes > 0, "maxNodes must stay positive")
	limit := min(len(nodes), maxNodes)
	parts := make([]string, 0, limit)
	for i := 0; i < limit; i++ {
		if nodes[i].Type == "paragraph" {
			parts = append(parts, renderInlineNodes(nodes[i].Content))
		} else {
			parts = append(parts, renderInlineNodes([]Node{nodes[i]}))
		}
	}
	assert.That(len(parts) == limit, "child block count must match limit")
	return strings.Join(parts, "\n")
}

func renderInlineNodes(nodes []Node) string {
	assert.That(maxNodes > 0, "maxNodes must stay positive")
	limit := min(len(nodes), maxNodes)
	var b strings.Builder
	for i := 0; i < limit; i++ {
		b.WriteString(renderSingleInline(nodes[i]))
	}
	assert.That(limit <= len(nodes), "inline loop bound must stay within slice")
	return b.String()
}

func renderSingleInline(n Node) string {
	assert.That(maxNodes > 0, "maxNodes must stay positive")
	switch n.Type {
	case "text":
		return applyMarks(n.Text, n.Marks)
	case "hardBreak":
		return "\n"
	case "mention":
		if t, ok := n.Attrs["text"].(string); ok {
			return t
		}
		return "@user"
	case "status":
		if t, ok := n.Attrs["text"].(string); ok {
			return "[" + t + "]"
		}
		return ""
	case "inlineCard":
		if u, ok := n.Attrs["url"].(string); ok {
			return u
		}
		return ""
	default:
		assert.That(n.Type != "text", "text node already handled")
		return n.Text
	}
}

func applyMarks(text string, marks []Mark) string {
	assert.That(len(marks) <= 16, "mark count must stay bounded")
	out := text
	for _, m := range marks {
		switch m.Type {
		case "code":
			out = "`" + out + "`"
		case "strong":
			out = "**" + out + "**"
		case "em":
			out = "*" + out + "*"
		case "strike":
			out = "~~" + out + "~~"
		case "link":
			if href, ok := m.Attrs["href"].(string); ok && href != "" {
				out = "[" + out + "](" + href + ")"
			}
		}
	}
	assert.That(len(out) >= len(text), "marked text must not shrink")
	return out
}
