package site

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
)

// RPackage describes an R package whose man/*.Rd files were added as a
// reference section.
type RPackage struct {
	Dir         string // package root
	Description string // path of the DESCRIPTION file
	Section     *Node  // the generated top-level directory
}

// AddReference adds a top-level section named title with one page per
// man/*.Rd file, if pkgDir contains a DESCRIPTION file and a man/ dir.
// It reports whether the section was added. man/figures/* are copied
// next to the pages so \figure works.
func AddReference(s *Site, pkgDir, title string) (bool, error) {
	desc := filepath.Join(pkgDir, "DESCRIPTION")
	man := filepath.Join(pkgDir, "man")
	if fi, err := os.Stat(desc); err != nil || fi.IsDir() {
		return false, nil
	}
	if fi, err := os.Stat(man); err != nil || !fi.IsDir() {
		return false, nil
	}

	slug := slugify(title)
	for _, c := range s.Root.Children {
		if c.IsDir && c.Slug == slug {
			return false, fmt.Errorf("docs folder %q clashes with the R reference section %q; rename one (see -reference)", c.SrcPath, title)
		}
	}

	entries, err := os.ReadDir(man)
	if err != nil {
		return false, err
	}
	var files []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".Rd") {
			files = append(files, e.Name())
		}
	}
	sort.Slice(files, func(i, j int) bool {
		a, b := strings.ToLower(files[i]), strings.ToLower(files[j])
		if a != b {
			return a < b
		}
		return files[i] < files[j]
	})

	dir := &Node{Slug: slug, Order: Unordered, Title: title, IsDir: true, Parent: s.Root,
		SrcPath: "man", OutPath: slug}
	dir.Index = &Node{Slug: "index", Order: Unordered, Title: title, Parent: dir,
		SrcPath: "man/index", OutPath: path.Join(slug, "index.html"), File: desc, Format: RdIndex}
	s.Pages = append(s.Pages, dir.Index)

	for i, f := range files {
		pslug := strings.TrimSuffix(f, ".Rd")
		if pslug == "index" {
			pslug = "index-topic"
		}
		p := &Node{Slug: pslug, Order: i, Parent: dir, SrcPath: "man/" + f,
			OutPath: path.Join(slug, pslug+".html"), File: filepath.Join(man, f), Format: Rd}
		dir.Children = append(dir.Children, p)
		s.Pages = append(s.Pages, p)
	}

	figures := filepath.Join(man, "figures")
	if entries, err := os.ReadDir(figures); err == nil {
		for _, e := range entries {
			if e.IsDir() || strings.HasPrefix(e.Name(), ".") {
				continue
			}
			s.Assets = append(s.Assets, Asset{SrcPath: "man/figures/" + e.Name(),
				OutPath: path.Join(slug, "figures", e.Name()), File: filepath.Join(figures, e.Name())})
		}
	}

	s.Root.Children = append(s.Root.Children, dir) // always last in the top bar
	s.RPackage = &RPackage{Dir: pkgDir, Description: desc, Section: dir}
	return true, nil
}

// slugify turns a section title into a folder name: "API Reference" -> "api-reference".
func slugify(s string) string {
	var b strings.Builder
	dash := false
	for _, r := range strings.ToLower(strings.TrimSpace(s)) {
		switch {
		case r >= 'a' && r <= 'z' || r >= '0' && r <= '9':
			if dash && b.Len() > 0 {
				b.WriteByte('-')
			}
			dash = false
			b.WriteRune(r)
		default:
			dash = true
		}
	}
	if b.Len() == 0 {
		return "reference"
	}
	return b.String()
}
