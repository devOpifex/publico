package markdown

import (
	"html"
	"strconv"
	"strings"
	"unicode"
)

// Options configures rendering.
type Options struct {
	// RewriteLink, if set, maps every link and image destination.
	RewriteLink func(dest string) string
	// Highlight, if set, returns highlighted HTML for a fenced code block
	// with a language. ok=false falls back to plain escaped code.
	Highlight func(code, lang string) (html string, ok bool)
}

type renderer struct {
	b   strings.Builder
	opt Options
	ids map[string]int
}

// Render renders a document produced by Parse as HTML.
func Render(doc *Node, opt Options) string {
	r := &renderer{opt: opt, ids: map[string]int{}}
	r.node(doc)
	return r.b.String()
}

func (r *renderer) node(n *Node) {
	b := &r.b
	switch n.Kind {
	case Document:
		r.children(n)
	case Heading:
		tag := "h" + strconv.Itoa(n.Level)
		b.WriteString("<" + tag + ` id="` + r.uniqueID(Slugify(PlainText(n))) + `">`)
		r.children(n)
		b.WriteString("</" + tag + ">\n")
	case Paragraph:
		b.WriteString("<p>")
		r.children(n)
		b.WriteString("</p>\n")
	case Quote:
		b.WriteString("<blockquote>\n")
		r.children(n)
		b.WriteString("</blockquote>\n")
	case HR:
		b.WriteString("<hr>\n")
	case CodeBlock:
		if n.Info != "" && r.opt.Highlight != nil {
			if h, ok := r.opt.Highlight(n.Literal, n.Info); ok {
				b.WriteString(`<pre class="chroma"><code class="language-` + html.EscapeString(n.Info) + `">` +
					h + "</code></pre>\n")
				return
			}
		}
		b.WriteString("<pre><code")
		if n.Info != "" {
			b.WriteString(` class="language-` + html.EscapeString(n.Info) + `"`)
		}
		b.WriteString(">" + html.EscapeString(n.Literal) + "</code></pre>\n")
	case List:
		tag := "ul"
		if n.Ordered {
			tag = "ol"
		}
		b.WriteString("<" + tag)
		if n.Ordered && n.Start != 1 {
			b.WriteString(` start="` + strconv.Itoa(n.Start) + `"`)
		}
		b.WriteString(">\n")
		for _, item := range n.Children {
			r.listItem(item, n.Tight)
		}
		b.WriteString("</" + tag + ">\n")
	case Text:
		b.WriteString(html.EscapeString(n.Literal))
	case Code:
		b.WriteString("<code>" + html.EscapeString(n.Literal) + "</code>")
	case Emph:
		b.WriteString("<em>")
		r.children(n)
		b.WriteString("</em>")
	case Strong:
		b.WriteString("<strong>")
		r.children(n)
		b.WriteString("</strong>")
	case Break:
		b.WriteString("<br>\n")
	case Link:
		b.WriteString(`<a href="` + r.url(n.Dest) + `"`)
		r.title(n)
		b.WriteString(">")
		r.children(n)
		b.WriteString("</a>")
	case Image:
		b.WriteString(`<img src="` + r.url(n.Dest) + `" alt="` + html.EscapeString(PlainText(n)) + `"`)
		r.title(n)
		b.WriteString(">")
	}
}

func (r *renderer) children(n *Node) {
	for _, c := range n.Children {
		r.node(c)
	}
}

// listItem renders <li>; in tight lists paragraphs lose their <p> wrapper.
func (r *renderer) listItem(n *Node, tight bool) {
	r.b.WriteString("<li>")
	for i, c := range n.Children {
		if tight && c.Kind == Paragraph {
			r.children(c)
			if i < len(n.Children)-1 {
				r.b.WriteByte('\n')
			}
			continue
		}
		if i == 0 {
			r.b.WriteByte('\n')
		}
		r.node(c)
	}
	r.b.WriteString("</li>\n")
}

func (r *renderer) title(n *Node) {
	if n.Title != "" {
		r.b.WriteString(` title="` + html.EscapeString(n.Title) + `"`)
	}
}

func (r *renderer) url(dest string) string {
	if r.opt.RewriteLink != nil {
		dest = r.opt.RewriteLink(dest)
	}
	if s := strings.ToLower(strings.TrimSpace(dest)); strings.HasPrefix(s, "javascript:") ||
		strings.HasPrefix(s, "vbscript:") || strings.HasPrefix(s, "data:text/html") {
		dest = "#"
	}
	return html.EscapeString(strings.ReplaceAll(dest, " ", "%20"))
}

func (r *renderer) uniqueID(id string) string {
	n := r.ids[id]
	r.ids[id] = n + 1
	if n == 0 {
		return id
	}
	return id + "-" + strconv.Itoa(n)
}

// Slugify turns heading text into an HTML id: "Get Started!" -> "get-started".
func Slugify(s string) string {
	var b strings.Builder
	dash := false
	for _, r := range strings.ToLower(s) {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			if dash && b.Len() > 0 {
				b.WriteByte('-')
			}
			dash = false
			b.WriteRune(r)
		case r == ' ' || r == '-' || r == '_':
			dash = true
		}
	}
	if b.Len() == 0 {
		return "section"
	}
	return b.String()
}
