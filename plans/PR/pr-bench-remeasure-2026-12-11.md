# chore(deps): bump blinkless to master (PR #73), record the 2026-12-11 benchmark re-measure, and gate allocations in CI

Filled copy of [`skills/PR/PR_TEMPLATE.md`](../../skills/PR/PR_TEMPLATE.md).

- Base: `master`
- Head: `docs/bench-remeasure-2026-12-11`

---

## Summary

Moves blinkless from the master pseudo-version at `faeeec65` to blinkless master at `12057074` (`v0.1.16-allocfix.3.0.20261211122227-12057074894d`), which now includes the fixes for two regressions that master had introduced (blinkless PR #73): a 1,000-row allocation jump and a slower `css.Apply`. CI now also gates allocations. Re-ran every benchmark in `BENCHMARKS.md` on Linux and Windows and recorded the cause of each difference in a new section 10.

---

## Motivation / context

- Plans: none. This came from re-running `BENCHMARKS.md` against the current code.
- Blinkless master (`5f55612`, "linear heading groups") built two slices for every box with children. Class and attribute patches on a 1,000-row list went from about 140 to about 1,140 allocations. Fixed and merged in blinkless PR #73.
- `css.Apply` closed its loader's idle connections on every call (blinkless `dc5ba29`). That made `net/http` set up HTTP/2 on a client that never dialed. `RedrawStages/CSSApply` went from 930 ns and 20 allocs to 1,570 ns and 31 allocs. PR #73 skips the close when nothing was dialed: 877 ns and 18 allocs.
- Issues: none.

---

## Changes

### Dependencies
- `go.mod`, `examples/go.mod`: blinkless `v0.1.16-allocfix.3.0.20261211122227-12057074894d` (master at `12057074`) in both, so the pins stay equal. blinkless's own requirements also raise `golang.org/x/image`, `net`, `sys`, `text` and the `tdewolff` modules. `go.sum`, `examples/go.sum` and `go.work.sum` follow.

### Benchmarks doc
- `BENCHMARKS.md` section 10: each difference from sections 1 to 9, its cause, and whether it is justified. Baselines were rebuilt at the commit that recorded them and run on the same machine. One stale line in section 6 now says click dispatch is the exception to "0 allocs".

### CI performance gate
- `scripts/perf_baseline.py`: the benchmark list now includes `RetainedMutations`, `ListPatchVsRebuild`, `ListWorkloads/PerfOff` and the `Frame_` set, the ones that regressed.
- `.github/workflows/ci.yml`: the `performance` job runs `make bench-gate` on the same parent and candidate output, so allocs and bytes are held to 2x and a 0-alloc row may not gain one. The existing `ns/op` gate (1.5x) stays. Checked locally with the same two commands: 0 failures on this branch.

### Test
- `examples/perf-benchmarks/list_workload_test.go`: skip the `StyleTime > 0` check for the windowed page. It styles in microseconds and the Windows clock reads in steps of about 0.5 ms, so `PerfOn/WindowedScroll` failed on Windows.

---

## Impact

| Area | Impact |
| :--- | :--- |
| **Performance** | No time change. `ClassToggle1Row` 1,143 to 137 allocs, `AttributeSetRemove1Row` 1,140 to 134, `Resize` 4,211 to 3,200, `CSSApply` 1,570 to 877 ns, all against blinkless master. |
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
- [x] The CI performance commands run locally against `master`: both gates pass
- [x] `go test -c` for the benchmark packages on Linux and Windows `amd64`
- [x] Benchmarks from `BENCHMARKS.md` on Linux and Windows, median of 3
- [x] `PerfOn/WindowedScroll` passes on Windows and Linux
- [x] Benchmarks re-run on the master pin, Linux and Windows: no regression, `CSSApply` about 45% faster, `make bench-gate` passes on the CI list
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

- The pin is a blinkless master pseudo-version. Tag a blinkless release and re-pin both `go.mod` files to it before the next ownframe release.
- `bench-gate` holds idle rows (names with `Idle`) to no slowdown at all, so a 0.2% change on `Frame_Tick_Idle` fails it. That benchmark stays out of the CI list. Loosen the idle time budget before adding any.

---

## Diff stat by extension

| Extension | Files | Insertions | Deletions |
| --- | ---: | ---: | ---: |
| `.go` | 1 | 2 | 1 |
| `.md` | 2 | 141 | 1 |
| `.mod` | 2 | 26 | 26 |
| `.py` | 1 | 3 | 0 |
| `.sum` | 3 | 103 | 1 |
| `.yml` | 1 | 4 | 0 |
| **Total** | **10** | **279** | **29** |
