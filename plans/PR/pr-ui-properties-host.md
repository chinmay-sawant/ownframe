# feat: act on the UI properties blinkless exports

## Summary

blinkless now exports `cursor`, `pointer-events`, `caret-color`, `touch-action` and `resize` as `Box.Declared`. ownframe now acts on them in the desktop window and on Android, and the module pins the blinkless commit that exports them.

## Changes

- `cursor`: keyword shapes (hand, crosshair, move, not-allowed, resize arrows) with inheritance. A `url(...)` image the page already holds is drawn as a software cursor with the hotspot, since Ebiten 2.10.6 has no custom cursor image call. A missing, oversize (over 128x128) or undecodable image falls back to the keyword.
- `pointer-events: none`: `internal/page/hit/hit.go` skips the box, so clicks reach what is behind it.
- `caret-color`: the caret takes the first color (`internal/page/form/caret_color.go`). The second color is for a block caret in overwrite mode, which ownframe does not draw.
- `touch-action`: one-finger pan axes and two-finger pinch obey it. The rule is locked where the first finger lands and held until all fingers lift (`internal/window/touch_action.go`).
- `resize`: a dotted grip, drag to resize with a 20px floor, and the size persists across redraws through theme rules keyed by element id (`internal/page/resize.go`).
- `go.mod`: blinkless moves from v0.2.0 to the pseudo-version of the commit that exports these values.

## Test plan

- [x] `make test`
- [x] `make lint`
- [x] Desktop: cursor shapes, the red-dot image cursor, click counters for `pointer-events`, `user-select`, the green caret, and dragging the resize grip
- [x] Pixel 7, debug APK: vertical drags starting in `touch-action: none` and `pan-x` zones do not scroll the page, including long drags that leave the zone; `auto` and `pan-y` zones scroll
- [ ] Two-finger pinch against `touch-action` is not tested on a device; `adb input` cannot send it

Known limits: any element with an id and a `resize` value gets a grip, because blinkless does not export `overflow`; each resize drag step redraws the page.

## Related issues

Needs chinmay-sawant/blinkless#82, merged as cbf66f4.

## Diff stat by extension

| Extension | Files | Insertions | Deletions |
| --- | ---: | ---: | ---: |
| `.go` | 29 | 1465 | 7 |
| `.mod` | 1 | 1 | 1 |
| `.sum` | 1 | 2 | 2 |
| **Total** | **31** | **1468** | **10** |
