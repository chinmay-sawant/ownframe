---
name: ownframe-ui
description: Build, fix and debug UI in own-code and other ownframe apps. Use when editing components/html or components/css, when a layout, wrapping, clipping, scrolling or overflow problem shows up on screen, or when you need a screenshot or the display-list (ops) dump of the running window. Covers the blinkless CSS compatibility matrix (what CSS is supported), keeping a current copy of it on the user's machine, and the dev-mode debug endpoints.
---

# ownframe UI: build with supported CSS, debug with the display list

own-code is not a browser. Its UI is HTML + CSS that **blinkless** lays out into a
*display list* (a flat list of paint operations, "ops"), and **ownframe** paints
that list in a native window (GPU) or a browser (`-web`). There is no script tag and no
canvas. Only the CSS that blinkless implements does anything; the rest is silently
ignored. So the work has three parts: use supported CSS, build the UI, and when
something looks wrong, read the display list instead of guessing.

```
components/html + components/css  ->  blinkless layout  ->  display list (ops)  ->  ownframe renderer
        (you edit these)                (CSS support)         (what /debug/ops shows)   (GPU window / -web)
```

The three repos involved. Where they live differs per user: often checked out side by side, or
cloned under `~/.own-code/src/` (Step 1). Find them from the `replace` lines in `go.mod`, or from
`go list -m -f '{{.Dir}}' github.com/chinmay-sawant/blinkless github.com/chinmay-sawant/ownframe`.

| Repo | Role | Where the CSS support lives |
|---|---|---|
| `blinkless` | HTML/CSS to display list | `internal/layout/` (e.g. `overflow_clip.go`) |
| `ownframe` | window, renderers, devtools, debug server | `internal/replay` (GPU), `internal/bitmap` (CPU), `internal/window` |
| `own-code` | the app | `components/`, `internal/app/` |

own-code can resolve the other two through `replace` lines in `go.mod` (for example
`replace github.com/chinmay-sawant/ownframe => ../ownframe`), or through pinned module versions
when there are none. If a checkout is linked by `replace`, leave the line alone while developing;
drop it only when the fixes are released and the pinned versions are bumped.

## Step 1. Make sure the compatibility matrix is on this machine and current

The matrix is the contract for what CSS and HTML work:

- Pinned reference (where the user pointed us):
  <https://github.com/chinmay-sawant/blinkless/blob/7ac60edbfe92be3e06e0e2ede01e7d5499425fe7/documentation/compatibility-matrix.md#L4>
- Latest: <https://github.com/chinmay-sawant/blinkless/blob/master/documentation/compatibility-matrix.md>
- Authoritative data behind it: `testdata/css/catalog/properties.json` in blinkless.

At the time of writing (measured 2026-11-02 in the matrix itself): **785 property rows,
688 implemented, 0 partial, 89 unsupported, 8 intentionally ignored**, plus a list of
supported HTML tags, units, selectors and feature limits. Re-read the counts in the copy
you have; they change.

The local copy lives in the **user directory**, not in this repo and not under `skills/`:

```
~/.own-code/docs/blinkless/compatibility-matrix.md      # the matrix
~/.own-code/docs/blinkless/properties.json              # optional: the catalog
~/.own-code/src/blinkless  ~/.own-code/src/ownframe     # optional shallow clones for reading code
```

(Implementation notes for this repo, such as debug endpoints and rendering details, stay
in `docs/` here. See `documentation/ui-rendering-and-debugging.md`.)

### What to do

1. **Detect.** Does `~/.own-code/docs/blinkless/compatibility-matrix.md` exist?
2. **Ask the user before you fetch or write anything.** Downloading and writing under the
   home directory is not something to do silently. Ask, in one question:
   *"I need the latest blinkless compatibility matrix (and optionally a shallow clone of
   blinkless and ownframe) in `~/.own-code/`. It is missing / out of date. May I download it?"*
3. **If it is missing, or not current, copy it** (after the user says yes):

```sh
mkdir -p ~/.own-code/docs/blinkless
curl -fsSL https://raw.githubusercontent.com/chinmay-sawant/blinkless/master/documentation/compatibility-matrix.md \
  -o ~/.own-code/docs/blinkless/compatibility-matrix.md
# optional, for the authoritative catalog and for reading the engine source
curl -fsSL https://raw.githubusercontent.com/chinmay-sawant/blinkless/master/testdata/css/catalog/properties.json \
  -o ~/.own-code/docs/blinkless/properties.json
git clone --depth 1 https://github.com/chinmay-sawant/blinkless ~/.own-code/src/blinkless
git clone --depth 1 https://github.com/chinmay-sawant/ownframe  ~/.own-code/src/ownframe
```

4. **Freshness check** (does the local copy match upstream?). It needs the network, so it
   also needs the user's OK:

```sh
curl -fsSL https://raw.githubusercontent.com/chinmay-sawant/blinkless/master/documentation/compatibility-matrix.md \
  | cmp - ~/.own-code/docs/blinkless/compatibility-matrix.md && echo current || echo "differs: update it"
```

If a local blinkless checkout exists (a `replace` line in `go.mod` points at it, or you cloned
it in Step 1), its `documentation/compatibility-matrix.md` is also a valid source. Say which copy you used and its date or commit when you report back.

If the user declines or the network is unavailable, continue with the copy you have,
**say it may be stale**, and treat anything you cannot find in it as unverified.

## Step 2. Build HTML/CSS only from supported styles

Before you write a property, a value, a selector or a tag, **look it up in the matrix**.

Where things are in the matrix:

| Section | What it answers |
|---|---|
| 1. Supported HTML tags | Which elements render. Anything else is stripped or shown as inline text. |
| 2.1 Implemented | Property rows: `property | accepted values | source | behavior tests`. Use only the values listed. |
| 2.2 Partial | Properties with a named missing behavior (read the limitation). |
| 2.3 Unsupported | No effect at all. Do not use; pick a supported alternative. |
| 2.4 Intentionally ignored | Deliberately a no-op. |
| 3. Units, 4. Selectors | Which units and selector forms parse. |
| 5. Feature limits | Niche families, host effects, vendor prefixes, interactive declarations. |

How to look up:

```sh
grep -n '^| `overflow-wrap`' ~/.own-code/docs/blinkless/compatibility-matrix.md   # implemented? which values?
grep -n -A100 '^### 2.3 Unsupported' ~/.own-code/docs/blinkless/compatibility-matrix.md | grep '`text-wrap`'
```

Rules:

1. **Use any supported style freely, and only those.** If a property is in 2.1, use it with the
   values the row lists. If it is in 2.3 or not in the matrix, it will not work; do not rely on it.
2. **"Implemented" is not "same as a browser".** The matrix says so itself: it means a
   handler, a consumer and a behavior test exist. Always confirm in the real renderer (Step 4).
   Some implemented properties misbehave in some layouts of this app (see the observed
   list below).
3. **Style with tokens.** Colors come from `var(--...)` custom properties. The test
   `TestComponentCSSColorBudget` fails a stylesheet that adds a raw color literal.
4. **Prefer the simplest construct.** Plain block flow, `display:flex`, paragraphs and `div`s are
   the best-trodden paths.

## Step 3. Build it in own-code

- HTML fragments: `components/html/*.html`. CSS: `components/css/*.css`.
- **Editing an HTML file needs codegen.** `internal/app/build.go` has a `//go:generate`
  line that runs `ownframegen` and rewrites `internal/app/view_render_gen.go`.
  Run `go generate ./internal/app` after changing a template. CSS changes need no codegen;
  a normal build or `make dev` (air) picks them up.
- Some views are also rendered by hand-written Go that must match the template. The
  OpenCode transcript is mirrored in `renderOpenCodeTranscriptHTML`
  (`internal/app/retained_patch.go`). Change both together.
- Content built in Go (for example the tool rows in `internal/app/opencode_panel.go`)
  is escaped with `html.EscapeString`. Keep it that way.
- Scrolling inside the chat transcript is owned by the app, not by CSS overflow. The engine
  has no input path that moves an inner overflow box, so
  `internal/app/opencode_transcript_scroll.go` keeps an offset and applies it as the inner
  box's `top`. Do not "fix" scrolling with `overflow:auto`.

### Observed in this renderer (measured, not from the matrix)

Treat these as hard-won facts and re-check them if the engine changes.

- `z-index` on the transcript region or the composer made the **whole chat panel blank**.
  (The matrix lists `z-index` as implemented; this combination did not work in a flex column.)
  Avoid stacking tricks there. A `z-index` on the history dropdown (`.opencode-history-menu`) is
  in use but was never checked on its own; verify it with a screenshot after any change.
- `<pre>` with `white-space: pre-wrap` wrapped **per word** and overflowed its box. Render
  multi-line text as one `<p>` per line, using no-break spaces to keep indentation.
- A `<button>`'s label does not wrap. Use a `div role="button"` with `data-action` for a
  label that can be long.
- `overflow-wrap: anywhere` and `word-break: break-all` split words mid-token in titles and
  summaries. Use `overflow-wrap: break-word; word-break: normal`.
- In the headless renders, text painted above later elements' backgrounds, so **do not try to
  cover a leaking line with a later element**. Clip at the right ancestor instead (below).
- Clipping text needed an engine fix: a text line crossing an `overflow:hidden` edge used to be
  painted whole. blinkless now records the clip on that op and both renderers scissor to it
  (blinkless and ownframe branch `fix/miscellaneous`). If you ever see text beyond a clip
  edge again, go to Step 4 and read the op's `clip`.
- Put `overflow:hidden` on the **scroll viewport**. Before the engine fix above, an inner
  `overflow:hidden` box taller than the viewport let its last text line escape, and removing it
  helped. Whether that is still needed after the fix was not re-tested.

## Step 4. Debug with dev mode: screenshots and the ops dump

Do not guess at pixels. Look at the picture and at the display list.

### Rules before you run anything

- **If the user already has the app running, do not start another copy.** Ask for their port,
  or have them restart it. A second instance competes for ports and confuses the report.
- Read-only requests to a running debug listener (`GET /debug/...`) are fine.
- The debug routes exist **only in builds with the tag `ownframe_debug`**, only on loopback.

### Start the app in dev mode

```sh
go run -tags ownframe_debug ./cmd/own-code -dev            # debug listener on 127.0.0.1:8145
go run -tags ownframe_debug ./cmd/own-code -dev -addr 127.0.0.1:8146   # another port
```

`-dev` opens the in-app developer dock (Frame, Elements, **Ops** tabs; F12 opens it) and, with
`-perf` (on by default), starts the debug listener on `-addr` (default `127.0.0.1:8145`).
`-web` is a different mode: it serves the page to a browser and opens no GUI window, so its
`/frame.png` cannot show the desktop window.

### Endpoints (desktop window, `ownframe_debug` builds)

| Request | Returns |
|---|---|
| `GET /debug/frame.png` | PNG of the window's current page (display list at the current scroll, window-sized, 1x). Header `X-Sample-Age-Ms` says how old it is (about 0.5 s at most). Not an OS capture: no window chrome. 503 before the first frame or in image-fallback mode. |
| `GET /debug/ops/all` | **Every** op of the current screen, uncapped, each with its index in the full list. `?limit=N` stops after N (`truncated` says so). `?noop=1` also lists deactivated ops. `counts` is the per-kind tally the dock's DISPLAY panel shows. |
| `GET /debug/ops` | Filtered view, capped at 200: `?contains=<text>`, `?y0=<px>&y1=<px>` (ops whose box overlaps that vertical range). |
| `GET /debug/state` | JSON: window size, scroll, every layout box with its id (`opencode-transcript`, ...), op counts, frame timing. |
| `GET /debug/pprof/...` | CPU, heap, trace profiles. |

Each op looks like this (illustrative values):

```json
{"index":307,"kind":"text","text":"v0.0.0-20210121224620-deaf08...","x":1055,"y":684.1,"w":311,"h":16.5,
 "clip":[1041,155,399,533.4]}
```

`x y w h` are CSS pixels; `clip` is the recorded overflow box in the same unit (absent when
none). The list follows the current screen, so the op count changes as you change screens
(a few hundred on one screen, more on another). Wait about half a second after switching
before you read it.

### Grab a screenshot and the dump

```sh
curl -s -o /tmp/shot.png http://127.0.0.1:8145/debug/frame.png
curl -s http://127.0.0.1:8145/debug/ops/all   | python3 -m json.tool | head -60
curl -s 'http://127.0.0.1:8145/debug/ops?contains=BurntSushi'      # find one line by its text
curl -s 'http://127.0.0.1:8145/debug/ops?y0=800&y1=900'            # everything near an edge
curl -s http://127.0.0.1:8145/debug/state | python3 -c "
import json,sys; d=json.load(sys.stdin)
for b in d['boxes']:
    if b.get('ID') in ('opencode-transcript','opencode-transcript-inner'):
        print(b['ID'], 'y=%.1f h=%.1f bottom=%.1f' % (b['Y'], b['H'], b['Y']+b['H']))"
```

Open the PNG (the Read tool shows images) and compare it with the numbers.

### Headless screenshots (no window, no running app)

```sh
OWNFRAME_CODE_VIEW_SCREENSHOT=1 go test -p 1 -run '^TestScreenshotOpenCodePanelUI$' ./internal/app
# PNGs land in /tmp/opencode/code-view-shots/
```

`writeShot(t, app, "name")` in `internal/app/app_test.go` writes one. To reproduce a state:
build the app with `newRunTestApp(t)`, set `a.openCode.messages`, `a.openCode.scroll`, call
`a.refresh()` and `a.Page().Redraw(ctx)`, then `writeShot`. Delete throwaway test files
afterwards, and keep real regression tests.

### A debugging recipe: "something paints outside its box"

1. `/debug/frame.png` and see it. Note the pixel position of the offender.
2. `/debug/state`: get the viewport box (`bottom`) and the offending element's box.
3. `/debug/ops?contains=<its text>`: find the op. Is it past the clip edge? Does it have a
   `clip`? An op with **no `clip` that crosses an edge** is an engine problem (blinkless layout
   did not record one); an op **with** a `clip` that still paints outside is a renderer problem
   (ownframe scissor). That one question points you at the right repo.
4. Fix in the right place, add a test next to the code, re-run the capture.

### Examples (to be extended)

Add real captures here as they come up. Put images under `documentation/images/` and link them.

- _Screenshot of the OpenCode panel with an expanded tool row:_ `documentation/images/…` (to add)
- _Ops dump of the straddling text line before the fix (`clip` absent):_ `documentation/images/…` (to add)
- _Same line after the fix (`clip` = the transcript viewport):_ `documentation/images/…` (to add)

## Checklist before you report a UI change as done

- [ ] Every property and value is in matrix 2.1 (or you said it is unverified).
- [ ] You looked at a screenshot of the result (headless or `/debug/frame.png`), not only at CSS.
- [ ] HTML templates changed, so `go generate ./internal/app` was run and `view_render_gen.go` updated.
- [ ] `go test -p 1 ./internal/app` passes (`TestSettingsThemesAndSelection` was already failing
      before this work; do not count it against your change, and say so).
- [ ] You did not start a second copy of the app while the user's was running.
- [ ] You said what you verified and what you did not (for example "headless render only; not
      checked in the real GPU window").
