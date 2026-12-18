# R packages

If the folder that contains your docs folder is an R package (it has a `DESCRIPTION` file and a `man/` folder), Publico adds a **Reference** section built from the package's `.Rd` files. Nothing to configure:

```
mypackage/
  DESCRIPTION
  man/
    filter.Rd
    mutate.Rd
  docs/
    index.md
```

```sh
cd mypackage
publico
```

## What you get

- A **Reference** link in the top bar, always last.
- One page per `.Rd` file, such as `reference/filter.html`, with the sections R's own help uses, in the same order: Description, Usage, Arguments, Details, Value, custom sections, Note, Source, References, Author(s), See also and Examples.
- Usage and Examples are highlighted as R code. `\dontrun{}` blocks are kept and marked `## Not run:`, like in R; `\dontshow{}` is left out.
- An index page listing every topic alphabetically, with all its aliases and its title, plus a search box that filters as you type.
- `\link{}` resolves to the page documenting that topic; links to other packages are shown as plain code.
- Images used with `\figure{}` are copied from `man/figures/`.

In the sidebar and index, topics are shown by their `\name`; each page's heading is its `\title`.

Topics marked `\keyword{internal}` still get a page, so links to them work, but are left out of the sidebar and index.

## Renaming the section

```sh
publico -reference "API"
```

This changes the title and the folder: the pages end up in `api/`. If your docs already have a top-level folder with the same name, the build stops with an error.

## The search box

The search box is the only JavaScript Publico outputs: about ten lines, inlined on the index page. With JavaScript off, the box is hidden and the full list still shows.

## Supported Rd markup

Publico reads the Rd files that roxygen2 and hand-written packages produce: text formatting (`\code`, `\emph`, `\strong`, `\pkg`, `\sQuote`, ...), links (`\link`, `\url`, `\href`, `\email`, `\doi`), lists (`\itemize`, `\enumerate`, `\describe`), `\tabular`, `\preformatted`, equations (`\eqn`, `\deqn`, shown as text), `\if{html}` and `\ifelse`, and S3 and S4 methods in usage.

`\Sexpr` cannot be run without R and is left out, which mostly affects lifecycle badges.
