# Get started

## Install

You need Go 1.26 or newer.

```sh
git clone <repo> publico
cd publico
go build -o publico .
```

Move the `publico` binary somewhere on your `PATH`.

## Your first site

Create a `docs/` folder with an `index.md`:

```sh
mkdir docs
echo "# My project" > docs/index.md
echo "# Install" > docs/0-install.md
```

Build it:

```sh
publico
```

Open `html/index.html` in a browser. No server needed: every link is relative.

## Next steps

- Learn how [folders become navigation](1-writing/0-structure.md).
- See which [Markdown features](1-writing/1-markdown.md) are supported.
- Make it yours with [theming](2-theming/index.md).
