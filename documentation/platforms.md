# Platforms

Target native hosts (currently in the `v0.0.x` preview cycle; no `v1.0` tag yet)
are desktop `Run` (Linux, Windows, macOS) and Android `BindMobile`. That is a
native window for an operator you control: one compiled Go process and an Ebiten
window or Activity, no Chromium, no WebView. On Linux, Orca and Accerciser can
read the page tree over AT-SPI; AT-SPI focus, activation, and `EditableText` for
enabled non-password text controls reach the page through the window loop.
On Windows (`amd64` and `arm64`), a preview UI Automation provider answers NVDA
and Narrator ([accessibility-native.md](accessibility-native.md)). On Android,
an Activity that attaches `AccessibilityBridge` exposes a virtual node tree to
TalkBack. VoiceOver cannot inspect an ownframe window because the macOS
VoiceOver (`NSAccessibility`) adapter is not shipped. Native does not mean OS
widgets or a complete screen-reader adapter.

`ownframe-examples/scripts/browser.sh` is a wasm canvas preview. `-web` / `Serve` is a loopback
browser preview and debugger (live HTML document with a `?dom=0` PNG shell), not
a release host. iOS has no Xcode project and is not a planned `v1.0` target.

## Current (`v0.0.x`) vs planned (`v1.0`)

| Area | Current (`v0.0.x`) | Planned (`v1.0`) |
|---|---|---|
| **Desktop windowing** | Linux, Windows, macOS via Ebiten `Run` | Same, with real-host Windows & macOS validation records |
| **Android** | `BindMobile` + shared `android-host` Activity (arm64 APK) | Same, with reproducible CI/release APK builds |
| **IME** | Linux, Android, and Windows (Microsoft Japanese IME) validated; macOS open (`plans/README.md`) | Validated preedit/commit/cancel on macOS and full Windows candidate/cancel coverage |
| **Clipboard** | X11, Windows, macOS (cgo); Wayland uses built-in data-control where offered; GNOME and Weston/WSLg still require `wl-clipboard` on `PATH` | Wayland without `wl-clipboard` on compositors lacking data-control (needs a focused-surface `wl_data_device` path from the window layer) |
| **Accessibility** | Go snapshot + live Linux AT-SPI bridge (`EditableText`), preview Windows UIA provider (`amd64`/`arm64`, validated with NVDA and Narrator), and Android TalkBack bridge (`androidaccess` + `AccessibilityBridge`) | Explicit `v1.0` policy or native macOS VoiceOver (`NSAccessibility`) adapter and broader UIA/TalkBack pattern coverage |

Each host draws the same template and calls the same handlers. What the host
can do is not the same. Use the matrix below.

## Desktop window

```
go run ./login
```

`Run` opens a window with a title bar. Drag an edge to resize it; the page is
laid out again at the new size, inside the min and max range
([window.md](window.md)). Clicks, the mouse wheel, and the keyboard work as
the other guides describe ([pointer.md](pointer.md),
[scrolling.md](scrolling.md), [keys.md](keys.md)).

`Run` installs the desktop file dialog ([forms.md](forms.md)), creates the
audio context ([window.md](window.md)), draws the page when it has not been
drawn yet, and enters the Ebiten loop. It returns when the window closes or a
handler returns an error, and it recovers a panic into a crash report
([crash.md](crash.md)). Idle park is desktop only
(`internal/window/idle_supported.go`).

On Windows a window is fitted to its monitor. A window opened on a 150 percent
panel is larger in pixels than the same window opened at 100 percent, and it
keeps that size when it lands on a smaller monitor, so the bottom (or the whole
title bar) could hang off the screen. Once at startup, and once after the window
settles on a different monitor, it is shrunk and moved just enough to lie inside
that monitor's work area (`internal/window/window_fit.go`). It is never
enlarged, and a window that already fits is left alone. The fit waits while the
window is maximized, minimized, full screen, or being dragged. The move is
queued on the window's own thread (`SWP_ASYNCWINDOWPOS`); a synchronous move
from inside the update loop crashes the window.

## Android native

`BindMobile` registers the page with Ebitengine's mobile view. Call it from
the package that `ebitenmobile bind` compiles, and do not call `Run` from that
package. [ownframe-examples/login/mobile](https://github.com/chinmay-sawant/ownframe-examples/tree/master/login/mobile) is the pattern:

- `mobile.go` holds an `init` that calls `start` and an exported `Dummy` so
  the bind tool compiles the package.
- `start_mobile.go`, behind `//go:build android || ios`, calls
  `ownframe.BindMobile`.
- `start_other.go`, behind the opposite tag, returns nil so desktop builds
  still compile.

[ownframe-examples/android-host](https://github.com/chinmay-sawant/ownframe-examples/tree/master/android-host) is the shared Activity
helper: insets, Back, lifecycle, and `TouchCancellation`. Release APKs are
listed in [ownframe-examples/android-host/APPS.md](https://github.com/chinmay-sawant/ownframe-examples/blob/master/android-host/APPS.md)
(login, platform, dino, lg-remote, telegram, eyes, depth-alert, digital-wellbeing). Build with
`ownframe-examples/scripts/android-release.sh`. Unset `GOWORK` for the bind: gomobile copies
packages into a temporary module. Setup steps are in
[android-app-creation.md](android-app-creation.md).

The generated view fills the screen, so rotating the phone or changing the
split lays the page out again. A tap arrives as a click
([pointer.md](pointer.md)). Focusing a text field opens the phone's soft
keyboard: the window drives an `exp/textinput` session and the page paints
the preedit ([interaction.md](interaction.md)). The clipboard is process
memory ([clipboard.md](clipboard.md)). There is no file dialog
([forms.md](forms.md)). Idle park is off
(`internal/window/idle_supported_other.go`). Attaching
`dev.ownframe.android.AccessibilityBridge` to the `EbitenView` exposes a
virtual node tree to TalkBack ([accessibility-native.md](accessibility-native.md)).
A file-backed page reads its file once at startup
([hot-reload.md](hot-reload.md)).

Telegram and eyes are the 1.0 exhibits ([ownframe-examples/readme.md](https://github.com/chinmay-sawant/ownframe-examples/blob/master/readme.md)).

## Wasm canvas preview

```
sh ownframe-examples/scripts/browser.sh
```

The script builds `./login` with `GOOS=js GOARCH=wasm`, copies
`wasm_exec.js` and `browser/index.html`, and serves the folder at
http://127.0.0.1:8092/. A first argument picks another example:
`sh ownframe-examples/scripts/browser.sh drop` serves the drag-and-drop example, where a file
dropped on the canvas prints the entry name. `Run` is the same call; on wasm
the browser canvas is the window. Resizing the browser lays the page out at
the new size.

Ticks run each frame ([frames.md](frames.md)), key events arrive from the
canvas ([keys.md](keys.md)), and registered images paint. The clipboard uses
the memory copy ([clipboard.md](clipboard.md)). There is no file dialog, so a
file input focuses and keeps the typed name ([forms.md](forms.md)). A
file-backed page reads its file once at startup; wasm has no watch
([hot-reload.md](hot-reload.md)). A panic is recovered but writes no report
file ([crash.md](crash.md)). Idle park is off.

## Serve web preview and debugger

`Serve` serves the live HTML document by default (with real form controls and a
boot script that posts input back to Go), plus a `?dom=0` PNG fallback shell
(`GET /frame.png`), and drives the page over HTTP. It is a loopback preview and
debugger, not a release host. Start it with `-web` and change the address with
`-addr`:

```
go run ./login -web
```

Every example has a default port; [ownframe-examples/readme.md](https://github.com/chinmay-sawant/ownframe-examples/blob/master/readme.md)
lists them all. login defaults to 8091, web to 8110, and platform to 8115.
[web.md](web.md) has the routes, the click map, and what the mode drops. A
file-backed page is polled before `GET /` and `GET /frame.png`. When the page
registers a tick callback (`SetTick`), `Serve` runs a 60 Hz tick loop
(`internal/web/tick_loop.go`), pushing snapshot updates and in-place tick
patches over `/events` (with `/state` polling fallback) while a watch or tick is
active ([hot-reload.md](hot-reload.md)). `Serve` creates the 48 kHz Ebiten audio
context on the host machine, so Go code that plays through it is heard there. It
also serves `GET /audio` with `/state` playback metadata when a page stores a
clip with `SetAudio`; that is a preview hook for the browser tab, not audio
playback in a native window (`internal/web/audio_http.go`,
[window.md](window.md#audio)). There is no clipboard route, no relayout when
the browser tab resizes, and keys, clicks, form changes, and wheel events arrive
from the browser page. A handler panic becomes HTTP 500.
`Serve` writes no crash-report file.

## iOS

iOS is not a 1.0 target. There is no Xcode project, no IPA pipeline, and no
App Store listing. `BindMobile` is the Android host today. The mobile
package already compiles under `//go:build android || ios`, so an iOS bind
would reuse that Go entry. Next work, if anyone starts it, is
`ebitenmobile bind -target ios`, an Xcode host that owns insets, Back, IME,
and lifecycle the way `ownframe-examples/android-host` does on Android, then signing
and App Store review. None of that is in this repo.

## Capability matrix

| | Desktop `Run` | Android `BindMobile` | Wasm preview | `Serve` web preview/debugger |
|---|---|---|---|---|
| Input | pointer, keys, wheel ([pointer.md](pointer.md), [keys.md](keys.md)) | tap, Back, long press; see [android-app-creation.md](android-app-creation.md) | canvas pointer and keys | `POST /click`, `/change`, `/key`, `/hover`, `/wheel`, plus `/type` and `/backspace` in PNG shell ([web.md](web.md)) |
| Clipboard | X11, Windows, macOS+cgo; Wayland prefers built-in data-control, then `wl-copy`/`wl-paste`; if missing, X11 CLIPBOARD when DISPLAY is set; otherwise no-op/`ErrUnavailable` ([clipboard.md](clipboard.md)) | process memory (`internal/clipboard/clipboard_other.go`) | memory copy | none |
| Files | desktop dialog (`internal/filepick`) | typed name; no file dialog. Telegram camera/gallery is app Java | typed name | typed name |
| IME | Composer path with preedit; Linux and Windows (Microsoft Japanese IME) validated, macOS unverified ([interaction.md](interaction.md)) | `exp/textinput` | canvas text | browser input via `/change` (`/type` in PNG shell) |
| A11y | Go snapshot, experimental live Linux AT-SPI bridge (read, focus, activation, and `EditableText` on enabled non-password text controls) for Orca and Accerciser, and preview Windows UIA provider (`amd64`/`arm64`) validated with NVDA and Narrator. No macOS `NSAccessibility` adapter ([accessibility.md](accessibility.md), [accessibility-native.md](accessibility-native.md), [atspi.md](atspi.md)) | Go snapshot + TalkBack virtual node provider via `androidaccess` and `AccessibilityBridge` ([accessibility-native.md](accessibility-native.md)) | Go snapshot | snapshot on the page object; no AT |
| Packaging | unsigned `scripts/package.sh` ([packaging.md](packaging.md)) | `ownframe-examples/scripts/android-release.sh` sideload APK; Play is not 1.0 ([play-store.md](play-store.md), [APPS.md](https://github.com/chinmay-sawant/ownframe-examples/blob/master/android-host/APPS.md)) | wasm zip preview | not a ship target |
| Idle | desktop park after clean frames (`idle_supported.go`) | off (`idle_supported_other.go`) | off | none |
| Tick | yes ([frames.md](frames.md)) | yes | yes | yes (about 60 Hz via `internal/web/tick_loop.go`, [web.md](web.md)) |
| Hot reload | file watch, 250 ms poll ([hot-reload.md](hot-reload.md)) | none; file read once | none; file read once | poll per `GET /` and `/frame.png`, push over `/events` |
| Crash | report file 0600 ([crash.md](crash.md)) | panic recover and file | recover, no file | handler 500, no file |
| Resize | window drag relayouts ([window.md](window.md)) | rotation and split relayout | browser canvas resize | no; Go layout stays at `Page.Size()` |

Audio: `Run`, `BindMobile`, and `Serve` create the 48 kHz Ebiten audio context,
and examples play through it with `ownframe-examples/music`. There is no audio API and no
`<audio>` element. In `-web`, that sound plays on the host machine. `SetAudio`
only stores one clip so the `-web` browser tab can play it via `GET /audio` and
`/state`; a native window plays nothing from it
(`internal/web/audio_http.go`, [web.md](web.md), [window.md](window.md#audio),
[features.md](features.md)). Drop: desktop and wasm canvas only
([drag-drop.md](drag-drop.md)). The window modes replay the display list or blit
the fallback bitmap; `Serve` serves the live HTML document by default and paints
a PNG from the template source for `GET /frame.png` and `?dom=0`
([screen.md](screen.md)).
