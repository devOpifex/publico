# Custom template

`docs/template.html` is a Go [html/template](https://pkg.go.dev/html/template). It receives:

- `.Title`: the page title
- `.SiteTitle`: the title of `docs/index.md`
- `.Root`: relative prefix to the site root, like `../../`
- `.Path`: this page's output path
- `.RepoURL`, `.RepoName`: the source repository link and its label (such as `GitHub`), or empty
- `.SyntaxCSS`: URL of `syntax.css`, or empty when highlighting is off
- `.TopNav`: the top bar list, as HTML
- `.Sidebar`: the sidebar, as HTML; empty when there is none
- `.Content`: the rendered page, as HTML

Always build URLs with `.Root` so the site works from any folder:

```html
<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <title>{{.Title}} · {{.SiteTitle}}</title>
  <link rel="stylesheet" href="{{.Root}}style.css">
  {{if .SyntaxCSS}}<link rel="stylesheet" href="{{.SyntaxCSS}}">{{end}}
</head>
<body class="pb-page">
  <header class="pb-header">
    <a class="pb-brand" href="{{.Root}}index.html">{{.SiteTitle}}</a>
    <nav class="pb-topnav">{{.TopNav}}</nav>
    {{if .RepoURL}}<a class="pb-repo" href="{{.RepoURL}}">{{.RepoName}}</a>{{end}}
  </header>
  {{if .Sidebar}}<aside class="pb-sidebar"><nav class="pb-nav">{{.Sidebar}}</nav></aside>{{end}}
  <main class="pb-main"><article class="pb-content">{{.Content}}</article></main>
</body>
</html>
```
