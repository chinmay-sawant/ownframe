## Summary

`Springs.TextColorTo` now mixes text that is painted with a gradient or an image (`fill-image`). Until now that paint stayed as laid out and only the flat fallback color moved. The mix is a cross-fade of the painted pixels toward the tint, done where the painter draws the image, so no gradient stops are needed and no relayout runs.

**This branch does not build against the pinned blinkless.** It needs an engine change that is not merged or released: `Op.SetTextFillTint` and `Op.TextFillTint`, on blinkless branch `proto/text-fill-stops`. Do not merge it until blinkless ships that change and `go.mod` and `examples/go.mod` pin the release.

---

## Motivation / context

- Issue #73 asks for spring motion across animatable properties. The color PRs (#146, #147, #148) left gradient and image text out: the display list gives that paint as an encoded image on the text run (`TextFillImage`), already rendered, with no stops or image source to mix. They concluded it needed engine support.
- The smallest engine support is not stops. A host can already see the image and the glyph mask. What it lacks is a per-op place to put "mix this image toward a color by this much". Stops would need a re-render per frame; a tint costs a color scale and one extra draw.
- Documentation: [documentation/springs.md](../../documentation/springs.md), "Colors" and "Limits".

---

## Changes

### blinkless (separate repo, not in this diff)

Branch `proto/text-fill-stops`, cut from `v0.1.15`.

- `Op.SetTextFillTint(r, g, b, mix)` writes four numbers on the op's own extra payload. A mix of 0, or a value that is not finite, clears it. Values clamp to 0..1.
- `Op.TextFillTint()` reads them back. The tint is part of `Op.SameExtra`, so a host's change detection sees it.
- The image bytes are shared by every run of a gradient group and stay untouched. A test shows a write reaches one op only, and that rewriting a tint allocates nothing.
- `TextStrokeFillImage` (the `-webkit-text-stroke` outline image) is not tinted.

### Replay (screen path)

- `internal/replay/text_fill.go`: a fill layer with a tint draws its image scaled by `1 - mix`, applies the glyph mask as before, then adds `mix * tint * alpha` with one solid draw whose blend is "source times destination alpha, added". The result is the premultiplied cross-fade `(1 - mix) * paint + mix * tint * alpha`, exactly, with no scratch image beyond what a gradient run already used. A 1 by 1 white image is made once per renderer for that draw and dropped by `flush`.
- `internal/replay/text_fill_cache.go`: a tinted run skips the composed-run cache. The tint changes every frame while a spring runs, so caching would bake, store and evict a run per step. It paints through the scratch pool instead and uses the cache again at mix 0.
- `internal/replay/chunk_plan.go`: `sigTextFill` folds the tint, so a retained chunk or layer cache does not serve a stale picture.

### Software painter

- `internal/bitmap/text_fill.go`: the same mix on the scaled gradient pixels before the glyph alpha is applied. This is the path `Probe().PNG()` takes.

### Spring

- `internal/frame/spring_color.go`: binding the text ink family records which runs carry a gradient image (`colorOps.fill`). `writeColors` also writes `SetTextFillTint(tint, clamp(mix))` on those runs. The flat color keeps mixing as before, so the base-color and rebind rules are unchanged, and a run with no gradient is untouched. At mix 0 the tint is cleared and the spring releases as before.
- A retarget to another tint while the mix is away from 0 uses the existing hidden blend spring, so the tint color blends instead of jumping, the same as the flat families.
- `spring.go`, `documentation/springs.md`: `TextColorTo` comment, the Colors bullet and a Limits section.

---

## Impact

| Area | Impact |
|------|--------|
| **Performance** | Not benchmarked. A tinted gradient run costs one extra solid draw and loses the composed-run cache for the frames it is tinted. Spring steps still allocate nothing (`TestSpringSetGradientTextStepAllocatesNothing`). |
| **Memory** | Not measured. One 1 by 1 image per renderer once a run is tinted. |
| **Behavior / correctness** | `TextColorTo` on gradient or image text now changes its picture, where before it did not. The middle of a spring is a cross-fade of gradient and tint, not a recolored gradient. Only the glyph fill mixes. |
| **API / CLI** | No change to the `ownframe` API. New blinkless methods `SetTextFillTint` and `TextFillTint`. |
| **Dependencies** | Needs an unreleased blinkless change (see Summary). `go.mod` and `examples/go.mod` are not bumped. |
| **Binary size / build time** | Not measured. |

---

## Breaking changes / migration

None for ownframe users. Anyone who read "gradient text keeps its paint" as a guarantee gets a color change on `TextColorTo` now.

---

## Library freeze (until Page wrap)

- [x] No new `type X =` at the module root except documented re-exports
- [x] No new `func (p *Page)` on `internal/page`
- [x] No new example `ownframe/internal/` imports
- [x] No synonym names
- [x] No new exported ownframe API
- [x] No new `panic`
- [x] No new example

## Test plan

Run against a scratch `go.work` that uses this tree and the blinkless worktree, because the committed `go.work` and `go.mod` still point at `v0.1.15`.

- [x] blinkless `internal/layout`: `TextFillTint` tests, plus `TextFill` and `TestOpSizePacked` (the hot op record stays 256 bytes)
- [x] `go test -count=1 ./internal/frame`, including the new gradient text tests: mix and return, flat run untouched, fallback base kept, redraw, two rebinds, overshoot, reduced motion, retint blend, damage, zero allocations per step
- [x] `go test -count=1 -run 'Spring|Color' .`, including the new root tests that read `Probe().PNG()`: the headline turns green at full mix, restoring gives back the same picture byte for byte, and a redraw keeps the mix
- [x] `internal/bitmap`: pixels at mix 0 match the untinted paint, at mix 1 are green, at mix 0.5 are the mean
- [x] `internal/replay`: `TestSigOpSeesTextFillTint`
- [x] `TestGPUTextFillTint`, run once under `xvfb-run` with `OWNFRAME_REPLAY_GPU_TEST=1` (software GL). It paints the same paragraph at mix 0, 0.5 and 1 through the replay painter and checks the pixels. The test is added to `scripts/check-graphics.sh` and `scripts/test_graphics_gate.py`.
- [x] `gofmt` and `go vet` on the edited packages
- [x] `make docs-check plans-check internal-import-check`
- [ ] A real window frame of gradient text under a spring (not run; only the Xvfb software-GL pixel test)
- [ ] `golangci-lint` (not run)
- [ ] `make test`, `make lint`, `make test-race`, `make graphics-check` (not run; left to CI)
- [ ] Windows, macOS, Wayland and a real Linux GPU (not run)
- [ ] Rotated, projected or transformed gradient text under a tint: the code shares one path with the plain case, but no test covers it
- [ ] Benchmarks

### Commands

```sh
GOWORK=<scratch go.work> go test -count=1 ./internal/frame ./internal/bitmap
GOWORK=<scratch go.work> go test -count=1 -run 'Spring|Color' .
OWNFRAME_REPLAY_GPU_TEST=1 xvfb-run -a <replay.test> -test.run TestGPUTextFillTint
make docs-check plans-check internal-import-check
```

---

## Screenshots / sample output

Not attached.

---

## Related issues

- Relates to #73

---

## PR metadata checklist (author)

- [ ] Self-assigned (`--assignee @me`)
- [ ] Labels applied
- [x] Related issues filled with real ticket IDs
- [x] Filled body committed under `plans/PR/pr-spring-gradient-text.md`

No PR is open for this branch.

---

## Follow-ups (out of scope)

- Land and release the blinkless change, then bump `go.mod` and `examples/go.mod` together.
- Mix the `stroke-image` outline (`TextStrokeFillImage`) the same way, with its own tint.
- Recolor by stops instead of a cross-fade, if a spring should keep the gradient's shape while it changes hue. That needs the engine to expose kind, angle and stops, and a re-render per step.
- A gradient text lane in `examples/springs`.

---

## Diff stat by extension

Counts for this repo only; the blinkless branch is separate.

| Extension | Files | Insertions | Deletions |
| --- | ---: | ---: | ---: |
| `.go` | 11 | 917 | 8 |
| `.md` | 2 | 170 | 4 |
| `.py` | 1 | 1 | 0 |
| `.sh` | 1 | 1 | 0 |
| **Total** | **15** | **1089** | **12** |
