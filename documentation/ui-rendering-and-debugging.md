# UI rendering and debugging

Implementation notes behind the `ownframe-ui` skill
(`.agents/skills/ownframe-ui/SKILL.md`, with an identical copy at `.claude/skills/ownframe-ui/SKILL.md`). The skill is the how-to; this is how it works
and why.

## How a frame is made

1. `components/html/*.html` and `components/css/*.css` are embedded (`assets.go`). HTML
   templates are compiled into Go by `ownframegen` (`internal/app/view_render_gen.go`,
   regenerate with `go generate ./internal/app`).
2. **blinkless** resolves the CSS and lays the page out into a `layout.Display`: a flat list of
   paint ops (fill, stroke, line, text, image, grid, path) plus boxes. Only properties in the
   blinkless compatibility matrix have an effect.
3. **ownframe** paints the display list:
   - desktop window: GPU renderer in `internal/replay` (Ebiten);
   - `-web`, tests and `/debug/frame.png`: CPU painter in `internal/bitmap`.

Overflow clipping is decided in layout (`blinkless/internal/layout/overflow_clip.go`): a box
clips descendant ops to its padding box. Rectangles, lines, images and paths are shrunk to the
clip or removed. **Text cannot shrink**, so a line that crosses the clip edge needs a recorded
clip that the renderer applies as a pixel scissor.

## Example: scrolling in own-code's chat transcript

own-code's OpenCode chat transcript is scrolled by the app, not by CSS: the engine has no input path
that moves an inner overflow box. `#opencode-transcript` is the clipped viewport,
`#opencode-transcript-inner` is shifted with `position:relative; top:-offset`
(`internal/app/opencode_transcript_scroll.go`). Geometry (`viewH`, `contentH`) is measured from
the laid-out boxes. The thumb size and position matched the measured geometry when checked.

## Debug server (ownframe, `ownframe_debug` builds)

`ownframe/internal/window/debug_server_tag.go`. Compiled out without the tag, loopback only, no
remote opt-in. An app turns it on by setting `WindowOptions.DebugAddr` (examples take
`-debug-addr`; own-code sets it from `-dev` plus `-perf` in `cmd/own-code/main.go`).

| Route | Purpose |
|---|---|
| `/debug/state` | snapshot JSON: size, scroll, boxes, op counts, frame timing |
| `/debug/frame.png` | PNG of the current page |
| `/debug/ops` | filtered op list (`contains`, `y0`/`y1`), capped at 200 |
| `/debug/ops/all` | every op, optional `limit`, `noop=1`; returns `counts` and `total_ops` |
| `/debug/pprof/*` | standard Go `net/http/pprof` profiles for the full host process (app packages, ownframe, blinkless, and Ebiten) |

Because `/debug/pprof/*` wires Go's standard `net/http/pprof` handlers directly into the running binary, any application built on ownframe (such as `own-code`) gets full-process CPU, heap, allocs, goroutine, and trace dumps automatically when built with `-tags ownframe_debug` and given a loopback `WindowOptions.DebugAddr`. No separate pprof listener is needed in the app itself.

**Threading.** The window (game) thread publishes an immutable snapshot about every 500 ms
(`debug_snapshot.go`). The snapshot carries the display list pointer and the viewport rectangle.
HTTP handlers load it without a lock. The display list is replaced, never edited in place, and
`bitmap.Viewport` only reads it, so painting from the HTTP thread is safe. The cost: a capture is
up to one publish gap old (`X-Sample-Age-Ms`).

**What `/debug/frame.png` is not.** It is the page as ownframe draws it. It is not an OS screen
capture: no window chrome, and it is painted by the CPU painter, not the GPU renderer. That is
why the CPU painter had to learn the same overflow scissor as the GPU renderer.

**Op counts vs the dock.** The dock's "total" counts the painting kinds only. `/debug/ops/all`
lists every non-deactivated op (including ones that paint nothing, like links), so it can be
longer; its `counts` field is the dock's tally.

## Case study: a text line painted outside its clip

Found in own-code. Symptom: in the chat transcript the last visible line of a long tool result painted over the
"Ask the agent" box. Scroll maths were correct (thumb ratio 0.34 = 725/2072).

How it was found:

1. A `/debug/state` capture showed the viewport bottom at y=843.6 and the leaking line's box
   starting at y=847.2: outside the viewport, still painted.
2. A headless reproduction (`TestScreenshot...` pattern, same content and scroll offset) listed
   the text ops near the viewport bottom with their recorded clip. **None had a clip.**
3. Reading `clipTextOp` in blinkless showed text was removed only when wholly outside; a line
   crossing the edge was kept whole with no clip. The GPU renderer applied its scissor only to
   images and transformed ops, and the CPU painter never read the clip at all.

Fix (branch `fix/miscellaneous` in blinkless and ownframe):

- blinkless: a text line crossing the clip edge records the clip (`SetOverflowClip`); wholly
  outside is still removed. A small slack ratio avoids needless clips so translated-subtree
  layouts stay identical to a full layout (`TestRelayoutSubtreesAbsTranslate` guards that).
- ownframe: `drawOpAt` scissors text/bullet ops to the recorded clip; `bitmap.paintOp` does the
  same, and `Viewport` shifts and zooms the clip with the op.
- Tests: `TestOverflowClipRecordsStraddlingText` (blinkless),
  `TestDebugServerFramePNGHonorsOverflowClip`, `TestDebugServerServesOps`,
  `TestDebugServerServesAllOps` (ownframe).

## Dependency state

The text-clip fix and the debug routes live on branch `fix/miscellaneous` in blinkless and
ownframe until they are released. An app picks them up by pinning the branch's pseudo-versions
in `go.mod` (the root and `examples/` modules must pin the same blinkless version; `make
docs-check` enforces it), and may keep `replace` lines to local checkouts while developing.
Remove the `replace` lines (then `go mod tidy`) once the fixes are released and the pins are
bumped.

## Known gaps

- The GPU window itself is not captured by any route; `/debug/frame.png` is the CPU painter's view.
- `/debug/frame.png` draws the layout at 1x, so at a zoom other than 100% it shows the page laid out at the zoomed size, not scaled up, and returns 503 in image-fallback mode.
- `z-index` on the chat panel regions blanked own-code's panel (see the skill). The cause in the
  engine or host was not investigated.
