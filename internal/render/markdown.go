package render

import (
	"bytes"
	"fmt"
	"html"
	"html/template"
	"strings"

	"github.com/alecthomas/chroma/v2"
	chromahtml "github.com/alecthomas/chroma/v2/formatters/html"
	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/alecthomas/chroma/v2/styles"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

// Heading pairs a table-of-contents label with its generated document anchor.
type Heading struct{ ID, Text string }

var markdown = goldmark.New(
	goldmark.WithExtensions(extension.GFM),
	goldmark.WithRendererOptions(renderer.WithNodeRenderers(util.Prioritized(codeRenderer{}, 500))),
)

type codeRenderer struct{}

func (codeRenderer) RegisterFuncs(reg renderer.NodeRendererFuncRegisterer) {
	reg.Register(ast.KindFencedCodeBlock, renderCode)
}

var codeFormatter = chromahtml.New(chromahtml.WithClasses(true))

func renderCode(w util.BufWriter, source []byte, node ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		return ast.WalkContinue, nil
	}
	block := node.(*ast.FencedCodeBlock)
	code := string(block.Lines().Value(source))
	lexer := lexers.Get(string(block.Language(source)))
	if lexer == nil {
		_, err := fmt.Fprintf(w, "<pre><code>%s</code></pre>\n", html.EscapeString(code))
		return ast.WalkContinue, err
	}
	tokens, err := chroma.Coalesce(lexer).Tokenise(nil, code)
	if err != nil {
		return ast.WalkStop, err
	}
	return ast.WalkContinue, codeFormatter.Format(w, styles.Fallback, tokens)
}

func headingText(heading *ast.Heading, source []byte) string {
	var label strings.Builder
	_ = ast.Walk(heading, func(node ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch inline := node.(type) {
		case *ast.Text:
			label.Write(inline.Value(source))
			if inline.SoftLineBreak() || inline.HardLineBreak() {
				label.WriteByte(' ')
			}
		case *ast.String:
			label.Write(inline.Value)
		case *ast.AutoLink:
			label.Write(inline.Label(source))
		}
		return ast.WalkContinue, nil
	})
	return html.UnescapeString(label.String())
}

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
		headings = append(headings, Heading{id, headingText(heading, data)})
	}
	var out bytes.Buffer
	if err := markdown.Renderer().Render(&out, data, doc); err != nil {
		return "", nil, fmt.Errorf("render markdown: %w", err)
	}
	return template.HTML(out.String()), headings, nil // #nosec G203 -- Goldmark's safe renderer escapes raw HTML and rejects unsafe URLs.
}
