# How it works

Publico runs in three steps.

## 1. Scan

The input folder is walked once to build the tree: folders, pages, assets and output paths. Missing `index.md` files and clashing names are collected and reported together. If the parent folder is an R package, its `man/*.Rd` files are added as a reference section.

## 2. Parse

Every page, Markdown or Rd, is read and parsed **in parallel**. Page indexes are sent on a channel to a pool of workers. This pass comes first because each page's navigation needs the titles of all the others.

## 3. Render

Pages and assets go through the same worker pool. Each worker renders the Markdown (highlighting code blocks with Chroma), builds the navigation, fills in the template and writes the file. Errors from all workers are gathered and reported at the end.

## Code layout

- `main.go`: flags
- `internal/site`: scanning and naming
- `internal/markdown`: parser and HTML renderer
- `internal/rd`: Rd parser and HTML renderer
- `internal/build`: worker pool, navigation, templates, embedded theme, highlighting
