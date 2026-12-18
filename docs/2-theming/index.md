# Theming

Publico ships a small default theme: a stylesheet and a page template, both built into the binary.

To change the look, put your own files in the **root** of `docs/`:

- `docs/style.css` replaces the stylesheet.
- `docs/template.html` replaces the page template.

Neither file is copied as an asset.

The quickest change is overriding the CSS variables. Copy the default stylesheet and edit the top:

```css
:root {
  --pb-accent: #c2410c;
  --pb-font: Georgia, serif;
  --pb-sidebar-width: 18rem;
}
```

See [CSS classes](0-css-classes.md), [Custom template](1-custom-template.md) and [Syntax highlighting](2-syntax-highlighting.md).
