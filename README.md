# dyy ~ Document Your YAML

A Go program that generates beautiful HTML docs for YAML configs with a side-by-side layout.
Makes it easier for programmers to document the YAML and easier for users to understand that YAML.

![dyy screenshot](dyy-screenshot.jpg)

Full working example: https://mlrd.tech/docs/v0-beta/config/table/

## Usage

```sh
$ go run main.go config.yaml docs.md > partial.md
```

YAML comment "# Foo" matches Markdown docs header "# Foo".
YAML comments that end with `{xyz}` get a `<a name="xyz">` anchor so `https://.../#xyz` works, too.

Top-level YAML sections must be separated by an empty line, like:

```yaml
section1: # First {premiere}
  foo: "..."

section2: # Second {deuxieme}
  bar: 0
```

With Hugo, requires HTML rendering in Markdown:

```yaml
markup:
  goldmark:
    renderer:
      unsafe: true
```

## Example

mlrd docs use [Hugo](https://gohugo.io/), so this requires assets, shortcodes, and partials.

[Assets](https://github.com/mlrd-tech/website/tree/main/docs/assets):
* `table-config-v0-beta.yaml` - YAML config file
* `table-config-v0-beta.md` - Docs
* `_custom.scss` - dyy.css (and other custom CSS)

Programmers edit the YAML and Markdown docs (and sometimes the CSS); the reset is auto-generated with dyy and live-reloaded with Hugo.

Content: [table.md](https://github.com/mlrd-tech/website/blob/main/docs/content/v0-beta/config/table.md?plain=1)

Since Hugo content cannot include partials, a shortcut is needed:

Shortcode: [table-config.md](https://github.com/mlrd-tech/website/blob/main/docs/layouts/shortcodes/table-config.md?plain=1)

That shortcode includes the HTML/Markdown partial that dyy generates:

Partial: [table-config-v0-beta.md](https://github.com/mlrd-tech/website/blob/main/docs/layouts/partials/table-config-v0-beta.md?plain=1)

Compile the assets to generate the partial:

```sh
go run main.go \
  ../website/docs/assets/table-config-v0-beta.yaml \
  ../website/docs/assets/table-config-v0-beta.md \
> ../website/docs/layouts/partials/table-config-v0-beta.md
```

Result: nicely presented, documented YAML config file.
Now whether or not anyone actually _reads_ the docs...
