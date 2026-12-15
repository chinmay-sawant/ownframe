## Summary

This PR cuts allocation churn in the Spotify example by replacing the per-tick box-slice copy with ID lookups, pre-cropping cover art to the aspect ratios used by the shelf and browse hero cards, and switching the example to the ownframegen compiled renderer. It also fixes generic long-value selection clipping in the form field paint layer and resolves the Spotify search focus, hover, and pagination UI issues.

## Motivation / context

- Plans: No active plan is attached to this branch.
- Issues: None.

## Changes

### Spotify example rendering and allocations

- Replace `Page.Boxes()` in `animate()` with `Page.BoxByID()` lookups for `seek`, `elapsed`, `remaining`, and `credit`, removing a full box-slice copy every tick.
- Add pre-cropped cover artwork for the 4:3 recently played shelf cards and 16:9 browse hero cards, crop live iTunes artwork once during `Load`, and render those images with exact-size backgrounds. This avoids Blinkless decoding and PNG-encoding cropped background images on every layout and hover patch.
- Migrate the Spotify template to ownframegen via `gen_template` and `view_gen.go`; `NewWith` now wires `Render: RenderSpotify` instead of runtime `HTML: buildHTML()`.
- Keep the component fragments and add a `go generate` path that assembles them and compiles the bound renderer.

### Form field selection clipping

- Treat selection highlight fills and other generated inline content ops as field content in `internal/page/form/scroll.go`, so they scroll with the field text and are clipped to the field box.
- Clamp sharp fill geometry to the field box in addition to setting `OverflowClip`, since the GPU rectangle batcher draws from geometry without consulting the clip. Long values selected with Ctrl+A now stay inside the input instead of painting past the field edge.
- Add `TestSelectAllClipsSelectionHighlightToField`.

### Spotify UI fixes

- Turn off the generated focus outline on the search field and add vertical padding so focusing no longer scrolls the placeholder and caret upward.
- Remove the avatar hover scale transform that caused the search button transform to leak onto the search icon.
- Increase the tracklist pagination top margin by 12px so Previous/Next sit lower while remaining inside the main panel.

## Impact

| Area | Impact |
|------|--------|
| **Performance** | Home full-redraw allocations fell from 33.8 MB/op to 1.12 MB/op; browse fell from 16.1 MB/op to 0.92 MB/op; the per-tick animation path fell from 237.6 KB/op to 50 B/op. The live Windows allocation rate dropped from about 47 MB/s to about 10.2 MB/s. |
| **Memory** | `Page.Boxes()` no longer allocates 2.1 GB during a 105-second active session; background crop decode/encode allocations dropped from over 1.1 GB to residual levels. |
| **Behavior / correctness** | Selection highlights stay clipped inside form fields, including on the GPU fill path; search focus, avatar hover, and pagination layout match the intended UI. |
| **API / CLI** | No public API or CLI changes. |
| **Dependencies** | No new dependencies. |
| **Binary size / build time** | No measured change; Spotify now compiles its template at generate time and builds from generated Go code. |

## Breaking changes / migration

| Item | Migration |
|------|-----------|
| None | - |

## Library freeze (until Page wrap)

- [x] No new root type aliases or public root methods.
- [x] No new example imports of `ownframe/internal/`.
- [x] No synonym names or new public failure paths.
- [x] No new examples whose primary purpose is a product clone.

## Test plan

- [x] `make test TEST_P=4`
- [x] `golangci-lint run --config .golangci.yml ./examples/spotify-player/...`
- [x] `golangci-lint run --config .golangci.yml ./internal/page/...`
- [x] `go vet ./examples/spotify-player/...`
- [x] `make docs-check plans-check examples-check tools-check repo-size-check`
- [x] Spotify export and template tests
- [x] Form selection clipping regression test
- [x] Windows debug build generated at `/mnt/c/Users/acer/Downloads/ownframe/spotify-player.exe`

## Performance evidence

Measured locally with Go allocation benchmarks on the Spotify player and with the Windows debug endpoint over active interactions.

| Workload | Before | After | Gain |
|---|---:|---:|---:|
| Home `SetData` + full `Redraw` | 33.8 MB/op | 1.12 MB/op | 30.2x fewer bytes (96.7% reduction) |
| Browse full `Redraw` | 16.1 MB/op | 0.92 MB/op | 17.5x fewer bytes (94.3% reduction) |
| Per-tick `animate()` path | 237.6 KB/op | 50 B/op | ~4,753x fewer bytes (99.98% reduction) |
| Live Windows allocation rate | ~47 MB/s | ~10.2 MB/s | ~4.6x lower |
| Active-session total allocation | 4.93 GB over 105s | 1.22 GB over 120s | ~4.6x lower rate |

The live 105s profile before these changes attributed 2.11 GB to `Page.Boxes()` and more than 1.1 GB to background crop JPEG decode/PNG encode. Those entries are no longer top allocation sites after this PR.

## Screenshots / sample output

No screenshots attached; the fixes are covered by the Spotify UI and form selection regression tests. The 2-minute debug profile is saved under `temp/windows-memory-debug/`.

## Related issues

None.

## PR metadata checklist (author)

- [x] Self-assigned (`--assignee @me`)
- [x] Labels applied
- [x] Related issues filled (none)
- [x] Filled body committed under `plans/PR/pr-spotify-player-memory-ux.md`

## Follow-ups (out of scope)

- Further reduce Blinkless layout patch cloning during hover interactions.
- Cache decoded cover images across navigation in the replay image cache.

## Reviewer checklist

- [ ] Behavior matches summary and test plan
- [ ] No unrelated changes in diff
- [ ] Public API / CLI changes documented
- [ ] No new root aliases, synonym methods, or example `internal/` imports
- [ ] New exported methods return named `ownframe` types (not `host.Stats` / `*state.Store` unless re-exported here)
- [ ] New rules have fixture coverage when applicable
- [ ] PR has assignee and labels
- [ ] Related issues use correct Closes/Relates keywords
- [ ] No secrets or generated artifacts committed
- [ ] Diff-stat-by-extension table pasted at the bottom

## Diff stat by extension

| Extension | Files | Insertions | Deletions |
| --- | ---: | ---: | ---: |
| `.css` | 5 | 9 | 7 |
| `.go` | 19 | 1165 | 90 |
| `.html` | 1 | 1 | 1 |
| `.md` | 1 | 121 | 0 |
| **Total** | **26** | **1296** | **98** |
