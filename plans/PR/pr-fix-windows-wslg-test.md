# fix(ci): force the WSL answer in the WSLg workarea cache test

Filled copy of [`skills/PR/PR_TEMPLATE.md`](../../skills/PR/PR_TEMPLATE.md).

- Base: `master`
- Head: `fix/windows-wslg-workarea-test`

---

## Summary

`master` CI has been red on `windows-arm64` and `native-package (windows-latest)` since #152. One test, `TestWSLgHostWorkareaNegativeCacheAndOffMutex`, fails on Windows because it depends on `detectWSL`, which only answers true on Linux. The test now forces that answer, so it runs on every platform.

---

## Motivation / context

- Plans: none.
- #152 added the test. `master` was green at #151 and red from #152, #153, #154 and #155. Both failing Windows jobs print the same single failure: `chrome_placement_test.go:822: async workarea probe did not finish`.
- The test sets `WSL_DISTRO_NAME` and calls `sync.OnceValue(detectWSL)`. `detectWSL` returns false when `runtime.GOOS != "linux"`, so on Windows `isWSLg()` is false, `wslgHostWorkareaWithProbe` returns before it starts the async probe, and the test waits two seconds for a probe that never runs.
- The code is right: Windows is not WSL. The test only needed to stop depending on the host OS.
- Issues: none.

---

## Changes

- `internal/window/chrome_placement_test.go`: the test replaces `isWSLOnce` with `sync.OnceValue(func() bool { return true })` and no longer sets `WSL_DISTRO_NAME`. It keeps `WAYLAND_DISPLAY`, so `isWSLg()` is true on every OS. The cache, probe and mutex assertions are unchanged.

---

## Impact

| Area | Impact |
|------|--------|
| **Performance** | None. |
| **Memory** | None. |
| **Behavior / correctness** | None in the library. Test only. |
| **API / CLI** | None. |
| **Dependencies** | None. |
| **Binary size / build time** | None. |

---

## Breaking changes / migration

| Item | Migration |
|------|-----------|
| None | - |

---

## Test plan

- [x] `go test ./internal/window -run TestWSLgHostWorkareaNegativeCacheAndOffMutex` passes on Linux
- [x] `go test ./internal/window -run 'WSL|Workarea|Placement|Chrome|Maximize'` passes on Linux
- [x] `GOOS=windows GOARCH=arm64 go vet ./internal/window` and `GOARCH=amd64` are clean
- [x] `golangci-lint run ./internal/window/`: 0 issues
- [ ] CI `windows-arm64` and `native-package (windows-latest)` go green. I could not run a Windows test here, so this PR's CI run is the check.

---

## Related issues

- None.

---

## PR metadata checklist (author)

- [x] Self-assigned (`--assignee @me`)
- [x] Labels applied
- [x] Related issues filled (none exist)
- [x] Filled body committed under `plans/PR/pr-fix-windows-wslg-test.md`

---

## Follow-ups (out of scope)

- Other tests that call `detectWSL` or read WSL environment variables would fail the same way on Windows if they existed. None fail in the current Windows runs.

---

## Diff stat by extension

Generated with `bash scripts/pr-diff-stat.sh origin/master` before this file was added.

| Extension | Files | Insertions | Deletions |
| --- | ---: | ---: | ---: |
| `.go` | 1 | 4 | 2 |
| **Total** | **1** | **4** | **2** |
