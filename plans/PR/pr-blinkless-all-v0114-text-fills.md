## Summary

- Add the `blinkless-all` demo tabs for the 89 CSS properties that blinkless v0.1.14 now implements, and teach the Ebiten and bitmap painters to draw gradient, color and image fills on HTML text.
- Add page text selection, scroll physics, styled scrollbars and page zoom in the window, and pin blinkless to the merged master pseudo-version.

---

## Motivation / context

- Paired with blinkless PR [#64](https://github.com/chinmay-sawant/blinkless/pull/64), merged as `bc15bc305eeb`. The painter work needs the new `DisplayOp.TextFillImage`, `TextStrokeFillImage` and `TextStrokeAlpha` accessors from that PR.
- No release tag exists for that blinkless change yet, so both modules pin the master pseudo-version.
- Issues: see **Related issues**

---

## Changes

### Module pins

- Pin blinkless in `go.mod` and `examples/go.mod` to `v0.1.14-0.20261205140508-bc15bc305eeb` (master commit `bc15bc305eeb`). Both files carry the same version.

### Replay and bitmap painters (`internal/replay`, `internal/bitmap`)

- Draw gradient-filled HTML text, including transformed gradient text, with a run cache.
- Draw color and image fills on text, vertical text direction, 3D text in the software painter, and translucent outlines.

### Window (`internal/window`)

- Add page text selection, scroll physics and styled scrollbars.
- Add page zoom through the Ebiten `Layout` relayout, so zoom changes layout and not just paint.

### Examples and docs

- `examples/blinkless-all`: six tabs for the 89 v0.1.14 properties, visible SVG fill/stroke and speech tabs, dash-justify rows, live scroll demos.
- `documentation/`: recommend `ownframegen` in the README and update the codegen flags; document scrolling, keys, repaint and screen behavior.
- `scripts/check-graphics.sh`: cover the new painter paths.

---

## Impact

| Area | Impact |
|------|--------|
| **Performance** | Text fill runs are cached; no change for pages without gradient or image text fills. |
| **Memory** | One cached PNG per gradient or image text run. |
| **Behavior / correctness** | Text with `fill-image`/`stroke-image` now paints the fill. Zoom relayouts the page. |
| **API / CLI** | No public `ownframe` API change. |
| **Dependencies** | blinkless `v0.1.13` to `v0.1.14-0.20261205140508-bc15bc305eeb`. |
| **Binary size / build time** | Small increase from new painter and window files. |

---

## Breaking changes / migration

| Item | Migration |
|------|-----------|
| None | - |

---

## Library freeze (until Page wrap)

- [x] No new `type X =` at the module root except documented re-exports
- [x] No new `func (p *Page)` on `internal/page` that exists only so `ownframe.Page` grows
- [x] No new example `ownframe/internal/` imports (`make internal-import-check`)
- [x] No synonym names (`PreviousX` for `X`)
- [x] No new exported methods returning `host.Stats` or `*state.Store`
- [x] Library code panics only for invariants; new user-facing failure paths return `error`
- [x] No new context-ignoring `time.After`
- [x] No new examples whose primary purpose is resembling Telegram, Teams, Spotify, or Wispr

## Test plan

- [ ] CI `make test`
- [ ] CI `make lint`
- [ ] CI `make test-race`
- [ ] CI cross-compile, security, secrets

### Commands

```sh
make test
make lint
make graphics-check
```

---

## Screenshots / sample output

Painted output is exercised through the `examples/blinkless-all` tabs and the replay and bitmap tests.

---

## Related issues

- Relates to chinmay-sawant/blinkless#64

---

## PR metadata checklist (author)

- [x] Self-assigned (`--assignee @me`)
- [x] Labels applied (`enhancement`)
- [x] Related issues filled
- [x] Filled body committed under `plans/PR/pr-blinkless-all-v0114-text-fills.md`

---

## Follow-ups (out of scope)

- Tag a blinkless release and replace the pseudo-version pin with it.
- Tag `ownframe` and `examples/` after this lands.

---

## Reviewer checklist

- [ ] Behavior matches summary and test plan
- [ ] No unrelated changes in diff
- [ ] Public API / CLI changes documented
- [ ] No new root aliases, synonym methods, or example `internal/` imports
- [ ] PR has assignee and labels
- [ ] Related issues use correct Closes/Relates keywords
- [ ] No secrets or generated artifacts committed
- [ ] Diff-stat-by-extension table pasted at the bottom

---

## Diff stat by extension

| Extension | Files | Insertions | Deletions |
| --- | ---: | ---: | ---: |
| `.go` | 93 | 11888 | 253 |
| `.md` | 14 | 240 | 17 |
| `.mod` | 2 | 2 | 2 |
| `.sh` | 1 | 8 | 0 |
| `.sum` | 2 | 4 | 0 |
| **Total** | **112** | **12142** | **272** |
