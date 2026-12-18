# Markdown

Publico includes its own parser for the core of [CommonMark](https://commonmark.org).

## Supported

- Headings: `# ATX` and underlined setext style
- Paragraphs and hard line breaks (two trailing spaces, or a backslash)
- *Emphasis*, **strong**, and ***both***
- `inline code` and fenced or indented code blocks
- [Links](https://example.com "with titles"), images and autolinks like <https://go.dev>
- Ordered and bullet lists, nested to any depth
- Blockquotes, including nested ones
- Horizontal rules
- Backslash escapes and entities like &copy;

## Code blocks

Put a language after the opening fence and the block is highlighted when the site is built, with no JavaScript:

```go
// Greet says hello.
func Greet(name string) string {
	return fmt.Sprintf("hello, %s (%d)", name, 42)
}
```

```r
greet <- function(name) {
  paste0("hello, ", name)  # vectorised
}
```

```json
{ "name": "publico", "fast": true, "deps": 1 }
```

Highlighting is done by [Chroma](https://github.com/alecthomas/chroma), which knows about 250 languages; use any of its names or aliases, such as `go`, `r`, `js`, `ts`, `sh`, `python`, `sql`, `yaml` or `html`. Blocks with an unknown language, or none, are shown as plain text.

To pick another colour scheme or turn highlighting off, see [syntax highlighting](../2-theming/2-syntax-highlighting.md).

## Headings get ids

Every heading gets an id, so you can link to sections: this one is `#headings-get-ids`. Duplicates get a suffix: `-1`, `-2`, and so on.

## Not supported

- Tables, strikethrough and other GitHub extensions
- Reference-style links like `[text][ref]`
- Raw HTML: it is escaped and shown as text
