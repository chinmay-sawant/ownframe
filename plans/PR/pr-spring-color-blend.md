## Summary

Retargeting a color spring (`BackgroundTo`, `TextColorTo`, `BorderColorTo`) to a different tint while the mix is away from 0 no longer jumps. The old tint blends into the new one, and the mix spring keeps its position and velocity.

---

## Motivation / context

- Issue #73 asks for spring motion across animatable properties. PR #146 shipped color springs and documented one limit: a retarget to another tint changed the tint at once, so the painted color jumped.
- Documentation: [documentation/springs.md](../../documentation/springs.md), "Colors".

---

## Changes

### Color blend

- `internal/frame/spring_color.go`: each color family holds a `colorTint`: a `from` and `to` tint and a `blend` spring that runs 0 to 1 when the tint changes. The tint in force is `from` blended toward `to` by the clamped blend, and the painted color is still `declared + (tint - declared) * mix`. At blend 0 the painted color is what it was before the retarget, and the mix spring is not touched, so its velocity carries over.
- Why this design: re-expressing the painted color as a mix toward the new tint has no solution when the painted color is off the line from the declared color to the new tint, and restarting the mix from the painted color would lose the declared color that a restore returns to. A second anchor that fades out needs one extra spring per family and no per-op state.
- A retarget mid-blend starts from the tint in force. With the mix below a thousandth the tint is not visible, so it changes at once. Reduced motion snaps the blend.
- The blend is stepped, counted as moving, and reconfigured with the element, so a parked mix still requests frames while the tint blends. A step allocates nothing; a test checks it with a blend in flight.
- Rebind logic is unchanged: it compares ops to what the set last wrote and keeps the declared color. The blend lives on the element, not on the ops, so a rebind in the middle of a blend leaves it running. A test covers two rebinds mid-blend.

### Docs

- `documentation/springs.md`: the jump limit is replaced by the blend rule. The gradient and image text bullet now says why it stays unsupported.
- `spring.go`: `BackgroundTo` comment.

### Text with a gradient or an image (not implemented)

Not supported, and not changed. The display list carries that paint as an encoded image op attached to the text run (`TextFillImage` and `TextStrokeFillImage`, decoded by the replay layer), already rendered by the engine. It holds no gradient stops or image source that a spring could mix, so recoloring it needs either the engine to expose the stops, or a relayout per frame that restyles the gradient, which the layout override path does not carry. This is engine support, so it is left out rather than faked.

---

## Impact

| Area | Impact |
|------|--------|
| **Performance** | Not benchmarked. One extra spring step per color family while a tint blends; none otherwise. No relayout. |
| **Memory** | Not measured. One spring value and two tints per color family of a tracked element. |
| **Behavior / correctness** | A color retarget to a different tint is now continuous. A retarget to the same tint, and any retarget at mix 0, behave as before. |
| **API / CLI** | No signature change. Doc comments only. |
| **Dependencies** | None. |
| **Binary size / build time** | Not measured. |

---

## Breaking changes / migration

None. The only observable change is that a case that jumped now blends.

---

## Library freeze (until Page wrap)

- [x] No new `type X =` at the module root
- [x] No new `func (p *Page)` on `internal/page`
- [x] No new example `ownframe/internal/` imports
- [x] No synonym names
- [x] No new exported API
- [x] No new `panic`

## Test plan

- [x] `go test -count=1 ./internal/frame` (new: no jump on retint mid-flight, parked mix blends and requests frames, retint mid-blend is continuous, retint at mix 0 is immediate, rebind mid-blend keeps the declared color, reduced motion snaps, a blending step allocates nothing)
- [x] `go test -count=1 -run 'Springs' .` (new: root-level retarget keeps the fill and picture unchanged on the call, steps stay small, ends on the new tint, restores the declared color)
- [x] `gofmt -l` and `go vet` on `internal/frame` and the root package
- [x] `make docs-check plans-check internal-import-check`
- [ ] A real window or `-web` frame of a retargeted color (not run; only picture-level and op-level tests)
- [ ] `golangci-lint` and `make lint` (not run locally)
- [ ] `make test`, `make test-race`, `make graphics-check` (left to CI; not run locally)
- [ ] Benchmarks (not run)
- [ ] Windows, macOS and a real Linux GPU were not run

### Commands

```sh
go test -count=1 ./internal/frame
go test -count=1 -run 'Springs' .
make docs-check plans-check internal-import-check
```

---

## Screenshots / sample output

Not attached.

---

## Related issues

- Relates to #73 (partial: gradient and image text color, margin and the other layout properties remain open)

---

## PR metadata checklist (author)

- [ ] Self-assigned (`--assignee @me`)
- [ ] Labels applied
- [x] Related issues filled with real ticket IDs
- [x] Filled body committed under `plans/PR/pr-spring-color-blend.md`

---

## Follow-ups (out of scope)

- Color springs for text painted with a gradient or an image, once the engine exposes the paint stops.
- A real-window run of a retargeted color.
