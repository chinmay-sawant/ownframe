## Summary

- Move ownframe to blinkless `v0.2.0` and skialess and skialess/ebiten `v0.1.0`, then fix the places where the engine now behaves differently from what our examples and tests assumed.
- Nine example packages failed after the bump. In each case the engine was right and our example described old behavior. `make test TEST_P=2` now exits 0 with 163 packages ok.

---

## Motivation / context

- The engine causes were fixed upstream in blinkless, not here: blurred box-shadow layers became oval so skialess refused the page (it fell back to the bitmap path), an empty clip-path mask group in fixed chrome, the `rule-visibility-items` shorthand, the `overflow-x` visible axis, two-token `text-emphasis-position`, and `box-decoration-break: slice`.
- See sibling PRs for blinkless, skialess, gowkhtmltopdf.
- Merge order: blinkless PR first, then skialess, then this one.
- `go.mod` pins blinkless and skialess by pseudo-version of commits on their `chore/fixes` branches. Ask the maintainer to use merge commits (not squash) on those PRs. If they are squashed, re-pin after they merge.

---

## Changes

### Dependencies

- `go.mod`, `go.sum`: blinkless `v0.2.0` (tag on the merged blinkless PR #76) in both `go.mod` and `examples/go.mod` (the docs check requires the two to match); skialess and skialess/ebiten `v0.1.0`.

### ZIndex type

- `DisplayOp.ZIndex` is now `int32`. Nine casts to `int` or `int32` at the comparison sites: `internal/page/dirty/diff.go`, `internal/window/replay.go`, `internal/window/update.go`, `internal/motion/transition_discrete.go`, and the tests `internal/motion/transition_test.go`, `internal/page/dirty/diff_alloc_test.go`, `internal/window/test_helpers_test.go`, `examples/builder/loglens/hover_test.go`, `examples/blinkless-all/perf_props_harness_test.go`.

### CI fixes after the first push

- `examples/go.mod`: pinned to the same blinkless as the root module. It still pinned the old one, which failed `docs-check` ("library and examples Go/Blinkless requirements disagree").
- Lint, 4 gosec G115 findings: the z-index stack in `internal/motion/transition_discrete.go` and the helpers in `internal/motion/transition_test.go`, `internal/motion/transition_ext_test.go`, `internal/page/dirty/diff_alloc_test.go` and `internal/window/test_helpers_test.go` now hold `int32` values at the source, so no narrowing conversion is left. No `//nolint`, no config change.
- `graphics` job, `TestSidebarHoverPixels` (examples/builder/loglens): hovering the sidebar "Logs" row made the whole row disappear. This was an engine bug, fixed in blinkless `b7afd3d`: a hover patch numbered its positioned ancestors from 1, so the row sorted under the sidebar background. The bug was hidden before because a broken fallback sent this page down the bitmap path; plain `make test` skips graphics tests.
- `performance` job: `BenchmarkLargeRedraw` went from 3,172 to 19,040 allocs/op in CI (6.00x, budget 2.00x) and `BenchmarkListWorkloads/PerfOff/Resize` 3.51x. Cause and fix are in blinkless `778ccf6`: a per-text-run feature string that was built even for plain text. Locally `LargeRedraw` is 2,208 allocs/op now (12,900 before), the original stack 2,219.

### Pins now point at tags

The three pins moved from pseudo-versions to releases cut after the sibling PRs merged: blinkless `v0.2.0`, skialess `v0.1.0`, skialess/ebiten `v0.1.0`. `examples/go.mod` carries the same blinkless version. The last two pseudo-version pins on this branch were `778ccf6` and `a1d6279` (blinkless commits that are inside `v0.2.0`). In blinkless, `a1d6279` also removes four per-call allocations added with the cascade work; a click redraw in this repo went from 219 to 208 allocs/op (the pre-cascade stack: 209). Measured on Linux against the old stack, time is still about 17% higher for `ClickCount` and 7% for `LargeRedraw`; the gate (1.5x) passes.

### Example fixes (the engine was right)

- `examples/telegram/telegram/pin.go`: no longer subtracts `InsetTop`. Absolute boxes anchor to the padding box (blinkless `787a3d3`), so the old math put the tab bar 27px too high (y 317 instead of 344). `backspace_test.go` mirrors the new formula.
- Column-rule demo, test and captions (`examples/blinkless-all/shapes_demo.go`, `shapes_test.go`, `tab_shapes.go`) follow css-gaps-1 section 3.4: rules paint in gaps, not on outer edges. With 3 columns and text in the first, the counts are: between 0, around 1, all 2, normal 0. The rule-visibility specs in `spec_visual.go` use a container with empty tracks.
- Hyphenation demos (`spec_text.go`) are narrower. A word that fits is no longer hyphenated.
- The `box-decoration-break` demo is visible again, because `slice` now cuts at the line breaks for real.
- `components/chadcn/css/00-base.css`: the `.of-visually-hidden` clip-path rule was removed in one commit and restored in a later one. Net change in this file is none.

---

## Impact

| Area | Impact |
|------|--------|
| **Performance** | Not measured in this PR. Pages that used to hit the bitmap path because of oval shadow layers can stay on the skialess path. |
| **Memory** | Not measured. |
| **Behavior / correctness** | Telegram tab bar moves down 27px to the right place. Column-rule and hyphenation demos match the spec. |
| **API / CLI** | None. |
| **Dependencies** | blinkless and skialess pins move forward (see Changes). |
| **Binary size / build time** | Not measured. |

---

## Breaking changes / migration

| Item | Migration |
|------|-----------|
| None | - |

---

## Test plan

- [x] `make test TEST_P=2` exits 0, 163 packages ok (seen during this work)
- [x] `make graphics-check` exits 0 (all graphics tests, run under Xvfb)
- [x] `make docs-check` passes
- [x] CI on `61dd6ef1`: lint, graphics, test, test-race, sec, performance, module, site, reproducible, gates and CodeQL all pass
- [ ] `make run`: not run

### Commands

```sh
make test TEST_P=2
make graphics-check
make docs-check
```

---

## Related issues

- None.

---

## Follow-ups (out of scope)

- If the blinkless or skialess PRs are squash-merged, re-pin `go.mod` to the merged commits.

---

## Diff stat by extension

| Extension | Files | Insertions | Deletions |
| --- | ---: | ---: | ---: |
| `.go` | 17 | 64 | 39 |
| `.mod` | 1 | 3 | 3 |
| `.sum` | 1 | 16 | 0 |
| **Total** | **19** | **83** | **42** |

## Sibling PRs

Merge in this order, with merge commits (not squash):

1. blinkless: https://github.com/chinmay-sawant/blinkless/pull/76
2. skialess: https://github.com/chinmay-sawant/skialess/pull/1
3. ownframe: https://github.com/chinmay-sawant/ownframe/pull/161 (this PR)
4. gowkhtmltopdf: https://github.com/chinmay-sawant/gowkhtmltopdf/pull/96

🤖 Generated with [Claude Code](https://claude.com/claude-code)
