# blinkless-all

One window for every implemented CSS property in the catalog. Twelve hand-built
tabs hold 150 properties: the ones that needed a custom example, mostly the
v0.1.14 draft properties. Generated
tabs hold the remaining implemented properties, grouped by area (layout and
box, borders and corners, text, animation and timelines, background and mask,
effects and transforms, SVG paint, `-webkit-` aliases, other), at most 20 rows
per tab. The total matches the implemented count in
`documentation/compatibility-matrix.md`.

Every row has a status badge, a note, a **Description** (the accepted values
from the matrix) and a **Validate** line (what to compare by eye and by
readout). A generated row shows a control box beside a box that sets the
property to a sample value, and a readout of both boxes' size and paint-operation
count. `props_gen.go` is generated from the matrix table; `props.go` builds the
tabs. A few properties (the mask position and size longhands) make the window
painter fall back to a bitmap, so their visible box leaves the declaration out
and the readout comes from the layout alone. The `font-variant*` family,
`font-feature-settings` and `text-autospace` replay natively. `writing-mode: vertical-rl` and `vertical-lr` replay natively as
quarter-turned glyphs; only other glyph rotations still fall back.

The top of the window states the catalog counts: how many properties the
catalog lists, how many are implemented, and how many of the properties on the hand-built
tabs are implemented, exported, partial or unsupported now. The numbers come from
`blinkless/testdata/css/catalog/properties.json`, so they move when a row is
flipped.

A family is a group of properties that one example covers. Two example boxes
can stand for eight properties, so the number on a tab is the number of
properties, not the number of boxes. Each row names the properties it also
covers.

| Tab | Properties |
|---|---|
| Navigation and UI | 20 |
| Draft borders and shapes | 18 |
| Motion path | 6 |
| Fragmentation and generated content | 7 |
| Reading order and misc | 5 |
| SVG leftovers | 5 |
| Scroll and scrollbars | 34 |
| SVG fill and stroke | 20 |
| Speech and aural | 19 |
| Rhythm and line grid | 9 |
| Draft sizing and values | 4 |
| MathML layout | 3 |
| Generated tabs (`all-*`) | the other implemented properties |

## Status badges

The badge on a row says what you can see, not only what the catalog says:

- **implemented**: the picture or behavior in the window shows the property, and a
  test checks it.
- **exported**: blinkless parses the property and exports it on `Box.Declared`, but
  nothing in the window acts on it. Only a few rows stay here (see `exportedOnly` in
  `status.go`): the rhythm and line-grid
  family, `min-intrinsic-sizing`, `frame-sizing`, the MathML properties and a few
  scroll properties.
- **partial**: the engine lays the property out but the window painter does not draw it.

Two tabs show a property by drawing a picture from the exported values:

- **SVG fill and stroke** (`tab_svg_paint.go`, `svg_paint_demo.go`): blinkless paints
  `fill-color`, `fill-image`, `stroke-color`, `stroke-image`, `fill-break`, `stroke-break` (on SVG text with several lines, and on wrapped HTML text through a CSS gradient, a `url()` image or a plain color, with a gradient surviving `text-shadow`, an image sized, placed and tiled by `fill-size`, `fill-position`, `fill-repeat` and `fill-origin`, space-separated `rgb()` and `hsl()` colors, and the alpha of a fill color over a colored box: `html_text_fill_demo.go`), `stroke-align`,
  `stroke-alignment`, the dash adjust, justify and corner properties, and the fill and
  stroke repeat, size, position and origin longhands (tiles of a gradient paint). Each
  row shows a control picture next to the property picture, with a thin black line at
  the shape's true edge where the alignment matters.
- **Speech and aural** (`tab_speech.go`, `speech_plan.go`, `speech_view.go`): the
  window plays no audio. Each row draws the speech plan, a timeline of pause, cue and
  rest bars around the spoken text with meters for pitch, rate, volume, balance and
  stress, from the engine's exported values. The millisecond, hertz and percent values
  for keywords such as `strong` or `fast` are this demo's own choice, listed in each
  row's description, because CSS Speech leaves them to the implementation.

Each tab button loads a page that holds only that tab's section. The other
sections are not in the document, so nothing of them is laid out or painted.

Run it:

    go run ./examples/blinkless-all
    go run ./examples/blinkless-all -tab motion
    go run ./examples/blinkless-all -tab shapes -png shapes.png

`-png` lays the tab out and writes one picture without opening a window. Flags:
`-width`, `-height`, `-tab`, `-png`.

Test it:

    go test ./examples/blinkless-all

The engine stores each property and exports it as `Box.Declared` (or acts on it
in layout, for border clips, motion path, bookmarks and block-ellipsis). Where
the browser would act on a property, this program decides what happens in plain
functions (`nav_focus.go`, `read_order.go`, `motion_host.go`, `frag_host.go`)
that the tests call without a window. On the Navigation and UI tab the examples are live: arrow keys and on-screen buttons move focus, carets blink, fields take typing, sliders drag, the mock window drags and the image frames cycle (`nav_session.go`, `nav_draw.go`). `-tab nav -demo -demo-out DIR` plays a scripted session without a window and writes one PNG per step. A row stays `partial` in the catalog
until its behavior is checked by hand in the window.

Files: `app.go`, `catalog.go`, `page.go`, `tabs.go` and `main.go` are the shell.
Each tab has a `tab_<id>.go` and its own host and test files.

`-web ADDR` also has the live sessions (`web_live.go`): hover, click, key and
typed text from the web routes drive the same sessions the window uses. A click
carries the box under the point, not the point, so a slider click lands
mid-track, and dragging needs the window. `scripts/gui-drive.sh` in the
repository root of ownframe drives the real window; see
`documentation/testing.md`.
