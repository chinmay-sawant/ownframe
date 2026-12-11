# refactor: tidy Go idioms, report clipboard write errors, and add ownframe.SetLogger

Filled copy of [`skills/PR/PR_TEMPLATE.md`](../../skills/PR/PR_TEMPLATE.md).

- Base: `master`
- Head: `refactor/go-idioms-cleanup`

---

## Summary

A review of the library (everything except `examples/`) found a few Go idiom gaps. This PR fixes the ones that are safe to fix now: `ctx` argument order, test-only package globals, a clipboard `Write` that dropped its error, and 33 direct writes to the process-wide `log` package. Behavior is unchanged except that `Write` now returns its error and library messages can be redirected with `ownframe.SetLogger`.

---

## Motivation / context

- Plans: none. This came from an architecture and Go-idiom review of the library.
- The review also named renaming the door methods (`Form().FormValue` to `Form().Value`), removing the per-method nil guards on `ownframe.Page`, and splitting `page.Page` and the `window` globals. None of those are in this PR. See **Follow-ups**.
- Issues: none.

---

## Changes

### Idiom fixes (`a87cda93`)

- `internal/page`: 42 unexported helpers took `(p *Page, ctx, ...)`; they now take `(ctx, p, ...)`. Declarations and call sites were rewritten with an AST tool, not by hand.
- `internal/uia`: two `errors.New("..." + err.Error())` calls now use `fmt.Errorf("...: %w", err)`, so `errors.Is` and `errors.As` still see the syscall error.
- `internal/window`: `endBatchQuiet` logs a recovered panic instead of discarding it. The cancelled-context error from the dead draw is still ignored on purpose.
- A scan of every `fmt.Errorf` for an `err` argument without `%w` found no other case, so the `%w` count in the review was leaf errors.

### Test-only globals moved onto their owners (`db9e10cc`)

- The template and theme file reader is an unexported `Config` field and a `Page` field, replacing the package-level `srcFiles` and `installSourceReader`.
- The form hash and button-rewrite counters live on `Page` (`syncCounts`), so one page's count no longer leaks into another's.
- The replay group-plan and chunk-plan counters live on the renderer's plan cache. Production folds go through `Renderer.foldChunks`.
- The `asciiGlyphs` table and its `init()` are gone. `content[i:i+1]` is the same alloc-free glyph, and `TestGlyphAt_ASCIIZeroAllocs` still passes.

### Clipboard `Write` reports its error (`ae48f22e`)

- `ownframe.Write` and `internal/clipboard.Write` return `error`, wrapping `ErrUnavailable` when the OS clipboard cannot store the text. `Read` already returned one.
- Callers that ignore the result still compile. They now say so with `_ =`, which `errcheck` requires. The window skips a failed copy so it never ends the frame loop, the same way paste does.
- The clipboard package tests assert on the error, and a new test proves it reaches the caller.

### Library messages go through a host-owned logger (`9c3a0900`)

- New `internal/diag` holds one `*slog.Logger` slot with `Info`, `Warn` and `Error`. It defaults to `slog.Default`, so output goes where it did before until the host sets a logger.
- New `ownframe.SetLogger(*slog.Logger)`. `nil` restores the default.
- All 33 `log.Print*` calls in `internal/` log structured fields (`name`, `panic`, `err`, `channel`).
- An `internal/ipc` test that captured the global `log` now captures through `diag`.
- `documentation/crash.md` describes the hook.

---

## Impact

| Area | Impact |
|------|--------|
| **Performance** | None expected. The glyph lookup and the counters are the same cost. No benchmark was re-run. |
| **Memory** | None. The glyph table (128 strings) is gone. |
| **Behavior / correctness** | A failed OS clipboard write is now reported to the caller of `Write`. Library messages keep going to the standard `log` output by default, now with a level and `key=value` fields. |
| **API / CLI** | `Write(text string)` becomes `Write(text string) error`. Added `SetLogger`. |
| **Dependencies** | None. `log/slog` is standard library. |
| **Binary size / build time** | None. |

---

## Breaking changes / migration

| Item | Migration |
|------|-----------|
| `ownframe.Write` now returns `error` | Source compatible. A call that ignores the result still compiles. Add `_ =` or check the error. Method values or function variables typed `func(string)` need a wrapper. |

---

## Library freeze (until Page wrap)

- [x] No new `type X =` at the module root except documented re-exports
- [x] No new `func (p *Page)` on `internal/page` that exists only so `ownframe.Page` grows
- [x] No new example `ownframe/internal/` imports (`make internal-import-check`)
- [x] No synonym names
- [x] New exported API takes and returns standard or `ownframe` types (`SetLogger` takes `*slog.Logger`)
- [x] Library code panics only for invariants; new user-facing failure paths return `error`
- [x] `context.Context` stays the first parameter where the function does I/O, cancel, or deadline
- [x] No new examples

## Test plan

- [x] `golangci-lint run ./...` on the root module: 0 issues
- [x] `golangci-lint run` on the example packages that changed: 0 issues
- [x] `go vet` on the root, `internal/...` packages touched, and the example packages touched; `GOOS=windows go vet ./internal/window ./internal/clipboard ./internal/uia`; `-tags ownframe_debug go vet ./internal/window ./internal/web`
- [x] Targeted tests: `internal/diag`, `internal/clipboard`, `internal/ipc`, `internal/safego`, `internal/web`, and filtered runs in `internal/page`, `internal/replay`, `internal/window` and the root package
- [ ] `make test` and `make test-race` run in CI, not locally

### Commands

```sh
golangci-lint run ./...
go test ./internal/diag ./internal/clipboard ./internal/ipc ./internal/safego ./internal/web -count=1
```

---

## Related issues

- None.

---

## PR metadata checklist (author)

- [x] Self-assigned (`--assignee @me`)
- [x] Labels applied
- [x] Related issues filled (none exist)
- [x] Filled body committed under `plans/PR/pr-go-idioms-cleanup.md`

---

## Follow-ups (out of scope)

- Rename the stuttering door methods (`Form().FormValue` to `Value`, `Scroll().ScrollOffset` to `Offset`). `plans/v0.0.4/go-review-hardening/phase-04-p2-ci-modules-and-api-hygiene.md` records a `v0.0.x` compatibility freeze on these names, so it needs a deprecation window decided before `v1.0`.
- Per-method nil guards on `ownframe.Page` stay. `TestNilAndZeroPageMethodsDoNotPanic` requires a nil and a zero `Page` to be safe.
- `Access().AccessibilityTree` cannot be renamed alone because `Access` satisfies `host.Accessible`, which the AT-SPI, UIA and Android bridges implement.
- The `internal/window` window-manager state stays process-wide. Ebiten runs one OS window per process, and `RequestClose`, `Maximized` and `ContentCursorPosition` are exported package functions with no shell.
- Splitting `page.Page` (179 methods) is a multi-PR extraction. `dirty` is the suggested first slice.

---

## Reviewer checklist

- [ ] Behavior matches summary and test plan
- [ ] No unrelated changes in diff
- [ ] Public API changes documented (`Write` returns `error`, `SetLogger` added)
- [ ] No new root aliases, synonym methods, or example `internal/` imports
- [ ] No secrets or generated artifacts committed
- [ ] Diff-stat-by-extension table pasted at the bottom

---

## Diff stat by extension

Generated with `bash scripts/pr-diff-stat.sh master` before this file was added.

| Extension | Files | Insertions | Deletions |
| --- | ---: | ---: | ---: |
| `.go` | 75 | 490 | 334 |
| `.md` | 2 | 5 | 1 |
| **Total** | **77** | **495** | **335** |
