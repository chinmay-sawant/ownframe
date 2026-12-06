# OwnFrame v0.0.15

Dependency release on top of `v0.0.14`. It moves the Blinkless pin from `v0.1.14` to the published `v0.1.15`. Blinkless `v0.1.15` is a patch release with no engine change, so OwnFrame paints, lays out and behaves as in `v0.0.14`.

- Range: `v0.0.14` through `v0.0.15` (2026-12-06), one pin PR and one follow-up examples PR
- Engine: pins `github.com/chinmay-sawant/blinkless` to the published `v0.1.15` in `go.mod` and `examples/go.mod` (it was `v0.1.14`)
- Examples module: `examples/v0.0.15` is tagged separately and pins `ownframe v0.0.15` (follow-up PR)

## Summary

| Area | What changed |
| :--- | :--- |
| **Engine pin (`go.mod`, `go.sum`)** | `github.com/chinmay-sawant/blinkless` moves from `v0.1.14` to **`v0.1.15`**. Only the `blinkless` lines in `go.sum` change. |
| **Examples module (`examples/go.mod`, `examples/go.sum`)** | Same `blinkless` pin, so the two modules stay equal. The `ownframe` pin moves to `v0.0.15` in the follow-up PR, after the root tag exists. |
| **Website (`frontend/`)** | The install command and the site check show `go get github.com/chinmay-sawant/ownframe@v0.0.15`. This ships in the follow-up PR, as #141 did for `v0.0.14`. |

## What Blinkless v0.1.15 brings

Blinkless `v0.1.15` (released 2026-12-06) includes its PR #65 and PR #66:

- The Blinkless site now reports `v0.1.15` and carries the current CSS catalog: 785 properties, 777 implemented, 0 partial, 0 unsupported, 8 intentionally ignored. The count of 777 is the same as in `v0.1.14`.
- A race in Blinkless tests is fixed. Parallel SVG tests called `emulatePresentation` without holding `canvasSem`, the lock production rasterization takes. They now take it through a test helper. This changes test scheduling only, not engine behavior or the public API.

## Behavior notes

- No painter, window, layout or CSS change in OwnFrame. The diff against `v0.0.14` is the two module manifests, their checksums, these notes, the PR body and the website install command.
- There is no public `ownframe` API change.

## Validation

- `make module-check` on the pin PR: the isolated consumer compiles with no workspace and no `replace`.
- `go build .` and `go vet` on the root module pass with `GOWORK=off`.
- CI on both PRs runs `make test`, `make lint`, `make test-race` and the site check.

## Known limitations

- Unchanged from `v0.0.14`: elliptical corners, dashed borders, diagonal lines, paths, images, grids, skewed or projective transforms, `box-shadow`, gradients and `clip-path` are still on the legacy painters.
- Audible output from the audio and video tabs in `examples/blinkless-all` was not confirmed on WSL.

## Pull requests

- chore(deps): pin the published blinkless v0.1.15 in both modules, with these release notes
- chore(examples): pin ownframe v0.0.15 and show the v0.0.15 install command on the site (after the `v0.0.15` tag)

## Install

```sh
go get github.com/chinmay-sawant/ownframe@v0.0.15
```

## Breaking changes

None.
