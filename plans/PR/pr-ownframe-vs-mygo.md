## Summary

- Adds `documentation/ownframe-vs-mygo.md`: a measured comparison of the same styled thousand-row table in ownframe and MyGo, with time, allocation and peak memory at 100, 1,000 and 4,000 rows, on Linux (WSL2) and on native Windows.
- Records why a click was slow at first. A changed element without an `id` makes `View.Update` fall back to a full render (`ui/diff.go`), and ownframe rejects pages over 20,000 elements (`MaxDOMNodes`).

## Changes

- `documentation/ownframe-vs-mygo.md`: new page with the setup, the result tables, the Windows run and how it differs from the Linux run, the click root cause, the limits found, a developer experience table, and the commands to reproduce.
- `documentation/README.md` and `documentation/compare-mygo.md`: link to the new page.

## Test plan

- [x] `make docs-check` exits 0.
- [x] Every number in the tables comes from `ownframe-examples/benchmarks` (median of 7 runs on an idle machine, built from the pinned releases). The harness is in the companion PR.
- [x] No em dashes in the page.

## Related issues

- Companion PR with the harness: chinmay-sawant/ownframe-examples#4.
- Blinkless change found while profiling the click: chinmay-sawant/blinkless#83. The numbers in the page do not include it, because it is not released yet.

## Diff stat by extension

| Extension | Files | Insertions | Deletions |
| --- | ---: | ---: | ---: |
| `.md` | 3 | 233 | 0 |
| **Total** | **3** | **233** | **0** |

🤖 Generated with [Claude Code](https://claude.com/claude-code)
