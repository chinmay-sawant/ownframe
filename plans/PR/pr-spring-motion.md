## Summary

Add spring-driven element motion: `ownframe.NewSprings(page, cfg)` moves an element with damped-spring physics (`MoveTo`, `ScaleTo`, `RotateTo`, `WidthTo`, `FadeTo`, `Jump`), so it overshoots and settles instead of following a fixed curve. Springs step through a new tick hook that does not make the page poll, so a settled window parks.

---

## Motivation / context

- Issue #73 asks for spring motion that keeps its velocity when the target changes, which CSS `transition` cannot do.
- Documentation: [documentation/springs.md](../../documentation/springs.md).

---

## Changes

### Physics and driver

- `internal/motion`: closed-form damped-spring integrator, stable at any frame time (frame time clamped to 100 ms).
- `internal/frame`: `SpringSet` drives position, scale and opacity over retained display ops, with rebind after a new display and reduced-motion and pause switches.

### Page tick

- `internal/page`: `Page.AddTickHook` runs hooks after motion and before the tick callback, and does not set `FramePolling`. Registering through `SetTick` kept an idle window presenting about 8 times a second.

### Public API and example

- `ownframe.Springs`, `SpringConfig`, `SpringFromDuration`, `SpringProperty` and `SpringStats`. Six properties: X, Y, scale, opacity, rotation and width. Width is layout, not paint: it relayouts one element per frame through `Page.SetElementWidth`, and the other five never relayout. All methods are nil-safe.
- `examples/springs` (port 8153): toggle, drawer, sheet, reduced-motion switch, two balls with different physics, and one lane each for translate, rotation, scale, opacity and width plus a combined one. Clicking a lane plays it, and clicking again mid-flight bends it. Below a horizontal rule, the same properties plus colour (also as a CSS `transition`) and width run as plain CSS lanes for comparison. A `-move` flag starts the trip with no input, for frame-rate runs.
- `documentation/springs.md`, linked from the README, `frames.md` and `updates.md`.

---

## Impact

| Area | Impact |
|------|--------|
| **Performance** | About 550 ns per step for a two-op element. On Windows (165 Hz panel) the example holds **60 / 120 / 144 / 164.8** presents a second at caps 60 / 120 / 144 / 165 with frame p99 near 1.3 ms. Under WSLg software rendering it reaches **44-49** a second whatever the cap. Relayouts stayed 0. |
| **Memory** | Windows RSS 155-170 MB, WSLg 182-185 MB, for the example window. |
| **Behavior / correctness** | No change without `NewSprings`. A width spring relayouts one element per frame and cannot run inside an absolute box; the engine's refusal is reported through `Springs.Err()`. A settled window presents 0 times in 12 s on Windows and about 0.2 a second under WSLg. Hit boxes do not follow the spring pose, by design. |
| **API / CLI** | New public `ownframe.Springs` set. New `Page.AddTickHook` and `Page.SetElementWidth` on `internal/page` only, not on `ownframe.Page`. |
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
- [x] No new `func (p *Page)` on `internal/page` that exists only so `ownframe.Page` grows (`AddTickHook` serves `Springs`, and `ownframe.Page` gains no method)
- [x] No new example `ownframe/internal/` imports (`make internal-import-check` is clean)
- [x] No synonym names
- [x] New exported methods return named types in package `ownframe`
- [x] Library code panics only for invariants; there is no new `panic`
- [x] `context.Context` is the first parameter where a function does I/O; the new functions do none
- [x] No new example that resembles Telegram, Teams, Spotify, or Wispr

## Test plan

- [x] `go vet` for `./examples/springs/...`
- [x] Tests for `internal/motion`, `internal/frame`, `internal/page`, the root package and `examples/springs`
- [x] `make docs-check`, `gofmt`, `golangci-lint` on `examples/springs`, `make internal-import-check`
- [ ] `make test` (left to CI; not run locally)
- [ ] `make lint` (left to CI; only the parts above were run locally)
- [ ] `make test-race` (left to CI)
- [ ] `make graphics-check` (left to CI; `internal/window` and the GPU pixel suites were not run after touching `internal/page/tick.go`)

### Commands

```sh
go test -p 1 ./internal/motion ./internal/frame ./internal/page ./examples/springs/...
make docs-check internal-import-check
```

---

## Screenshots / sample output

Real-window runs used `-tags ownframe_debug` with `-perf` and `/debug/state`. CPU is the app process alone, as a share of one core.

| Host | `MaxFPS` | Presents/s while moving | CPU | Frame p99 |
|------|----------|-------------------------|-----|-----------|
| Windows, 165 Hz | 60 | **60.0** | 19% | 1.9 ms |
| Windows, 165 Hz | 120 | **120.1** | 33% | 1.3 ms |
| Windows, 165 Hz | 144 | **144.0** | 37% | 1.2 ms |
| Windows, 165 Hz | 165 | **164.8** | 43% | 1.3 ms |
| Windows, 165 Hz | 0 (default) | **164.8** | 44% | 1.3 ms |
| WSLg, software | 60 / 120 / 144 | **44-49** | 1-4.5% idle | 16-21 ms |

---

## Related issues

- Relates to #73 (partial: the items under Follow-ups remain open)

---

## PR metadata checklist (author)

- [x] Self-assigned (`--assignee @me`)
- [x] Labels applied
- [x] Related issues filled with real ticket IDs
- [x] Filled body committed under `plans/PR/pr-spring-motion.md`

---

## Follow-ups (out of scope)

- macOS and a real Linux GPU.
- A sprung element inside a clipping container, and overlapping paint order.
- Colour springs (blend RGB per op) and springs for the other layout properties such as height. `documentation/springs.md` has the property groups.
- Side-by-side comparison with a cubic-bezier transition, and a draggable demo.

---

## Diff stat by extension

| Extension | Files | Insertions | Deletions |
| --- | ---: | ---: | ---: |
| `.go` | 20 | 3448 | 3 |
| `.html` | 1 | 210 | 0 |
| `.json` | 2 | 10 | 0 |
| `.md` | 6 | 357 | 0 |
| **Total** | **29** | **4025** | **3** |
