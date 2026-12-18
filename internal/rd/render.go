package rd

import (
	"bufio"
	"html"
	"os"
	"strings"

	"publico/internal/markdown"
)

// Doc is a parsed Rd file.
type Doc struct {
	Name     string
	Title    string
	Aliases  []string
	Keywords []string
	DocType  string
	root     []*node
}

// Internal reports whether the topic is marked \keyword{internal}.
func (d *Doc) Internal() bool {
	for _, k := range d.Keywords {
		if k == "internal" {
			return true
		}
	}
	return false
}

// Parse parses Rd source.
func Parse(src []byte) *Doc {
	d := &Doc{root: parse(string(src))}
	for _, n := range d.root {
		if len(n.args) == 0 {
			continue
		}
		v := strings.TrimSpace(collapse(plain(n.args[0])))
		switch n.macro {
		case "name":
			d.Name = v
		case "title":
			d.Title = v
		case "alias":
			d.Aliases = append(d.Aliases, v)
		case "keyword":
			d.Keywords = append(d.Keywords, v)
		case "docType":
			d.DocType = v
		}
	}
	return d
}

func collapse(s string) string { return strings.Join(strings.Fields(s), " ") }

// Options configures rendering.
type Options struct {
	// Link resolves a topic (an \alias) to a URL; ok=false renders plain text.
	Link func(topic string) (href string, ok bool)
	// Highlight renders code as HTML for a language, as in markdown.Options.
	Highlight func(code, lang string) (html string, ok bool)
}

// Section order follows R's own help pages.
var sectionOrder = []struct{ macro, heading string }{
	{"description", "Description"},
	{"usage", "Usage"},
	{"format", "Format"},
	{"arguments", "Arguments"},
	{"details", "Details"},
	{"value", "Value"},
	{"section", ""}, // custom sections, in source order
	{"note", "Note"},
	{"source", "Source"},
	{"references", "References"},
	{"author", "Author(s)"},
	{"seealso", "See also"},
	{"examples", "Examples"},
}

// HTML renders the topic as an HTML fragment.
func (d *Doc) HTML(opt Options) string {
	r := &renderer{opt: opt}
	var b strings.Builder
	b.WriteString(`<div class="pb-rd">` + "\n")
	b.WriteString(`<h1 id="` + markdown.Slugify(d.Title) + `">` + html.EscapeString(d.Title) + "</h1>\n")
	for _, sec := range sectionOrder {
		for _, n := range d.root {
			if n.macro != sec.macro || len(n.args) == 0 {
				continue
			}
			heading, body := sec.heading, n.args[0]
			if sec.macro == "section" {
				heading = collapse(plain(n.args[0]))
				body = nil
				if len(n.args) > 1 {
					body = n.args[1]
				}
			}
			var content string
			switch sec.macro {
			case "usage", "examples":
				content = r.code(body)
			case "arguments":
				content = r.blocks(body, "pb-rd__args")
			default:
				content = r.blocks(body, "pb-rd__items")
			}
			if strings.TrimSpace(content) == "" {
				continue
			}
			b.WriteString(`<section class="pb-rd__section pb-rd__section--` + sec.macro + `">` + "\n")
			b.WriteString(`<h2 id="` + markdown.Slugify(heading) + `">` + html.EscapeString(heading) + "</h2>\n")
			b.WriteString(content)
			b.WriteString("</section>\n")
		}
	}
	b.WriteString("</div>\n")
	return b.String()
}

type renderer struct {
	opt    Options
	inHTML bool // inside \if{html}: \out is passed through
}

// ---- R code (usage, examples) ----

func (r *renderer) code(ns []*node) string {
	src := strings.Trim(r.codeText(ns), "\n")
	src = strings.TrimRight(dedent(src), " \n") + "\n"
	if strings.TrimSpace(src) == "" {
		return ""
	}
	if r.opt.Highlight != nil {
		if h, ok := r.opt.Highlight(src, "r"); ok {
			return `<pre class="chroma"><code class="language-r">` + h + "</code></pre>\n"
		}
	}
	return `<pre><code class="language-r">` + html.EscapeString(src) + "</code></pre>\n"
}

// codeText flattens R-like content to source text, the way R's help does.
func (r *renderer) codeText(ns []*node) string {
	var b strings.Builder
	for _, n := range ns {
		arg := func(i int) string {
			if i < len(n.args) {
				return r.codeText(n.args[i])
			}
			return ""
		}
		switch n.macro {
		case "":
			b.WriteString(n.text)
		case "{}":
			b.WriteString(arg(0))
		case "R":
			b.WriteString("R")
		case "dots", "ldots":
			b.WriteString("...")
		case "method", "S3method":
			if cls := arg(1); cls == "default" {
				b.WriteString("## Default S3 method:\n" + arg(0))
			} else {
				b.WriteString("## S3 method for class '" + cls + "'\n" + arg(0))
			}
		case "S4method":
			b.WriteString("## S4 method for signature '" + arg(1) + "'\n" + arg(0))
		case "dontrun":
			b.WriteString("## Not run: " + arg(0) + "## End(Not run)")
		case "dontshow", "testonly", "Sexpr", "newcommand", "renewcommand":
		case "if":
			if strings.Contains(arg(0), "html") || strings.Contains(arg(0), "example") {
				b.WriteString(arg(1))
			}
		case "ifelse":
			if strings.Contains(arg(0), "html") {
				b.WriteString(arg(1))
			} else {
				b.WriteString(arg(2))
			}
		default:
			b.WriteString(arg(0))
		}
	}
	return b.String()
}

func dedent(s string) string {
	lines := strings.Split(s, "\n")
	min := -1
	for _, l := range lines {
		if strings.TrimSpace(l) == "" {
			continue
		}
		n := len(l) - len(strings.TrimLeft(l, " "))
		if min < 0 || n < min {
			min = n
		}
	}
	if min <= 0 {
		return s
	}
	for i, l := range lines {
		if len(l) >= min {
			lines[i] = l[min:]
		} else {
			lines[i] = strings.TrimLeft(l, " ")
		}
	}
	return strings.Join(lines, "\n")
}

// ---- LaTeX-like text ----

// flow collects inline content into paragraphs and interleaves blocks.
type flow struct {
	out, para strings.Builder
	dlClass   string
	inDL      bool
}

func (f *flow) inline(s string) { f.para.WriteString(s) }

func (f *flow) text(s string) {
	parts := splitParagraphs(s)
	for i, p := range parts {
		if i > 0 {
			f.flushPara()
		}
		f.para.WriteString(html.EscapeString(p))
	}
}

func (f *flow) flushPara() {
	if t := strings.TrimSpace(f.para.String()); t != "" {
		f.closeDL()
		f.out.WriteString("<p>" + t + "</p>\n")
	}
	f.para.Reset()
}

func (f *flow) block(s string) {
	f.flushPara()
	f.closeDL()
	f.out.WriteString(s)
}

func (f *flow) item(dt, dd string) {
	f.flushPara()
	if !f.inDL {
		f.out.WriteString(`<dl class="` + f.dlClass + `">` + "\n")
		f.inDL = true
	}
	f.out.WriteString("<dt>" + dt + "</dt>\n<dd>" + dd + "</dd>\n")
}

func (f *flow) closeDL() {
	if f.inDL {
		f.out.WriteString("</dl>\n")
		f.inDL = false
	}
}

func (f *flow) String() string {
	f.flushPara()
	f.closeDL()
	return f.out.String()
}

// splitParagraphs splits text at blank lines.
func splitParagraphs(s string) []string {
	var parts []string
	lines := strings.Split(s, "\n")
	start := 0
	for i, l := range lines {
		if strings.TrimSpace(l) == "" && i > 0 && i < len(lines)-1 {
			parts = append(parts, strings.Join(lines[start:i], "\n"))
			start = i + 1
		}
	}
	return append(parts, strings.Join(lines[start:], "\n"))
}

// blocks renders LaTeX-like content as paragraphs and block elements.
// \item{term}{desc} pairs become a <dl class="dlClass">.
func (r *renderer) blocks(ns []*node, dlClass string) string {
	f := &flow{dlClass: dlClass}
	r.render(f, ns)
	return f.String()
}

// fragment renders content and unwraps a single paragraph, for list
// items and definitions.
func (r *renderer) fragment(ns []*node) string {
	s := strings.TrimSpace(r.blocks(ns, "pb-rd__items"))
	if strings.HasPrefix(s, "<p>") && strings.HasSuffix(s, "</p>") && strings.Count(s, "<p>") == 1 {
		s = s[3 : len(s)-4]
	}
	return s
}

func (r *renderer) inline(ns []*node) string {
	f := &flow{}
	r.render(f, ns)
	f.flushPara()
	return strings.TrimSpace(strings.ReplaceAll(strings.ReplaceAll(f.out.String(), "<p>", ""), "</p>\n", " "))
}

func (r *renderer) render(f *flow, ns []*node) {
	for _, n := range ns {
		arg := func(i int) []*node {
			if i < len(n.args) {
				return n.args[i]
			}
			return nil
		}
		wrap := func(open, close string) { f.inline(open + r.inline(arg(0)) + close) }
		switch n.macro {
		case "":
			f.text(n.text)
		case "{}":
			r.render(f, arg(0))
		case "R":
			f.inline("R")
		case "dots", "ldots":
			f.inline("...")
		case "cr":
			f.inline("<br>")
		case "tab":
			f.inline(" ")
		case "code", "samp", "kbd", "env", "option", "command", "file", "verb":
			f.inline("<code>" + r.codeInline(arg(0)) + "</code>")
		case "emph", "var", "dfn", "cite":
			wrap("<em>", "</em>")
		case "strong", "bold":
			wrap("<strong>", "</strong>")
		case "pkg":
			wrap(`<span class="pb-rd__pkg">`, "</span>")
		case "sQuote":
			wrap("‘", "’")
		case "dQuote":
			wrap("“", "”")
		case "acronym", "abbr", "special":
			wrap("", "")
		case "link", "linkS4class":
			f.inline(r.link(n))
		case "url":
			u := plain(arg(0))
			f.inline(`<a href="` + html.EscapeString(strings.TrimSpace(u)) + `">` + html.EscapeString(u) + "</a>")
		case "href":
			f.inline(`<a href="` + html.EscapeString(strings.TrimSpace(plain(arg(0)))) + `">` + r.inline(arg(1)) + "</a>")
		case "email":
			e := strings.TrimSpace(plain(arg(0)))
			f.inline(`<a href="mailto:` + html.EscapeString(e) + `">` + html.EscapeString(e) + "</a>")
		case "doi":
			d := strings.TrimSpace(plain(arg(0)))
			f.inline(`<a href="https://doi.org/` + html.EscapeString(d) + `">doi:` + html.EscapeString(d) + "</a>")
		case "eqn":
			f.inline(`<code class="pb-rd__eqn">` + html.EscapeString(eqnText(n)) + "</code>")
		case "deqn":
			f.block(`<p class="pb-rd__eqn"><code>` + html.EscapeString(eqnText(n)) + "</code></p>\n")
		case "method", "S3method", "S4method":
			f.inline(html.EscapeString(plain(arg(0))))
		case "enc":
			r.render(f, arg(0))
		case "if":
			if strings.Contains(plain(arg(0)), "html") {
				prev := r.inHTML
				r.inHTML = true
				r.render(f, arg(1))
				r.inHTML = prev
			}
		case "ifelse":
			if strings.Contains(plain(arg(0)), "html") {
				r.render(f, arg(1))
			} else {
				r.render(f, arg(2))
			}
		case "out":
			if r.inHTML {
				f.inline(plain(arg(0)))
			}
		case "figure":
			file := strings.TrimSpace(plain(arg(0)))
			alt := file
			if a := arg(1); a != nil && !strings.HasPrefix(strings.TrimSpace(plain(a)), "options:") {
				alt = collapse(plain(a))
			}
			f.inline(`<img class="pb-rd__figure" src="figures/` + html.EscapeString(file) + `" alt="` + html.EscapeString(alt) + `">`)
		case "preformatted":
			f.block("<pre><code>" + html.EscapeString(strings.Trim(plain(arg(0)), "\n")) + "\n</code></pre>\n")
		case "itemize", "enumerate":
			f.block(r.list(n.macro, arg(0)))
		case "describe":
			f.block(r.blocks(arg(0), "pb-rd__items"))
		case "tabular":
			f.block(r.table(plain(arg(0)), arg(1)))
		case "item":
			if len(n.args) >= 2 {
				f.item(r.inline(arg(0)), r.fragment(arg(1)))
			}
		case "subsection":
			f.block("<h3>" + r.inline(arg(0)) + "</h3>\n")
			f.out.WriteString(r.blocks(arg(1), "pb-rd__items"))
		case "Sexpr", "newcommand", "renewcommand", "dontshow", "testonly",
			"alias", "keyword", "concept", "name", "title", "docType", "encoding":
		case "dontrun", "donttest", "examples", "usage":
			f.inline("<code>" + r.codeInline(arg(0)) + "</code>")
		default:
			for _, a := range n.args {
				r.render(f, a)
			}
		}
	}
}

// codeInline renders \code content: escaped source with links kept.
func (r *renderer) codeInline(ns []*node) string {
	var b strings.Builder
	for _, n := range ns {
		switch n.macro {
		case "":
			b.WriteString(html.EscapeString(n.text))
		case "link", "linkS4class":
			b.WriteString(r.link(n))
		default:
			b.WriteString(html.EscapeString(r.codeText([]*node{n})))
		}
	}
	return b.String()
}

// link renders \link{topic}, \link[=topic]{text}, \link[pkg]{topic}
// and \linkS4class{cls}. Links to other packages render as plain text.
func (r *renderer) link(n *node) string {
	var content []*node
	if len(n.args) > 0 {
		content = n.args[0]
	}
	text := r.codeInline(content)
	topic := strings.TrimSpace(plain(content))
	switch {
	case n.macro == "linkS4class":
		topic += "-class"
	case strings.HasPrefix(n.opt, "="):
		topic = n.opt[1:]
	case n.opt != "":
		return text // other package
	}
	if r.opt.Link != nil {
		if href, ok := r.opt.Link(topic); ok {
			return `<a href="` + html.EscapeString(href) + `">` + text + "</a>"
		}
	}
	return text
}

func eqnText(n *node) string {
	if len(n.args) > 1 {
		return collapse(plain(n.args[1]))
	}
	if len(n.args) > 0 {
		return collapse(plain(n.args[0]))
	}
	return ""
}

// list renders \itemize / \enumerate, whose items are separated by bare \item.
func (r *renderer) list(kind string, ns []*node) string {
	var items [][]*node
	for _, n := range ns {
		if n.macro == "item" && len(n.args) == 0 {
			items = append(items, nil)
			continue
		}
		if len(items) == 0 {
			if n.macro == "" && strings.TrimSpace(n.text) == "" {
				continue
			}
			items = append(items, nil)
		}
		items[len(items)-1] = append(items[len(items)-1], n)
	}
	tag := "ul"
	if kind == "enumerate" {
		tag = "ol"
	}
	var b strings.Builder
	b.WriteString("<" + tag + ">\n")
	for _, it := range items {
		b.WriteString("<li>" + r.fragment(it) + "</li>\n")
	}
	b.WriteString("</" + tag + ">\n")
	return b.String()
}

// table renders \tabular{format}{cells}, with \tab between cells and \cr between rows.
func (r *renderer) table(format string, ns []*node) string {
	var aligns []string
	for _, c := range format {
		switch c {
		case 'l':
			aligns = append(aligns, "left")
		case 'c':
			aligns = append(aligns, "center")
		case 'r':
			aligns = append(aligns, "right")
		}
	}
	rows := [][][]*node{{nil}}
	for _, n := range ns {
		row := &rows[len(rows)-1]
		switch n.macro {
		case "tab":
			*row = append(*row, nil)
		case "cr":
			rows = append(rows, [][]*node{nil})
		default:
			(*row)[len(*row)-1] = append((*row)[len(*row)-1], n)
		}
	}
	var b strings.Builder
	b.WriteString(`<table class="pb-rd__table">` + "\n")
	for _, row := range rows {
		if len(row) == 1 && strings.TrimSpace(plain(row[0])) == "" {
			continue
		}
		b.WriteString("<tr>")
		for i, cell := range row {
			style := ""
			if i < len(aligns) {
				style = ` style="text-align:` + aligns[i] + `"`
			}
			b.WriteString("<td" + style + ">" + r.inline(cell) + "</td>")
		}
		b.WriteString("</tr>\n")
	}
	b.WriteString("</table>\n")
	return b.String()
}

// ReadDescription reads the fields of an R DESCRIPTION file (Debian
// control format: "Key: value", continuation lines start with whitespace).
func ReadDescription(path string) (map[string]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	fields := map[string]string{}
	var last string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := sc.Text()
		if line != "" && (line[0] == ' ' || line[0] == '\t') && last != "" {
			fields[last] += " " + strings.TrimSpace(line)
			continue
		}
		if k, v, ok := strings.Cut(line, ":"); ok {
			last = strings.TrimSpace(k)
			fields[last] = strings.TrimSpace(v)
		}
	}
	return fields, sc.Err()
}
