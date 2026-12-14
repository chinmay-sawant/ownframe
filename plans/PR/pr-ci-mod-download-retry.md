# fix(ci): retry go mod download and disable fail-fast in cross

Filled copy of [`skills/PR/PR_TEMPLATE.md`](../../skills/PR/PR_TEMPLATE.md).

- Base: `master`
- Head: `fix/ci-mod-download-retry`

---

## Summary

`master` CI run `49360479444` failed in `reproducible` and `cross (386)` on transient HTTP/2 `INTERNAL_ERROR` resets during Go module downloads, and `cross (386)` canceled `cross (arm)` because `cross.strategy` had no `fail-fast: false`. This change adds bounded retries (3 attempts with 5s/10s backoff) to module download steps in `.github/workflows/ci.yml` and sets `fail-fast: false` on `cross`.

---

## Motivation / context

- Plans: none.
- `master` CI run `49360479444` passed every code, lint, security, performance, race, and packaging gate, failing only on `cross (386)` (`go vet` cold module download) and `reproducible` (`go mod download`), with `cross (arm)` canceled as a side effect.
- `native-package` and `windows-arm64` also run with `cache: false` and download modules without retries.
- Issues: none.

---

## Changes

### `.github/workflows/ci.yml`

- `cross`: set `strategy.fail-fast: false` so a failure on one arch does not cancel the sibling arch, and add a `Download module graph` pre-download step with 3 attempts (5s/10s backoff) before `go vet`.
- `reproducible`: replace the two unretried `go mod download` steps with a `Download both module graphs` step that retries both `.` and `examples` (3 attempts, 5s/10s backoff).
- `native-package`: add the same 3-attempt retry loop to `Download both module graphs`.
- `windows-arm64`: add a `Download module graph` pre-download step with the same 3-attempt retry loop before `go vet`.

---

## Impact

| Area | Impact |
|------|--------|
| **Performance** | None on the happy path; up to 15s backoff per module only on transient proxy errors. |
| **Memory** | None. |
| **Behavior / correctness** | CI only; no library or example code changes. |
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

- [x] `zizmor .github/workflows/ci.yml`: 0 findings
- [x] YAML syntax check via Python `yaml.safe_load`: OK
- [x] `make plans-check`
- [ ] PR CI (`lint-actions` runs `actionlint` + `zizmor`, plus `reproducible` and PR gates)

---

## Related issues

- None

---

## PR metadata checklist (author)

- [x] Self-assigned (`--assignee @me`)
- [x] Labels applied (`ci`, `bug`)
- [x] Related issues section filled
- [x] Filled body committed under `plans/PR/pr-ci-mod-download-retry.md`

---

## Diff stat by extension

| Extension | Files | Insertions | Deletions |
| --- | ---: | ---: | ---: |
| `.md` | 1 | 87 | 0 |
| `.yml` | 1 | 47 | 4 |
| **Total** | **2** | **134** | **4** |
