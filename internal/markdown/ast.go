// Package markdown is a small CommonMark-core parser and HTML renderer.
//
// Supported: ATX and setext headings, paragraphs, emphasis and strong
// emphasis, code spans, fenced and indented code blocks, links, images,
// autolinks, nested ordered and bullet lists, blockquotes, thematic breaks,
// hard line breaks, backslash escapes and entities. Raw HTML is escaped.
package markdown

import "strings"

// Kind identifies a node type.
type Kind int

const (
	Document Kind = iota
	// Blocks.
	Heading
	Paragraph
	List
	ListItem
	CodeBlock
	Quote
	HR
	// Inlines.
	Text
	Emph
	Strong
	Code
	Link
	Image
	Break
)

// Node is an element of the document tree.
type Node struct {
	Kind     Kind
	Children []*Node
	Literal  string // Text, Code and CodeBlock content
	Level    int    // Heading level 1-6
	Ordered  bool   // List
	Start    int    // ordered List start number
	Tight    bool   // List: items render without <p>
	Info     string // CodeBlock language
	Dest     string // Link/Image URL
	Title    string // Link/Image title

	raw string // block phase: unparsed paragraph/heading text
}

// Parse parses Markdown source into a document tree.
func Parse(src []byte) *Node {
	doc := &Node{Kind: Document, Children: parseBlocks(normalize(src))}
	walk(doc, func(n *Node) {
		if n.Kind == Paragraph || n.Kind == Heading {
			n.Children = parseInlines(n.raw)
			n.raw = ""
		}
	})
	return doc
}

func walk(n *Node, fn func(*Node)) {
	fn(n)
	for _, c := range n.Children {
		walk(c, fn)
	}
}

// Title returns the plain text of the first top-level level-1 heading, or "".
func Title(doc *Node) string {
	for _, n := range doc.Children {
		if n.Kind == Heading && n.Level == 1 {
			return strings.TrimSpace(PlainText(n))
		}
	}
	return ""
}

// PlainText returns the text content of n with all formatting removed.
func PlainText(n *Node) string {
	var b strings.Builder
	var rec func(*Node)
	rec = func(n *Node) {
		switch n.Kind {
		case Text, Code:
			b.WriteString(strings.ReplaceAll(n.Literal, "\n", " "))
		case Break:
			b.WriteByte(' ')
		}
		for _, c := range n.Children {
			rec(c)
		}
	}
	rec(n)
	return b.String()
}
