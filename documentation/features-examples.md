# Implemented features

Verified scan of code, docs, and tests on 2026-10-05; `make test` passes on `master` for the v0.0.2 release.
This is a point-in-time report; [features.md](features.md) remains the canonical
feature index with links to the detailed docs.

## Core rendering

- HTML template -> CSS -> layout pipeline via `blinkless`, with hit-test boxes (`internal/render/display.go`, `internal/render/state.go`, `skialess/bitmap`)
- Optional theme stylesheet layered after the template's own styles, swappable at runtime (`Config.Theme`, `Page.SetTheme`; `internal/page/config.go`, `internal/render/state.go`)
- Display-list replay (fills, strokes, lines, grids, images, shaped text); non-replayable pages fall back to a bitmap with a "bitmap fallback" badge (`internal/render/display.go`, `internal/window/draw.go`)
- Rounded/elliptical/masked strokes, rounded fills, pixel-snapped borders, letter-spaced text, cached fonts/images (`skialess/ebiten/replay`)
- `page.Probe().PNG` on-demand rasterization with caching (`internal/page/image.go`, `internal/page/draw/png.go`)
- Frame animation: `Page.SetTick` runs a callback each window frame, and the retained `Display` operations can change paint fields without a Redraw (`internal/page/tick.go`, `internal/frame/`)

## Forms and interaction

- Click focus, toggle, radio, and select activation through `page.Click`. Typing uses auto-repeat `Backspace` and `DeleteWord` on `page.Edit()` (`internal/page/form.go`, `internal/page/form/`, `internal/window/keys.go`)
- `data-bind` two-way binding to struct fields via reflection, `BeforeEdit`/`Change` handlers (`internal/page/source.go`, `internal/page/form.go`)
- `page.Edit()` calls for copy, cut, paste, select all, undo, and redo ([editing.md](editing.md)). Form values survive redraw (`internal/page/gesture.go`, `internal/page/form/merge.go`)
- Host CSS states: `:focus`, `:focus-visible`, `:hover`, `:active`, `:checked` (`internal/page`)
- Mouse-wheel and touch scrolling with configurable page scrollbar thumbs ([scrolling.md](scrolling.md)); click, hover, and tap input ([pointer.md](pointer.md)) (`internal/window/window_fit.go`, `internal/window/pointer.go`)

## Navigation and platform

- Browser-style history `Load`/`Back`/`Forward`/`HTML` with `ErrNoHistory`; `data-action` route map (`internal/page/nav.go`, `internal/page/nav/history.go`)
- Desktop window via Ebiten, wasm browser build, and mobile binding; sizing is in [window.md](window.md) and the run modes are in [platforms.md](platforms.md) (`internal/window/run.go`, `ownframe-examples/scripts/browser.sh`, `BindMobile`)
- DevTools overlay: a desktop right dock with Frame (window and pipeline counters), Elements (element JSON), and Ops (operation list with outlines) tabs, and a bottom metrics panel on Android; it opens on Frame, F12 or Ctrl+Shift+I toggles it, `Config.DevTools` starts it on, and `Page.Window().SetDevTools` changes it at runtime ([devtools.md](devtools.md), `internal/window/devtools*.go`, `internal/host/screen.go`)
- Web mode HTTP server: `GET /`, `GET /frame.png`, `GET /debug/state` (with `ServeOptions{InsecureAllowDebugState: true}` and `-tags ownframe_debug`), `POST /click`, `POST /type`, `POST /backspace` ([web.md](web.md), `internal/web/server.go`)

## Services

- In-process IPC `Send`/`Listen`/`Handle`/`Request` with `ErrNoHandler` (`internal/ipc/`)
- `Fetch` GET + `XHR` arbitrary method; http/https only, no cookies (`fetch.go`, `internal/fetch/`)
- OS clipboard on X11, Windows, and macOS with cgo. `UseMemory` is the test mode. On Linux with no data-control compositor, no Wayland helpers and no `DISPLAY`, a write is a no-op and a read returns `ErrUnavailable`. See [clipboard.md](clipboard.md) (`internal/clipboard/`).
- Panic recovery writing local timestamped crash reports (`internal/crash/`)

## Examples and tests

- `ownframe-examples/login` (sign-in, secret/secret), `ownframe-examples/forms` (all control types), `ownframe-examples/bind` (two-way binding), `ownframe-examples/input-lab` (all nine form and input demos in one window: forms, controls, bind, bind-hooks, editing, clipboard, input, login, states), `ownframe-examples/theme` (light/dark switch), `ownframe-examples/wispr-flow-dashboard` (Wispr Flow app clone: a collapsible sidebar, one package per screen, dictation history, notetaker, insights with usage, voice, and leaderboard tabs, dictionary, snippets, style, transforms, scratchpad, invite, free month, settings, and help; the grids stack on a narrow window), `ownframe-examples/spotify-player` (dark web-player clone with eight screens for home, search, library, liked songs, browse, radio, queue, and profile, live iTunes data, local free-music playback, a CSS-animated now-bar equalizer, and CSS hover motion), `ownframe-examples/teams` (Microsoft Teams-like app clone with Activity, Chat, Teams and channels, Calendar, Calls, and Files menus, a dark theme and a light theme toggle, a More apps flyout, a profile flyout with presence, chat compose, live chat and search filtering, expandable channel threads with emoji reactions, a meeting card with date and time picks, a dial pad, and file details; the state persists in SQLite, seeded from `ownframe-examples/teams/store/seed/*.sql`, and `-db` selects the database file (`:memory:` keeps it in memory); Marvel-cast sample data), `ownframe-examples/dino` (keyboard-only dinosaur game with a per-frame tick and an FPS readout), `ownframe-examples/flappy-bird` (Flappy Bird with an HTML/CSS scene, gravity and pipe physics, and keyboard or click control)
- `ownframe-examples/devtools` (right-dock inspector with Elements JSON, Frame counters, and Ops outlines; F12 or Ctrl+Shift+I), `ownframe-examples/reload` (a file-backed page that redraws when `index.html` changes; the counter keeps its value), `ownframe-examples/drop` (a dropped file prints its path; a file control takes a path from the picker), `ownframe-examples/input-lab` (focus traversal, caret keys, drag selection, context menu, cursor shapes, touch scroll and pinch, page scrolling, and F11 alongside the form/bind/clipboard demos), `ownframe-examples/desktop-cat` (transparent desktop companion with 30 expression PNGs, native click-through and dragging, a notification server that defaults to a Unix socket (`-notify-addr=auto`; TCP `127.0.0.1:6969` is opt-in), and a wasm canvas preview), `ownframe-examples/resize` (media-query columns, a `100vw` bar, rewrapping text, and a hover control)
- `ownframe-examples/music` is shared example support: MP3/WAV decode, playback through Ebiten audio, and a generated demo tune for tests. The Spotify player supplies clips from its bundled CC0 soundtrack. Package `ownframe` does not import it.
- `ownframe-examples/video` is shared example support for the blinkless-all Video player tab: an MPEG-1 and MP2 decoder over `github.com/gen2brain/mpeg` (pure Go), a player clock that follows the sound, and a bundled 16 s Big Buck Bunny clip (CC BY 3.0). Package `ownframe` does not import it ([media-players.md](media-players.md)).
- `ownframe-examples/accessibility` demonstrates desktop IME composition, the semantic tree and its actions, password redaction, and scrollbar thumb feedback.
- `ownframe-examples/departure-board` is a split-flap board: per-character tiles over a seeded timetable, four liveries with a night variant, and tick-driven flaps that write only `op.Text` and rebind per `page.Probe().Generation()`; the refresh bar is a `frame.Fill` lookup that needs the livery accent. `ownframe-examples/theme-studio` is an editor beside a live preview: Apply calls `Page.SetTheme` and writes the watched `Config.ThemeFile`, a token strip renders `--name: value` pairs with colour swatches, and four presets ship with it.
- Go tests cover packages across `internal/` and `examples/`, including `internal/page`, `render`, `window`, `ipc`, `fetch`, `crash`, and `clipboard`; `make test` runs both modules
- The CSS property catalog example documents how to run and profile it in [PROFILING.md](https://github.com/chinmay-sawant/ownframe-examples/blob/master/css-preview/PROFILING.md), and the cost of an element patch against a full redraw is in [PATCH_COST.md](https://github.com/chinmay-sawant/ownframe-examples/blob/master/css-preview/PATCH_COST.md)
- Other examples: `layout`, `replay`, `shapes`, `css-masking`, `png`, `scrolling`, `history`, `web`, `ipc`, `fetch`, `crash`, `platform` (with `controls`, `bind-hooks`, `editing`, `states`, and `clipboard` consolidated into `input-lab`); main index in [ownframe-examples/readme.md](https://github.com/chinmay-sawant/ownframe-examples/blob/master/readme.md)

Update 2026-10-13: `ownframe-examples/css-masking` demonstrates raster alpha and
luminance masks, SVG `mask-type`, and two-layer `mask-composite` through
retained display replay. Its test checks PNG pixels and retained display
selection (`ownframe-examples/css-masking/page_test.go:11-24`). The replay package
compares GPU mask compositing with the software painter
(`skialess/ebiten/replay`, originally `internal/replay/gpu_pixels_test.go` and `internal/replay/layer_test.go`).

## Known gaps

Documented in [features.md](features.md) and [../plans/PHASES.md](../plans/PHASES.md), not
implemented: JS engine/Chromium, cookies/sessions, native menus/tray,
auto-update, video/WebGL, a library-level audio API (the examples play
audio through `ownframe-examples/music`), macOS VoiceOver (`NSAccessibility`), and some engine CSS limits
(transformed WOFF2, `:disabled`, `::placeholder`).
Desktop IME composition is implemented in the window and page packages, with
native input-method checks still open in the
[phase checklist](../plans/v0.0.2/accessibility-desktop-ime.md).

Update: ownframe exposes a page-level semantic tree and
supported control actions alongside preview native bridges for Linux AT-SPI,
Windows UIA, and Android TalkBack (macOS VoiceOver remains unshipped);
see [accessibility.md](accessibility.md) and [accessibility-native.md](accessibility-native.md).
