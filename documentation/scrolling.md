# Scrolling

A page taller or wider than the window scrolls on the mouse wheel, a touch drag, or a request from the page. The window moves the page and owns the offset.

## Wheel

`internal/window/update.go` (`scrollStep`, `panScroll`) moves the offset 48 px per wheel notch. A positive wheel moves toward the start of the page, a negative wheel toward the end, and the horizontal wheel pans sideways. The offset is clamped to the content, so a wheel or a drag cannot pass an edge. Holding Ctrl (or Command) while turning the wheel zooms the page (a layout zoom) instead of scrolling it, unless the page sets `Config.DisableWheelZoom`, in which case that wheel scrolls. [keys.md](keys.md) has the zoom keys and the range.

The window measures the canvas and grows it to cover every box that overflows it. A fixed-width child wider than the window scrolls too. The replay buffer uses the same measure, so scrolled content stays painted.

`Config.Scrollbar` controls the scrollbar thumbs. `ownframe.ScrollbarAuto` is
the default: it shows thumbs on desktop and web, and hides them on Android and
iOS. Set `ownframe.ScrollbarVisible` or `ownframe.ScrollbarHidden` to override
that choice for one page. Hovering a visible thumb shows the matching resize
cursor; dragging it moves that scroll axis without sending a page click.

Thumb visibility does not control scrolling. Touch drags, mouse wheels, and
page requests continue to work when thumbs are hidden. `Page.Scroll().SetAllowScroll`
controls whether the page can scroll at all. Stretched pages do not show thumbs.

## Coordinates

The window maps a cursor before the page sees it ([pointer.md](pointer.md)). A scrolling page adds the offset, so page coordinates start at the content's top left. A stretched picture scales the cursor instead, so a point halfway across the window is halfway across the picture. Both mappings (`contentPoint` and `scrollStep`) live in `internal/window/update.go`.

## Inner regions

A page can claim a wheel event before the window pans the page. Set
`Handlers.Wheel` to `func(ctx context.Context, x, y, dx, dy float64) (bool, error)`.
The point is in page coordinates, including the current offset. Return true to
consume the event; return false to let the window scroll the page. The handler
owns any redraw. The code-view explorer uses this to scroll its file tree while
the editor keeps the page offset.

For builder-authored inner panes, `components/chadcn` provides `ScrollState` and
`Scrollbar`. The state supports pixel or row ranges, fractional wheel input,
track paging, focused keyboard input, and native thumb dragging. The host
measures the pane, clips and translates or windows its content, and routes
its events. These inner scrollbars inherit theme properties independently of
the window-owned page scrollbar. See the [component guide](../components/chadcn/README.md#host-owned-composites)
and `ownframe-examples/builder/jmap-mail` for two independent scroll panes.

## Page requests

`Page.ScrollTo(x, y)` and `Page.ScrollBy(dx, dy)` store one request. The window consumes it through `host.ScrollRequester`, clamps it to the content, and clears it. The offset stays owned by the shell, so a request, the wheel, and a touch drag all move the same value. [interaction.md](interaction.md) has the calls.

## Touch

A finger that moves past 8 px drags the page, clamped to the content ends. After lift, the page continues with a decaying fling. Mobile updates follow the display refresh. `Page.Window().SetTouchScrollOptions` tunes finger sensitivity and how quickly the fling slows; both settings have bounded defaults. Two fingers pinch a zoom that stays between 0.25 and 4. [interaction.md](interaction.md) has the gesture details.

## Pinned chrome and virtualized lists

Prefer CSS `position: sticky` for standard viewport-pinned headers and bars. Blinkless derives sticky paint operations and hit boxes from the original layout at the current scroll offset, so ordinary headers stay in flow until their inset reaches the viewport edge without Go-side counter-offsets. See [screen.md](screen.md#viewport-sticky-and-height-queries) for supported constraints.

For fixed-row virtualized lists with more than 200 rows (logs, chat threads, tables), compute the visible slice and top/bottom spacer heights with `ui/virtual.Window` and update the slice inside `Page.SetScrollWindow` (with `Page.Scroll().SetWindowing(true)`). When a windowed page also needs pinned chrome such as a header or composer overlay, call `Page.Scroll().SetViewportPinZ(z)` so operations at z-index `z` or above draw at the display's committed viewport offset instead of drifting with the tile blit. See [updates.md](updates.md) for how virtualization fits alongside `SetData` and `PatchElement`.

## Limits

- The offset survives `Load`, `Back`, and `Forward` ([navigation.md](navigation.md)).
  The window clamps it to the content after any relayout or redraw, so a
  shorter page cannot show empty space below it.
- Desktop and wheel scrolling keep their existing step behavior. Touch scroll
  inertia applies only to touch gestures.

The [scrolling example](https://github.com/chinmay-sawant/ownframe-examples/tree/master/scrolling) is a column of 40 rows in a 360x480 window.
