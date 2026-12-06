# OwnFrame v0.0.14

Release on top of `v0.0.13`, delivering the painters and window behavior for Blinkless `v0.1.14`: gradient, color and image fills on HTML text, page text selection, scroll physics and styled scrollbars, page zoom through the Ebiten layout, and a `blinkless-all` example with audio and video player tabs. The Blinkless pin moves from a master pseudo-version to the published `v0.1.14` tag.

- Range: `v0.0.13` through `v0.0.14` (2026-12-06), 21 commits and four merged PRs (#136 to #139), 181 files, +25,442 / -392 (measured at `f0541e22`, before the pin PR)
- Engine: pins `github.com/chinmay-sawant/blinkless` to the published `v0.1.14` in `go.mod` and `examples/go.mod` (it was `v0.1.14-0.20261205140508-bc15bc305eeb`)
- Examples module: `examples/v0.0.14` is tagged separately and pins `ownframe v0.0.14` (follow-up PR)

## Summary

| Area | What changed |
| :--- | :--- |
| **Gradient text (`internal/replay`, `internal/bitmap`)** | Both painters draw `fill-image` and `stroke-image` gradients, colors and `url()` images on HTML text. The glyphs go into a temporary mask, the gradient image is drawn at its rectangle, and the gradient stays only under the glyphs. The window painter reads the three new Blinkless accessors, `DisplayOp.TextFillImage`, `TextStrokeFillImage` and `TextStrokeAlpha`. |
| **Transformed gradient text (`internal/replay`, `internal/masking`)** | Under rotate, scale, skew and 3D transforms the glyph mask and the gradient go through one matrix, at any zoom, so the gradient turns with the text. Vertical writing modes keep their gradient in the run's own text space. `RotateDeg` is the engine's y-up angle, so the sign was flipped in masking and in the software painter: `vertical-rl` text was drawn counter-clockwise and outside its box. |
| **Text fill cache (`internal/replay/text_fill_cache.go`)** | Composed gradient runs are cached (LRU, size limited). The key holds the run, the linear part of its transform, the colors and each gradient image with its rectangle. A run over 1024 px a side or 2M pixels, or one that changes every frame, borrows pooled scratch images. Per-frame allocations for a static run fall from 17 to 4. The cache is freed by `Close` and when the window parks. |
| **Outlines and 3D text (`internal/replay`, `internal/bitmap`)** | A translucent `stroke-color` outline is drawn opaque on a layer and composited once at its own alpha, so the shifted copies no longer stack. The software painter applies the linear part of a 3D projection to text like the window painter. |
| **Text selection (`internal/window`, `internal/textrun`)** | GPU-overlay page text selection with lazy `DisplayOpText` indexing and O(log N) rune offset lookup. Word and line selection, `Ctrl+C`, `Ctrl+A`, `Escape`, context-menu copy, fixed-layer isolation, and rebinding across live `PatchElements` ticks. |
| **Scroll physics and scrollbars (`internal/window`)** | `scrollbar-color`, `scrollbar-width` and `scrollbar-gutter` style the scrollbars. `scroll-behavior: smooth`, `scroll-snap-type`, `scroll-snap-align`, `scroll-snap-stop`, `scroll-padding`, `scroll-margin` and `overscroll-behavior` act on wheel and touch scrolling. Snap point selection is directional, so wheeling away from a snap point does not pull the page back. |
| **Page zoom (`internal/window`, `internal/replay`)** | Zoom relayouts through Ebiten `Layout` (the page is laid out at the window size divided by the zoom) instead of the engine's CSS zoom. The text cache and GPU draw follow the scale, and IME, pointer, text selection and idle paths use the layout scale. |
| **Motion (`internal/motion`)** | `interpolate-size: allow-keywords` resolves `auto`, `min-content`, `max-content`, `fit-content` and `stretch` to the box's pixel extent, so a size animation blends smoothly between `0px` and `auto`. |
| **Click handling (`internal/page/click`)** | `click.Run` keeps `data-action` on id-less elements inside id-bearing ancestors. |
| **`examples/blinkless-all`** | Six hand-built tabs for the 89 properties Blinkless `v0.1.14` implements (Scroll and scrollbars, SVG fill and stroke, Speech and aural, Rhythm, Sizing, MathML), 150 hand-built properties across 12 tabs and 777 in total with the generated tabs. Control-versus-property pictures for the painted SVG and text fill properties, visible dash-justify rows, live scroll demos, a zoom control, and an exported-status badge. Tabs open 5 to 12 times faster, and the page chrome is built from generated templates. |
| **Speech tab** | Plays through the machine's voice with a playhead that keeps in step with the sound. The Rhythm, Sizing and MathML tabs are redrawn and badged experimental. |
| **Audio and video player tabs (new)** | The audio tab plays a bundled CC0 clip through `examples/music`, with play and pause, stop, volume, and a progress bar you can click or drag. The video tab plays 16 s of Big Buck Bunny (CC BY 3.0, 1.5 MB MPEG-1) decoded in pure Go by `gen2brain/mpeg` (`examples/video`), with sound, seek, mute and volume. Both bars move by patching the fill's `width` style, so a bar dragged backwards repaints what it leaves. The desktop window now runs the speech, audio and video ticks. Both tabs are example-side: the library gains no audio or video element. |
| **Docs** | `SetAudio` and `SetAudioPlayback` are described as `-web` preview hooks only. New `documentation/media-players.md`. README recommends `ownframegen` and the codegen flags are updated. Scrolling, keys, repaint and screen behavior are documented. |
| **Graphics gate and lint (`scripts`, `.golangci.yml`)** | `check-graphics.sh` runs the zoom and text-fill pixel tests, and `test_graphics_gate.py` requires them. Named constants replace magic numbers, pixel conversions in tests are checked, and a documented exclusion covers the paint-time `pxPerPt` zoom scale. |
| **Site and dependencies** | The website still shows the `v0.0.13` install command from #136; it moves to `v0.0.14` in the follow-up PR that pins the examples module, as #136 did for `v0.0.13`. `examples/go.mod` adds `github.com/gen2brain/mpeg v0.6.2`. |

## Behavior notes

- Text with `fill-image` or `stroke-image` now paints its fill. A page without gradient or image text fills pays nothing extra. One cached PNG is held per gradient or image text run.
- Zoom changes layout, not just paint. A zoomed page is laid out at the window size divided by the zoom.
- `SetAudio` and `SetAudioPlayback` store the clip and playback state for the `-web` preview only. A native window plays nothing from them, and ownframe has no audio element. Sound in a window comes from Go code that plays through the Ebiten audio context, as `examples/music` does. The window opens with `NoAudio: true`, and each tab creates the audio context on its first Play.
- Scroll, snap, overscroll and scrollbar properties are read by the window from `Box.Declared`. The engine paints nothing for them.
- There is no public `ownframe` API change other than the corrected `SetAudio` and `SetAudioPlayback` doc comments in `page.go`.

## Validation

- CI on `master` passed (`ci`, `codeql`, `semgrep`, GitHub Pages) after #139.
- The `ci` run on the #138 merge was cancelled by the next push, and #139 re-ran the full gate.
- CI on #137 passed `test`, `test-race`, `lint`, `graphics`, `site`, `module`, `reproducible`, `android-bind`, `sec`, `secrets` and CodeQL.
- This release's pin PR runs `make module-check`: 1,394 archive entries, with the isolated consumer compiling with no workspace and no `replace`. A root `go build .` and `go vet` on `internal/page` and `internal/replay` pass with the workspace off.
- The #138 and #139 checks that ran locally: headless Go tests for both player tabs and `examples/video` with fake voices, `make examples-check`, `docs-check`, `plans-check` and `repo-size-check`.
- The audio tab was rendered with `-png`, and the video tab was seen playing in `-web` mode and in a window.

## Known limitations

- Audible output from the audio and video tabs was not confirmed. The development machine (WSL) has no confirmed audio device, and the #138 PR says so.
- Dragging a bar in a real window was not re-checked after the last fix, and `-web` mode seeks by click on the audio bar only.
- #138 reported `TestClickingATabLoadsThatTab/rhythm` failing locally with "empty picture", on a clean checkout of `HEAD` too. CI on `master` passed afterwards.
- Elliptical corners, dashed borders, diagonal lines, paths, images, grids, skewed or projective transforms, `box-shadow`, gradients and `clip-path` are still on the legacy painters, as in `v0.0.13`.
- Blinkless does not wrap vertical text or stack columns, so `fill-break` has nothing to separate in vertical writing.
- Only the first layer of a `fill-image` list paints.

## Pull requests

- #136 chore(examples): pin ownframe v0.0.13, show the v0.0.13 install command on the site and mark the batched replay plan complete (merged after the `v0.0.13` tag)
- #137 feat(blinkless-all): paint v0.1.14 text fills, add text selection, scroll physics and zoom
- #138 feat(blinkless-all): speech playback, faster tabs, audio and video players
- #139 docs: describe the audio and video player tabs
- chore(deps): pin the published blinkless v0.1.14 in both modules, with these release notes

## Install

```sh
go get github.com/chinmay-sawant/ownframe@v0.0.14
```

## Breaking changes

None.
