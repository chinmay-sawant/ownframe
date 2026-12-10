## Summary

Add the four example lanes that went missing when the engine-backed spring features merged (Margin, Padding, Siblings and Gradient in `examples/springs`), and fix the DevTools dock X key, which a click could not close.

---

## Motivation / context

- PR #149 merged margin and padding springs, layout springs on several elements in one container, and color springs on gradient and image text. The springs example had no lane for any of them, so only tests covered them.
- Documentation: [documentation/springs.md](../../documentation/springs.md), [examples/readme.md](../../examples/readme.md).

- The dock bug was found while checking the animations example in a real window: a click on the X key of the DevTools dock did nothing and the cursor turned into the vertical-scroll arrow.

---

## Changes

### Example (`examples/springs`)

- Four narrower lanes at the right of the All together, Width, Height and Color rows, so the page stays 640 x 980: **Siblings** (two sprung bars in one container grow in one pass), **Margin** (a bar's left margin springs and pushes its marker), **Padding** (a box's left and right padding spring and push its marker) and **Gradient** (text painted with `fill-image` cross-fades toward pink with `TextColorTo`).
- `-play` accepts `margin`, `padding`, `siblings` and `gradient`. The new lanes are in the hidden-panel overlap test.
- Margin, padding and siblings stay in normal flow, like the width lane, because the engine cannot lay out again an element inside an absolute box.

### Window (`internal/window/scrollbar.go`)

- `scrollbarGrab` tested only `x >= viewW-thick`, with no upper bound. With the dock open the viewport ends where the dock starts, so the whole dock counted as the scrollbar column. At scroll 0 the thumb spans the header height, so a press on the X became a thumb grab.
- Both scrollbar columns now end at the viewport edge (the horizontal bar had the same missing bound on y).
- `TestScrollbarGrabStopsAtTheDock` presses the X on a page tall enough to have a thumb. It fails without the bound.

### Tests

- `layout_lanes_test.go`: the margin bar moves and its marker follows, then returns; the padding box grows and its marker follows, then returns; both siblings hold their sizes with no error and the second reflows behind the first; the gradient text shows blue at rest, none at mix 1, and blue again after the second click.

### Docs

- `documentation/springs.md`: the example description, the `-play` lane list, and the property table, which still said margin and padding were not built.
- `examples/readme.md`: the springs row.

---

## Impact

| Area | Impact |
|------|--------|
| **Performance** | None. Four more lanes on the example page. |
| **Behavior / correctness** | A press inside the DevTools dock is no longer taken as a page scrollbar grab. Page scrollbars behave as before. |
| **API / CLI** | The example's `-play` flag accepts four more lane names. |
| **Dependencies** | None. |

---

## Breaking changes / migration

| Item | Migration |
|------|-----------|
| None | - |

---

## Library freeze (until Page wrap)

- [x] No new `type X =` at the module root
- [x] No new `func (p *Page)` on `internal/page`
- [x] No new example `ownframe/internal/` imports (`make internal-import-check` is clean)
- [x] No new example that resembles Telegram, Teams, Spotify, or Wispr

## Test plan

- [x] `go test` for `examples/springs/...`, and the new lane tests at `-count=3`
- [x] `go vet -p 1 ./examples/springs` and `golangci-lint` on `examples/springs` (0 issues)
- [x] `make docs-check examples-check`
- [x] Served with `-web` and read `/frame.png` at rest and after clicking all four lanes: both sibling bars grow, the margin bar moves right with its marker, the padding box grows, and the gradient text turns pink
- [x] A real Windows window on a 1080p display, captured with `PrintWindow`: `-play siblings,margin,padding,gradient,height,lean,tint` settles with every lane in its moved pose
- [x] The animations example in a real Windows window and in WSL (`xdotool` click, `import -window` capture): before the fix the click on the dock X leaves the dock open; after it the dock closes and the page reflows to full width
- [x] `go test ./internal/window` (new test fails without the fix) and `golangci-lint` on `internal/window` and `examples/springs`: 0 issues
- [ ] Mid-motion frames of the new lanes were not captured: the motion had finished before the first capture
- [ ] macOS and a real Linux GPU
- [ ] `make test`, `make lint`, `make graphics-check` (left to CI)

---

## Related issues

- Follows #73 (closed) and PR #149

---

## PR metadata checklist (author)

- [ ] Self-assigned (`--assignee @me`)
- [ ] Labels applied
- [x] Filled body committed under `plans/PR/pr-spring-example-lanes.md`

---

## Follow-ups (out of scope)

- Find out why `/debug/frame.png` returns blank frames under rapid polling, and why `examples/animations` returns a blank frame on a single fetch even before these changes. Real window captures of both are fine.
- A keyframes lane for margin and padding in the CSS section, for comparison.

---

## Diff stat by extension

| Extension | Files | Insertions | Deletions |
| --- | ---: | ---: | ---: |
| `.go` | 6 | 239 | 32 |
| `.html` | 1 | 23 | 0 |
| `.md` | 2 | 10 | 4 |
| **Total** | **9** | **272** | **36** |

The PR body file is not counted.
