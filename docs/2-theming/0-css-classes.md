# CSS classes

All generated markup uses these classes, so a theme only needs to target them.

## Page

- `pb-page` on `<body>`
- `pb-header`, `pb-brand` (the site title), `pb-footer`

## Top navigation

- `pb-topnav`, `pb-topnav__list`, `pb-topnav__item`, `pb-topnav__link`

## Layout

- `pb-layout`, plus `pb-layout--full` when a page has no sidebar
- `pb-sidebar`, `pb-main`

## Sidebar

- `pb-nav`, `pb-nav__title` (the section heading)
- `pb-nav__list`, `pb-nav__item`, `pb-nav__link`
- `pb-nav__group`, `pb-nav__group-title` (a sub-folder)

## Content

`pb-content` wraps the rendered Markdown. Inside it is plain HTML (`h1` to `h6`, `p`, `pre`, `code`, `blockquote`, `ul`, `ol`, `img`), so style it with selectors like `.pb-content h2`.

Highlighted code blocks are `<pre class="chroma"><code class="language-go">` with Chroma token classes inside; their colours come from `syntax.css`. Plain code blocks have no `chroma` class.

## State

- `is-active`: the current section in the top bar
- `is-current`: the current page in the sidebar
- `is-open`: a group containing the current page

## Variables

The default theme reads these custom properties:

```css
--pb-bg  --pb-fg  --pb-muted  --pb-heading  --pb-accent  --pb-accent-hover
--pb-border  --pb-surface
--pb-font  --pb-mono
--pb-sidebar-width  --pb-content-width  --pb-header-height
```
