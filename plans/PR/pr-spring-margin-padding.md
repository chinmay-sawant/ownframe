## Summary

Add margin and padding springs to `ownframe.Springs`: eight per-side properties, plus `MarginTo` and `PaddingTo` for all four sides at once. They are layout channels, so they reuse the shared one-element relayout: an element that springs width, height, margin and padding costs one relayout per frame.

**This is a prototype and it does not build against a released blinkless.** It reads `layout.Box.Margin` and `layout.Box.Padding`, which exist only on the unmerged blinkless branch `proto/box-margin-padding` (chinmay-sawant/blinkless#68). `go.mod` still pins blinkless v0.1.15, so this branch needs that change released and the pin bumped (root `go.mod` and `examples/go.mod` together) before it can merge.

---

## Motivation / context

- Issue #73 asks for spring motion across animatable properties. PR #145 shipped width, #146 skew and color, and the height PR listed margin as a follow-up.
- The engine already accepts margin and padding overrides, but ownframe could not read the declared value back: `layout.Box` carried only the border box. A spring sends an absolute value each call (declared plus delta), so it needs the declared value. chinmay-sawant/blinkless#68 asks for it.
- Documentation: [documentation/springs.md](../../documentation/springs.md), new "Margin and padding" section.

---

## Changes

### Channels

- `ownframe`: `SpringMarginTop/Right/Bottom/Left` and `SpringPaddingTop/Right/Bottom/Left`, plus `Springs.MarginTo` and `Springs.PaddingTo` (top, right, bottom, left, the CSS shorthand order).
- **Per side, not one channel for all four.** One uniform channel cannot grow only the bottom padding of an accordion or slide a card in on its left margin. Per side matches the CSS longhands the engine override takes and still gives the uniform case through the two helpers. The request is one list either way, so it costs the same.
- **Margin may go negative**, because CSS allows it and the engine honors it. **Padding is floored at zero**, because CSS forbids negative padding and a spring with overshoot would otherwise ask for an invalid value.

### Shared layout channel

- `internal/frame/spring_layout.go`: the two layout dimensions become ten (width, height, four margin sides, four padding sides). The request builder, dirty tracking, the page call, the shared-container check and `Stats().Relayouts` are the existing ones, indexed over more dimensions. `errSharedContainer` behaves as before and now also covers margin and padding.
- Margin and padding are read from `Box.Margin` and `Box.Padding` when an element is bound or bound again after a redraw. The override sent is declared plus delta, every call.
- `Stats().Relayouts` stays 0 unless a layout channel is used. A test pins it for paint channels on an element that also has padding and a margin.

### Padding and the border-box calibration

Width and height deltas are measured on the border box, and the engine override sets the content size, so the set already measures "chrome" (padding plus border) and subtracts it. A padding spring changes that chrome. The set now records the padding the chrome was measured at and predicts the chrome at the padding each request sets, so the border box stays on the sprung size on every frame, not only at rest.

Whether padding moves the border box depends on `box-sizing`, which the display does not report. The set reads it from the first measurement (padding and no chrome is border-box, chrome is content-box) or, when that says nothing, from the first padding move. A wrong guess costs a second relayout before the frame is drawn, once. A padding spring with no size spring on its axis just does what CSS does.

### Not done

- No example lane. The springs example is unchanged.
- No page-level change: `SetElementOverrides` already passes any property name through.

---

## Impact

| Area | Impact |
|------|--------|
| **Performance** | Not benchmarked. A margin or padding spring costs one element relayout per frame it moves, shared with width and height. Paint springs are unchanged. |
| **Memory** | Not measured. A tracked element holds ten small layout records where it held two, whether or not it uses them. |
| **Behavior / correctness** | `SpringStats` and `Err()` now cover margin and padding. No change for width, height or paint springs. |
| **API / CLI** | New exported `SpringMargin*`, `SpringPadding*`, `Springs.MarginTo`, `Springs.PaddingTo`. No change to `ownframe.Page`. |
| **Dependencies** | **Needs a blinkless release with `Box.Margin` and `Box.Padding`.** Not in v0.1.15. |
| **Binary size / build time** | Not measured. |

---

## Breaking changes / migration

None for users of the existing API. The branch does not compile against blinkless v0.1.15 until the pin is bumped.

---

## Known limits (documented in springs.md)

- An `auto` margin reads as 0, so a spring on that side replaces the `auto` with a length.
- A top margin that collapses through its parent is reported as 0 on the child, so a spring on it builds on 0.
- Spacing is sent as pixels, so `em` stops following the font size while a spring holds the element. A percentage margin or padding is resolved by the engine against the viewport width, not the container, and the spring builds on that.
- Same as width and height: in-flow elements only, one sprung element per container.

---

## Library freeze (until Page wrap)

- [x] No new `type X =` at the module root except documented re-exports
- [x] No new `func (p *Page)` on `internal/page`
- [x] No new example `ownframe/internal/` imports
- [x] No synonym names
- [x] New exported methods return named types in package `ownframe`
- [x] Library code panics only for invariants; there is no new `panic`
- [x] No new function does I/O
- [x] No new example that resembles Telegram, Teams, Spotify, or Wispr

## Test plan

Everything below ran with a scratch `go.work` that adds the blinkless worktree; the committed `go.work` was not edited.

- [x] Root tests in `spring_spacing_test.go`: margin moves the element and reflows siblings, negative margin, delta measured from a declared margin, auto margin, collapsed top margin, padding on a content-box and a border-box element, padding floored at zero, padding under width and height springs holds the border box on every frame, one relayout per frame for width, height, margin and padding together, margin and padding keep each other across calls, shared container reported, survive a redraw, reduced motion, paint channels cost no relayout
- [x] `go test -run Spring .`, `go test ./internal/frame`, `go test ./internal/page`
- [x] `gofmt` and `go vet` on `.` and `./internal/frame`
- [x] `make docs-check plans-check internal-import-check` (with the scratch `go.work`; `docs-check` vets its snippets)
- [ ] `examples/springs` build and tests (not run)
- [ ] A real window or `-web` frame of a margin or padding spring (not run; no example lane exists)
- [ ] `golangci-lint`, `make lint`, `make test`, `make test-race`, `make graphics-check` (not run)
- [ ] Windows, macOS, WSLg and a real Linux GPU (not run)

### Commands

```sh
GOWORK=<scratch go.work with the blinkless worktree> go test -count=1 -run 'Spring' .
GOWORK=<scratch go.work with the blinkless worktree> go test -count=1 ./internal/frame ./internal/page
```

---

## Screenshots / sample output

Not attached.

---

## Related issues

- Relates to #73 (partial: margin and padding; other layout properties remain open)
- Depends on chinmay-sawant/blinkless#68 (`Box.Margin` and `Box.Padding`)

---

## PR metadata checklist (author)

- [ ] Self-assigned (`--assignee @me`)
- [ ] Labels applied
- [x] Related issues filled with real ticket IDs
- [x] Filled body committed under `plans/PR/pr-spring-margin-padding.md`

---

## Follow-ups (out of scope)

- Release blinkless with `Box.Margin` and `Box.Padding`, then bump the pin in `go.mod` and `examples/go.mod`.
- A Margin and Padding lane in `examples/springs`.
- Reading `box-sizing` from the engine, which would remove the one-time guess in the padding calibration.
- Spacing that follows `em` and container percentages instead of being sent as pixels.
