# v0.0.16 - Ponytail Go code review

> **Parent:** [plans/README.md](../../README.md)
> **Baseline:** `master` at `81ed73c7` (Go `1.26.11`, excluding `examples/`)
> **Branch:** `review/ponytail` (fixes applied on top of `a318394c`)
> **Rubric:** Global `~/.claude/skills/ponytail-audit` and `~/.claude/skills/ponytail-review` (correctness, safety, scale, missing tests, speed, and lean cuts)
> **Status:** Linux implementation and verification complete (71 / 76 `[x]`, 5 `[-]` deferred or waiting on Windows runner)

---

## What this repo does

`ownframe` is a Go library that renders HTML and CSS screens through `blinkless` onto an Ebiten window on desktop (Linux, Windows, macOS) and Android, with no browser engine or JavaScript runtime. It also ships a `-web` preview server, a `ui` / `components/chadcn` builder layer, native accessibility bridges (Linux AT-SPI, Windows UIA, Android TalkBack), and the `ownframegen` template compiler.

**Assumed load:** Single-user desktop and mobile GUI apps running at 60 to 120 FPS for hours, paired with local loopback `-web` and debug HTTP servers that may receive concurrent or slow browser requests and untrusted or malformed HTML, CSS, images, or clipboard payloads.

---

## Phase summary

| Order | Phase | Scope | Tasks | Closed | Deferred / Windows | Closure Gates | File |
| :---: | :--- | :--- | :---: | :---: | :---: | :---: | :--- |
| 1 | **Phase 1: High impact (Must fix)** | Panics, FD leaks, decompression bomb, depth-guard bypass, IME/form/style corruption, HTTP lock-across-write, WSLg UI stalls, `ownframegen` crashes and bad codegen | **21** | **20** | **1** (`PNT-H04`) | **2 / 3** | [phase-01-high-impact.md](phase-01-high-impact.md) |
| 2 | **Phase 2: Medium impact (Should fix) - Correctness, scale, speed & tests** | X11/AT-SPI/UIA/Wayland races and unbounded queues, form/nav/dirty/zoom leaks, missing IME and backdrop tests, hot-path scans and allocations | **18** | **17** | **1** (`PNT-M03`) | **2 / 3** | [phase-02-medium-impact-correctness-and-scale.md](phase-02-medium-impact-correctness-and-scale.md) |
| 3 | **Phase 3: Medium impact (Should fix) - Lean cuts & dead packages** | Unreachable `internal/state` store, dead `internal/runtimebehavior`, `internal/perfcheck`, `internal/viewtransition`, finished `migrate-ui-builder`, duplicated preview/HTTP/D-Bus/scanner code | **17** | **15** | **2** (`PNT-L06`, `PNT-L14`) | **3 / 3** | [phase-03-medium-impact-lean-and-cleanup.md](phase-03-medium-impact-lean-and-cleanup.md) |
| 4 | **Phase 4: Low impact (Nice to have)** | Minor edge cases (`NaN`/`Inf`, int64 overflow, UTF-8 byte loops, cleared audio gen), stdlib replacements, and small helper cleanup | **20** | **19** | **1** (`PNT-N10`) | **2 / 2** | [phase-04-low-impact.md](phase-04-low-impact.md) |
| | **Total** | | **76** | **71** | **5** | **9 / 11** | |

---

## Execution and evidence rules

- Use one state per row across all phase files:
  - `[ ]` open, not yet implemented or not proven.
  - `[x]` implemented and proven with commit hash, exact command, exit status, and observed result beside the row.
  - `[-]` intentionally deferred with a concrete reconsideration condition.
- Write a failing regression test (or `-race` reproducer) before fixing each bug wherever headless testing works.
- Never mark a Windows, WSLg, or macOS native row `[x]` from Linux-only compilation. Record actual host or CI runner evidence, or leave open explicitly.
- Keep `AGENTS.md` invariants intact: `ownframe.Page` stays wrapped with an unexported `*page.Page`, no unapproved root `type X =` aliases, no new `examples/` imports of `ownframe/internal/`, and clipboard tests keep `clipboard.UseMemory(true)`.
- Every code phase requires `gofmt`, `make lint`, `make test`, and `make test-race`. Changes touching paint, replay, motion, or windowing also require `make graphics-check`.

---

## Verification summary (`review/ponytail`)

- `make lint` (`GOLANGCI_LINT_VERSION=v2.15.0`): exited `0` (0 issues across Go library and examples, docs-check, plans-check, repo-size-check, examples-check, internal-import-check, ui-gen-check, and website ESLint).
- `make test` (`go test -p 4 ./... ./examples/...`): exited `0`.
- `make test-race` (`go test -race -p 1 ./...`): exited `0`.
- `make graphics-check` (`bash scripts/check-graphics.sh`): exited `0`.
- `make build BUILD_P=4` (`go vet -p 4 ./... ./examples/...`): exited `0`.
- `GOOS=windows GOARCH=amd64 go vet -p 4 ./internal/...`: exited `0`.
- `cd scripts && GOWORK=off go test -p 1 ./...`: exited `0`.

## Verdict and lean summary

- **Verdict:** All 71 Linux-verifiable items are fixed and verified; 4 Windows-only runtime items (`PNT-H04`, `PNT-M03`, `PNT-L14`, `PNT-N10`) have code landed and `GOOS=windows GOARCH=amd64 go vet` clean, awaiting a Windows `go test -race` run (`P1-GATE-03`, `P2-GATE-03`). `PNT-L06` (`animationpreview` / `transitionpreview` merge) is deferred because only ~60-80 lines are shared across distinct `Player`/`Renderer` APIs.
- **Not checked:**
  - `examples/` (excluded from the audit; updated only in `examples/builder/ui-builder` for `PNT-L16` and vetted with `make build`/`make test`/`make lint`).
  - Generated and third-party files: `ui/properties_generated.go` (2,053 lines), `frontend/node_modules/flatted/golang/...`.
  - Assembly thunks: `internal/uia/hit_windows_amd64.s`, `internal/uia/hit_windows_arm64.s`.
  - Largest internal files sampled rather than read line-by-line during the initial audit (`internal/page/{dirty.go,form.go,gesture.go,motion_wire.go,render.go}`, `internal/page/dirty/diff.go`, `internal/motion/{bind.go,compose.go,player.go,svg.go,transition.go,transition_discrete.go,values.go}`, `internal/replay/{layer.go,layer_cache.go,chunk_plan.go,shapes.go,borders.go,xform.go}`, `internal/bitmap/{path.go,shape.go,text_transform.go}`, `internal/window/{chrome.go,devtools*.go,text_select.go,scrollbar*.go,pointer.go,keys.go,touch.go,window_drag.go,window_fit*.go,perf*.go,replay*.go,paint_surface.go}`, `internal/web/{boot_script.go,shell.go,reload.go,areas.go}`).
