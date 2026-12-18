package build

import (
	"html"
	"html/template"
	"strings"

	"publico/internal/site"
)

// section returns the top-level directory containing page p,
// or nil for pages in the root directory.
func section(p *site.Node) *site.Node {
	n := p.Parent
	if n == nil || n.Parent == nil {
		return nil
	}
	for n.Parent.Parent != nil {
		n = n.Parent
	}
	return n
}

// topNav lists the top-level directories, marking the current one is-active.
func topNav(s *site.Site, p *site.Node, root string) template.HTML {
	var b strings.Builder
	cur := section(p)
	b.WriteString(`<ul class="pb-topnav__list">`)
	for _, c := range s.Root.Children {
		if !c.IsDir {
			continue
		}
		b.WriteString(`<li class="pb-topnav__item"><a class="pb-topnav__link`)
		if c == cur {
			b.WriteString(` is-active" aria-current="true`)
		}
		b.WriteString(`" href="` + root + c.Index.OutPath + `">` + html.EscapeString(c.Title) + `</a></li>`)
	}
	b.WriteString(`</ul>`)
	return template.HTML(b.String())
}

// sidebar shows the tree of the current section, or the root-level pages
// on pages in the root directory. Index pages are reached via their
// directory's title, never listed as items.
func sidebar(s *site.Site, p *site.Node, root string) template.HTML {
	var b strings.Builder
	sec := section(p)
	if sec == nil {
		if !hasPages(s.Root) {
			return ""
		}
		writeList(&b, s.Root, p, root, true)
		return template.HTML(b.String())
	}
	b.WriteString(`<a class="pb-nav__title` + current(sec.Index, p) + `" href="` +
		root + sec.Index.OutPath + `">` + html.EscapeString(sec.Title) + `</a>`)
	if len(sec.Children) > 0 {
		writeList(&b, sec, p, root, false)
	}
	return template.HTML(b.String())
}

func writeList(b *strings.Builder, dir, cur *site.Node, root string, pagesOnly bool) {
	b.WriteString(`<ul class="pb-nav__list">`)
	for _, c := range dir.Children {
		switch {
		case c.Hidden && c != cur, c.IsDir && pagesOnly:
		case c.IsDir:
			b.WriteString(`<li class="pb-nav__item pb-nav__group`)
			if isAncestor(c, cur) {
				b.WriteString(` is-open`)
			}
			b.WriteString(`"><a class="pb-nav__group-title` + current(c.Index, cur) + `" href="` +
				root + c.Index.OutPath + `">` + html.EscapeString(c.Title) + `</a>`)
			if len(c.Children) > 0 {
				writeList(b, c, cur, root, false)
			}
			b.WriteString(`</li>`)
		default:
			b.WriteString(`<li class="pb-nav__item"><a class="pb-nav__link` + current(c, cur) + `" href="` +
				root + c.OutPath + `">` + html.EscapeString(c.Title) + `</a></li>`)
		}
	}
	b.WriteString(`</ul>`)
}

// current returns the class suffix and aria attribute for the current page.
func current(n, cur *site.Node) string {
	if n == cur {
		return ` is-current" aria-current="page`
	}
	return ""
}

func isAncestor(dir, n *site.Node) bool {
	for p := n.Parent; p != nil; p = p.Parent {
		if p == dir {
			return true
		}
	}
	return false
}

func hasPages(dir *site.Node) bool {
	for _, c := range dir.Children {
		if !c.IsDir {
			return true
		}
	}
	return false
}
