# chore: bump Go to 1.26.12 and golang.org/x/net to v0.64.0

Filled copy of [`skills/PR/PR_TEMPLATE.md`](../../skills/PR/PR_TEMPLATE.md).

- Base: `master`
- Head: `chore/bump-go-1.26.12`

---

## Summary

Bumps the Go toolchain pin from `1.26.11` to `1.26.12` across the workspace, root and example modules, orphan sentinel modules, `CONTRIBUTING.md`, and GitHub Actions workflows. Upgrades `golang.org/x/net` from `v0.61.0` to `v0.64.0` along with its `golang.org/x/sync`, `golang.org/x/sys`, and `golang.org/x/text` updates, and verifies `govulncheck` reports zero affected vulnerabilities.

---

## Motivation / context

- Plans: none
- Issues: none

---

## Changes

### Go toolchain and workspace pins

- Updated `go.work`, `go.mod`, `examples/go.mod`, and `scripts/go.mod` from `go 1.26.11` to `go 1.26.12`, then ran `go work sync`.
- Updated orphan sentinel `go.mod` files in `assets/`, `browser/`, `docs/`, `documentation/`, `frontend/`, `plans/`, and `skills/` to `go 1.26.12`.
- Kept `github.com/chinmay-sawant/blinkless` pinned to `v0.1.16-0.20261210190115-faeeec6552ac` in both `go.mod` and `examples/go.mod`.
- Updated `CONTRIBUTING.md` line 9 from `1.26.11` to `1.26.12`.
- Updated `go-version` from `"1.26.11"` to `"1.26.12"` across `.github/workflows/ci.yml`, `.github/workflows/dependency-review.yml`, `.github/workflows/release.yml`, and `.github/workflows/vuln.yml`.

### Dependency updates

- Root `go.mod` and `go.sum`: upgraded `golang.org/x/net` from `v0.61.0` to `v0.64.0`, `golang.org/x/sync` from `v0.24.0` to `v0.25.0`, `golang.org/x/sys` from `v0.49.0` to `v0.50.0`, and `golang.org/x/text` from `v0.43.0` to `v0.44.0`.
- `examples/go.mod` and `examples/go.sum`: applied the same `golang.org/x/net`, `golang.org/x/sync`, `golang.org/x/sys`, and `golang.org/x/text` upgrades.

---

## Impact

| Area | Impact |
|------|--------|
| **Performance** | None. |
| **Memory** | None. |
| **Behavior / correctness** | Moves both modules and CI runners onto Go `1.26.12` and `golang.org/x/net` `v0.64.0`. |
| **API / CLI** | None. |
| **Dependencies** | Upgrades `golang.org/x/net` `v0.61.0` -> `v0.64.0`, `golang.org/x/sync` `v0.24.0` -> `v0.25.0`, `golang.org/x/sys` `v0.49.0` -> `v0.50.0`, `golang.org/x/text` `v0.43.0` -> `v0.44.0`. |
| **Binary size / build time** | None expected beyond the `1.26.12` patch toolchain. |

---

## Breaking changes / migration

| Item | Migration |
|------|-----------|
| Go `1.26.12` toolchain directive in `go.mod`, `examples/go.mod`, `scripts/go.mod`, and `go.work` | Install Go `1.26.12` or let `GOTOOLCHAIN=auto` download it. |

---

## Test plan

- [x] `govulncheck ./...` on root and `examples/`
- [x] `make lint`
- [x] `make test`
- [x] `make test-race`
- [x] `make build BUILD_P=4`

### Commands

```sh
cd scripts && GOWORK=off go tool govulncheck -C .. -show verbose ./...
cd examples && govulncheck -show verbose ./...
make lint
make test
make test-race
make build BUILD_P=4
make plans-check docs-check lint
```

---

## Screenshots / sample output

```text
Your code is affected by 0 vulnerabilities.
PASS maintenance tooling
PASS linter version regression
PASS Go library and examples (v2.15.0)
PASS documentation snippets
PASS plan states
PASS tracked file size guardrail
PASS example maintenance inventory
PASS example internal imports
PASS ui generated properties drift
PASS website ESLint
```

---

## Related issues

- None.

---

## PR metadata checklist (author)

- [x] Self-assigned
- [x] Labels applied
- [x] Related issues filled
- [x] Filled body committed under `plans/PR/pr-bump-go-1.26.12.md`

---

## Follow-ups (out of scope)

- Note on `make vuln`: the root scan passes with 0 affected vulnerabilities, and the examples scan in `Makefile` sets `GOWORK=off`, which resolves `ownframe` to `v0.0.15` before `SpringConfig` landed on `master`. Running `govulncheck` inside `examples/` with workspace mode enabled passes with 0 affected vulnerabilities.

---

## Reviewer checklist

- [x] Behavior matches summary and test plan
- [x] No unrelated changes in diff
- [x] Public API / CLI changes documented
- [x] No new root aliases, synonym methods, or example `internal/` imports
- [x] PR has assignee and labels
- [x] No secrets or generated artifacts committed
- [x] Diff-stat-by-extension table pasted at the bottom

---

## Diff stat by extension

| Extension | Files | Insertions | Deletions |
| --- | ---: | ---: | ---: |
| `.md` | 2 | 144 | 1 |
| `.mod` | 10 | 18 | 18 |
| `.sum` | 2 | 18 | 32 |
| `.work` | 1 | 1 | 1 |
| `.yml` | 4 | 19 | 19 |
| **Total** | **19** | **200** | **71** |
