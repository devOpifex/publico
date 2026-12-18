// Command publico turns a directory of Markdown files into a static HTML docs site.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"publico/internal/build"
	"publico/internal/site"
)

func main() {
	in := flag.String("in", "docs", "input directory of .md files")
	out := flag.String("out", "html", "output directory")
	workers := flag.Int("workers", runtime.NumCPU(), "number of parallel workers")
	clean := flag.Bool("clean", false, "remove the output directory before building")
	dry := flag.Bool("dry-run", false, "print the site tree and exit")
	refName := flag.String("reference", "Reference", "title of the section generated from an R package's man/*.Rd files")
	repo := flag.String("repo", "auto", `source repository URL for the header; "auto" reads git's origin remote, "none" hides it`)
	hl := flag.String("highlight", build.DefaultHighlight, `code highlighting style, "none" to disable, "list" to show styles`)
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "usage: publico [flags] [input-dir]\n\n")
		flag.PrintDefaults()
	}
	flag.Parse()
	if flag.NArg() > 1 {
		flag.Usage()
		os.Exit(2)
	}
	if flag.NArg() == 1 {
		*in = flag.Arg(0)
	}

	if *hl == "list" {
		fmt.Println(strings.Join(build.HighlightStyles(), "\n"))
		return
	}
	if err := build.CheckDirs(*in, *out); err != nil {
		fail(err)
	}
	start := time.Now()
	s, err := site.Scan(*in)
	if err != nil {
		fail(err)
	}
	// An R package (DESCRIPTION + man/) in the folder containing the docs
	// gets a reference section built from its .Rd files.
	absIn, err := filepath.Abs(*in)
	if err != nil {
		fail(err)
	}
	if _, err := site.AddReference(s, filepath.Dir(absIn), *refName); err != nil {
		fail(err)
	}
	if *dry {
		site.Print(os.Stdout, s.Root)
		return
	}
	var r *build.Repo
	switch *repo {
	case "none":
	case "auto":
		r = build.DetectRepo(filepath.Dir(absIn))
	default:
		if r = build.ParseRepo(*repo); r == nil {
			fail(fmt.Errorf("-repo: cannot make a web link from %q", *repo))
		}
	}
	cfg := build.Config{In: *in, Out: *out, Workers: *workers, Clean: *clean, Warn: os.Stderr, Highlight: *hl, Repo: r}
	if err := build.Build(cfg, s); err != nil {
		fail(err)
	}
	fmt.Printf("publico: %d pages, %d assets -> %s (%s)\n",
		len(s.Pages), len(s.Assets), *out, time.Since(start).Round(time.Millisecond))
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "publico:", err)
	os.Exit(1)
}
