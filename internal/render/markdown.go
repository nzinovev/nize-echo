package render

import (
	"bytes"
	"fmt"
	"html/template"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/text"
)

// Heading pairs a table-of-contents label with its generated document anchor.
type Heading struct{ ID, Text string }

var markdown = goldmark.New()

// Markdown renders author Markdown with raw HTML and unsafe link schemes disabled.
func Markdown(source string) (template.HTML, []Heading, error) {
	data := []byte(source)
	doc := markdown.Parser().Parse(text.NewReader(data))
	var headings []Heading
	for node := doc.FirstChild(); node != nil; node = node.NextSibling() {
		heading, ok := node.(*ast.Heading)
		if !ok || heading.Level != 2 {
			continue
		}
		id := fmt.Sprintf("part-%d", len(headings)+1)
		heading.SetAttributeString("id", []byte(id))
		headings = append(headings, Heading{id, string(heading.Lines().Value(data))})
	}
	var out bytes.Buffer
	if err := markdown.Renderer().Render(&out, data, doc); err != nil {
		return "", nil, fmt.Errorf("render markdown: %w", err)
	}
	return template.HTML(out.String()), headings, nil // #nosec G203 -- Goldmark's safe renderer escapes raw HTML and rejects unsafe URLs.
}
