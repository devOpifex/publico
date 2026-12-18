package build

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"publico/internal/site"
)

func buildDir(t *testing.T, md, highlight string) (string, error) {
	t.Helper()
	dir := t.TempDir()
	in := filepath.Join(dir, "docs")
	os.MkdirAll(in, 0o755)
	os.WriteFile(filepath.Join(in, "index.md"), []byte(md), 0o644)
	s, err := site.Scan(in)
	if err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "html")
	return out, Build(Config{In: in, Out: out, Workers: 2, Highlight: highlight}, s)
}

func TestHighlightDefault(t *testing.T) {
	out, err := buildDir(t, "```go\nfunc main() {}\n```\n\n```nosuchlang\n<x>\n```", "")
	if err != nil {
		t.Fatal(err)
	}
	page := read(t, out, "index.html")
	for _, want := range []string{
		`<link rel="stylesheet" href="syntax.css">`,
		`<pre class="chroma"><code class="language-go"><span class="kd">func</span>`,
		`<pre><code class="language-nosuchlang">&lt;x&gt;`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("index.html missing %s", want)
		}
	}
	css := read(t, out, "syntax.css")
	if !strings.Contains(css, "publico") || !strings.Contains(css, ".chroma .kd { color: #00b7ff }") {
		t.Errorf("unexpected syntax.css:\n%s", css)
	}
}

func TestHighlightOtherStyle(t *testing.T) {
	out, err := buildDir(t, "```go\nx := 1\n```", "github")
	if err != nil {
		t.Fatal(err)
	}
	if css := read(t, out, "syntax.css"); !strings.Contains(css, "github") {
		t.Errorf("want github style, got:\n%s", css[:min(200, len(css))])
	}
}

func TestHighlightNone(t *testing.T) {
	out, err := buildDir(t, "```go\nx := 1\n```", "none")
	if err != nil {
		t.Fatal(err)
	}
	page := read(t, out, "index.html")
	if strings.Contains(page, "syntax.css") || strings.Contains(page, "chroma") {
		t.Error("highlighting should be off")
	}
	if _, err := os.Stat(filepath.Join(out, "syntax.css")); err == nil {
		t.Error("syntax.css should not be written")
	}
}

func TestHighlightUnknownStyle(t *testing.T) {
	if _, err := buildDir(t, "x", "no-such-style"); err == nil || !strings.Contains(err.Error(), "unknown highlight style") {
		t.Errorf("want unknown style error, got %v", err)
	}
}
