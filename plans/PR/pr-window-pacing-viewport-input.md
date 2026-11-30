## Summary

This PR reduces unnecessary window work after input, improves fixed-layer replay and Windows UI Automation pacing, and makes pointer hits respect overflow clipping. It also fixes stale motion operation indexes exposed by the Components search click-away test, pins the merged Blinkless commit, and removes local path replacements from both Go modules.

## Motivation / context

- Plans: No active plan is attached to this branch.
- Issues: None.

## Changes

### Window pacing and retained rendering

- Adjust the fast-loop and Windows pace-timer behavior to reduce idle work while keeping interaction responsive.
- Cache fixed-layer replay and publish Windows UI Automation snapshots lazily.
- Expose tagged frame and element state through the debug endpoints.

### Input and motion correctness

- Ignore hit targets outside an ancestor overflow clip.
- Scroll UI-builder interaction targets into the real viewport before clicking or dragging; keep the existing assertions and interactions.
- Validate cached motion indexes against operation IDs and owner mappings before reuse, including same-pointer mutations. Rebuild when the display topology changed.

### Module pins

- Pin Blinkless in root and examples to merged commit `6473d7cd4a544888ed3a80d3ed86d4bfe0ff5064` (`v0.1.13-0.20261130063915-6473d7cd4a54`).
- Pin the standalone examples module to published OwnFrame `v0.0.11` and remove local sibling-path replacements. The repository workspace continues to use the root module for in-repo development.

## Impact

| Area | Impact |
|------|--------|
| **Performance** | Reduces idle window and UI Automation work; fixed-layer replay can reuse its cached draw. |
| **Memory** | The motion index stores operation IDs and owner mappings so cache reuse can verify topology. |
| **Behavior / correctness** | Clipped-out controls no longer receive pointer hits; stale operation indexes are rebuilt instead of selecting beyond the current display. |
| **API / CLI** | No public API or CLI changes. |
| **Dependencies** | Blinkless is pinned to the merged master commit; no new dependencies. |
| **Binary size / build time** | Not measured. |

## Breaking changes / migration

| Item | Migration |
|------|-----------|
| None | - |

## Library freeze (until Page wrap)

- [x] No new root type aliases or public root methods.
- [x] No new example imports of `ownframe/internal/` (`make lint` passed).
- [x] No synonym names or new public failure paths.
- [x] No new examples whose primary purpose is a product clone.

## Test plan

- [x] `xvfb-run -a make test`
- [x] `make lint`
- [x] `make build`
- [x] `xvfb-run -a make test-race`
- [x] `GOWORK=off go mod verify` in the root and `examples/` modules.
- [x] Focused UI-builder and motion-index regression tests.

## Screenshots / sample output

No screenshots; automated interaction tests cover the viewport and search behavior.

## Related issues

None.

## PR metadata checklist (author)

- [x] Self-assigned (`--assignee @me`)
- [x] Labels applied
- [x] Related issues filled (none)
- [x] Filled body committed under `plans/PR/pr-window-pacing-viewport-input.md`

## Follow-ups (out of scope)

None.

## Reviewer checklist

- [ ] Behavior matches summary and test plan
- [ ] No unrelated changes in diff
- [ ] Public API / CLI changes documented
- [ ] No new root aliases, synonym methods, or example `internal/` imports
- [ ] New rules have fixture coverage when applicable
- [ ] PR has assignee and labels
- [ ] Related issues use correct Closes/Relates keywords
- [ ] No secrets or generated artifacts committed
- [ ] Diff-stat-by-extension table is current

## Diff stat by extension

| Extension | Files | Insertions | Deletions |
| --- | ---: | ---: | ---: |
| `.go` | 27 | 771 | 77 |
| `.md` | 4 | 107 | 9 |
| `.mod` | 2 | 6 | 7 |
| `.sum` | 2 | 6 | 6 |
| **Total** | **35** | **890** | **99** |
