package build

import (
	"html"
	"strings"

	"publico/internal/rd"
	"publico/internal/site"
)

// reference renders the R package reference section: one page per Rd
// topic and a searchable index.
type reference struct {
	pkg    *site.RPackage
	desc   map[string]string
	topics map[string]string // alias -> output path
	pages  []refPage         // index entries, in order
}

type refPage struct {
	node *site.Node
	doc  *rd.Doc
}

func newReference(s *site.Site, rds []*rd.Doc) (*reference, error) {
	if s.RPackage == nil {
		return nil, nil
	}
	desc, err := rd.ReadDescription(s.RPackage.Description)
	if err != nil {
		return nil, err
	}
	ref := &reference{pkg: s.RPackage, desc: desc, topics: map[string]string{}}
	byNode := map[*site.Node]*rd.Doc{}
	for i, p := range s.Pages {
		if rds[i] == nil {
			continue
		}
		byNode[p] = rds[i]
		for _, a := range append([]string{rds[i].Name}, rds[i].Aliases...) {
			if _, dup := ref.topics[a]; !dup && a != "" {
				ref.topics[a] = p.OutPath
			}
		}
	}
	for _, c := range s.RPackage.Section.Children {
		if d := byNode[c]; d != nil && !c.Hidden {
			ref.pages = append(ref.pages, refPage{c, d})
		}
	}
	return ref, nil
}

func (ref *reference) page(d *rd.Doc, root string, hl *highlighter) string {
	opt := rd.Options{Link: func(topic string) (string, bool) {
		out, ok := ref.topics[topic]
		return root + out, ok
	}}
	if hl != nil {
		opt.Highlight = hl.highlight
	}
	return d.HTML(opt)
}

// searchScript filters the index; without JavaScript the full list shows.
const searchScript = `<script>
(function () {
  var q = document.querySelector(".pb-rd-search"), empty = document.querySelector(".pb-rd-index__empty");
  var items = document.querySelectorAll(".pb-rd-index__item");
  q.hidden = false;
  q.addEventListener("input", function () {
    var t = q.value.toLowerCase().trim(), n = 0;
    items.forEach(function (li) {
      var m = !t || li.dataset.search.indexOf(t) >= 0;
      li.hidden = !m;
      if (m) n++;
    });
    empty.hidden = n > 0;
  });
})();
</script>
`

func (ref *reference) index(root string) string {
	var b strings.Builder
	b.WriteString(`<h1 id="reference">` + html.EscapeString(ref.pkg.Section.Title) + "</h1>\n")
	if name := ref.desc["Package"]; name != "" {
		b.WriteString(`<p class="pb-rd-index__pkg"><strong>` + html.EscapeString(name) + "</strong>")
		if v := ref.desc["Version"]; v != "" {
			b.WriteString(" " + html.EscapeString(v))
		}
		if t := ref.desc["Title"]; t != "" {
			b.WriteString(": " + html.EscapeString(t))
		}
		b.WriteString("</p>\n")
	}
	b.WriteString(`<input type="search" class="pb-rd-search" placeholder="Search functions…" aria-label="Search functions" hidden>` + "\n")
	b.WriteString(`<ul class="pb-rd-index">` + "\n")
	for _, p := range ref.pages {
		names := p.doc.Aliases
		if len(names) == 0 {
			names = []string{p.doc.Name}
		}
		search := strings.ToLower(strings.Join(names, " ") + " " + p.doc.Name + " " + p.doc.Title)
		b.WriteString(`<li class="pb-rd-index__item" data-search="` + html.EscapeString(search) + `">`)
		b.WriteString(`<a class="pb-rd-index__link" href="` + root + p.node.OutPath + `">`)
		for i, a := range names {
			if i > 0 {
				b.WriteString(", ")
			}
			b.WriteString("<code>" + html.EscapeString(a) + "</code>")
		}
		b.WriteString(`</a> <span class="pb-rd-index__title">` + html.EscapeString(p.doc.Title) + "</span></li>\n")
	}
	b.WriteString("</ul>\n")
	b.WriteString(`<p class="pb-rd-index__empty" hidden>No matching functions.</p>` + "\n")
	b.WriteString(searchScript)
	return b.String()
}
