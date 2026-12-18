# Publico

A tiny static documentation site generator. One Go binary, no JavaScript in the output.

Point it at a folder of Markdown files and get a folder of HTML pages back. The folder structure **is** the navigation.

```sh
publico            # docs/ -> html/
```

- **Small**: one binary, about 2,000 lines of Go, one dependency ([Chroma](https://github.com/alecthomas/chroma), for code highlighting).
- **Fast**: pages are parsed and rendered in parallel.
- **Predictable**: what you see in `docs/` is what you get in the navigation.
- **R-friendly**: point it at an R package and get a reference section from its `.Rd` files.
- **Themeable**: every element has a stable `pb-` class; override one CSS file.

New here? Start with [Get started](0-get-started.md).

Source code, issues and releases: [github.com/devOpifex/publico](https://github.com/devOpifex/publico).
