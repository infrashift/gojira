package markup

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestMarkdownToADFAndBack(t *testing.T) {
	md := strings.Join([]string{
		"## Overview",
		"",
		"Use **bold**, *italic*, ~~old~~, `code`, and [docs](https://example.test).",
		"",
		"- [x] Done step",
		"- [ ] Next step",
		"",
		"- Bullet one",
		"- Bullet two",
		"",
		"1. First",
		"2. Second",
		"",
		"> [!WARNING]",
		"> Watch rate limits.",
		"",
		"```go",
		"fmt.Println(\"hi\")",
		"```",
		"",
		"| Field | Value |",
		"| --- | --- |",
		"| Env | Prod |",
		"",
		"---",
	}, "\n")

	doc := MarkdownToADF(md)
	if doc.Type != "doc" || doc.Version != 1 {
		t.Fatalf("unexpected ADF root: %+v", doc)
	}
	raw, err := EncodeADF(doc)
	if err != nil {
		t.Fatalf("EncodeADF failed: %v", err)
	}
	decoded, err := DecodeADF(raw)
	if err != nil {
		t.Fatalf("DecodeADF failed: %v", err)
	}
	rendered := ADFToMarkdown(decoded)
	wants := []string{
		"## Overview",
		"**bold**",
		"*italic*",
		"~~old~~",
		"`code`",
		"[docs](https://example.test)",
		"- [x] Done step",
		"- [ ] Next step",
		"- Bullet one",
		"1. First",
		"> [!WARNING]",
		"```go",
		"| Field | Value |",
		"---",
	}
	for _, want := range wants {
		if !strings.Contains(rendered, want) {
			t.Fatalf("ADFToMarkdown missing %q in:\n%s", want, rendered)
		}
	}
}

func TestRawADFToMarkdownHandlesV3AndV2(t *testing.T) {
	adfJSON, err := EncodeADF(MarkdownToADF("# Cloud Ticket\n\nBody text"))
	if err != nil {
		t.Fatalf("EncodeADF failed: %v", err)
	}
	gotV3 := RawADFToMarkdown(json.RawMessage(adfJSON))
	if !strings.Contains(gotV3, "# Cloud Ticket") || !strings.Contains(gotV3, "Body text") {
		t.Fatalf("RawADFToMarkdown v3 = %q", gotV3)
	}

	v2JSON, err := json.Marshal("h2. Server Ticket\n\n* item one")
	if err != nil {
		t.Fatalf("Marshal failed: %v", err)
	}
	gotV2 := RawADFToMarkdown(json.RawMessage(v2JSON))
	if !strings.Contains(gotV2, "## Server Ticket") || !strings.Contains(gotV2, "- item one") {
		t.Fatalf("RawADFToMarkdown v2 = %q", gotV2)
	}
}

func TestMarkdownToWikiAndBack(t *testing.T) {
	md := "# Title\n\nUse **bold** and `code` with [Jira](https://jira.test).\n\n- Alpha\n1. One\n\n```go\nx := 1\n```"
	wiki := MarkdownToWiki(md)
	wants := []string{"h1. Title", "*bold*", "{{code}}", "[Jira|https://jira.test]", "* Alpha", "# One", "{code:go}", "{code}"}
	for _, w := range wants {
		if !strings.Contains(wiki, w) {
			t.Fatalf("MarkdownToWiki missing %q in:\n%s", w, wiki)
		}
	}
	back := WikiToMarkdown(wiki)
	if !strings.Contains(back, "# Title") || !strings.Contains(back, "```go") || !strings.Contains(back, "`code`") {
		t.Fatalf("WikiToMarkdown unexpected output:\n%s", back)
	}
}

func TestDecodeADFRejectsInvalid(t *testing.T) {
	if _, err := DecodeADF([]byte(`{"type":"paragraph","version":1}`)); err == nil {
		t.Fatal("expected error for wrong root type")
	}
	if _, err := DecodeADF([]byte(`{"type":"doc","version":2}`)); err == nil {
		t.Fatal("expected error for wrong version")
	}
}
