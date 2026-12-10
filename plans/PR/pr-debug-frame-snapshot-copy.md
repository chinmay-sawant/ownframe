## Summary

Fix `GET /debug/frame.png` returning a blank page while a page animates: the debug snapshot now paints a private copy of the display list.

---

## Motivation / context

- `/debug/frame.png` was correct at rest and blank (a 5 KB white PNG) whenever layout-driven motion ran, for example the animations example (always) and the springs layout lanes (while moving). The window itself was fine, so the endpoint disagreed with the screen.
- Cause: the snapshot kept a pointer to the live display list and the HTTP thread painted it later. The page replaces its list on every frame of such a motion and releases the old one to the engine pool, which clears the ops and hands the arrays back. A temporary log in the handler showed `ops=0` on a display of the right size. The engine documents this: a caller that keeps a list's slices past Release must clone them. `/debug/state` still showed 572 ops because it reuses the previous counts when the geometry looks unchanged.
- Documentation: [documentation/devtools.md](../../documentation/devtools.md).

---

## Changes

- `internal/window/debug_snapshot.go`: `debugDisplayCopy` clones `Ops`, `OpOwners`, `Order`, `Boxes` and `Keyframes` at publish time. Only a window with a debug listener pays for it, about twice a second.
- `internal/window/debug_server_tag_test.go`: `TestDebugServerFramePNGSurvivesTheDisplayBeingReleased` publishes a snapshot, clears the live list the way Release does, and expects the green rect in the PNG. It fails without the copy.
- `documentation/devtools.md`: one sentence on the private copy.

---

## Impact

| Area | Impact |
|------|--------|
| **Performance** | None for a window without `-debug-addr`. With it, one clone of the display lists about twice a second. |
| **Behavior / correctness** | `/debug/frame.png` and the ops routes read a stable copy, so they no longer return an empty page during motion. |
| **API / CLI** | None. |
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
- [x] No new example `ownframe/internal/` imports
- [x] No new example that resembles Telegram, Teams, Spotify, or Wispr

## Test plan

- [x] `go test ./internal/window` with and without `-tags ownframe_debug`; the new test fails without the copy
- [x] `golangci-lint` on `internal/window`: 0 issues
- [x] Animations example in WSL, polled eight times: before the change every sample after the first was a 5 KB blank PNG, after it every sample is a full 120 KB picture that differs as the badges move
- [x] Springs example with `-play siblings,margin,padding,height,width`: full 76 KB frames throughout the motion
- [ ] Windows and macOS (the code is platform independent)
- [ ] `make test`, `make lint` (left to CI)

---

## Related issues

- Follows PR #150, where the blank frames were first noticed

---

## PR metadata checklist (author)

- [ ] Self-assigned (`--assignee @me`)
- [ ] Labels applied
- [x] Filled body committed under `plans/PR/pr-debug-frame-snapshot-copy.md`

---

## Follow-ups (out of scope)

- `/debug/state` reuses the previous op counts when the geometry is unchanged, so its counts can be stale while ops change in place.
- The frame covers the page area only, so the dock area of a 1140 px window is blank. That is documented as the page, not the window.

---

## Diff stat by extension

| Extension | Files | Insertions | Deletions |
| --- | ---: | ---: | ---: |
| `.go` | 2 | 63 | 5 |
| `.md` | 1 | 1 | 1 |
| **Total** | **3** | **64** | **6** |

The PR body file is not counted.
