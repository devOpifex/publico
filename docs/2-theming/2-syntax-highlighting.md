# Syntax highlighting

Code blocks with a language are highlighted at build time by [Chroma](https://github.com/alecthomas/chroma). The colours go into a separate `syntax.css`, which the default template links on every page.

## Choosing a style

The default style, `publico`, uses the same palette as the default theme. Pick any other Chroma style with `-highlight`:

```sh
publico -highlight dracula
publico -highlight github     # a light style
publico -highlight list       # print every style name
publico -highlight none       # no highlighting, no syntax.css
```

An unknown name stops the build with an error.

## Styling it yourself

Highlighted blocks look like this:

```html
<pre class="chroma"><code class="language-go"><span class="kd">func</span> ...</code></pre>
```

Each token gets a short Chroma class: `kd` for declaration keywords, `s` for strings, `c1` for comments, and so on. The easiest way to make your own colours is to build once, copy the generated `syntax.css` as a starting point, and add your changes to `docs/style.css`. That file loads before `syntax.css`, so use rules at least as specific, such as `.pb-content .chroma .kd`.

If you write a custom `template.html`, link `{{.SyntaxCSS}}` as shown in [Custom template](1-custom-template.md).
