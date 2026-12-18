package rd

import (
	"os"
	"strings"
	"testing"
)

func TestGreet(t *testing.T) {
	src, err := os.ReadFile("testdata/greet.Rd")
	if err != nil {
		t.Fatal(err)
	}
	d := Parse(src)
	if d.Name != "greet" || d.Title != "Greet someone" || strings.Join(d.Aliases, ",") != "greet,greet.default" || !d.Internal() {
		t.Fatalf("metadata: %+v", d)
	}
	got := d.HTML(Options{Link: func(topic string) (string, bool) {
		if topic == "shout" {
			return "shout.html", true
		}
		return "", false
	}})
	for _, want := range []string{
		`<h1 id="greet-someone">Greet someone</h1>`,
		// usage: S3 method comment, R strings kept
		"greet(name, ...)\n\n## Default S3 method:\ngreet(name, punct = &#34;!&#34;, ...)\n</code></pre>",
		// arguments
		`<dl class="pb-rd__args">`,
		`<dt>name</dt>` + "\n" + `<dd>A <code>character</code> vector of names. See <code><a href="shout.html">shout</a></code>.</dd>`,
		`<dd>Punctuation, e.g. <code>&#34;{&#34;</code> or <code>%</code>.</dd>`,
		`<dt>...</dt>` + "\n" + `<dd>Passed to <code>paste()</code>.</dd>`,
		// value: text then items
		"<p>A list with:</p>\n" + `<dl class="pb-rd__items">` + "\n<dt>text</dt>",
		// description paragraphs and inline markup
		`<p>Says hello. Uses <span class="pb-rd__pkg">greeter</span> and R&#39;s <code><a href="shout.html">loud mode</a></code>.</p>`,
		`<em>emphasis</em>, <strong>strong</strong>, ‘quotes’`,
		`<a href="https://example.com">https://example.com</a> and <a href="https://r-project.org">R project</a>.</p>`,
		// lists and tables
		"<ul>\n<li>First point.</li>\n<li>Second point with <code>x &lt; y</code>.</li>\n</ul>",
		`<td style="text-align:left">Name</td><td style="text-align:right">Value</td>`,
		// custom section, \Sexpr dropped, escaped percent
		`<h2 id="lifecycle">Lifecycle</h2>`,
		"Stable since 1.0. 100% tested.",
		// examples: comments with quotes/braces, dontrun, dontshow dropped
		"greet(&#34;you&#34;) # don&#39;t panic: {braces} and quotes &#39; in comments\nx &lt;- list(a = &#34;}&#34;)\n## Not run: \ngreet(NULL)\n## End(Not run)\n</code></pre>",
		// see also: unresolved link is plain
		`<code><a href="shout.html">shout</a></code>, nowhere`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing:\n%s", want)
		}
	}
	if strings.Contains(got, "secret") || strings.Contains(got, "lifecycle::badge") {
		t.Error("dontshow/Sexpr content leaked")
	}
	// Sections in R's order.
	order := []string{"Description", "Usage", "Arguments", "Details", "Value", "Lifecycle", "See also", "Examples"}
	last := -1
	for _, h := range order {
		i := strings.Index(got, ">"+h+"</h2>")
		if i < last {
			t.Errorf("section %s out of order", h)
		}
		last = i
	}
	if t.Failed() {
		t.Log(got)
	}
}

func TestEnumerateDescribeEqn(t *testing.T) {
	d := Parse([]byte(`\name{x}\title{X}\details{
\enumerate{\item one \item two}
\describe{\item{a}{first}\item{b}{second}}
Inline \eqn{\alpha}{alpha} and display:
\deqn{x^2}
\preformatted{  keep  {this}
}
}`))
	got := d.HTML(Options{})
	for _, want := range []string{
		"<ol>\n<li>one</li>\n<li>two</li>\n</ol>",
		"<dt>a</dt>\n<dd>first</dd>\n<dt>b</dt>\n<dd>second</dd>",
		`<code class="pb-rd__eqn">alpha</code>`,
		`<p class="pb-rd__eqn"><code>x^2</code></p>`,
		"<pre><code>  keep  {this}\n</code></pre>",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in:\n%s", want, got)
		}
	}
}

func TestReadDescription(t *testing.T) {
	f := t.TempDir() + "/DESCRIPTION"
	os.WriteFile(f, []byte("Package: greeter\nTitle: Say Hello\nVersion: 1.2.0\nDescription: Long text\n    continues here.\n"), 0o644)
	got, err := ReadDescription(f)
	if err != nil {
		t.Fatal(err)
	}
	if got["Package"] != "greeter" || got["Version"] != "1.2.0" || got["Description"] != "Long text continues here." {
		t.Errorf("got %v", got)
	}
}
