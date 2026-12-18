// Package site scans a docs directory into a navigation tree.
package site

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
)

// Reserved root-level files that override the built-in theme.
const (
	TemplateFile = "template.html"
	StyleFile    = "style.css"
)

// Node is a directory or a page.
type Node struct {
	Slug     string
	Order    int
	Title    string // pages: first H1 or TitleFromSlug; dirs: title of Index
	SrcPath  string // slash path relative to the input dir, e.g. "1-examples/0-example-1.md"
	OutPath  string // slash path relative to the output dir, e.g. "examples/example-1.html"
	File     string // file to read: a .md or .Rd file
	Format   Format // how the page is produced
	Hidden   bool   // rendered, but left out of navigation and indexes
	IsDir    bool
	Index    *Node   // dirs only: the index.md page
	Children []*Node // dirs only: sub-dirs and pages, sorted; never includes Index
	Parent   *Node   // for pages: the directory containing them
}

// Format says how a page is produced.
type Format int

const (
	Markdown Format = iota // a .md file from the docs dir
	Rd                     // an .Rd file from an R package's man/ dir
	RdIndex                // the generated index of an R package's topics
)

// Asset is a non-Markdown file copied verbatim.
type Asset struct {
	SrcPath, OutPath string
	File             string // path to copy from
}

// Site is the scanned input.
type Site struct {
	Root   *Node
	Pages  []*Node // every page, index pages included
	Assets []Asset
	// OutPaths maps every source path (pages and assets) to its output path.
	OutPaths map[string]string

	TemplateOverride string // file path, "" if absent
	StyleOverride    string // file path, "" if absent

	// RPackage is set when an R package reference section was added.
	RPackage *RPackage
}

// Scan walks dir and builds the site tree. Every directory must contain
// an index.md; all problems found are reported together.
func Scan(dir string) (*Site, error) {
	info, err := os.Stat(dir)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("%s: not a directory", dir)
	}
	s := &Site{
		Root:     &Node{IsDir: true, Order: Unordered},
		OutPaths: map[string]string{},
	}
	var errs []error
	s.walk(dir, "", "", s.Root, &errs)
	if len(errs) > 0 {
		return nil, errors.Join(errs...)
	}
	return s, nil
}

func (s *Site) walk(base, srcRel, outRel string, dir *Node, errs *[]error) {
	full := filepath.Join(base, filepath.FromSlash(srcRel))
	entries, err := os.ReadDir(full)
	if err != nil {
		*errs = append(*errs, err)
		return
	}
	seen := map[string]string{} // output name -> source name
	claim := func(out, name string) bool {
		if prev, ok := seen[out]; ok {
			*errs = append(*errs, fmt.Errorf("%s: %q and %q both map to %q",
				full, prev, name, path.Join(outRel, out)))
			return false
		}
		seen[out] = name
		return true
	}

	for _, e := range entries {
		name := e.Name()
		if strings.HasPrefix(name, ".") {
			continue
		}
		src := path.Join(srcRel, name)
		if srcRel == "" && !e.IsDir() {
			switch name {
			case TemplateFile:
				s.TemplateOverride = filepath.Join(full, name)
				continue
			case StyleFile:
				s.StyleOverride = filepath.Join(full, name)
				continue
			}
		}
		switch {
		case e.IsDir():
			order, slug := ParseName(name)
			if !claim(slug, name) {
				continue
			}
			child := &Node{Slug: slug, Order: order, IsDir: true, Parent: dir,
				SrcPath: src, OutPath: path.Join(outRel, slug)}
			dir.Children = append(dir.Children, child)
			s.walk(base, src, child.OutPath, child, errs)
		case name == "index.md":
			claim("index.html", name)
			dir.Index = s.addPage(dir, src, path.Join(outRel, "index.html"), Unordered, "index")
			dir.Index.File = filepath.Join(full, name)
		case strings.HasSuffix(name, ".md"):
			order, slug := ParseName(name)
			if !claim(slug+".html", name) {
				continue
			}
			p := s.addPage(dir, src, path.Join(outRel, slug+".html"), order, slug)
			p.File = filepath.Join(full, name)
			dir.Children = append(dir.Children, p)
		default:
			if !claim(name, name) {
				continue
			}
			out := path.Join(outRel, name)
			s.Assets = append(s.Assets, Asset{SrcPath: src, OutPath: out, File: filepath.Join(full, name)})
			s.OutPaths[src] = out
		}
	}

	if dir.Index == nil {
		*errs = append(*errs, fmt.Errorf("%s: missing index.md", full))
	} else {
		// Links to the directory itself resolve to its index page.
		s.OutPaths[path.Clean("./"+srcRel)] = dir.Index.OutPath
	}
	sort.SliceStable(dir.Children, func(i, j int) bool {
		a, b := dir.Children[i], dir.Children[j]
		if a.Order != b.Order {
			return a.Order < b.Order
		}
		return a.Slug < b.Slug
	})
}

func (s *Site) addPage(dir *Node, src, out string, order int, slug string) *Node {
	p := &Node{Slug: slug, Order: order, Parent: dir, SrcPath: src, OutPath: out}
	s.Pages = append(s.Pages, p)
	s.OutPaths[src] = out
	return p
}

// Dirs returns every directory node, root first.
func (s *Site) Dirs() []*Node {
	var out []*Node
	var rec func(*Node)
	rec = func(n *Node) {
		out = append(out, n)
		for _, c := range n.Children {
			if c.IsDir {
				rec(c)
			}
		}
	}
	rec(s.Root)
	return out
}

// Print writes the tree with source and output paths, for -dry-run.
func Print(w io.Writer, root *Node) {
	var rec func(n *Node, depth int)
	rec = func(n *Node, depth int) {
		ind := strings.Repeat("  ", depth)
		if n.Index != nil {
			fmt.Fprintf(w, "%s%s/  (%s -> %s)\n", ind, n.SrcPath, n.Index.SrcPath, n.Index.OutPath)
		}
		for _, c := range n.Children {
			if c.IsDir {
				rec(c, depth+1)
			} else {
				fmt.Fprintf(w, "%s  %s -> %s\n", ind, c.SrcPath, c.OutPath)
			}
		}
	}
	rec(root, 0)
}
