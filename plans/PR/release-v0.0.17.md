## OwnFrame v0.0.17

The desktop window and Android now act on five more CSS properties, `Page.Redraw` reuses unchanged subtrees, the examples move to their own repository, and the engine pin moves to **blinkless v0.2.1**.

- **Compare:** https://github.com/chinmay-sawant/ownframe/compare/v0.0.16...v0.0.17
- **Engine pins:** `blinkless v0.2.1`, `skialess v0.1.0`, `skialess/ebiten v0.1.0`, Go `1.26.12`
- **PRs:** #164 to #172

### What changed

- **UI properties (#170).** The desktop window now acts on `cursor`, `pointer-events`, `caret-color`, `touch-action` and `resize`. Android shares the code, but only `touch-action` was tested on a device, and two-finger pinch was not.
  - `cursor` handles a set of keywords (such as `pointer`, `text`, `crosshair`, `move`, `not-allowed` and the straight resize arrows) and `url()` images.
  - `resize` applies to elements that have an `id` and declare `resize`.
  - Pages that already declare these properties now behave differently: `pointer-events: none` lets clicks through, and `resize` paints a grip.
- **Faster redraws (#169).** With `Config.RetainState` (on under `ui.Mount`), a `Page.Redraw` that changes only some elements with an `id` patches those subtrees. On the 1,000-row benchmark this takes about half the time and about a quarter of the memory of a full redraw. Risky cases fall back to a full parse and layout.
- **Web preview hook (#166).** New `ServeOptions.PollFunc` runs under the server lock before each page, frame, DOM and state response.
- **Long form values (#165).** Selection highlight of a long value is now clipped to its field. The Spotify example also allocates less.
- **Engine (blinkless v0.2.1).** Rendering can change: hairline gradient bands are kept, triangle emphasis marks are drawn, `crispEdges` works at any zoom, and `page` and adjacent `text-spacing-trim` are added. CSS parsing is faster.
- **Examples moved (#167, #168).** The examples moved out of this repository to [ownframe-examples](https://github.com/chinmay-sawant/ownframe-examples). If you build from a checkout:
  - `scripts/package.sh` now needs a checkout of ownframe-examples (a sibling folder or `OWNFRAME_EXAMPLES_DIR`).
  - The Android and browser scripts moved there.
  - `make open`, `make air` and `make debug` are gone.
- **Comparison page (#171).** `documentation/ownframe-vs-mygo.md` measures the same table in ownframe and MyGo.
- **Windows packaging (#172).** `scripts/package.sh` writes native Windows paths into its temporary `go.work`.

### Install

```sh
go get github.com/chinmay-sawant/ownframe@v0.0.17
```
