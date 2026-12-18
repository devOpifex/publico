# Structure and navigation

## Folders and files

Put any structure you like inside `docs/`. There is one rule:

> Every folder **must** contain an `index.md`.

Publico lists every folder that breaks the rule and stops without writing anything.

```
docs/
  index.md
  0-get-started.md
  1-examples/
    index.md
    0-example-1.md
    1-example-2.md
```

## Ordering

Names follow the pattern `{int}-{name}.md`. The number sets the order in the navigation and is removed from the output path:

- `index.md` → `index.html`
- `0-get-started.md` → `get-started.html`
- `1-examples/` → `examples/`
- `1-examples/0-example-1.md` → `examples/example-1.html`

Folders follow the same pattern. Names without a number sort after numbered ones, alphabetically. Two names that end up at the same output path, such as `0-foo.md` and `1-foo.md`, are an error.

Files and folders starting with a dot are ignored.

## Navigation

- **Top bar**: one link per top-level folder, pointing at its `index.md`. The site title (from `docs/index.md`) links home.
- **Sidebar**: the tree of the current top-level folder. Sub-folders show as groups whose heading links to their `index.md`. On root-level pages, the sidebar lists the root-level files.

An `index.md` is never listed as an item; you reach it by clicking its folder's heading.

- **Source link**: if the docs are in a git repository, a link to its `origin` remote (GitHub, GitLab, Codeberg, ...) appears at the right of the top bar. SSH remotes become web links, and any credentials in the remote URL are removed. See `-repo` in the [command line](../3-reference/0-cli.md) reference.

## Titles

A page's title is its first `# Heading`. Without one, the title comes from the file name: `0-get-started.md` becomes *Get started*. A folder takes the title of its `index.md`.
