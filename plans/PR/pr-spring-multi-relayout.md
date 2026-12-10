## Summary

Let layout springs on two or more elements of one container hold their sizes at once. The spring set now sends every sprung size to the engine in one relayout per frame, through a new multi-element engine call, instead of one relayout per element. `Springs.Err()` no longer reports a shared container; it keeps reporting what the engine still refuses.

**This is a prototype and it depends on an unmerged blinkless change.** It does not build against the blinkless version `go.mod` pins (v0.1.15). See "Dependency" below.

---

## Motivation / context

- PR #147 shipped the height spring and recorded the limit: the engine's one-element relayout starts from the declared page and keeps no override between calls, so relaying out element B puts element A back at its declared size. Two sprung siblings could not both hold. The set detected it, reported `errSharedContainer` through `Springs.Err()`, and settled.
- The follow-up lists in PR #147 and the color blend PR both name this as needing engine support.
- Documentation: [documentation/springs.md](../../documentation/springs.md), "Width and height".

---

## Dependency

- blinkless branch `proto/multi-element-relayout`, one commit on top of v0.1.15 (`6bc62dc`), adds `layout.RelayoutElementsWithOverrides(ctx, doc, prev, overrides, options) (*Display, error)` and `layout.ErrPartialRelayout`. The branch is not pushed or released.
- It applies the overrides of every named element to the cascade together, then places the containing block once. Elements are grouped by the block a one-element patch would re-place; a block nested in another group's block joins that group, and blocks that do not nest are patched one after the other. Targets and override values are validated before the first block is built.
- Until a blinkless release carries it, this branch compiles only in a workspace that `use`s that blinkless checkout. The committed `go.work` and both `go.mod` files are unchanged. Merging needs a blinkless tag first, then a bump of the pin in `go.mod` and `examples/go.mod` together.

---

## Changes

### Springs

- `internal/frame/spring_layout.go`: `applyLayout` builds one batch per frame and makes one `SetElementsOverrides` call. The batch is every element with a changed size plus every element whose earlier sprung size the page still holds. The held ones must be sent again because the engine keeps no override between calls.
- `errSharedContainer`, `noteSharedContainer` and the per-dimension `held` field are gone. They only existed to detect the old limit.
- `SpringLayoutHost` now requires `SetElementsOverrides(ctx, []motion.LayoutRequest) (bool, error)` in place of `SetElementOverrides`. `*page.Page` is the only implementer.
- On an engine error the set drops the pending sizes of the whole batch and marks them unsent, so the next target sends every size again. `Err()` carries the error until then, the same as before.
- `Stats().Relayouts` is one per frame that moved a size, not one per element. The first-use calibration pass for padding and border still costs one extra relayout, once, now for the batch.

### Page

- `internal/page/element_overrides.go`: `SetElementsOverrides`, the batch form of `SetElementOverrides`. Same retained-state debt on first call. It is internal, so the public `ownframe.Page` is unchanged.
- `internal/page/motion_wire.go`: `applyLayoutRequests` calls the engine once and adopts the display. When the engine reports `ErrPartialRelayout` the page still adopts the patched display and returns the error, so it never keeps a picture that disagrees with the retained layout.
- `internal/render/relayout_element.go`: panic-recovering wrapper for the new engine call.
- The CSS `width` and `height` animation driver (`applyLayout` in `motion_wire.go`) is not changed. It still relays out one element per request, so two CSS-animated siblings in one container have the same limit the springs had.

### Tests and docs

- Root tests (`spring_layout_siblings_test.go`): two siblings hold both widths and the third reflows after both; a settled sibling keeps its size while the other moves and when it moves back; a width spring and a height spring on different siblings; separate containers. `TestSpringLayoutOnTwoSiblingsReportsTheSharedContainer` is replaced by `TestSpringLayoutOnTwoSiblingsHoldsBoth`.
- `internal/page` tests: two siblings hold through one `SetElementsOverrides` call, and a refused batch leaves the display and the box sizes alone.
- `documentation/springs.md`: the one-sprung-element-per-container limit is replaced by what holds now, the cost of sending held sizes every frame, and the one remaining way to be refused (a size that resizes its own container).

---

## Impact

| Area | Impact |
|------|--------|
| **Performance** | Not benchmarked. A frame that moves any layout spring now also relays out the blocks of every other element whose sprung size is held, in any container. A page with many settled layout springs pays for all of them each frame one of them moves. Springs back at rest are dropped and are not sent. A filter that sends only the held elements inside the moving elements' blocks would cut this; it needs the engine to say which block it re-places. |
| **Memory** | Not measured. The set keeps two reused slices. |
| **Behavior / correctness** | Two layout springs in one container now hold both sizes. `Err()` is no longer set for that case. Nothing else changes for paint springs. |
| **API / CLI** | No change to the public API. `SpringLayoutHost` is in an internal package. |
| **Dependencies** | Needs the unmerged blinkless change above. |
| **Binary size / build time** | Not measured. |

---

## Breaking changes / migration

None for library users. Code that read `Springs.Err()` to detect a shared container no longer sees it.

---

## Library freeze (until Page wrap)

- [x] No new `type X =` at the module root
- [x] No new `func (p *Page)` on `internal/page` added to grow `ownframe.Page` (`SetElementsOverrides` is not delegated)
- [x] No new example `ownframe/internal/` imports
- [x] No synonym names
- [x] No new `panic`
- [x] `context.Context` is the first parameter where a function does I/O

## Test plan

Run in a scratch workspace that `use`s this checkout, `./examples` and the blinkless worktree, with `GOWORK` pointing at it. The committed `go.work` was not edited.

- [x] `go test -count=1 -run 'Spring' .`
- [x] `go test -count=1 ./internal/frame ./internal/page`
- [x] The new siblings tests with `-count=20`
- [x] blinkless: `go test -count=20 -run RelayoutElementsWithOverrides ./layout` and `go test -run 'Override|Relayout' ./layout ./internal/layout`
- [x] `gofmt -l` and `go vet` on the edited packages
- [x] `make docs-check plans-check internal-import-check`
- [ ] `go test ./examples/springs/...` (not run)
- [ ] A real window or `-web` frame of two sprung siblings (not run; headless tests only)
- [ ] blinkless `make test`, `make golden` and `make lint` (not run; only the layout packages above)
- [ ] ownframe `make test`, `make test-race`, `make lint`, `make graphics-check` (not run)
- [ ] Any benchmark, including the cost of sending held sizes (not run)
- [ ] An engine failure after one block was already patched through the page (`ErrPartialRelayout` is tested in blinkless; the page path that adopts the partial display has no test)
- [ ] Windows, macOS and a real Linux GPU

### Commands

```sh
GOWORK=<scratch go.work> go test -count=1 -run 'Spring' .
GOWORK=<scratch go.work> go test -count=1 ./internal/frame ./internal/page
make docs-check plans-check internal-import-check
```

---

## Screenshots / sample output

Not attached.

---

## Related issues

- Relates to #73 (partial: margin and the other layout properties remain open)

---

## PR metadata checklist (author)

- [ ] Self-assigned (`--assignee @me`)
- [ ] Labels applied
- [x] Related issues filled with real ticket IDs
- [x] Filled body committed under `plans/PR/pr-spring-multi-relayout.md`

---

## Follow-ups (out of scope)

- Land the blinkless change, tag it, then bump the pin in `go.mod` and `examples/go.mod` together.
- Send held sizes only for blocks a moving element touches.
- Use the batch call in the CSS `width` and `height` animation driver, so two CSS-animated siblings hold too.
- A page test for the partial-patch path.
