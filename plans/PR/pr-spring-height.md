## Summary

Add a height spring to `ownframe.Springs`: `HeightTo` changes an element's real height, and siblings reflow around it, the same way `WidthTo` does. A width and a height spring on one element share one relayout per frame. The springs example gets a Height lane.

---

## Motivation / context

- Issue #73 asks for spring motion across animatable properties. PR #145 shipped width and PR #146 shipped skew and color. PR #146 listed height as a follow-up.
- Documentation: [documentation/springs.md](../../documentation/springs.md), including the renamed "Width and height" section.

---

## Changes

### Layout springs

- `internal/frame/spring_layout.go`: the width code moves out of `spring.go` into one layout channel that serves width and height. Each frame an element has a dirty size, the set sends one relayout request that carries every layout property in use on that element, because the engine keeps no override between calls.
- Deltas are measured on the border box. The engine's override sets the content size, so the first relayout of an element finds its padding and border and corrects for them before any frame is drawn. A test checks that the uncorrected size is never painted.
- Two elements that share a containing block cannot both hold a size: the engine relays out one element per call from the declared page, so the second relayout puts the first back. `Springs.Err()` reports this, and the springs settle instead of relaying out forever. Elements in separate containers hold both, and a test covers each case.
- `ownframe`: `SpringHeight` and `Springs.HeightTo`. The `WidthTo` and `Err` comments now say border box and cover height.

### Page

- `internal/page/element_overrides.go` (renamed from `element_width.go`): `SetElementWidth` becomes `SetElementOverrides`, which takes a list of layout overrides. It is internal, so the public `Page` is unchanged.
- `internal/page/tick.go`: the redraw that turns retained layout state on lays the page out at its declared state, which undid what the tick hooks had written that tick. The first frame of a layout spring therefore showed the declared page, and a mid-flight picture could be blank. The hooks now run again after that redraw. A hook must tolerate a second call in the same tick; the spring set does, because a repeated step has no elapsed time to advance.

### Example and docs

- `examples/springs`: a Height lane, a green bar that grows and pushes a floor bar down, and `height` for `-play`. Row padding is 1 px so the extra lane fits.
- `documentation/springs.md`: property table, the Width and height section, limits and the `-play` lane list.

---

## Impact

| Area | Impact |
|------|--------|
| **Performance** | Not benchmarked. A height spring costs one element relayout per frame it moves, shared with a width spring on the same element. `Stats().Relayouts` stays 0 without either. |
| **Memory** | Not measured. An element holds two small layout records. |
| **Behavior / correctness** | `WidthTo` is now measured on the border box, so an element with padding or border grows by the delta that is drawn, where before the delta was added to the content width. Tick hooks run twice in the tick that turns retained layout state on. No change for paint-only springs. |
| **API / CLI** | New exported `SpringHeight` and `Springs.HeightTo`. No change to `ownframe.Page`. The `-play` flag accepts `height`. |
| **Dependencies** | None. |
| **Binary size / build time** | Not measured. |

---

## Breaking changes / migration

| Item | Migration |
|------|-----------|
| `WidthTo` delta is on the border box | Only elements with padding or border change. Adjust the delta by the padding and border if the old content-box growth is wanted. |

---

## Library freeze (until Page wrap)

- [x] No new `type X =` at the module root except documented re-exports
- [x] No new `func (p *Page)` on `internal/page` added to grow `ownframe.Page` (`SetElementOverrides` replaces `SetElementWidth` and is not delegated)
- [x] No new example `ownframe/internal/` imports (`make internal-import-check` is clean)
- [x] No synonym names
- [x] New exported methods return named types in package `ownframe`
- [x] Library code panics only for invariants; there is no new `panic`
- [x] `context.Context` is the first parameter where a function does I/O; the new functions do none
- [x] No new example that resembles Telegram, Teams, Spotify, or Wispr

## Test plan

- [x] `go test` for `internal/frame`, `internal/page` (spring, tick hook and override tests), the root spring tests and `examples/springs/...`
- [x] `gofmt -l` and `go vet` on the edited packages
- [x] `make docs-check examples-check plans-check internal-import-check`
- [x] Root tests: height grows the element and reflows siblings, never goes negative, deltas on the border box, width and height share one relayout, survive a redraw, an absolute box is reported and not retried, two siblings report the shared container, separate containers hold both, and the picture is never blank mid-flight
- [x] `internal/bitmap`: `bitmap.Viewport` is never blank while a layout spring runs (it lives there because root tests may not import internal packages)
- [x] Example picture tests: the Height lane grows the bar and pushes the floor down, and the static rows keep their pixels while a layout spring runs
- [ ] A real window or `-web` frame of the Height lane (not run for this slice; only the picture tests above)
- [ ] `golangci-lint` (not run locally)
- [ ] `make test` (left to CI; not run locally)
- [ ] `make lint` (left to CI; only the parts above were run locally)
- [ ] `make test-race` (left to CI)
- [ ] `make graphics-check` (left to CI; the window and GPU suites were not run)
- [ ] Windows, macOS, WSLg and a real Linux GPU were not run for this lane

### Commands

```sh
go test -p 1 ./internal/frame ./internal/page ./examples/springs/...
go test -run 'Spring' .
make docs-check examples-check plans-check internal-import-check
```

---

## Screenshots / sample output

Not attached.

---

## Related issues

- Relates to #73 (partial: margin and the other layout properties remain open)

---

## PR metadata checklist (author)

- [x] Self-assigned (`--assignee @me`)
- [x] Labels applied
- [x] Related issues filled with real ticket IDs
- [x] Filled body committed under `plans/PR/pr-spring-height.md`

---

## Follow-ups (out of scope)

- Springs for `margin` and the other layout properties, through the same override path.
- Two layout springs on elements in one container. The engine relays out one element per call from the declared page, so this needs engine support.
- A real-window run of the Height lane on Windows, macOS and a Linux GPU.

---

## Diff stat by extension

| Extension | Files | Insertions | Deletions |
| --- | ---: | ---: | ---: |
| `.go` | 18 | 1051 | 163 |
| `.html` | 1 | 11 | 1 |
| `.md` | 3 | 181 | 35 |
| **Total** | **22** | **1243** | **199** |
