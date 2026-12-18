package build

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"publico/internal/site"
)

func buildTestdata(t *testing.T) (string, string) {
	t.Helper()
	s, err := site.Scan("../../testdata/docs")
	if err != nil {
		t.Fatal(err)
	}
	out := t.TempDir()
	var warn strings.Builder
	if err := Build(Config{In: "../../testdata/docs", Out: out, Workers: 4, Warn: &warn}, s); err != nil {
		t.Fatal(err)
	}
	return out, warn.String()
}

func read(t *testing.T, out, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(out, name))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestBuild(t *testing.T) {
	out, warn := buildTestdata(t)
	if warn != "" {
		t.Errorf("unexpected warnings: %s", warn)
	}
	for _, f := range []string{
		"index.html", "get-started.html", "faq.html", "logo.svg", "style.css",
		"examples/index.html", "examples/example-1.html", "examples/example-2.html",
		"reference/index.html", "reference/cli.html", "reference/api/index.html", "reference/api/functions.html",
	} {
		if _, err := os.Stat(filepath.Join(out, f)); err != nil {
			t.Errorf("missing %s", f)
		}
	}

	checks := map[string][]string{
		"index.html": {
			`<title>Publico</title>`,
			`<a class="pb-topnav__link" href="examples/index.html">Examples</a>`,
			`<a class="pb-nav__link" href="get-started.html">Get started</a>`,
			`<a class="pb-nav__link" href="faq.html">FAQ</a>`,
			`<img src="logo.svg" alt="logo">`,
		},
		"get-started.html": {
			`<title>Get started · Publico</title>`,
			`href="examples/index.html">examples</a>`,
			`href="examples/example-1.html#usage">first example</a>`,
			`<a class="pb-nav__link is-current" aria-current="page" href="get-started.html">`,
		},
		"examples/example-2.html": {
			`href="../style.css"`,
			`<a class="pb-topnav__link is-active" aria-current="true" href="../examples/index.html">`,
			`<a class="pb-nav__title" href="../examples/index.html">Examples</a>`,
			`<a class="pb-nav__link" href="../examples/example-1.html">Example one</a>`,
			`<a href="../examples/example-1.html">example one</a>`,
		},
		"reference/api/functions.html": {
			`<li class="pb-nav__item pb-nav__group is-open"><a class="pb-nav__group-title" href="../../reference/api/index.html">API</a>`,
		},
	}
	for file, wants := range checks {
		html := read(t, out, file)
		for _, w := range wants {
			if !strings.Contains(html, w) {
				t.Errorf("%s: missing %s", file, w)
			}
		}
	}
	// index.md is reached via headers, never listed as a sidebar item.
	if strings.Contains(read(t, out, "examples/example-1.html"), `pb-nav__link" href="../examples/index.html"`) {
		t.Error("index page listed as nav item")
	}
	// Root pages have no section dirs in their sidebar.
	if strings.Contains(read(t, out, "index.html"), "pb-nav__group") {
		t.Error("root sidebar should list only root pages")
	}
}

func TestOverrides(t *testing.T) {
	dir := t.TempDir()
	in := filepath.Join(dir, "docs")
	os.MkdirAll(in, 0o755)
	os.WriteFile(filepath.Join(in, "index.md"), []byte("[gone](missing.md)"), 0o644)
	os.WriteFile(filepath.Join(in, "style.css"), []byte("body{}"), 0o644)
	os.WriteFile(filepath.Join(in, "template.html"), []byte("<x>{{.Title}}|{{.Content}}</x>"), 0o644)
	s, err := site.Scan(in)
	if err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "html")
	var warn strings.Builder
	if err := Build(Config{In: in, Out: out, Workers: 2, Warn: &warn}, s); err != nil {
		t.Fatal(err)
	}
	if got := read(t, out, "style.css"); got != "body{}" {
		t.Errorf("style override not used: %q", got)
	}
	if got := read(t, out, "index.html"); !strings.HasPrefix(got, "<x>Home|<p>") {
		t.Errorf("template override not used: %q", got)
	}
	if !strings.Contains(warn.String(), `broken link "missing.md"`) {
		t.Errorf("want broken link warning, got %q", warn.String())
	}
}

func TestCheckDirs(t *testing.T) {
	for _, tt := range []struct {
		in, out string
		ok      bool
	}{
		{"docs", "html", true},
		{"docs", "docs/html", false},
		{"docs/x", "docs", false},
		{"docs", "docs", false},
		{"docs", "docs2", true},
	} {
		if err := CheckDirs(tt.in, tt.out); (err == nil) != tt.ok {
			t.Errorf("CheckDirs(%q, %q) = %v", tt.in, tt.out, err)
		}
	}
}
