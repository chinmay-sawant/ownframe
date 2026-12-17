# Features

OwnFrame renders HTML and CSS screens while your app logic runs in Go. Blinkless lays out the page, and Ebitengine opens the native window. OwnFrame does not embed a browser or JavaScript runtime.

Target native hosts (currently in the `v0.0.x` preview cycle; no `v1.0` tag yet) are desktop `Run` and Android `BindMobile`, for an operator you control. Native means a compiled Go process and an Ebiten window or Activity, not OS widgets and not a screen reader. wasm is a canvas preview. `-web` / `Serve` is a PNG debugger for a machine you control: it binds loopback by default, has no authentication, and is not a release ship target. The Android deliverable is a signed arm64 APK for sideload; a Play Store listing is out of scope. See [platforms.md](platforms.md), [accessibility-native.md](accessibility-native.md), and [web.md](web.md).

This page summarizes supported features and current limits. Use the linked guides for setup and examples. See [Android runtime limits](android-runtime.md) and [all examples](https://github.com/chinmay-sawant/ownframe-examples/blob/master/readme.md).

## CSS and HTML support

This matrix is the 1.0 language. Most holes are blinkless. The motion rows below name the ownframe phases that are still open. ownframe's workaround is `Page.SetScrollWindow` and `Page.Scroll().SetViewportPinZ`. Those are not tickets on ownframe. A long list is a slice window plus spacers, not `content-visibility`. See `ownframe-examples/list`, `ownframe-examples/ops-console`, and [tricks-tips.md](tricks-tips.md).

| Feature | 1.0 |
|---|---|
| Flex | yes |
| Grid | yes |
| Tables | yes; collapsed borders replay as `OpGridRun` ([screen.md](screen.md)) |
| Circular corner radii | replay path |
| `var()` | yes; theme sheets can define custom properties ([theming.md](theming.md)) |
| `rgb()`, `hsl()` | yes in templates and theme sheets ([theming.md](theming.md)) |
| `linear-gradient` | yes; engine rasterizes to `OpImage` |
| `fill-image`, `stroke-image`, `fill-color`, `stroke-color`, `fill-break`, `stroke-break` on HTML text | gradient text: the engine hands each run a gradient image and its rectangle (`Op.TextFillImage`), and the replay and software painters draw the glyphs through it, also for a rotated, scaled or skewed run (see Gradient text below) |
| `:hover`, `:focus`, `:focus-visible`, `:active`, `:checked` | host state for hover, focus, and active; `:checked` follows the control's `checked` attribute ([forms.md](forms.md)) |
| CSS masks | first pass: border box, simple sizes, `repeat` variants (see CSS masks below) |
| `@keyframes` on `transform` (2D), `opacity`, and colours | automatic from the window tick ([css-motion.md](css-motion.md)) |
| 3D `transform` lists and `perspective` | automatic through the engine re-projection; retained state turns on by itself ([css-motion.md](css-motion.md)) |
| `transition` on colour, `opacity`, 2D `transform`, and `width`, `height`, `top`, `left` | automatic from the next style change; the window tick samples it ([css-motion.md](css-motion.md)) |
| `transition-behavior: allow-discrete` on `visibility`, `content-visibility`, `z-index`, and `position` | automatic; `display`, `order`, and the grid-line integers stay blocked ([css-motion.md](css-motion.md)) |
| CSS motion counters | `Page.Probe().Motion()`: animation, transition, timeline, layout, SVG paint, re-stamp, rebind, error, and gap counters ([css-motion.md](css-motion.md)) |
| `@media` width, height, and orientation | height/block-size exact, min/max, and single comparisons use the actual viewport; px, pt, em, rem ([screen.md](screen.md#viewport-sticky-and-height-queries)) |
| `overflow` clipping | yes; clipped ops become `OpNoop` ([screen.md](screen.md)) |
| Overflowing page | the window scrolls content larger than the frame ([scrolling.md](scrolling.md)) |
| `z-index` | yes; `Display.Order` ([screen.md](screen.md)) |
| `position: relative` | yes; containing block ([screen.md](screen.md)) |
| `position: absolute` | yes on a block container |
| `position: absolute` on a flex child | out of flow and honours explicit `top` and `left` offsets in `TestFlexChildAbsoluteOverlays` ([tested scope](screen.md#positioning-and-limits)) |
| `position: sticky` under viewport scroll | engine-derived paint and hit placement, containing-block release and return; tested on Linux native Xvfb ([scope](screen.md#viewport-sticky-and-height-queries)) |
| `position: fixed` under window scroll | engine Fixed operations ignore page translation |
| Letter-spacing, `text-transform` | replay path ([screen.md](screen.md)) |
| `<img>`, `background-image` | PNG, JPEG, SVG via `SetImage` ([screen.md](screen.md)) |
| `input`, `textarea`, `select`, `button` | yes ([forms.md](forms.md)) |

| Absent or app workaround | 1.0 |
|---|---|
| Nested sticky scroll spaces | nested overflow scrolling, nested sticky elements, transformed/fixed ancestors, vertical writing, 3D content, and percentage insets are outside the verified viewport contract ([screen.md](screen.md#viewport-sticky-and-height-queries)) |
| Pinned chrome | `Page.Scroll().SetViewportPinZ` and `Page.SetScrollWindow` (Telegram header and composer). Do not fake sticky in ownframe. ([screen.md](screen.md), [tricks-tips.md](tricks-tips.md)) |
| `@media print` | never matches ([theming.md](theming.md)) |
| `prefers-color-scheme` | never matches ([theming.md](theming.md)) |
| Elliptical fill radii | bitmap fallback ([screen.md](screen.md)) |
| Non-separable blend modes | bitmap fallback ([repaint.md](repaint.md)) |
| Glyph rotation other than a quarter turn, fake oblique, missing font | bitmap fallback on desktop; quarter-turn runs from `writing-mode: vertical-rl` / `vertical-lr`, font features (`font-variant-*`, `font-kerning`), and `text-autospace` replay on the display list; the software painter draws a run without its font features instead of failing the page ([screen.md](screen.md), [android-runtime.md](android-runtime.md)) |
| `display`, `order`, and grid-line transitions | blocked by the engine; the change snaps, and `Probe().Motion()` reports the reason ([css-motion.md](css-motion.md)) |
| `@starting-style` | not read ([css-motion.md](css-motion.md)) |
| A `display` cross-fade | blocked on the outgoing layer; the change snaps ([css-motion.md](css-motion.md)) |
| Keyframed `filter` and `backdrop-filter` | left at base paint and listed in `Probe().Motion().Gaps` ([css-motion.md](css-motion.md)) |
| `@container` vs element patch | a document with `@container` refuses every patch ([optimizations.md](optimizations.md)) |
| `content-visibility` as a list-windowing substitute | not used by ownframe. Window the rows and pad with spacers. |

## Not in 1.0

These stay out of 1.0. Do not plan them as library work for this tag:

- JavaScript
- a live DOM
- `<a href>` navigation
- video
- canvas
- WebGL
- `<audio>` as HTML and any library audio API. `Run`, `BindMobile`, and `Serve` still create an Ebiten audio context for Go playback, and `Page.SetAudio` only stores one clip for the `-web` preview to serve at `GET /audio`; it plays nothing in a native window

## Screen paint

OwnFrame updates the page from its template and draws it in the window. A page can repaint only the area changed by an action. Read [how a screen is rendered](screen.md) and [how repaint works](repaint.md).

## Element patches

`Config.RetainState` keeps the layout state a single element patch needs: the resolved styles of the document and the box tree the placement produced. It is off by default, so a page that never patches an element pays nothing for it.

With it on, `Page.PatchElement(ctx, id, edits...)` edits an element in the cached tree, asks the engine to re-lay out that element alone, and adopts the patched display the engine hands back. The engine hands over the whole display because a patch that changes the operation count moves every later operation index, and with it the paint order and the owners. The page rebuilds its box index, marks the changed operations dirty the way a redraw does, drops the cached picture, and refreshes the accessibility tree, so the window repaints the card and not the canvas. The engine refuses the cases it cannot represent, such as a subtree that holds a float, a sticky box, an anchored element, a named flow, or an out-of-flow box whose containing block lies outside the subtree and is not the viewport, an element that changed size or place, or a document that uses a container query. `PatchElement` then returns an error wrapping `ErrPatchRefused`; check with `errors.Is`. The patch is atomic: a refused patch drops the cached tree, so the next redraw parses the source again and the page shows the source's state. An app that keeps state only in the tree must re-apply it, which is what `page.Probe().SetAfterRedraw` is for.

Text set through a patch does not go through the emoji pass. The pass runs on the source before it is parsed, and a text edit lands on the parsed tree, so an emoji in patched text paints as text rather than as the color image the same emoji gets from the template. The engine's tree API only writes a text node, so the image cannot be built inside the tree.

`Handlers.ClickPaint` runs after a click handler and after a control's own change. When it reports that it painted the frame, the page skips the redraw, so a click that patched an element does not also pay for a layout.

`page.Probe().SetAfterRedraw(fn)` registers a callback that runs after a committed redraw, so an app that keeps its state in the parsed tree can reapply it after the page rebuilt.

`Page.PatchElements(ctx, patches...)` batches DOM-style edits (`ToggleClass`, `AddClass`, `RemoveClass`, `SetAttribute`, `RemoveAttribute`, `AppendHTML`, `InnerHTML`, `Remove`) in one relayout pass (`ownframe-examples/retained-dom`).

Detail is in [optimizations.md](optimizations.md). For compile-time HTML-to-Go code generation (`Config.Render` and typed `PatchBuilder` batches), see [codegen.md](codegen.md). The measured cost of an
element patch against a full redraw is in
[PATCH_COST.md](https://github.com/chinmay-sawant/ownframe-examples/blob/master/css-preview/PATCH_COST.md).

## Gradient text

`fill-image: linear-gradient(...)` (also radial and conic, or a `url()` image) paints the glyphs of an HTML element with a gradient, and `stroke-image` does the same for the `-webkit-text-stroke` outline. `fill-break` says how a wrapped paragraph takes it: `bounding-box` (the initial value) is one gradient over the box that holds every line, `slice` lays the lines end to end in one strip so each line shows the next slice, and `clone` gives each line a whole gradient. `fill-color` and `stroke-color` give flat colors, and an ordinary `color` or `-webkit-text-stroke-color` that is closer wins over them. The `ownframe-examples/blinkless-all` tab "SVG fill and stroke" has a row for each case.

How it is drawn:

- blinkless puts the gradient on the text op as an image and a rectangle in layout points, stored relative to the op. Moving the op moves its gradient.
- The replay painter (`skialess/ebiten/replay`) draws the glyphs into a temporary mask the size of the run's ink, draws the gradient image into a second image at its rectangle, and keeps the gradient only under the glyphs. The mask goes through the text raster cache, so a repeated run bakes once. The composed run is cached too: the key holds the run (text, font, pixel size, spacing, sub-pixel phase), the linear part of its transform, the colors, and each gradient image with its rectangle, so a change of gradient, text, size, zoom or transform bakes a new image and a repaint or whole-pixel scroll of an unchanged run blits one image. A run that is too large to cache (over 1024 px a side or 2M pixels), or that changes every frame, paints through a small pool of scratch images bucketed by size, so it allocates no images in steady state. The cache is freed by `Close` and when the window parks.
- The software painter (`skialess/bitmap`, behind `Probe().PNG()` and `-web` `/frame.png`) does the same on a pixel buffer. It decodes the gradient PNG for every run.
- A gradient that does not decode paints the run in its flat color.
- A run with a CSS `transform` (rotate, scale, skew) takes the same machinery in the replay painter: the glyph mask and the gradient go through one matrix, so the gradient turns, scales and skews with the text, at any page zoom, and the overflow clip applies. `TestGPUTextFillTransformed` compares the picture with the software painter's. A run drawn through a 3D transform (`rotateX`, `rotateY`, `translateZ`, `perspective()`) takes the same path with the linear part of the projection about the projected baseline origin, so the run is foreshortened or grown as one piece (the engine gives no convergence inside a run) and the gradient runs along the projected axis; `TestGPUTextFillPerspective` compares the window painter with the software painter at 1x and 2x. A vertical-writing run (`writing-mode: vertical-rl` / `vertical-lr`, a quarter turn about the baseline origin) keeps its gradient in the run's own text space, so `linear-gradient(90deg)` runs down the column with the glyphs, and a `text-orientation: upright` stack keeps a page-space gradient; `TestGPUTextFillVertical` checks both painters, and that the run reads down inside its box. blinkless does not wrap vertical text or stack columns (a second line starts below the first, not in the next column), so `fill-break` has no columns to separate and the three modes draw one line alike.
- A `text-shadow` does not split a gradient group: its shadow copies sit inside the group and are skipped when runs are grouped, so one gradient rectangle spans every line of a shadowed paragraph and `bounding-box`, `slice` and `clone` behave as for a plain one. Shadows paint in the plain shadow color, never in the gradient.
- A `url()` image as `fill-image` or `stroke-image` takes the same path as a gradient: blinkless loads it through the resolver `background-image` uses (a page registers it with `Page.SetImage`), puts the encoded image on the text op with the rectangle of its `fill-break` group, and both painters stretch it to that rectangle under the glyph mask. `fill-size`, `fill-position`, `fill-repeat` and `fill-origin` (and the `stroke-` twins) size, place and tile the image or gradient inside that rectangle: blinkless composes the tiles into the PNG it hands over (one pixel per CSS px, over the flat color of the run so a glyph the tiles do not reach keeps its color), so neither painter does any tiling of its own. Every origin keyword means the rectangle, except `stroke-box`, which grows it by half the text stroke width. `fill-size` is `auto` (the natural size of a `url()` image, the whole rectangle for a gradient), lengths or percentages, `cover` or `contain`; only the first layer of a list paints, and a run that sets none of size, position and repeat keeps the stretched image. `ownframe-examples/blinkless-all/html_text_fill_demo.go` has a cell for each (`TestHTMLTextFillTileRepeat`, `TestHTMLTextFillNoRepeatPosition`, `TestHTMLTextFillCoverContain`). A plain color as `fill-image` or `stroke-image` is not an image: it recolors the run like `fill-color`, under the same "closer `color` wins" rule. A `url()` that does not load paints its fallback color (`url(x) #rrggbb`) or the run color.
- Colors on text take the syntaxes the engine reads for any color, space-separated `rgb(0 255 0 / 50%)` and `hsl(120 100% 50%)` included (blinkless `css.ParseColor` reads them for every color property). The alpha of `fill-color` and of a color `fill-image` (`rgba()`, `hsla()`, `#rrggbbaa`, `transparent`) is the op's `Alpha`, which both painters already fold into the glyph opacity through `Opacity()`, so the page behind shows through (`TestHTMLTextFillAlphaOverBackdrop` reads the pixels over a green box). A color under a gradient or image is only its fallback and does not fade the picture. The alpha of `stroke-color` and a color `stroke-image` reaches the display list as `Op.TextStrokeAlpha()`, and both painters apply it to the outline, not the fill's alpha. The outline is many shifted copies of the run, so a translucent one is drawn opaque on a scratch layer and laid down once at that alpha (in `skialess/ebiten/replay` and `skialess/bitmap`; `TestHTMLTextStrokeAlphaReachesTheDisplay` in `ownframe-examples/blinkless-all` and the GPU stroke tests in `skialess` check the pixels). `color: rgba()` on ordinary text still drops its alpha, as before.

Pictures that check this: `ownframe-examples/blinkless-all/html_text_fill_test.go` (software painter on the whole demo), plus the replay GPU tests, benchmarks, and bitmap tests in `skialess` (`skialess/ebiten/replay` and `skialess/bitmap`).

## CSS masks

Blinkless resolves mask image bytes and stores the CSS values on a display
group (`blinkless/internal/layout/mask_paint.go:25-56,86-124`;
`blinkless/internal/layout/blend_group.go:13-15,38-55`). OwnFrame keeps masked
pages on the display-list path. Replay paints the element and its
children into a GPU layer, applies a mask texture with destination-in
compositing, then draws that layer back into the page
(`skialess/ebiten/replay` and `skialess/masking`).
`page.Probe().PNG` uses the software painter when PNG pixels are requested
([internal/page/image.go:33-44](../internal/page/image.go)). The
mask painter reads raster alpha or luminance and supports `add`, `subtract`,
`intersect`, and `exclude` layer composition. The first pass uses the element
border box and accepts simple percentage or pixel sizes and positions, plus
`no-repeat`, `repeat`, `repeat-x`, and `repeat-y`. Blinkless preprocesses SVG
`<mask>` content using its `mask-type`; OwnFrame reads that result from the
alpha channel.

Values outside this first pass, including `content-box`, `padding-box`,
`cover`, `contain`, `space`, and `round`, return a paint error. The
[CSS masking example](https://github.com/chinmay-sawant/ownframe-examples/tree/master/css-masking) shows the ten standard
properties and checks the output pixels.

Detail is in [../css-masking/README.md](https://github.com/chinmay-sawant/ownframe-examples/blob/master/css-masking/README.md).

## Theming

`Config.Theme` and `Page.SetTheme` store one extra stylesheet that the render state hands to the engine as an extra sheet. The engine walks its rules last, but each sheet numbers rule order from zero, so an equal-specificity tie can still go to a late template rule; theming.md spells out the order rule. Any property the engine implements can appear in the theme, including custom properties the template reads with `var()`. `SetTheme` does not draw; the next `Redraw` applies the sheet. An empty theme is removed.

Detail is in [theming.md](theming.md).

## CSS motion

Blinkless reads `@keyframes` records, and the page samples them automatically.
The driver binds at every commit and steps before the `SetTick` callback, so a
page that declares an animation and draws gets motion with no callback and no
manual player. `Page.Window().SetAnimations(false)` turns the page driver off;
there is no per-element switch. `Page.Probe().Motion()` reports the bound,
active, and sampled players, the 3D re-projection counts, rebinds, the last bind
and re-projection errors, and the fidelity gaps.

A transition adds no callback either. A style change at a commit captures the
paint before it, binds one renderer after the commit, and steps it before the
animation pass. Colour, `opacity`, 2D `transform`, and the four box lengths are
the shipped paint set; `visibility`, `content-visibility`, `z-index`, and
`position` need `transition-behavior: allow-discrete`.
Reversal starts from the paint on screen and shortens the duration by the CSS
reversing factor. `Page.Window().SetTransitions(false)` releases the live
renderers without writing, so an interrupted transition freezes at its presented
paint; `Transitions()` reports the switch, which is independent of the animation
switch. `display`, `order`, the grid-line integers, and the `display` cross-fade
are still blocked.

A 2D `transform` writes the operation's matrix, so the element moves without a
layout. `opacity` and colour keyframes write only the operations the element
owns. A 3D transform list or `perspective` goes through the engine re-projection
pass, which needs `Config.RetainState`; the page turns it on by itself and pays
one redraw, so a page that starts without it shows the first 3D sample one tick
later. Keyframed layout properties relayout the one element per frame, inline SVG
paint restyles through the engine, and `filter`/`backdrop-filter` stay at base
paint and are listed in `Probe().Motion().Gaps`.

The [CSS motion guide](css-motion.md) has the property tables, the counters, and
the limits. The [animations example](https://github.com/chinmay-sawant/ownframe-examples/tree/master/animations) declares all of its
motion in CSS. The [motion-conformance example](https://github.com/chinmay-sawant/ownframe-examples/tree/master/motion-conformance)
has one sampled card per animation class and its three colour, opacity, and
transform transition cards. The [CSS property catalog example](https://github.com/chinmay-sawant/ownframe-examples/tree/master/css-preview) keeps a
manual Start button for each of its 43 motion properties. Its
[profiling notes](https://github.com/chinmay-sawant/ownframe-examples/blob/master/css-preview/PROFILING.md) cover running the
example and measuring a click.

## Hot reload

`Config.File` reads the template from disk at `New` and watches it; `Config.ThemeFile` does the same for the theme. The window polls the files every 250 ms and swaps the template, replacing the current history entry in place, so form values, focus, hover, and active survive while their elements do, and `SetImage` and `SetTick` stay. A parse error keeps the last good picture and prints one line to stderr; the bytes are retried on the next poll. `Serve` polls before `GET /` and `GET /frame.png`, and the shell page refreshes the image while a watch is active. wasm and mobile read the file once. Setting `HTML` and `File` together is `ErrBadSource`.

Detail is in [hot-reload.md](hot-reload.md).

## Frames

`Page.SetTick` registers one function the window calls before it draws each frame. The function can change an operation in the retained display list, or call `Redraw`, so a page can animate without parsing the HTML again. `Serve` runs the same tick at about 60 Hz and redraws only when a tick reports damage.

For physics-based element motion, `ownframe.Springs` steps closed-form damped springs over retained transform, opacity, color, and layout properties (`width`, `height`, `margin`, and `padding`) and parks idle frames automatically ([springs.md](springs.md)).

Detail is in [frames.md](frames.md).

## Keys

`Handlers.KeyDown` and `Handlers.KeyUp` receive key presses and releases the window does not own, with a lowercase key name, such as `"space"` or `"arrowdown"`; `Digit1` arrives as `"1"`, and a caret key held with a modifier arrives as `"shift+arrowleft"`. A key handler does not draw; an error stops the window, and `Run` returns it. The window drops auto-repeat pulses with a two-frame guard, so a tap shorter than two frames loses its release. Tab and Shift+Tab are consumed when focus moves; F11, F12, Ctrl+Shift+I, and the zoom chords are consumed by the window. Tab and Shift+Tab move focus when the page has a focusable control, and F11 toggles fullscreen on desktop; [interaction.md](interaction.md) covers both. `Serve` forwards the same key names from its browser page, moves focus on Tab, and forwards wheel events to the page.

Detail is in [keys.md](keys.md).

## IPC

`Send`, `Listen`, `Handle`, and `Request` pass strings between callers in this process. `Send`, `Listen`, and `Handle` do nothing for an empty channel. `Request` returns `ErrNoHandler` for an empty channel or when nobody is handling that channel. There is no socket and no page-process bridge.

Detail is in [ipc.md](ipc.md).

## Navigation

`Load` replaces the template, drops every forward entry, and pushes history; a blank template is `ErrEmptyHTML`. `Back` and `Forward` move through that history and return `ErrNoHistory` at either end. `Route` maps a `data-action` value to HTML. It returns an error for HTML beyond `MaxSourceSize` or the DOM limits, and a click on that action loads the HTML instead of calling the click handler; an empty action is ignored, an action with no route falls through to the handler, and a form control never follows a route. `HTML` returns the current template source. `Handlers.OpenLink` receives `http`, `https`, and `mailto` targets from clicked anchors, and `Config.DeepLinkSchemes` with `Handlers.DeepLink` receives app URLs, though the library never registers an OS protocol. There is no `loadURL`, no `<a href>` navigation, and no custom protocol.

Detail is in [navigation.md](navigation.md).

## Crash reports

`Run` stores a startup or window failure in a text file and returns the original error. A canceled context or a deadline returns that error and writes no file. `LastReportPath` returns the file path: panics go through the recover, and other startup or window errors go through the same writer. `BindMobile` recovers a panic the same way and returns the original error as well. `Serve` turns a handler panic into HTTP 500 and writes no file; a browser build recovers and returns an error, but writes no file. `Report` writes the same kind of file without a panic, and `SetCrashDir` points both `Report` and a recovered panic at another directory. The default is `ownframe/crashes` under `os.UserConfigDir`, or `ownframe-crashes-<uid>` (or username) under `os.TempDir` when that cannot be resolved; the directory is mode `0700` and each file `0600`. Nothing is uploaded. `ownframe.SetLogger` routes background panic, preview-server, and debug-listener log messages to a caller-supplied `*slog.Logger`.

Detail is in [crash.md](crash.md).

## Fetch and XHR

`Fetch` sends GET. `XHR` sends a method, headers, and a body. Only `http` and `https` are accepted. A redirect to any other scheme returns `ErrScheme`, and a redirect that steps from `https` down to `http` returns `ErrDowngrade`. Hosts that resolve to loopback, private, link-local, multicast, or unspecified addresses are rejected with `ErrPrivateAddress`. The client stores no cookies and no cache.

Detail is in [fetch.md](fetch.md).

## Clipboard

`Write` stores the memory copy in memory-only mode and otherwise writes only the OS clipboard, so a failed read cannot resurface older text. `Read` returns the OS text, or `""` plus `ErrUnavailable` when the OS read fails. On Wayland, `Write`, `Read`, and `Clear` first use a built-in data-control client (`ext`/`wlr`), then run `wl-copy` and `wl-paste` when those binaries are on PATH. If they are missing, Linux uses the X11 `CLIPBOARD` selection when `DISPLAY` is set. Without the helpers and without `DISPLAY`, a write is a no-op and a read returns `ErrUnavailable`. Windows uses `CF_UNICODETEXT`. macOS with cgo uses `NSPasteboard`. Without cgo, on wasm, and on Android there is no OS clipboard, so a write is a no-op and a read returns `ErrUnavailable` unless the app calls `UseMemory(true)`. Tests call `UseMemory(true)` and do not touch the desktop clipboard. `Serve` has no clipboard route.

Detail is in [clipboard.md](clipboard.md).

## Drag and drop

The window reads Ebiten's dropped files once per frame and hands them to a screen that implements `host.Dropper`. `Handlers.Drop` receives each file's name, size, directory flag, absolute path on desktop, and a `Read` function that serves the bytes during the call. A dropped directory arrives as one entry. `-web` has no window loop, so it receives no drops; the wasm canvas build does.

Detail is in [drag-drop.md](drag-drop.md).

## Forms

An `input`, `textarea`, or `select` with an id is stored on the page. A click focuses a text field or a textarea, toggles a checkbox, checks a radio, or cycles a select. Typing edits the focused text field even when the type handler is nil. A file input opens the desktop file dialog under `Run` or `RunWithOptions` and stores the chosen path; a missing dialog returns `ErrNoDialog`; wasm, mobile, and `-web` keep the typed name. `SetFormValue` and `SetFormChecked` do not redraw. A control with `data-bind` is tied to a field on the pointer passed to `SetData`; `Handlers.BeforeEdit` runs before the built-in edit and can refuse it, an edit writes through before the redraw, and `Handlers.Change` receives the changed control's box. `:focus`, `:hover`, and `:active` match with host state, and `:checked` follows the control's `checked` attribute; `data-ownframe-*` remains the attribute alternative. The engine's default stylesheet gives a `<button>` a face when the author does not style it, and an `input` with `type=submit`, `button`, or `reset` is rewritten to a `button`. The login example uses a button.

Detail is in [forms.md](forms.md). Select all, undo, and redo are in [editing.md](editing.md).

## Accessibility tree

`Page.Access().AccessibilityTree` returns a detached snapshot from the last
successful redraw: semantic roles, names, descriptions, live form state,
document order, actions, and bounds. A node gets bounds from a unique HTML ID,
or from a unique tag and normalized-text match against the placed boxes; only an
ambiguous anonymous match lacks them. Password values are always empty.
`Page.Access().AccessibilityPerform` routes supported focus, activation, and
text-value actions through the page's existing input paths; link activation is
not supported. Example programs call both on the `Page.Access()` door. The
window still calls the inner screen. The snapshot
is a host contract for the operator who runs the process. 1.0 does not ship a
screen-reader product. Linux serves the tree over the AT-SPI accessibility bus,
so Accerciser and Orca can inspect the window. AT-SPI focus, activation, and
`EditableText` for enabled non-password text controls run on the window loop.
Windows (`amd64` and `arm64`) ships a preview UI Automation provider validated
with NVDA and Narrator, and Android ships a preview TalkBack bridge
(`androidaccess` and `AccessibilityBridge`). macOS VoiceOver (`NSAccessibility`)
is not shipped. CSS-only hidden content remains unresolved.

Detail is in [accessibility.md](accessibility.md),
[accessibility-native.md](accessibility-native.md), and [atspi.md](atspi.md).

## Interaction

Tab and Shift+Tab move focus in document order when a page has a focusable control; id-bearing buttons join the order and an offscreen one scrolls into view. Escape closes the context menu first, then clears focus. A mouse press in a field places the caret, a press outside a control blurs it, a drag extends the selection, a double-click selects a word, a triple-click selects a line, and a press held in place selects the word under the point or reaches `Handlers.LongPress`. A right click opens a shell menu with cut, copy, paste, select all, undo, and redo. The hovered shape picks the cursor, a touch drag scrolls with a fling after lift and a pinch zooms by default; `Config.DisableTouchZoom` or `Page.Window().SetTouchZoomAllowed(false)` disables only pinch zoom. A page without that option can still pinch on devices that provide touch input. `Ctrl+=`, `Ctrl++`, and `Ctrl+-` zoom the page by 10 percent per press, as a layout zoom that relayouts the page at the window size divided by the zoom while `Ctrl+0` resets it, unless `Config.DisableKeyZoom` is set, in which case the chords reach the page handler. Ctrl+wheel zooms too unless `Config.DisableWheelZoom` is set. The zoom stays between 0.25 and 4 on desktop, `Page.ScrollTo` and `Page.ScrollBy` move the offset, and F11 toggles fullscreen on desktop.

Detail is in [interaction.md](interaction.md).

## Window options

`RunWithOptions` opens the desktop window with a `WindowOptions` value.
`Transparent` leaves unpainted pixels transparent, `Borderless` removes the
frame, `Floating` keeps the window above normal windows, and `FixedSize`
stops resizing. Drawing is uncapped with VSync disabled; there is no VSync
option. Idle desktop pages can still park between scheduled frames.
`BottomRight` places the window at the current monitor's
bottom right, inset by `Margin` CSS pixels. `MousePassthrough` sends every
pointer event to the application underneath, `Interactive` keeps input only
where its callback returns true, and `Draggable` reserves a region for moving
the window. The zero value opens the same window as `Run`; placement,
decorations, and passthrough do not apply to a browser canvas or a phone
view.
`ownframe-examples/desktop-cat` uses the transparent, click-through settings. Detail
is in [window.md](window.md).

## DevTools

The window can draw an inspector over the page. F12 or Ctrl+Shift+I toggles
it, `Config.DevTools` starts it on, and `Page.Window().SetDevTools` changes it at
runtime. On desktop the inspector is a right-side dock with three tabs; Android
uses a bottom metrics panel with frame, memory, and pipeline counters, and
Elements and Ops stay desktop tools. The dock opens on
Frame, which shows the frame and pipeline counters; Elements shows the pinned
or hovered element as pretty JSON, and Ops lists the display operations
colour by kind. The dock shrinks the page viewport while it is open, so the
page relayouts to the strip left of it. The Picker toggle arms the element
picker, which starts off, and the armed picker outlines the innermost box under
the cursor; a click pins the box and opens the Ops tab on the operation inside
it. A click on an Ops row outlines that operation and copies its line to the
clipboard. The dock adds no operations of its own, so `page.Probe().PNG` never
shows it; opening or resizing it relayouts the page at the new viewport width,
so the display list and box list are rebuilt there. A custom screen implements
`host.Inspector` to opt in; a screen without it gets no overlay.
`GET /debug/state` serves the page pipeline and runtime memory in web mode when the endpoint is enabled (`ServeOptions{InsecureAllowDebugState: true}`) and the build uses `-tags ownframe_debug`; it has no native frame ring.

### Debug server and profiling

Desktop builds compiled with `-tags ownframe_debug` can bind a loopback HTTP server through `WindowOptions.DebugAddr` (examples expose `-debug-addr`). Release builds compile the server out, and non-loopback addresses are rejected.

- `GET /debug/frame.png` returns a PNG of the current page rendered from the display list by the CPU painter (`skialess/bitmap`), with no OS window chrome.
- `GET /debug/ops` and `GET /debug/ops/all` dump the current display list as JSON with op counts, coordinates, and overflow-clip boxes (`?contains=`, `?y0=&y1=`, `?limit=`, `?noop=1`).
- `GET /debug/state` and `GET /debug/devtools` return window size, scroll offsets, laid-out boxes, op tallies, and frame timing snapshots.
- `GET /debug/pprof/*` mounts Go's `net/http/pprof` handlers (`profile`, `heap`, `allocs`, `goroutine`, `trace`, `cmdline`, `symbol`). Because pprof reads from the Go runtime, every app built on ownframe gets full-process CPU, heap, and goroutine profiles covering its own packages alongside `ownframe`, `blinkless`, `skialess`, and Ebiten with no extra profiler setup in the app.

Detail is in [devtools.md](devtools.md) and [ui-rendering-and-debugging.md](ui-rendering-and-debugging.md).

## Performance

The perf checklist lives in [performance.md](performance.md), with per release numbers in [performance-baseline.md](performance-baseline.md). The Frame tab carries PERFORMANCE, PIPELINE DETAIL, PACING, and MEMORY counters for frame stages, repaint work, idle pacing, and memory. `GET /debug/state` serves the page pipeline and runtime memory in web mode when the endpoint is
enabled (`ServeOptions{InsecureAllowDebugState: true}`) and the build uses `-tags ownframe_debug`; it has no native frame ring. Sampling stays off while DevTools is closed unless `Config.Perf`, `ownframe.WithPerf(true)`, `WindowOptions.Perf`, or `Page.Window().SetPerf(true)` opts in. Opening DevTools automatically enables page timing, frame sampling, and runtime memory sampling. `ServeOptions{InsecureAllowPprof: true}` is separate: it adds `GET /debug/pprof/*` and the server runtime memory, not page timing. The three benchmark apps sit in `ownframe-examples/perf-benchmarks`; `scripts/perf-idle.sh` prints a manual idle checklist, `scripts/perf-longrun.sh` samples a running debug endpoint, `scripts/perf-baseline.sh` records the baseline, and `make soak-check` runs the automated soak pass.

## Still absent

These Electron pieces are not in this branch. The scan that listed them is [../plans/v0.0.1/compare.md](../plans/v0.0.1/compare.md).

- Chromium, V8, preload, `contextBridge`, and Node.
- Cross-process IPC, native menus, tray, and more than one window. The library ships no notification API; `ownframe-examples/desktop-cat` draws its own message bubble, takes agent messages over a local HTTP endpoint, and reads Chrome's media session on Windows. File dialogs exist on desktop `Run` and `RunWithOptions` only; wasm, mobile, and `-web` keep the typed name.
- Session, cookies, cache, and web storage.
- An ownframe auto-updater, installer, and uploaded crash dump. Applications
  or their distribution channels own update checks and installation
  ([packaging.md](packaging.md#auto-update)).
- Video, document canvas, WebGL, and a context menu were the v0.0.1 absences. The context menu shipped in v0.0.2 ([interaction.md](interaction.md)); video, document canvas, and WebGL are still out. There is no library audio API or `<audio>` element; the examples play audio through `ownframe-examples/music`. `Run`, `BindMobile`, and `Serve` create a 48 kHz Ebiten audio context. In `-web` that sound comes out of this machine, not the browser tab. `Page.SetAudio` is a separate `-web` preview hook: it stores one clip for `GET /audio` and plays nothing in a native window ([window.md](window.md#audio)). The blinkless-all example's "Audio player" tab plays a bundled clip through `ownframe-examples/music`, and its "Video player" tab plays a bundled MPEG-1 clip decoded in the example; both are example-side, with no `<video>` or `<audio>` element.
- macOS VoiceOver (`NSAccessibility`) remains unshipped. Windows has a preview UI Automation provider
  ([accessibility-native.md](accessibility-native.md#windows-ui-automation)),
  Android ships a preview TalkBack bridge (`androidaccess`, `internal/a11ybridge`,
  and `AccessibilityBridge` in `ownframe-examples/android-host`), and Linux serves the Go
  tree over a live AT-SPI bridge so Accerciser and Orca can inspect the window
  ([accessibility.md](accessibility.md), [atspi.md](atspi.md)). Native
  spellcheck and OS-global shortcuts are also out. The deep-link test helper
  validates URLs under a scheme allowlist; direct OS delivery has no public
  production entry point yet. The app and its installer still own OS protocol
  registration and delivery. Android uses Ebiten's experimental
  `exp/textinput`; desktop builds have a Composer path with temporary preedit
  painting, pending native input-method checks ([interaction.md](interaction.md)).
  iOS is not shipped. The phase plan is
  [here](../plans/v0.0.2/accessibility-desktop-ime.md).
- Sandbox, CSP, and context isolation.

Paint-only hover handlers and scroll callbacks that reuse overscan are described in [frames.md](frames.md).
