## Summary

Update all `github.com/chinmay-sawant/*` dependencies in `go.mod` to their current `master` pseudo-versions: `blinkless` `v0.2.3-0.20261223142003-6059d1550526` (`6059d15`), `skialess` `v0.2.1-0.20261223145230-959ad55baa19` (`959ad55`), and `skialess/ebiten` `v0.2.1-0.20261223145230-959ad55baa19` (`959ad55`). Update `firstElementOp` in `internal/page/motion_test.go` to read `p.FallbackDisplay()` when `p.Display()` is nil, matching `skialess`'s intentional bitmap fallback for projected 3D quads.

---

## Motivation / context

- Upstream PRs: `chinmay-sawant/blinkless#105`, `chinmay-sawant/skialess#9`, `chinmay-sawant/skialess#10`
- Issues: see **Related issues**

---

## Changes

### Dependencies

- `go.mod`, `go.sum`, `go.work.sum`:
  - `github.com/chinmay-sawant/blinkless`: `v0.2.1` -> `v0.2.3-0.20261223142003-6059d1550526`
  - `github.com/chinmay-sawant/skialess`: `v0.1.0` -> `v0.2.1-0.20261223145230-959ad55baa19`
  - `github.com/chinmay-sawant/skialess/ebiten`: `v0.1.0` -> `v0.2.1-0.20261223145230-959ad55baa19`

### Tests

- `internal/page/motion_test.go`: fall back to `p.FallbackDisplay()` in `firstElementOp` when `p.Display()` is nil, because static perspective pages intentionally use the bitmap painter for projected quads.

### Process

- `plans/PR/pr-bump-blinkless-skialess.md`: PR body kept in sync with the GitHub PR.

---

## Impact

| Area | Impact |
|------|--------|
| **Performance** | All 33 core rows in `scripts/perf-baseline.sh` + `make bench-gate` pass (`0.99x` to `1.25x`), plus 54 scale/layout rows (`0.96x` to `1.21x`) and 12 GPU raster rows (`0.97x` to `1.02x`) |
| **Memory** | Zero allocation regressions across all 99 benchmark rows |
| **Behavior / correctness** | Pulls in `blinkless` v0.2.2 + `6059d15` layout/perf fixes and `skialess` v0.2.0 + `959ad55` painter fixes; Drawers and InputOTP stay on GPU replay |
| **API / CLI** | None |
| **Dependencies** | All `github.com/chinmay-sawant/*` pins moved to their `master` pseudo-versions |
| **Binary size / build time** | Negligible |

---

## Breaking changes / migration

| Item | Migration |
|------|-----------|
| None | - |

---

## Test plan

- [x] `go mod verify`
- [x] `make test TEST_P=2` (under `xvfb-run`)
- [x] `make lint` (all 8 checks including `golangci-lint v2.15.0`, `docs-check`, `plans-check`, `repo-size-check`, website ESLint)
- [x] `make graphics-check` (all Xvfb GPU/window pixel tests)
- [x] `make module-check`
- [x] `make test-race`
- [x] `go test -p 1 -tags ownframe_debug ./internal/web`
- [x] `go test -p 1 -count=1 -run Sec ./...`
- [x] Cross-OS `go vet` (`wasm`, `windows`, `darwin`)
- [x] `scripts/perf-baseline.sh` + `make bench-gate` against pre-update `master` (`282d282a`)

### Commands

```sh
go mod verify
xvfb-run -a make test TEST_P=2
make lint
make graphics-check
make module-check
make test-race
go test -p 1 -tags ownframe_debug ./internal/web
go test -p 1 -count=1 -run Sec ./...
GOOS=js GOARCH=wasm go vet -p 1 ./internal/... .
GOOS=windows go vet -p 1 ./internal/... .
GOOS=darwin go vet -p 1 ./internal/... .
sh scripts/perf-baseline.sh --count 3 --benchtime 500ms --out /tmp/ownframe-final.txt --baseline /tmp/ownframe-base.json --max-ratio 1.5
make bench-gate BENCH_REF=/tmp/ownframe-base.txt BENCH_CAND=/tmp/ownframe-final.txt
```

---

## Screenshots / sample output

```
make test: all packages ok
make lint: 8/8 checks PASS
make graphics-check: all Xvfb pixel tests PASS
make module-check: 1174 archive entries; isolated consumer compiled with no workspace or replace
make test-race: all packages ok
make bench-gate: 33 rows checked, all within budget (0.99x - 1.25x, zero alloc regressions)
```

---

## Related issues

- Relates to chinmay-sawant/blinkless#105
- Relates to chinmay-sawant/skialess#9
- Relates to chinmay-sawant/skialess#10

---

## PR metadata checklist (author)

- [x] Self-assigned (`--assignee @me`)
- [x] Labels applied (`enhancement`)
- [x] Related issues filled
- [x] Filled body committed under `plans/PR/pr-bump-blinkless-skialess.md`

---

## Follow-ups (out of scope)

- Sync `ownframe-examples/go.mod` when cutting the next `ownframe` release tag.

---

## Reviewer checklist

- [x] Behavior matches summary and test plan
- [x] No unrelated changes in diff
- [x] Public API / CLI changes documented (none)
- [x] New rules have fixture coverage when applicable
- [x] PR has assignee and labels
- [x] Related issues use correct Closes/Relates keywords
- [x] No secrets or generated artifacts committed
- [x] Diff-stat-by-extension table pasted at the bottom

---

## Diff stat by extension

| Extension | Files | Insertions | Deletions |
| --- | ---: | ---: | ---: |
| `.go` | 1 | 8 | 2 |
| `.md` | 1 | 144 | 0 |
| `.mod` | 1 | 3 | 3 |
| `.sum` | 2 | 14 | 9 |
| **Total** | **5** | **169** | **14** |
