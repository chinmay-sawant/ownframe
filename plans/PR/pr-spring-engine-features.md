## Summary

Add the spring features that waited on engine support in blinkless: margin and padding springs, layout springs on several elements in one container, color springs on gradient and image text, plus a small spring toggle example. It is one integration branch for all of them, built on blinkless PR #69 (merged), which carries the three engine changes.

---

## Motivation / context

- Issue #73 (closed) listed these as not done: margin and padding, two layout springs in one container, color on gradient or image text, and a toggle demo. The engine blockers are blinkless#68 and blinkless PR #69.
- The branches were prototyped separately and are merged here so their shared files (`spring_layout.go`, `spring.go`, `springs.md`) resolve once.
- Documentation: [documentation/springs.md](../../documentation/springs.md). Per-piece descriptions: [pr-spring-margin-padding.md](pr-spring-margin-padding.md), [pr-spring-multi-relayout.md](pr-spring-multi-relayout.md), [pr-spring-gradient-text.md](pr-spring-gradient-text.md), [pr-spring-toggle-example.md](pr-spring-toggle-example.md).

---

## Changes

### Dependency

- `go.mod` and `examples/go.mod` pin blinkless `v0.1.16-0.20261210190115-faeeec6552ac`, the blinkless `master` commit that merged PR #69, in both modules as AGENTS.md requires. This is a pre-release pin. After the blinkless PR merges and a release is tagged, bump both pins to that tag and take this PR out of draft.

### Margin and padding (`internal/frame`, `spring.go`)

- Eight per-side channels, `SpringMarginTop` to `SpringPaddingLeft`, plus `MarginTo` and `PaddingTo`. The delta is from the computed value that `layout.Box.Margin` and `Box.Padding` report. Margin may go negative; padding is floored at 0.
- They share the layout channel with width and height, so every layout property of an element costs one relayout per frame. Padding under a size spring keeps the border box on the sprung size.

### Several layout springs in one container (`internal/frame`, `internal/page`, `internal/render`)

- The spring set sends every element with a sprung size to the engine in one `RelayoutElementsWithOverrides` call per frame. Two sprung siblings in one container now hold both sizes. `errSharedContainer` and its tracking are removed; `Err()` still reports engine refusals such as out-of-flow boxes.
- `Stats().Relayouts` counts frames, not elements. A held size is sent again on every pass, so frame cost grows with the number of held sizes.
- An engine failure after an earlier block was patched returns the patched display with `ErrPartialRelayout`. The page adopts it and `Err()` reports it.

### Gradient and image text (`internal/frame`, `internal/replay`, `internal/bitmap`)

- `TextColorTo` also mixes text painted with a gradient or an image, toward the tint, by writing `Op.SetTextFillTint`. The replay path draws the fill image scaled by `1 - mix` and adds `mix * tint` in one blend draw; the software painter applies the same mix. A tinted run skips the composed-run cache. A mid-spring frame is a cross-fade between the gradient and the tint, not a recolored gradient. The stroke image is not tinted.
- A GPU test (`TestGPUTextFillTint`) joins `scripts/check-graphics.sh` and `scripts/test_graphics_gate.py`.

### Example

- `examples/spring-toggle`: three switches with their own physics. Knob offset and track color are both springs. Listed in `examples/maintenance.json` and `examples/readme.md`.

### Merge resolution

- Margin and padding and the one-pass relayout both rewrote the layout channel. The merged channel keeps the ten dimensions and the one-pass host call. The margin test that asserted the old shared-container error now asserts that both siblings hold their margin.

---

## Impact

| Area | Impact |
|------|--------|
| **Performance** | Not benchmarked. A layout frame is one engine pass. A tinted text run paints through scratch images, which costs more than the flat path. |
| **Memory** | Not measured. |
| **Behavior / correctness** | Siblings in one container no longer conflict. `Stats().Relayouts` counts frames. No change for springs that do not use layout channels or gradient text. |
| **API / CLI** | New exported `SpringProperty` values for margin and padding and `Springs.MarginTo` / `PaddingTo`. No change to `ownframe.Page`. |
| **Dependencies** | blinkless moves from `v0.1.15` to a pre-release commit (see above). |
| **Binary size / build time** | Not measured. |

---

## Breaking changes / migration

| Item | Migration |
|------|-----------|
| `Springs.Err()` no longer reports two sprung siblings in one container | Nothing to change. Both hold now. |
| `Stats().Relayouts` counts frames | Compare against steps, not elements. |

---

## Library freeze (until Page wrap)

- [x] No new `type X =` at the module root except documented re-exports
- [x] No new `func (p *Page)` on `internal/page` added to grow `ownframe.Page`
- [x] No new example `ownframe/internal/` imports (`make internal-import-check` is clean)
- [x] No synonym names
- [x] Library code panics only for invariants; there is no new `panic`
- [x] No new example that resembles Telegram, Teams, Spotify, or Wispr

## Test plan

Run locally against the pinned pre-release blinkless commit, with a scratch `go.work` that does not use `../blinkless`:

- [x] `go test` for `internal/frame`, `internal/page`, `internal/render`, `internal/bitmap`, `internal/replay`, the root package (`TestNoUnauthorizedPageTestingCalls` skipped locally, because agent worktrees under `.claude/worktrees/` trip its scan), `examples/springs/...` and `examples/spring-toggle/...`
- [x] The sibling and size-sharing tests at `-count=20`
- [x] `gofmt` and `go vet` on the edited packages and the two examples
- [x] `make docs-check examples-check plans-check internal-import-check`
- [x] A real picture of the toggle example served with `-web`
- [ ] A real window of the margin, padding, sibling and gradient text lanes (not run; there is no example lane for them yet)
- [ ] `golangci-lint`, `make lint`, `make test`, `make test-race`, `make graphics-check` (left to CI; the GPU text-tint test ran once under software GL in the prototype)
- [ ] Rotated or projected gradient text under a tint, and the page path that adopts a partially patched display, have no test

### Commands

```sh
go test -p 1 ./internal/frame ./internal/page ./internal/render ./internal/bitmap ./internal/replay ./examples/springs/... ./examples/spring-toggle/...
go test -skip TestNoUnauthorizedPageTestingCalls .
make docs-check examples-check plans-check internal-import-check
```

---

## Screenshots / sample output

Not attached.

---

## Related issues

- Relates to #73 (closed) and blinkless PR #69
- Margin and padding values: chinmay-sawant/blinkless#68

---

## PR metadata checklist (author)

- [x] Self-assigned (`--assignee @me`)
- [x] Labels applied
- [x] Related issues filled with real ticket IDs
- [x] Filled body committed under `plans/PR/pr-spring-engine-features.md`

---

## Follow-ups (out of scope)

- Cut a blinkless release, bump both pins, and take this PR out of draft.
- Example lanes for margin, padding, sibling layout springs and gradient text in `examples/springs`.
- Move the CSS width and height animation driver to the one-pass relayout.
- A real-window run of these features on Windows, macOS and a Linux GPU.

---

## Diff stat by extension

| Extension | Files | Insertions | Deletions |
| --- | ---: | ---: | ---: |
| `.go` | 22 | 2281 | 177 |
| `.html` | 1 | 39 | 0 |
| `.json` | 2 | 9 | 0 |
| `.md` | 7 | 632 | 27 |
| `.mod` | 2 | 2 | 2 |
| `.py` | 1 | 1 | 0 |
| `.sh` | 1 | 1 | 0 |
| `.sum` | 2 | 4 | 0 |
| **Total** | **38** | **2969** | **206** |
