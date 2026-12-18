# Publico

A tiny static documentation site generator. One Go binary, no JavaScript in the output. **Support for R packages**

```sh
go build -o publico .
publico            # docs/ -> html/
```

- **Your folders are the navigation.** Top-level folders go in the top bar; each folder's tree is its sidebar. Every folder needs an `index.md`.
- **Ordered by file name.** `0-get-started.md` becomes `get-started.html`; the number sets the order.
- **Code highlighting** when the site is built, with [Chroma](https://github.com/alecthomas/chroma) (`-highlight dracula`, `-highlight none`).
- **R packages:** if the folder containing `docs/` has a `DESCRIPTION` and `man/`, a searchable Reference section is built from the `.Rd` files.
- **Easy theming:** stable `pb-` CSS classes; drop `style.css` or `template.html` into `docs/` to override.

Flags: `-in`, `-out`, `-clean`, `-dry-run`, `-highlight`, `-reference`, `-repo`, `-workers`. See `publico -h`.

Full documentation is in [`docs/`](docs/index.md), built with Publico itself:

```sh
publico    # then open html/index.html
```
