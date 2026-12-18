package markdown

import (
	"strings"
	"testing"
)

func render(src string) string {
	return Render(Parse([]byte(src)), Options{})
}

func TestRender(t *testing.T) {
	tests := []struct{ name, in, want string }{
		// Headings
		{"atx", "# Hello *world*", `<h1 id="hello-world">Hello <em>world</em></h1>`},
		{"atx closing", "## Title ##", `<h2 id="title">Title</h2>`},
		{"atx needs space", "#nope", "<p>#nope</p>"},
		{"setext", "Title\n=====\n\nSub\n---", `<h1 id="title">Title</h1>` + "\n" + `<h2 id="sub">Sub</h2>`},
		{"dup ids", "# A\n# A", `<h1 id="a">A</h1>` + "\n" + `<h1 id="a-1">A</h1>`},

		// Paragraphs and breaks
		{"paragraphs", "a\nb\n\nc", "<p>a\nb</p>\n<p>c</p>"},
		{"hard break spaces", "a  \nb", "<p>a<br>\nb</p>"},
		{"hard break backslash", "a\\\nb", "<p>a<br>\nb</p>"},
		{"hr", "a\n\n***\n\n- - -", "<p>a</p>\n<hr>\n<hr>"},

		// Emphasis
		{"em strong", "*a* **b** _c_ __d__", "<p><em>a</em> <strong>b</strong> <em>c</em> <strong>d</strong></p>"},
		{"nested", "**a *b* c**", "<p><strong>a <em>b</em> c</strong></p>"},
		{"triple", "***a***", "<p><em><strong>a</strong></em></p>"},
		{"intraword underscore", "snake_case_word", "<p>snake_case_word</p>"},
		{"intraword star", "a*b*c", "<p>a<em>b</em>c</p>"},
		{"unmatched", "*a **b", "<p>*a **b</p>"},
		{"rule of 3", "*a**b*", "<p><em>a**b</em></p>"},

		// Code
		{"code span", "use `a < b`", "<p>use <code>a &lt; b</code></p>"},
		{"code span ticks", "`` a ` b ``", "<p><code>a ` b</code></p>"},
		{"code no md", "`*not em*`", "<p><code>*not em*</code></p>"},
		{"unclosed tick", "a `b", "<p>a `b</p>"},
		{"fenced", "```go\nfunc() {}\n*x*\n```", `<pre><code class="language-go">func() {}` + "\n*x*\n</code></pre>"},
		{"fenced tilde unclosed", "~~~\na", "<pre><code>a\n</code></pre>"},
		{"indented", "    a\n\n    b", "<pre><code>a\n\nb\n</code></pre>"},

		// Links and images
		{"link", `[a](http://x.com "T")`, `<p><a href="http://x.com" title="T">a</a></p>`},
		{"link em", "[*a*](b)", `<p><a href="b"><em>a</em></a></p>`},
		{"link parens", "[a](foo(bar))", `<p><a href="foo(bar)">a</a></p>`},
		{"link angle", "[a](<b c>)", `<p><a href="b%20c">a</a></p>`},
		{"not a link", "[a] (b)", "<p>[a] (b)</p>"},
		{"image", `![alt *x*](i.png "t")`, `<p><img src="i.png" alt="alt x" title="t"></p>`},
		{"autolink", "<https://a.b/c>", `<p><a href="https://a.b/c">https://a.b/c</a></p>`},
		{"email", "<me@x.org>", `<p><a href="mailto:me@x.org">me@x.org</a></p>`},
		{"js url", "[x](javascript:alert(1))", `<p><a href="#">x</a></p>`},

		// Escaping
		{"raw html escaped", "<div>hi</div>", "<p>&lt;div&gt;hi&lt;/div&gt;</p>"},
		{"backslash", `\*a\* \[b\]`, "<p>*a* [b]</p>"},
		{"entity", "&copy; &amp; &bogus;", "<p>© &amp; &amp;bogus;</p>"},

		// Blockquotes
		{"quote", "> a\n> b", "<blockquote>\n<p>a\nb</p>\n</blockquote>"},
		{"quote lazy", "> a\nb", "<blockquote>\n<p>a\nb</p>\n</blockquote>"},
		{"quote nested", "> > a", "<blockquote>\n<blockquote>\n<p>a</p>\n</blockquote>\n</blockquote>"},
		{"quote ends", "> a\n\nb", "<blockquote>\n<p>a</p>\n</blockquote>\n<p>b</p>"},

		// Lists
		{"tight ul", "- a\n- b", "<ul>\n<li>a</li>\n<li>b</li>\n</ul>"},
		{"loose ul", "- a\n\n- b", "<ul>\n<li>\n<p>a</p>\n</li>\n<li>\n<p>b</p>\n</li>\n</ul>"},
		{"ol start", "3. a\n4. b", `<ol start="3">` + "\n<li>a</li>\n<li>b</li>\n</ol>"},
		{"nested", "- a\n  - b\n  - c\n- d",
			"<ul>\n<li>a\n<ul>\n<li>b</li>\n<li>c</li>\n</ul>\n</li>\n<li>d</li>\n</ul>"},
		{"mixed nested", "1. a\n   - b", "<ol>\n<li>a\n<ul>\n<li>b</li>\n</ul>\n</li>\n</ol>"},
		{"list lazy", "- a\nb", "<ul>\n<li>a\nb</li>\n</ul>"},
		{"change bullet", "- a\n* b", "<ul>\n<li>a</li>\n</ul>\n<ul>\n<li>b</li>\n</ul>"},
		{"code in item", "- a\n\n  ```\n  x\n  ```", "<ul>\n<li>\n<p>a</p>\n<pre><code>x\n</code></pre>\n</li>\n</ul>"},
		{"list in quote", "> - a\n> - b", "<blockquote>\n<ul>\n<li>a</li>\n<li>b</li>\n</ul>\n</blockquote>"},
		{"para not interrupted by 2.", "a\n2. b", "<p>a\n2. b</p>"},
		{"para interrupted by list", "a\n- b", "<p>a</p>\n<ul>\n<li>b</li>\n</ul>"},
		{"tabs", "-\tA\n\t-\tB", "<ul>\n<li>A\n<ul>\n<li>B</li>\n</ul>\n</li>\n</ul>"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := strings.TrimSuffix(render(tt.in), "\n")
			if got != tt.want {
				t.Errorf("input:\n%s\ngot:\n%s\nwant:\n%s", tt.in, got, tt.want)
			}
		})
	}
}

func TestTitle(t *testing.T) {
	for in, want := range map[string]string{
		"# Hello `code` *x*":    "Hello code x",
		"intro\n\nTitle\n===\n": "Title",
		"## Only h2":            "",
		"> # In quote":          "",
	} {
		if got := Title(Parse([]byte(in))); got != want {
			t.Errorf("Title(%q) = %q; want %q", in, got, want)
		}
	}
}

func TestRewriteLink(t *testing.T) {
	got := Render(Parse([]byte("[a](x.md) ![i](p.png)")), Options{
		RewriteLink: func(d string) string { return "/" + d },
	})
	want := `<p><a href="/x.md">a</a> <img src="/p.png" alt="i"></p>` + "\n"
	if got != want {
		t.Errorf("got %q; want %q", got, want)
	}
}

func FuzzParse(f *testing.F) {
	for _, s := range []string{"# a", "- a\n  - b", "> *a* `b`", "[a](b \"c\")", "***a**b*", "1. x\n\n   ```\n   y"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		Render(Parse([]byte(s)), Options{})
	})
}

func TestHighlightHook(t *testing.T) {
	hl := func(code, lang string) (string, bool) {
		if lang != "go" {
			return "", false
		}
		return "<span>" + code + "</span>", true
	}
	got := Render(Parse([]byte("```go\nx\n```\n\n```zzz\ny\n```\n\n```\nz\n```")), Options{Highlight: hl})
	want := `<pre class="chroma"><code class="language-go"><span>x` + "\n" + `</span></code></pre>` + "\n" +
		`<pre><code class="language-zzz">y` + "\n</code></pre>\n" +
		"<pre><code>z\n</code></pre>\n"
	if got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}
