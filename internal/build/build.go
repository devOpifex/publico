// Package build renders a scanned site to HTML.
package build

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"publico/internal/markdown"
	"publico/internal/rd"
	"publico/internal/site"
)

// Config controls a build.
type Config struct {
	In, Out string
	Workers int
	Clean   bool
	Warn    io.Writer // broken-link warnings; nil discards them
	// Highlight is a Chroma style name for code blocks, or "none".
	// Empty means DefaultHighlight.
	Highlight string
	// Repo, if set, is linked at the right of the header.
	Repo *Repo
}

// CheckDirs rejects output directories that overlap the input directory,
// which would otherwise be scanned as docs or deleted by -clean.
func CheckDirs(in, out string) error {
	ai, err := filepath.Abs(in)
	if err != nil {
		return err
	}
	ao, err := filepath.Abs(out)
	if err != nil {
		return err
	}
	if within(ao, ai) || within(ai, ao) {
		return fmt.Errorf("input %q and output %q must not contain each other", in, out)
	}
	return nil
}

func within(child, parent string) bool {
	rel, err := filepath.Rel(parent, child)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

// Build renders every page and copies every asset of s into cfg.Out.
//
// Pass 1 reads and parses all pages concurrently: every page's navigation
// needs every other page's title. Pass 2 renders pages and copies assets
// through the same worker pool.
func Build(cfg Config, s *site.Site) error {
	if err := CheckDirs(cfg.In, cfg.Out); err != nil {
		return err
	}
	if cfg.Workers < 1 {
		cfg.Workers = 1
	}
	if cfg.Warn == nil {
		cfg.Warn = io.Discard
	}
	if cfg.Highlight == "" {
		cfg.Highlight = DefaultHighlight
	}
	hl, err := newHighlighter(cfg.Highlight)
	if err != nil {
		return err
	}
	if cfg.Clean {
		if err := os.RemoveAll(cfg.Out); err != nil {
			return err
		}
	}

	docs := make([]*markdown.Node, len(s.Pages))
	rds := make([]*rd.Doc, len(s.Pages))
	err = run(cfg.Workers, len(s.Pages), func(i int) error {
		p := s.Pages[i]
		if p.Format == site.RdIndex {
			return nil // generated; its title is set already
		}
		src, err := os.ReadFile(p.File)
		if err != nil {
			return err
		}
		switch p.Format {
		case site.Rd:
			rds[i] = rd.Parse(src)
			p.Title = rds[i].Name
			p.Hidden = rds[i].Internal()
		default:
			docs[i] = markdown.Parse(src)
			p.Title = markdown.Title(docs[i])
		}
		return nil
	})
	if err != nil {
		return err
	}
	assignTitles(s)
	ref, err := newReference(s, rds)
	if err != nil {
		return err
	}

	th, err := loadTheme(s)
	if err != nil {
		return err
	}
	th.hl = hl

	var warnMu sync.Mutex
	warn := func(format string, args ...any) {
		warnMu.Lock()
		defer warnMu.Unlock()
		fmt.Fprintf(cfg.Warn, "publico: warning: "+format+"\n", args...)
	}

	n := len(s.Pages)
	err = run(cfg.Workers, n+len(s.Assets), func(i int) error {
		if i < n {
			p := s.Pages[i]
			return renderPage(cfg, s, th, p, func(root string) string {
				switch p.Format {
				case site.Rd:
					return ref.page(rds[i], root, th.hl)
				case site.RdIndex:
					return ref.index(root)
				}
				opts := markdown.Options{
					RewriteLink: func(dest string) string { return rewrite(s, p, root, dest, warn) },
				}
				if th.hl != nil {
					opts.Highlight = th.hl.highlight
				}
				return markdown.Render(docs[i], opts)
			})
		}
		a := s.Assets[i-n]
		return copyFile(a.File, filepath.Join(cfg.Out, filepath.FromSlash(a.OutPath)))
	})
	if err != nil {
		return err
	}
	if err := writeFile(filepath.Join(cfg.Out, "style.css"), th.css); err != nil {
		return err
	}
	if hl == nil {
		return nil
	}
	css, err := hl.css()
	if err != nil {
		return err
	}
	return writeFile(filepath.Join(cfg.Out, "syntax.css"), css)
}

// assignTitles fills in missing page titles and gives each directory
// the title of its index page.
func assignTitles(s *site.Site) {
	for _, p := range s.Pages {
		if p.Title != "" {
			continue
		}
		switch {
		case p.Slug != "index":
			p.Title = site.TitleFromSlug(p.Slug)
		case p.Parent == s.Root:
			p.Title = "Home"
		default:
			p.Title = site.TitleFromSlug(p.Parent.Slug)
		}
	}
	for _, d := range s.Dirs() {
		d.Title = d.Index.Title
	}
}

// run calls fn(0..n-1) on a pool of workers fed through a channel and
// returns all errors joined.
func run(workers, n int, fn func(i int) error) error {
	jobs := make(chan int, workers)
	errs := make(chan error)
	var wg sync.WaitGroup
	for range min(workers, max(n, 1)) {
		wg.Go(func() {
			for i := range jobs {
				if err := fn(i); err != nil {
					errs <- err
				}
			}
		})
	}
	go func() {
		for i := range n {
			jobs <- i
		}
		close(jobs)
		wg.Wait()
		close(errs)
	}()
	var all []error
	for err := range errs {
		all = append(all, err)
	}
	return errors.Join(all...)
}

func writeFile(name string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
		return err
	}
	return os.WriteFile(name, data, 0o644)
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}
