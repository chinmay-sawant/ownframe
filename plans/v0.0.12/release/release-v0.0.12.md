# OwnFrame v0.0.12

Release on top of `v0.0.11`, delivering display debugging routes, text clipped to its overflow box, scrolling text fields, Windows frame-pacing fixes, and a Blinkless pin to the published `v0.1.13`.

- Range: `v0.0.11` through `v0.0.12` (2026-11-30)
- Engine: pins `github.com/chinmay-sawant/blinkless` to `v0.1.13`

## Summary

| Area | What changed |
| :--- | :--- |
| **Display debugging (`internal/window`, `internal/web`)** | Dev-mode listener serves `GET /debug/frame.png`, `GET /debug/ops` (filters `contains`, `y0`, `y1`) and `GET /debug/ops/all` (every op, `?limit=`, `?noop=1`, a per-kind `counts` summary). `/debug/ops` also reports each op's owner, font and display scale. Devtools Frame and Elements state is exposed on `/debug/state` and `/debug/devtools`. The dev-dock outline key `o` only fires while the dock has the keyboard (#130). |
| **Clipping and hit testing (`internal/replay`, `internal/bitmap`, `internal/hit`)** | Text that crosses an `overflow` edge is scissored to its recorded clip in both the GPU and CPU renderers. A hit-test change that ignored clipped-out boxes was added, reverted, and re-added after its example test was fixed. |
| **Forms (`internal/form`)** | Text fields scroll and clip so typed text never leaves its box; transformed text fields are left as laid out; the midpoint ratio is a named constant. |
| **Window pacing (`internal/window`)** | The fast loop is left 50 ms after input instead of 250 ms. Windows uses a 1 ms pace timer, throttles UIA publishes and publishes UIA lazily; `DrawFixed` is cached offscreen. |
| **Motion (`internal/motion`)** | Cached index topology is validated before reuse. |
| **Docs and tooling** | Added the `ownframe-ui` skill and display-debugging notes; refreshed `go.work.sum`; UI-builder example tests scroll clipped targets into view. |
| **Dependencies** | Blinkless is pinned to the published `v0.1.13` tag; the local `replace` lines are gone. The examples module follows in its own PR after this release. |

## Breaking changes

None.
