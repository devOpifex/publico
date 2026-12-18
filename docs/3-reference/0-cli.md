# Command line

```
publico [flags] [input-dir]
```

The input folder can be given as the last argument or with `-in`.

## Flags

- `-in` *(default `docs`)*: folder of Markdown files
- `-out` *(default `html`)*: folder to write the site to
- `-workers` *(default: number of CPUs)*: parallel workers
- `-clean`: delete the output folder before building
- `-dry-run`: print the tree and output paths, write nothing
- `-reference` *(default `Reference`)*: title of the [R package reference section](../1-writing/3-r-packages.md); the folder name is derived from it
- `-repo` *(default `auto`)*: link to the source repository at the right of the header. `auto` uses git's `origin` remote, if the docs are in a git repository; pass a URL to set it, or `none` to hide it
- `-highlight` *(default `publico`)*: [code highlighting style](../2-theming/2-syntax-highlighting.md); `none` turns it off, `list` prints all styles

## Exit codes

- `0`: success
- `1`: build error, such as a missing `index.md`
- `2`: wrong usage

The input and output folders must not contain each other. This stops `-clean` from deleting your docs.

## Example

```sh
$ publico -dry-run
/  (index.md -> index.html)
  0-get-started.md -> get-started.html
  1-writing/  (1-writing/index.md -> writing/index.html)
    1-writing/0-structure.md -> writing/structure.html
```
