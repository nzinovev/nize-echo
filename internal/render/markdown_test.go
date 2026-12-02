package render

import (
	"strings"
	"testing"
)

func TestMarkdownContentsAndEscaping(t *testing.T) {
	body, headings, err := Markdown("## Первый раздел\n\nТекст.\n\n## Первый раздел\n\n<script>alert(1)</script>")
	if err != nil {
		t.Fatal(err)
	}
	if len(headings) != 2 || headings[0].ID == headings[1].ID || headings[0].Text != "Первый раздел" {
		t.Fatalf("headings = %#v", headings)
	}
	if strings.Contains(string(body), "<script>") {
		t.Fatal("raw HTML rendered")
	}
	for _, h := range headings {
		if !strings.Contains(string(body), `id="`+h.ID+`"`) {
			t.Fatalf("missing anchor %s", h.ID)
		}
	}
}

func TestMarkdownGFMAndCode(t *testing.T) {
	body, headings, err := Markdown("## **Styled** heading\n\n| A | B |\n| --- | --- |\n| a | b |\n\n```go\npackage main\n```\n\n```unknown\n<script>\n```")
	if err != nil {
		t.Fatal(err)
	}
	if len(headings) != 1 || headings[0].Text != "Styled heading" {
		t.Fatalf("headings = %#v", headings)
	}
	for _, value := range []string{"<table>", "<strong>Styled</strong>", `class="chroma"`, `class="kn"`, "&lt;script&gt;"} {
		if !strings.Contains(string(body), value) {
			t.Errorf("missing %q in %s", value, body)
		}
	}
}
