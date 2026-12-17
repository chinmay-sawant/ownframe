# Theming

The template's own `<style>` elements and `style=` attributes are the base
look. `Config.Theme` and `Page.SetTheme` add one extra stylesheet after the
template's `<style>` elements. Any property the engine implements can appear
in the theme, including custom properties the template reads with `var()`.
The engine walks the extra sheet's rules last, but source order is numbered
per sheet: a theme rule wins a tie of equal specificity only when its index
in the theme sheet is at least the template rule's index. A theme declaration
marked `!important` beats any normal template declaration; a `style=`
attribute beats a normal theme declaration.

```go
page, err := ownframe.New(ownframe.Config{
    Title:  "Hello",
    HTML:   templateHTML, // reads var(--accent, #1a56db)
    Theme:  `:root { --accent: #7aa2f7; }`,
    Width:  480,
    Height: 640,
})
if err != nil {
    return err
}

if err := page.SetTheme(darkTheme); err != nil {
    return err
}
if err := page.Redraw(ctx); err != nil {
    return err
}
```

`Config.Theme` empty means no theme. `SetTheme` stores the sheet the next
`Redraw` applies and does not draw by itself; `SetTheme("")` removes the
theme. `page.Click` redraws after its handler, so a click can switch a theme
without an extra `Redraw`. A theme with unbalanced braces returns a parse
error from `New` or `SetTheme` and leaves the current theme in place; other
malformed input is skipped by the engine's CSS parser. The theme reaches both
the display-list path and the bitmap fallback, and `page.Probe().PNG` paints with the
current theme. It applies to whichever template is current; `Load` does not
change it. Media queries in the theme are evaluated against the screen: width
and orientation match; `@media print` and `prefers-color-scheme` never do. A
window resize re-evaluates them at the new frame, like the template's own
media queries. A theme can set `background-image: url(name)`; `Page.SetImage` resolves
that name like a template source.

The [theme example](https://github.com/chinmay-sawant/ownframe-examples/tree/master/theme) opens a page, applies a light
stylesheet through `Config.Theme`, and swaps in a dark one on a click. Both
of its sheets keep the same geometry, so the switch does not move the page.
Keep geometry in the template and let a theme change paint: two themes that
set different padding, borders, or font sizes reflow the content when the
theme changes.

## Custom properties

The recommended shape is a template that declares defaults with
`var(--name, fallback)` and a theme sheet that sets `--name`. Because the
theme sheet is a plain Go string parsed by the engine, its values are never
touched by `html/template` escaping. That matters for data-driven CSS: a
value such as `rgb(26, 86, 219)`, `hsl(...)`, a gradient, or a shadow
interpolated through template data becomes `ZgotmplZ` unless the Go field is
typed `template.CSS`. Reaching for a custom property set by `SetTheme` avoids
that.

## How much CSS

The paired Blinkless catalog in [compatibility-matrix.md](compatibility-matrix.md) has 785 rows: 777 implemented, 0 partial, 0 unsupported, and 8 intentionally ignored. A theme
can set any property implemented by the Blinkless revision used by this
checkout. The catalog is not a browser-coverage claim. Some CSS animation and
transition values also need runtime input from the caller; see
[CSS motion](css-motion.md). Selector, at-rule, function, and unit coverage is
smaller than property coverage. For each property and its evidence, see the
[Blinkless compatibility matrix](https://github.com/chinmay-sawant/blinkless/blob/master/documentation/compatibility-matrix.md).


## Builder components

The optional [`components/chadcn`](../components/chadcn/README.md) package uses semantic
`--of-*` variables. Set them in `Config.Theme` or `Page.SetTheme`, including when
the page was created through `ui.Mount`. A component reads each variable with
a fallback; it does not declare theme variables inline on its own node.
The same stylesheet can style the gallery, the mail example, and your own
components. App-specific illustrations and status colors can remain literal.


OwnFrame's generic palettes are `theme.Light` and `theme.Dark` in `ui/theme`.
`theme.Overrides` adds application properties through `Stylesheet()`, or local
properties through `Apply(element)`. Component properties take precedence over
inherited application properties and remain in effect when the global palette
changes. A descendant's own properties take precedence over its parent's.
The JMAP mail example defines a third palette locally in `theme.go`.

`theme.LoadOverrides(fs.FS, path)` accepts JSON properties from a filesystem or
embedded assets. A property set can include application-owned custom names as
well as OwnFrame's standard tokens. Shared controls accept application-owned
icons as builder nodes; theme properties and icon content are separate inputs.
