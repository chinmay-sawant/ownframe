# chore(deps): bump blinkless to v0.1.16-allocfix.2 and record the 2026-12-11 benchmark re-measure

Filled copy of [`skills/PR/PR_TEMPLATE.md`](../../skills/PR/PR_TEMPLATE.md).

- Base: `master`
- Head: `docs/bench-remeasure-2026-12-11`

---

## Summary

Moves blinkless from the master pseudo-version at `faeeec65` to the tag `v0.1.16-allocfix.2`, which removes a 1,000-row allocation jump that blinkless master introduced. Re-ran every benchmark in `BENCHMARKS.md` on Linux and Windows and recorded the cause of each difference in a new section 10.

---

## Motivation / context

- Plans: none. This came from re-running `BENCHMARKS.md` against the current code.
- Blinkless master (`5f55612`, "linear heading groups") built two slices for every box with children. Class and attribute patches on a 1,000-row list went from about 140 to about 1,140 allocations. The fix is on blinkless branch `fix/heading-keeps-allocs` (not merged to blinkless master), tag `v0.1.16-allocfix.2`.
- Issues: none.

---

## Changes

### Dependencies
- `go.mod`, `examples/go.mod`: blinkless `v0.1.16-allocfix.2` in both, so the pins stay equal. blinkless's own requirements also raise `golang.org/x/image`, `net`, `sys`, `text` and the `tdewolff` modules. `go.sum`, `examples/go.sum` and `go.work.sum` follow.

### Benchmarks doc
- `BENCHMARKS.md` section 10: each difference from sections 1 to 9, its cause, and whether it is justified. Baselines were rebuilt at the commit that recorded them and run on the same machine. One stale line in section 6 now says click dispatch is the exception to "0 allocs".

### Test
- `examples/perf-benchmarks/list_workload_test.go`: skip the `StyleTime > 0` check for the windowed page. It styles in microseconds and the Windows clock reads in steps of about 0.5 ms, so `PerfOn/WindowedScroll` failed on Windows.

---

## Impact

| Area | Impact |
| :--- | :--- |
| **Performance** | No time change. `ClassToggle1Row` 1,143 to 137 allocs, `AttributeSetRemove1Row` 1,140 to 134, `Resize` 4,211 to 3,200 against blinkless master. |
| **Memory** | Bytes per op unchanged or lower. |
| **Behavior / correctness** | None in ownframe code. |
| **API / CLI** | None. |
| **Dependencies** | blinkless pin and the transitive bumps above. |
| **Binary size / build time** | Not measured. |

Differences from the doc that are justified and only documented: click dispatch 5 allocs (`875c2f7c`, handlers can change template data in place), higher `Resize`/`TextUpdate` allocs (blinkless `f2f8cd67` copies cache keys to stop a memory leak), legacy painter about 49 FPS (`30eb029d`, the old figure skipped the chunk bake). Idle tick, `DrawRectScan` and uncapped FPS are noise or the machine.

---

## Breaking changes / migration

| Item | Migration |
| :--- | :--- |
| None | - |

---

## Library freeze (until Page wrap)

- [x] No new `type X =` at the module root except documented re-exports
- [x] No new `func (p *Page)` on `internal/page` that exists only so `ownframe.Page` grows
- [x] No new example `ownframe/internal/` imports (`make internal-import-check`)
- [x] No synonym names
- [x] No new exported methods
- [x] No new panics or `context.Context` changes
- [x] No new examples

## Test plan

- [ ] `make test` (not run)
- [ ] `make lint` (not run; `make docs-check` passes)
- [x] `go test -c` for the benchmark packages on Linux and Windows `amd64`
- [x] Benchmarks from `BENCHMARKS.md` on Linux and Windows, median of 3
- [x] `PerfOn/WindowedScroll` passes on Windows and Linux
- [x] On-screen FPS: `animations`, `motion-conformance`, `gpu-bench` on Windows DirectX 11

---

## Related issues

- None

---

## PR metadata checklist (author)

- [x] Self-assigned
- [x] Labels applied
- [x] Body committed under `plans/PR/pr-bench-remeasure-2026-12-11.md`

---

## Follow-ups (out of scope)

- The blinkless fix is on an unmerged branch. Merge it to blinkless master, tag a release, and re-pin both `go.mod` files to that tag before the next ownframe release.

---

## Diff stat by extension

| Extension | Files | Insertions | Deletions |
| --- | ---: | ---: | ---: |
| `.go` | 1 | 2 | 1 |
| `.md` | 2 | 128 | 1 |
| `.mod` | 2 | 26 | 26 |
| `.sum` | 3 | 95 | 1 |
| **Total** | **8** | **251** | **29** |
