## Summary

Add skew and color springs to `ownframe.Springs`: `SkewTo` shears an element, and `BackgroundTo`, `TextColorTo` and `BorderColorTo` spring its own fill, text and border toward a tint. Both write only retained paint, so neither relayouts, and a retarget keeps its velocity like the existing properties. The springs example gets a Skew lane and a Color lane.

---

## Motivation / context

- Issue #73 asks for spring motion across animatable properties. PR #145 shipped six (X, Y, scale, opacity, rotation, width) and listed color and skew as follow-ups.
- Documentation: [documentation/springs.md](../../documentation/springs.md), including the new Colors section.

---

## Changes

### Skew

- `internal/frame`: `SpringSkewX` and `SpringSkewY` channels in degrees, composed after scale about the painted center. Angles clamp to 89 so the shear stays finite.
- `ownframe`: `SpringSkewX`, `SpringSkewY` and `Springs.SkewTo`.

### Color

- `internal/frame/spring_color.go`: `SpringBackground`, `SpringColor` and `SpringBorder` channels. Each is a mix from 0 (declared color) to 1 (tint). The ops a family writes come from `motion.Select` with the fill, ink and stroke kinds, the same sets a CSS color transition writes, so a child's fill and a parent's text stay untouched.
- A rebind compares each op to what the set last wrote, so a width relayout or redraw does not read the mixed color back as the declared one. A test rebinds twice and fails if that breaks.
- `ownframe`: `BackgroundTo`, `TextColorTo`, `BorderColorTo` (take a `color.Color`, alpha divided out of the premultiplied value) and `RestoreColors`.

### Example and docs

- `examples/springs`: a Skew lane and a Color lane. Row padding is tighter and the window is 980 px tall so both fit above the hidden sheet. A `-play` flag starts named lanes at launch, like `-move`, so a picture or frame-rate run needs no input.
- `documentation/springs.md`: property table, a Colors section and the property groups. One new snippet is registered in `documentation/snippets.json`.

---

## Impact

| Area | Impact |
|------|--------|
| **Performance** | Not benchmarked. A color or skew step writes retained ops in place, and a test checks that a step with both allocates nothing. `Stats().Relayouts` stays 0. |
| **Memory** | Not measured. An element holds one pointer and two color slices per color family it uses, and is released once it is back at its declared colors. |
| **Behavior / correctness** | No change without the new calls. Retargeting to a different tint while the mix is away from 0 changes the tint at once, so the color jumps; this is documented. Text painted with a gradient or an image keeps that paint. |
| **API / CLI** | New exported `SpringProperty` values and `Springs` methods. No change to `ownframe.Page`. |
| **Dependencies** | None. |
| **Binary size / build time** | Not measured. |

---

## Breaking changes / migration

| Item | Migration |
|------|-----------|
| None | - |

---

## Library freeze (until Page wrap)

- [x] No new `type X =` at the module root except documented re-exports
- [x] No new `func (p *Page)` on `internal/page`
- [x] No new example `ownframe/internal/` imports (`make internal-import-check` is clean)
- [x] No synonym names
- [x] New exported methods return named types in package `ownframe`
- [x] Library code panics only for invariants; there is no new `panic`
- [x] `context.Context` is the first parameter where a function does I/O; the new functions do none
- [x] No new example that resembles Telegram, Teams, Spotify, or Wispr

## Test plan

- [x] `go test` for `internal/frame` (all), the root spring tests and `examples/springs/...`
- [x] `golangci-lint` v2.15.0 on `.`, `./internal/frame/...` and `examples/springs`
- [x] `make docs-check examples-check plans-check internal-import-check`
- [x] Real picture: served the example with `-web` and read `/frame.png` before and after clicking the Skew and Color lanes. The bar is sheared and the chip's fill, text and border move to the tint.
- [x] Picture tests in `examples/springs`: pixels of the chip fill, border and text, and of the bar's leaning corners, before, after and after returning
- [x] Windows window (`-tags ownframe_debug`, `-play lean,tint`): 22 `/debug/frame.png` frames over 1.5 s and a settled frame. The chip overshoots the tint and settles on amber, the bar's leaning edge eases back to its rest, and `/debug/state` reports `Layouts` 1, `Redraws` 1, an average frame of 0.78 ms, 0 long frames and an idle loop after the springs settle.
- [ ] `make test` (left to CI; not run locally)
- [ ] `make lint` (left to CI; only the parts above were run locally)
- [ ] `make test-race` (left to CI)
- [ ] `make graphics-check` (left to CI; the window and GPU suites were not run, and a skewed text run was not checked in the GPU replay)
- [ ] The Windows capture began after the trip had started, so it shows the tail of the motion, not the first frames. WSLg and a real Linux GPU were not run for these lanes

### Commands

```sh
go test -p 1 ./internal/frame ./examples/springs/...
go test -run 'Spring' .
make docs-check examples-check plans-check internal-import-check
```

---

## Screenshots / sample output

`-web` frames of the example after clicking the Skew lane and the Color lane: the bar leans about 35 degrees, and the chip's fill goes amber, its text near black and its border dark amber. Not attached.

---

## Related issues

- Relates to #73 (partial: height and other layout springs remain open)

---

## PR metadata checklist (author)

- [x] Self-assigned (`--assignee @me`)
- [x] Labels applied
- [x] Related issues filled with real ticket IDs
- [x] Filled body committed under `plans/PR/pr-spring-color-skew.md`

---

## Follow-ups (out of scope)

- Springs for `height`, `margin` and the other layout properties, through the width relayout path.
- Blending to a new tint without a jump while the mix is away from 0.
- Color springs on text painted with a gradient or an image.
- A CSS skew lane in the keyframes section for comparison.
- macOS and a real Linux GPU for these lanes, and a Windows run that captures the first frames of the trip.

---

## Diff stat by extension

| Extension | Files | Insertions | Deletions |
| --- | ---: | ---: | ---: |
| `.go` | 14 | 1086 | 15 |
| `.html` | 1 | 15 | 2 |
| `.json` | 1 | 11 | 0 |
| `.md` | 3 | 189 | 16 |
| **Total** | **19** | **1301** | **33** |
