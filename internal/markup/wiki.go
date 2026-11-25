package markup

import (
	"fmt"
	"strings"

	"github.com/infrashift/mcp-jira/internal/assert"
)

// MarkdownToWiki converts CommonMark and GFM Markdown into Atlassian Wiki Markup
// for Jira Server and Data Center REST API v2.
func MarkdownToWiki(md string) string {
	assert.That(maxLines > 0, "maxLines must stay positive")
	lines := strings.Split(strings.ReplaceAll(md, "\r\n", "\n"), "\n")
	if len(lines) > maxLines {
		lines = lines[:maxLines]
	}
	out := make([]string, 0, len(lines))
	i := 0
	for step := 0; step < len(lines) && i < len(lines); step++ {
		tr := strings.TrimSpace(lines[i])
		if strings.HasPrefix(tr, "```") {
			block, next := wikiCodeBlock(lines, i)
			out = append(out, block)
			i = next
			continue
		}
		if isTableStart(lines, i) {
			rows, next := wikiTable(lines, i)
			out = append(out, rows...)
			i = next
			continue
		}
		out = append(out, convertMDLineToWiki(lines[i]))
		i++
	}
	assert.That(len(out) <= len(lines)*2+1, "wiki output lines must stay bounded")
	return strings.Join(out, "\n")
}

func wikiCodeBlock(lines []string, start int) (string, int) {
	assert.That(start >= 0 && start < len(lines), "wiki code start must stay in bounds")
	lang := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(lines[start]), "```"))
	openTag := "{code}"
	if lang != "" {
		openTag = "{code:" + lang + "}"
	}
	body := make([]string, 0, 8)
	i := start + 1
	for step := 0; step < len(lines)-start && i < len(lines); step++ {
		if strings.HasPrefix(strings.TrimSpace(lines[i]), "```") {
			i++
			break
		}
		body = append(body, lines[i])
		i++
	}
	assert.That(i > start, "wiki code block must advance index")
	return openTag + "\n" + strings.Join(body, "\n") + "\n{code}", i
}

func wikiTable(lines []string, start int) ([]string, int) {
	assert.That(start >= 0 && start+1 < len(lines), "wiki table requires header and separator")
	headers := splitTableRow(lines[start])
	out := []string{"||" + strings.Join(headers, "||") + "||"}
	i := start + 2
	for step := 0; step < len(lines)-start && i < len(lines); step++ {
		tr := strings.TrimSpace(lines[i])
		if !strings.HasPrefix(tr, "|") {
			break
		}
		cells := splitTableRow(tr)
		out = append(out, "|"+strings.Join(cells, "|")+"|")
		i++
	}
	assert.That(len(out) >= 1, "wiki table must emit header")
	return out, i
}

func convertMDLineToWiki(line string) string {
	assert.That(maxLineChars > 0, "maxLineChars must stay positive")
	tr := strings.TrimSpace(line)
	if level, text, ok := matchHeading(tr); ok {
		return fmt.Sprintf("h%d. %s", level, inlineMDToWiki(text))
	}
	if isRuleLine(tr) {
		return "----"
	}
	if done, text, ok := cutTaskLine(tr); ok {
		mark := "( )"
		if done {
			mark = "(/)"
		}
		return "* " + mark + " " + inlineMDToWiki(text)
	}
	if isBulletLine(tr) {
		return "* " + inlineMDToWiki(strings.TrimSpace(tr[2:]))
	}
	if text, ok := cutOrderedLine(tr); ok {
		return "# " + inlineMDToWiki(text)
	}
	if strings.HasPrefix(tr, "> ") {
		return "bq. " + inlineMDToWiki(strings.TrimSpace(tr[2:]))
	}
	assert.That(len(tr) <= len(line), "trimmed line must not exceed original")
	return inlineMDToWiki(line)
}

func inlineMDToWiki(s string) string {
	assert.That(maxLineChars > 0, "maxLineChars must stay positive")
	nodes := parseInlines(s)
	var b strings.Builder
	for _, n := range nodes {
		out := n.Text
		for _, m := range n.Marks {
			switch m.Type {
			case "code":
				out = "{{" + out + "}}"
			case "strong":
				out = "*" + out + "*"
			case "em":
				out = "_" + out + "_"
			case "strike":
				out = "-" + out + "-"
			case "link":
				if href, ok := m.Attrs["href"].(string); ok && href != "" {
					out = "[" + out + "|" + href + "]"
				}
			}
		}
		b.WriteString(out)
	}
	assert.That(len(nodes) <= maxNodes, "inline nodes must stay bounded")
	return b.String()
}

// WikiToMarkdown converts common Atlassian Wiki Markup constructs to Markdown.
func WikiToMarkdown(wiki string) string {
	assert.That(maxLines > 0, "maxLines must stay positive")
	lines := strings.Split(strings.ReplaceAll(wiki, "\r\n", "\n"), "\n")
	if len(lines) > maxLines {
		lines = lines[:maxLines]
	}
	out := make([]string, 0, len(lines))
	inCode := false
	for i := 0; i < len(lines); i++ {
		tr := strings.TrimSpace(lines[i])
		if strings.HasPrefix(tr, "{code") && strings.HasSuffix(tr, "}") {
			if !inCode {
				lang := strings.TrimSuffix(strings.TrimPrefix(tr, "{code:"), "}")
				if lang == "{code" || lang == tr {
					lang = ""
				}
				out = append(out, "```"+lang)
				inCode = true
			} else {
				out = append(out, "```")
				inCode = false
			}
			continue
		}
		if inCode {
			out = append(out, lines[i])
			continue
		}
		out = append(out, convertWikiLineToMD(lines[i]))
	}
	assert.That(len(out) == len(lines), "wiki-to-md line count must match input")
	return strings.Join(out, "\n")
}

func convertWikiLineToMD(line string) string {
	assert.That(maxLineChars > 0, "maxLineChars must stay positive")
	tr := strings.TrimSpace(line)
	if len(tr) >= 4 && tr[0] == 'h' && tr[1] >= '1' && tr[1] <= '6' && tr[2] == '.' && tr[3] == ' ' {
		level := int(tr[1] - '0')
		return strings.Repeat("#", level) + " " + strings.TrimSpace(tr[4:])
	}
	if tr == "----" {
		return "---"
	}
	if strings.HasPrefix(tr, "bq. ") {
		return "> " + strings.TrimSpace(tr[4:])
	}
	if strings.HasPrefix(tr, "* ") {
		return "- " + strings.TrimSpace(tr[2:])
	}
	if strings.HasPrefix(tr, "# ") {
		return "1. " + strings.TrimSpace(tr[2:])
	}
	res := strings.ReplaceAll(strings.ReplaceAll(line, "{{", "`"), "}}", "`")
	assert.That(len(res) <= len(line), "converted wiki line must stay bounded")
	return res
}
