# Links and assets

## Linking pages

Link to other pages by their **source** file, relative to the current file:

```markdown
[Install](../0-get-started.md)
[A section](0-structure.md#ordering)
[A folder](../2-theming/)
```

Publico rewrites these to the generated pages, for example [this link to theming](../2-theming/index.md). Links to a folder go to its `index.md`.

Links to missing pages print a warning during the build:

```
publico: warning: 1-writing/0-structure.md: broken link "nope.md"
```

External links (`https://...`), absolute paths (`/...`) and fragments (`#...`) are left alone.

## Images and other files

Any file that is not Markdown is copied as-is, following the renamed folders. An image at `1-examples/diagram.png` ends up at `examples/diagram.png`, so a relative link from a page in the same folder keeps working:

```markdown
![Diagram](diagram.png)
```

Here is the Publico logo, stored next to this page:

![Publico logo](logo.svg)
