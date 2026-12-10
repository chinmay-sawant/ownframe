## Summary

Add the four example lanes that went missing when the engine-backed spring features merged: Margin, Padding, Siblings and Gradient in `examples/springs`, with tests, docs, and a real Windows window check.

---

## Motivation / context

- PR #149 merged margin and padding springs, layout springs on several elements in one container, and color springs on gradient and image text. The springs example had no lane for any of them, so only tests covered them.
- Documentation: [documentation/springs.md](../../documentation/springs.md), [examples/readme.md](../../examples/readme.md).

---

## Changes

### Example (`examples/springs`)

- Four narrower lanes at the right of the All together, Width, Height and Color rows, so the page stays 640 x 980: **Siblings** (two sprung bars in one container grow in one pass), **Margin** (a bar's left margin springs and pushes its marker), **Padding** (a box's left and right padding spring and push its marker) and **Gradient** (text painted with `fill-image` cross-fades toward pink with `TextColorTo`).
- `-play` accepts `margin`, `padding`, `siblings` and `gradient`. The new lanes are in the hidden-panel overlap test.
- Margin, padding and siblings stay in normal flow, like the width lane, because the engine cannot lay out again an element inside an absolute box.

### Tests

- `layout_lanes_test.go`: the margin bar moves and its marker follows, then returns; the padding box grows and its marker follows, then returns; both siblings hold their sizes with no error and the second reflows behind the first; the gradient text shows blue at rest, none at mix 1, and blue again after the second click.

### Docs

- `documentation/springs.md`: the example description, the `-play` lane list, and the property table, which still said margin and padding were not built.
- `examples/readme.md`: the springs row.

---

## Impact

| Area | Impact |
|------|--------|
| **Performance** | None for the library. Four more lanes on the example page. |
| **Behavior / correctness** | None. No library code changes. |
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
- [x] A real Windows window (`-tags ownframe_debug`, `-play siblings,margin,padding,gradient,height`): `/debug/frame.png` after 7 s shows all five lanes in their moved pose, and `/debug/state` shows 2 full layouts and 2 redraws against 154 relayouts
- [ ] Mid-motion frames of the new lanes in the Windows window were not captured: a rapid poll of `/debug/frame.png` returned blank frames after the first few, while a single fetch after startup returned the right picture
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

- Find out why `/debug/frame.png` returns blank frames under rapid polling, and why `examples/animations` returns a blank frame on a single fetch even before these changes.
- A keyframes lane for margin and padding in the CSS section, for comparison.

---

## Diff stat by extension

| Extension | Files | Insertions | Deletions |
| --- | ---: | ---: | ---: |
| `.go` | 4 | 204 | 29 |
| `.html` | 1 | 23 | 0 |
| `.md` | 3 | 105 | 4 |
| **Total** | **8** | **332** | **33** |
