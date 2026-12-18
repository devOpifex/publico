package build

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"publico/internal/site"
)

func TestRReference(t *testing.T) {
	in := "../../testdata/rpkg/docs"
	s, err := site.Scan(in)
	if err != nil {
		t.Fatal(err)
	}
	ok, err := site.AddReference(s, filepath.Dir(in), "API")
	if err != nil || !ok {
		t.Fatalf("AddReference = %v, %v", ok, err)
	}
	out := t.TempDir()
	if err := Build(Config{In: in, Out: out, Workers: 4}, s); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"api/index.html", "api/greet.html", "api/shout.html", "api/helpers.html", "api/figures/logo.svg"} {
		if _, err := os.Stat(filepath.Join(out, f)); err != nil {
			t.Errorf("missing %s", f)
		}
	}
	checks := map[string][]string{
		"index.html": {`<a class="pb-topnav__link" href="api/index.html">API</a>`},
		"api/index.html": {
			`<title>API · greeter</title>`,
			`<strong>greeter</strong> 1.2.0: Say Hello`,
			`<input type="search" class="pb-rd-search"`,
			`<a class="pb-rd-index__link" href="../api/greet.html"><code>greet</code>, <code>greet.default</code></a> <span class="pb-rd-index__title">Greet someone</span>`,
			`data-search="shout shout shout a greeting"`,
			`<script>`,
		},
		"api/shout.html": {
			`<title>shout · greeter</title>`,
			`<a class="pb-topnav__link is-active" aria-current="true" href="../api/index.html">API</a>`,
			`<a class="pb-nav__link is-current" aria-current="page" href="../api/shout.html">shout</a>`,
			`<code><a href="../api/greet.html">greet</a></code>`,
			`<img class="pb-rd__figure" src="figures/logo.svg" alt="Logo">`,
			`<pre class="chroma"><code class="language-r">`,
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
	// Internal topics get a page but are not listed.
	for _, f := range []string{"api/index.html", "api/greet.html"} {
		if strings.Contains(read(t, out, f), "helpers") {
			t.Errorf("%s lists internal topic", f)
		}
	}
}

func TestRReferenceAbsentOrClash(t *testing.T) {
	s, err := site.Scan("../../testdata/docs")
	if err != nil {
		t.Fatal(err)
	}
	if ok, err := site.AddReference(s, "../../testdata", "Reference"); ok || err != nil {
		t.Errorf("no DESCRIPTION: got %v, %v", ok, err)
	}
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "DESCRIPTION"), []byte("Package: x\n"), 0o644)
	os.MkdirAll(filepath.Join(dir, "man"), 0o755)
	// testdata/docs already has a "reference" folder.
	if _, err := site.AddReference(s, dir, "Reference"); err == nil || !strings.Contains(err.Error(), "clashes") {
		t.Errorf("want clash error, got %v", err)
	}
}
