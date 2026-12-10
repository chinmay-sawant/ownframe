## Summary

Retargeting a color spring to a different tint no longer jumps, the springs example gets two CSS lanes to compare against the spring lanes, and a stale-size bug in the layout springs is fixed along with the two tests that exposed it as flaky. This PR combines two branches (`feature/issue-73-spring-color-blend`, `feature/issue-73-spring-examples`) so their shared files merge once.

---

## Motivation / context

- Issue #73 asks for spring motion across animatable properties. PR #146 shipped color springs and listed two limits: a retarget to another tint changed the tint at once, and the CSS section had no skew lane to compare against. PR #147 shipped the height spring.
- Documentation: [documentation/springs.md](../../documentation/springs.md), "Colors".
- Per-branch descriptions are kept as [pr-spring-color-blend.md](pr-spring-color-blend.md) and [pr-spring-examples.md](pr-spring-examples.md).

---

## Changes

### Color blend

- `internal/frame/spring_color.go`: each color family holds a `from` and a `to` tint and a hidden blend spring that runs 0 to 1 on a tint change. The painted color is `declared + (lerp(from, to, blend) - declared) * mix`. At blend 0 the painted color is what it was before the retarget, and the mix spring is untouched, so its velocity carries over. A retarget mid-blend starts from the tint in force. With the mix below a thousandth the tint changes at once, and reduced motion snaps it.
- A step allocates nothing, with a blend in flight (tested). Rebinds keep the declared color and leave a running blend alone (tested twice).
- Gradient and image text is still not supported. The display list gives that paint as an encoded image with no stops to mix, so it needs engine support. `springs.md` says why.

### Example

- `examples/springs`: a CSS Skew lane (`skewX` keyframes on the same bar as the spring lane) and a CSS Overshoot lane (`cubic-bezier(0.34, 1.56, 0.64, 1)`) to set beside the Bouncy ball. Spacing in the CSS section is tighter so the last lane stays above the hidden sheet. Tests: both lanes in the bind and layout tests, a CSS skew picture test, and an overshoot test.

### Layout spring fix (found while integrating)

- `TestSpringLayoutOnTwoSiblingsReportsTheSharedContainer` and `TestSpringWidthAndHeightShareOneRelayoutAndKeepEachOther`, both from PR #147, failed about one run in ten on `master` and on every branch. The first exposed a real bug: when two sprung siblings conflict, the one the page puts back kept its recorded applied size, so retargeting it alone to the same value sent nothing and it stayed at its declared size. Which one is put back depends on which was laid out last, hence the flake.
- `internal/frame/spring_layout.go`: the put-back size is marked not applied, so the next target sends it again.
- The siblings test now tries each element as the one that stays, so it fails every time without the fix instead of one run in fourteen. The other test compared relayout counts of two timed runs; it now checks that one run's relayouts do not exceed its own steps, which is the sharing claim without the wall clock.

---

## Impact

| Area | Impact |
|------|--------|
| **Performance** | Not benchmarked. One extra spring step per color family while a tint blends. No relayout from color. |
| **Memory** | Not measured. One spring value and two tints per color family of a tracked element. |
| **Behavior / correctness** | A retarget to another tint blends instead of jumping. A layout spring that the page put back now applies again when retargeted to the same value. No change without the new calls. |
| **API / CLI** | None. |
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
- [x] No new exported API
- [x] Library code panics only for invariants; there is no new `panic`
- [x] No new example that resembles Telegram, Teams, Spotify, or Wispr

## Test plan

- [x] `go test` for `internal/frame`, `internal/page`, the root package and `examples/springs/...`. The root `TestNoUnauthorizedPageTestingCalls` was skipped locally because agent worktrees under `.claude/worktrees/` sit inside the repo and trip its scan; CI has no such directories.
- [x] The two flaky tests, 60 runs together, no failure. The siblings test fails on every run with the fix reverted.
- [x] `gofmt` and `go vet` on the edited packages
- [x] `make docs-check examples-check plans-check internal-import-check`
- [ ] A real window or `-web` frame of the new CSS lanes and of a color blend (not run; picture tests only)
- [ ] `golangci-lint`, `make lint`, `make test-race`, `make graphics-check` (left to CI)
- [ ] The new overshoot and skew example tests use the wall clock, so they could flake on a loaded runner

### Commands

```sh
go test -p 1 ./internal/frame ./internal/page ./examples/springs/...
go test -skip TestNoUnauthorizedPageTestingCalls .
make docs-check examples-check plans-check internal-import-check
```

---

## Screenshots / sample output

Not attached.

---

## Related issues

- Relates to #73 (partial)
- Margin and padding springs are parked on https://github.com/chinmay-sawant/blinkless/issues/68

---

## PR metadata checklist (author)

- [x] Self-assigned (`--assignee @me`)
- [x] Labels applied
- [x] Related issues filled with real ticket IDs
- [x] Filled body committed under `plans/PR/pr-spring-color-blend-examples.md`

---

## Follow-ups (out of scope)

- Margin and padding springs, once blinkless exposes computed margin and padding per box.
- Two layout springs in one container, which needs the engine to relayout more than one element per call.
- Color springs on gradient or image text.
- Spring toggle and drawer demos in other examples (`examples/states` does not exist on `master`; `examples/animations` is CSS-only with a fixed 33-card test).
- A real-window run of the new lanes on Windows, macOS and a Linux GPU.

---

## Diff stat by extension

| Extension | Files | Insertions | Deletions |
| --- | ---: | ---: | ---: |
| `.go` | 12 | 446 | 53 |
| `.html` | 1 | 30 | 5 |
| `.md` | 5 | 352 | 5 |
| **Total** | **18** | **828** | **63** |
