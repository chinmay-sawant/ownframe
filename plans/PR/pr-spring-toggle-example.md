## Summary

Add `examples/spring-toggle`: three switches whose knob and track color are driven by `ownframe.Springs`, each with its own physics. It replaces the toggle demo issue #73 named for `examples/states`, which no longer exists.

---

## Motivation / context

- Issue #73 listed a spring toggle demo. `examples/states` was removed in an earlier refactor, and `examples/animations` is a CSS-only gallery with a fixed 33-card test, so the demo gets its own small example.
- Documentation: [documentation/springs.md](../../documentation/springs.md).

---

## Changes

- `examples/spring-toggle/main.go` and `toggle/`: a Wi-Fi switch with no overshoot, a Dark mode switch with a bouncy spring, and a Notifications switch with a slow, bouncy one. The knob moves with `SpringX`; the track mixes its declared grey toward green with `BackgroundTo` and returns with `RestoreColors`. A click while a knob moves keeps its velocity.
- Tests: switches start off and at rest; a click moves each knob to its place and mixes the track color, and a second click on the knob restores both; a click mid-flight keeps the knob position and velocity.
- `examples/maintenance.json` and `examples/readme.md`: the new example is listed as experimental, port 8154.

---

## Impact

| Area | Impact |
|------|--------|
| **Performance** | None for the library. |
| **Behavior / correctness** | None. No library code changes. |
| **API / CLI** | None. The example takes `-web` and `-addr`. |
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

- [x] `go test -count=10` for `examples/spring-toggle/...`
- [x] `gofmt` and `go vet -p 1 ./examples/spring-toggle/...`
- [x] `make docs-check examples-check plans-check internal-import-check`
- [x] Served with `-web` and read `/frame.png` before and after clicking two switches: the clicked switches show a green track and a knob at the right, the other stays grey
- [ ] A native window (not run for this example)
- [ ] `make test`, `make lint`, `make graphics-check` (left to CI)

---

## Related issues

- Follows #73 (closed)

---

## PR metadata checklist (author)

- [ ] Self-assigned (`--assignee @me`)
- [ ] Labels applied
- [x] Filled body committed under `plans/PR/pr-spring-toggle-example.md`

---

## Follow-ups (out of scope)

- A native-window run on Windows, macOS and a Linux GPU.
