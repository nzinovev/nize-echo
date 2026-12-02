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
