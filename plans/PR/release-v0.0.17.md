## OwnFrame v0.0.17

The desktop window and Android now act on five more CSS properties, `Page.Redraw` reuses unchanged subtrees, the examples move to their own repository, and the engine pin moves to **blinkless v0.2.1**.

- **Compare:** https://github.com/chinmay-sawant/ownframe/compare/v0.0.16...v0.0.17
- **Engine pins:** `blinkless v0.2.1`, `skialess v0.1.0`, `skialess/ebiten v0.1.0`, Go `1.26.12`
- **PRs:** #164 to #172

### What changed

- **UI properties (#170).** `cursor`, `pointer-events`, `caret-color`, `touch-action` and `resize` now work in the desktop window and on Android.
- **Faster redraws (#169).** A `Page.Redraw` that changes only some elements with an `id` patches those subtrees. On the 1,000-row benchmark it goes from 11.4 ms and 3.06 MB to 3.9 ms and 0.80 MB. Risky cases fall back to a full parse and layout.
- **Web preview hook (#166).** New `ServeOptions.PollFunc` runs under the server lock before each page, frame, DOM and state response.
- **Examples moved (#167, #168).** The examples now live in [ownframe-examples](https://github.com/chinmay-sawant/ownframe-examples), so the library module no longer carries them. If you imported or ran code under `examples/`, use that repository. No separate `examples/vX.Y.Z` tag is cut.
- **Spotify example (#165).** Less allocation churn, and clipped selection of long form values is fixed.
- **Comparison page (#171).** `documentation/ownframe-vs-mygo.md` measures the same table in ownframe and MyGo.
- **Windows packaging (#172).** `scripts/package.sh` writes native Windows paths into its temporary `go.work`.

### Install

```sh
go get github.com/chinmay-sawant/ownframe@v0.0.17
```
