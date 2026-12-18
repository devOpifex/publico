package build

import (
	"bytes"
	"embed"
	"fmt"
	"html/template"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"

	"publico/internal/site"
)

//go:embed assets/template.html assets/style.css
var assets embed.FS

type theme struct {
	tmpl *template.Template
	css  []byte
	hl   *highlighter // nil when highlighting is off
}

// loadTheme returns the embedded template and stylesheet, replaced by
// template.html / style.css from the docs root when present.
func loadTheme(s *site.Site) (*theme, error) {
	read := func(override, embedded string) ([]byte, error) {
		if override != "" {
			return os.ReadFile(override)
		}
		return assets.ReadFile(embedded)
	}
	src, err := read(s.TemplateOverride, "assets/template.html")
	if err != nil {
		return nil, err
	}
	tmpl, err := template.New("page").Parse(string(src))
	if err != nil {
		return nil, fmt.Errorf("template: %w", err)
	}
	css, err := read(s.StyleOverride, "assets/style.css")
	if err != nil {
		return nil, err
	}
	return &theme{tmpl: tmpl, css: css}, nil
}

// PageData is what template.html is executed with.
type PageData struct {
	Title     string        // page title
	SiteTitle string        // title of the root index.md
	Root      string        // relative prefix to the site root: "", "../", ...
	Path      string        // output path of this page, e.g. "examples/example-1.html"
	SyntaxCSS string        // URL of syntax.css; empty when highlighting is off
	RepoURL   string        // source repository web URL; empty when unknown
	RepoName  string        // its label, e.g. "GitHub"
	TopNav    template.HTML // <ul class="pb-topnav__list">…
	Sidebar   template.HTML // section navigation; empty when there is none
	Content   template.HTML // rendered Markdown
}

// renderPage executes the page template around content(root), where root
// is the page's relative prefix to the site root.
func renderPage(cfg Config, s *site.Site, th *theme, p *site.Node, content func(root string) string) error {
	root := strings.Repeat("../", strings.Count(p.OutPath, "/"))
	syntaxCSS := ""
	if th.hl != nil {
		syntaxCSS = root + "syntax.css"
	}
	body := content(root)
	repoURL, repoName := "", ""
	if cfg.Repo != nil {
		repoURL, repoName = cfg.Repo.URL, cfg.Repo.Name
	}
	var buf bytes.Buffer
	err := th.tmpl.Execute(&buf, PageData{
		Title:     p.Title,
		SiteTitle: s.Root.Title,
		Root:      root,
		Path:      p.OutPath,
		SyntaxCSS: syntaxCSS,
		RepoURL:   repoURL,
		RepoName:  repoName,
		TopNav:    topNav(s, p, root),
		Sidebar:   sidebar(s, p, root),
		Content:   template.HTML(body),
	})
	if err != nil {
		return fmt.Errorf("%s: %w", p.SrcPath, err)
	}
	return writeFile(filepath.Join(cfg.Out, filepath.FromSlash(p.OutPath)), buf.Bytes())
}

// rewrite maps a relative link in page p's source, such as
// "../1-examples/0-foo.md#bar", to the generated file: "../examples/foo.html#bar".
// External, absolute and fragment-only links are returned unchanged.
func rewrite(s *site.Site, p *site.Node, root, dest string, warn func(string, ...any)) string {
	u, err := url.Parse(dest)
	if err != nil || u.Scheme != "" || u.Host != "" || dest == "" ||
		strings.HasPrefix(dest, "/") || strings.HasPrefix(dest, "#") || strings.HasPrefix(dest, "?") {
		return dest
	}
	target, suffix := dest, ""
	if i := strings.IndexAny(dest, "?#"); i >= 0 {
		target, suffix = dest[:i], dest[i:]
	}
	if t, err := url.PathUnescape(target); err == nil {
		target = t
	}
	src := path.Clean(path.Join(path.Dir(p.SrcPath), target))
	out, ok := s.OutPaths[src]
	if !ok {
		if strings.HasSuffix(target, ".md") || !strings.Contains(path.Base(target), ".") {
			warn("%s: broken link %q", p.SrcPath, dest)
		}
		return dest
	}
	return root + out + suffix
}
