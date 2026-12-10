## Summary

Add two CSS lanes to the plain `@keyframes` section of the springs example: a skew lane that matches the Skew spring lane, and a `cubic-bezier` overshoot lane to set beside the Bouncy ball. No library code changes.

---

## Motivation / context

- Issue #73 lists example work. PR #146 shipped the Skew spring lane, and the CSS section had no skew lane to compare it with.
- The issue also asks for a side-by-side of `cubic-bezier` overshoot and a velocity-preserving spring. The springs example had keyframe lanes but none with an overshooting curve.
- Documentation: [documentation/springs.md](../../documentation/springs.md), [examples/readme.md](../../examples/readme.md).

---

## Changes

### Example

- `examples/springs/springs/springs.html`: a Skew lane (`skewX(35deg)` keyframes on the same 44 x 20 bar as the spring lane) and an Overshoot lane (`translateX` keyframes with `cubic-bezier(0.34, 1.56, 0.64, 1)`). The engine supports `skewX` in `@keyframes`, so nothing is faked.
- Page height: the extra cells would have pushed the last CSS row under the hidden sheet. The rule margin, sub-heading padding, cell padding and cell height (40 to 34 px) are tighter. The last CSS lane now ends at y = 841 and the sheet starts at 852.
- `examples/springs/springs/springs.go`: the click handler routes the two new lanes to the CSS toggle.

### Tests

- `css_lanes_test.go`: both lanes join the bind-without-gaps test, and a new test samples the Overshoot bar while the keyframes run and checks it passes its rest pose by more than 3%.
- `visual_test.go`: the CSS skew bar leans in the picture the same way the spring bar does.
- `springs_test.go`: both lane ids join `controlIDs`, so the hidden-panel and above-the-sheet tests cover them.

### Docs

- `documentation/springs.md` and `examples/readme.md`: one clause each naming the new lanes.

---

## Impact

| Area | Impact |
|------|--------|
| **Performance** | Not measured. Two more keyframe bindings on the example page. |
| **Memory** | Not measured. |
| **Behavior / correctness** | None for the library. The CSS cell rows are 6 px tighter, so the keyframe lanes sit a little closer together. |
| **API / CLI** | None. |
| **Dependencies** | None. |
| **Binary size / build time** | Not measured. |

---

## Breaking changes / migration

None.

---

## Library freeze (until Page wrap)

- [x] No new `type X =` at the module root
- [x] No new `func (p *Page)` on `internal/page`
- [x] No new example `ownframe/internal/` imports
- [x] No synonym names
- [x] No new exported API
- [x] No new example that resembles Telegram, Teams, Spotify, or Wispr

## Test plan

- [x] `go test -count=1 -p 1 ./examples/springs/...`
- [x] `gofmt -l` and `go vet -p 1 ./examples/springs`
- [x] `make docs-check examples-check plans-check internal-import-check`
- [ ] A real window or `-web` frame of the two lanes (not run; only the picture and display-list tests above)
- [ ] `golangci-lint` (not run locally)
- [ ] `make test`, `make lint`, `make test-race`, `make graphics-check` (left to CI)
- [ ] Windows, macOS, WSLg and a real Linux GPU were not run

The Overshoot test and the CSS skew picture test read wall-clock time (a sleep and a tick), so a heavily loaded CI runner could make them late. They have wide margins but were not run under load.

### Commands

```sh
go test -count=1 -p 1 ./examples/springs/...
make docs-check examples-check plans-check internal-import-check
```

---

## Screenshots / sample output

Not attached.

---

## Related issues

- Relates to #73 (partial: example items below remain open)

---

## PR metadata checklist (author)

- [ ] Self-assigned (`--assignee @me`)
- [ ] Labels applied
- [x] Related issues filled with real ticket IDs
- [x] Filled body committed under `plans/PR/pr-spring-examples.md`

---

## Follow-ups (out of scope)

- A spring toggle in `examples/states`: that directory does not exist on master, although issue #73 names it. It needs a decision on where the example lives.
- A drawer, sidebar and draggable card or modal in `examples/animations`: the example is a 33-card CSS-only gallery whose README, audit and tests state it registers no tick and has exactly 33 cards. Adding springs would change that contract, so it is not a small edit. The springs example already has a drawer, a bottom sheet and a toggle.
- An in-gallery `cubic-bezier` versus spring card in `examples/animations`, for the same reason. The Overshoot lane here sits in the springs example instead.
- An optional ChadCN-style hover or button demo: not started.
- A real-window run of the two new lanes.
