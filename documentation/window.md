# Window and sizing

`New` takes the first frame size from `Config`. `Run` opens a window at that size. When the user resizes the window, the window lays the page out again at the new size and scrolls a page larger than the window.

## Config

```go
page, err := ownframe.New(ownframe.Config{
    Title:     "Inbox",
    HTML:      `<h1>Inbox</h1>`,
    Theme:     `h1 { color: navy }`,
    Width:     480,
    Height:    320,
    MinWidth:  320,
    MinHeight: 200,
    MaxWidth:  1280,
    MaxHeight: 800,
})
```

`Width` and `Height` are the first frame, in CSS pixels. `MinWidth` and `MinHeight` set the native window minimum; zero means 1. The host lays responsive pages out at the actual available viewport, including the narrower strip left by DevTools. CSS media queries use that viewport width. `LockView` retains its canvas minimum. `MaxWidth` and `MaxHeight` are the largest window the host asks the OS for; zero means no cap. They do not cap the picture. `New` clamps the first frame up to the minimum. Leave the maxes at zero when the window should keep its OS maximize control. X11 and Windows drop that control as soon as a maximum is set.

`New` returns `ErrBadSize` when `Width` or `Height` is not positive, or when a min is greater than a positive max. A blank template returns `ErrEmptyHTML` first ([screen.md](screen.md)). `Theme` is the extra stylesheet ([theming.md](theming.md)).

## Page size

`Size` returns the frame size in CSS pixels. `MinSize` returns the smallest frame and `MaxSize` the window bound from `Config`. `SetSize(width, height)` stores the size the next `Redraw` uses, pulled up to the minimum; it does not draw. `Clamp(width, height)` returns a size pulled up to the minimum without storing it. Neither one caps a frame at the maximum.

`page.Probe().Generation()` increases by one on every successful `Redraw`, on both the replay and bitmap paths. `SetSize`, `SetData`, and `SetTheme` do not move it on their own. `syncImage` in `internal/window/game.go` caches the drawn artifact with the generation it came from and rebuilds it when that generation differs. The window reads the inner screen.

## The window

`Run` opens a decorated, resizable window. The initial size is the page `Size`, the OS minimum is `MinSize`, and the OS maximum is `MaxSize` when it is positive. A desktop window cannot grow past that bound; the layout follows whatever size the window has. On a WebAssembly build the browser gives the canvas size, and `MaxSize` does not apply. On a phone the system gives the screen size, so rotation and split screen work the same way.

Host window controls on `Page.Window()` (`Minimize`, `ToggleMaximize`, `Maximized`, `Close`, and `CursorPosition`) are bound to the page only while it is attached to an active desktop host (`Run`, `RunWithOptions`, or `NewGame`). On detached pages, `Serve`, or headless tests, they are safe no-ops (`Maximized` returns `false`, `CursorPosition` returns `0, 0`).

## Resize

Ebiten calls `Layout` with the outside size when the window changes. `Layout` pulls a size below 1 up to 1, records it, and returns it. The next update commits it in `resize`:

- A size that held still for one update is laid out at once.
- A size that keeps changing relayouts at most every 100 ms, so text rewraps while the drag runs.
- Between commits the previous frame is scaled to the window.

The last size of a drag always commits, even when the throttle window is still open, and a burst of window events between two updates costs one relayout. The commit calls `SetSize` and `Redraw`, then re-resolves the hover and pressed ids against the new boxes. `syncImage` in `internal/window/game.go` rebuilds the drawn artifact only when the generation or the size changed, so a frame that matches both is drawn from the cache.

A file-backed page relayouts when its source changes too ([hot-reload.md](hot-reload.md)). A reload keeps the frame size, and a page that got shorter pulls the scroll offset back inside the content.

## Fit

`stretched` in `internal/window/update.go` reports that the drawn frame does not match the window. Since the cap became a window bound, that only happens while a relayout is in flight. A committed frame matches the window, so it draws at 1:1, one CSS pixel per window pixel, and scrolls when its content overflows.

The replay path draws through an offscreen buffer at the frame size and scales the buffer. The bitmap path scales the image directly. The wheel is ignored while the picture is stretched, so a scaled picture never scrolls ([scrolling.md](scrolling.md)). The `bitmap fallback` badge comes from the cached artifact, so it does not blink during a drag.

## DPI

The library has no DPI code. No code reads a device scale factor or applies one to a size. `Config.Width`, `SetSize`, and the window all use Ebiten device-independent pixels, so a frame that matches the window is one CSS pixel per window pixel.

## Title

`Config.Title` is the window title. Empty means `ownframe`. `Page.Title` returns it. `Run` reads it once when the window opens, and there is no runtime setter, so a title change after that has no effect.

## Pacing and update order

OwnFrame disables VSync and never enables it for capping: `WindowOptions.MaxFPS` paces the active loop with a monotonic sleep. On Windows the limiter reads the performance counter (`paceNow`) and polls it for the last 1.2 ms of a wait, because `time.Now` moves in steps of about 0.5 ms there. On desktop, `MaxFPS: 0` automatically paces to the active monitor's refresh rate (updating across monitors and falling back to 60 Hz when unreadable); explicit caps in 30..1000 are honored (validated choices 60/120/144/240), and negative values run uncapped. The loop runs at the cap while Updates run hotter at cap+20 TPS headroom (60 shows on the FE, the app ticks at 80), so input and `WantFrameIn(0)` animations are never starved. Ebiten starts uncapped at about 60 TPS; that update rate is not a drawing cap. Idle park and `BindMobile` do call `SetTPS`. `BindMobile` in `run.go` calls `ebiten.SetTPS(ebiten.SyncWithFPS)`. Idle park calls `ebiten.SetTPS(ebiten.SyncWithFPS)` in `applyIdle` and the capped loop TPS (or `g.base` uncapped) in `applyFast`, both in `internal/window/idle.go`. `paceWindow` in `internal/window/idle.go` stores `g.base` from `ebiten.TPS()` before the first park and `NormalizeMaxFPS` (`internal/window/run.go`) normalizes `MaxFPS`. The Frame tab shows FPS (presents, the FE number), TPS (hotter app rate), MaxFPS, Present FPS, and Presents alongside the pacing state. An active CSS animation asks for the next frame at once through `WantFrameIn(0)`; the pacer treats a deadline at or before now as a request to stay on the active drawing loop, so a moving page never enters idle park. The request stops when the last player finishes or waits. The motion driver does not change TPS; idle park and `BindMobile` keep their existing `SetTPS` calls. `OWNFRAME_PACE_DEBUG=1` prints one pacing line per second to stderr in `-tags ownframe_debug` builds; it is dev-only and off by default, so keep it off in shipped binaries. Every `Update` runs `ctx`, `a11y`, `close`, `devSync`, `ime`, `keys`, `resize`, `pass`, `pointer`, `touch`, `hold`, `drop`, `tick`, `optin`, `reload`, `sync` (including `syncA11y` for Linux AT-SPI, Windows UIA, and Android TalkBack), `scrollReq`, `smoothScroll`, `devRefresh`, `wheel`, `scrollWin`, and `bitmap` in that order (`internal/window/update.go`). Resize runs before pointer, so a hit test uses the boxes of the frame being drawn. A dock toggle requested by pointer or keyboard changes the page flag first; the next devtools sync applies it before resize, keeping drawing and viewport geometry in the same state. The tick is `Page.SetTick`; its call shape and cost are in [frames.md](frames.md). The reload poll asks a file-backed page for changes at most every 250 ms ([hot-reload.md](hot-reload.md)).

## Errors

A tick callback that returns an error stops the window, and `Run` returns it. Cancelling the context does the same. Any handler error behaves the same way: `Update` returns it to Ebiten, the window closes, and `Run` returns it.

## Audio

`Run`, `BindMobile`, and `Serve` create a 48 kHz Ebiten audio context once, when one is not already running (`ensureAudio` in `run.go`; `WindowOptions.NoAudio` skips it for a window that never plays sound, because Ebiten ends the window when the machine has no sound device). The library has no audio API and no `<audio>` element. Go code plays sound through that context, and the examples do it with [ownframe-examples/music](https://github.com/chinmay-sawant/ownframe-examples/tree/master/music) ([features.md](features.md)). In `-web` that sound comes out of this machine, not the browser tab.

`Page.SetAudio` and `SetAudioPlayback` are not a way to play sound in a window. They only store one encoded clip and a play and volume flag so the `-web` preview can serve the clip at `GET /audio` and the browser tab can play it ([web.md](web.md)). A native window ignores both.

The blinkless-all example has an "Audio player" tab that plays a bundled CC0 clip through `ownframe-examples/music`, with a progress bar that follows the sound, and a "Video player" tab that plays a bundled MPEG-1 clip decoded in the example. Both are example-side Go code; there is no `<video>` or `<audio>` element. [media-players.md](media-players.md) shows how they work.

## Showing the page

- `Run` opens the desktop window, or the browser canvas on wasm, and blocks until it closes.
- `BindMobile` registers the page with Ebitengine's mobile view. Call it from the package that `ebitenmobile bind` compiles, and do not call `Run` from that package. It returns after registering.
- `Serve` listens on `addr` and blocks. The page at `/` shows the latest picture, and clicks and the type form call the same handlers as `Run` ([forms.md](forms.md)).

All three return `ErrNilPage` when the page is nil. `Run` stores a startup or window failure in a crash report and returns the original error. A canceled context or a deadline returns that error and writes no file. `BindMobile` recovers a panic and returns the original error; `LastReportPath` exposes the file path ([crash.md](crash.md)). Build targets are in [platforms.md](platforms.md).

## Limits

- No second window or window icon. Bottom-right placement and dragging are available through `RunWithOptions`. Fullscreen, the cursor shape, touch scroll and pinch, and programmatic scroll are in [interaction.md](interaction.md).
- No runtime title setter.

## Transparent desktop overlays

`RunWithOptions(ctx, page, WindowOptions{...})` opens a page with optional
window settings. The zero value behaves like `Run`. `Transparent` leaves
unpainted pixels transparent; the template must also have transparent
backgrounds. Use a replayable page, because bitmap rendering may paint a
background. `Borderless` removes the title bar and window borders, `Floating`
requests a window above normal windows, and `FixedSize` disables resizing.
OwnFrame disables VSync and never uses it for capping. `MaxFPS` caps heavy presents (on desktop, `0` matches monitor refresh rate and negative runs uncapped); the loop is paced with sleep, the app ticks at cap+20, and the retained screen (`SetScreenClearedEveryFrame(false)`) keeps the last frame.
The desktop idle policy can still park a static page between scheduled frames.

### GPU choice on Windows

Ebiten has no option to choose a graphics adapter. On a laptop with two GPUs,
Windows usually picks the integrated one, even for a window on a monitor the
discrete GPU drives. `HighPerformanceGPU: true` asks Windows for the high
performance GPU. It is off by default and does nothing on other platforms.

The option writes a per-user registry value before the graphics device is
created: `HKCU\Software\Microsoft\DirectX\UserGpuPreferences`, named after the
full path of the executable, with `GpuPreference=2;`. The value stays after the
app exits. Other settings in it are kept, and a GPU preference already stored
there is never changed. If the write fails, the window opens anyway.

To undo it, open Windows Settings > System > Display > Graphics, then change or
remove the app. Turning the option off in code does not remove the value.

### Shared desktop header

Desktop `Run` and `RunWithOptions` provide an OwnFrame header with drag,
double-click maximize/restore, minimize, and close controls. The header sits
above the page viewport; HTML, fixed elements, and event coordinates remain
relative to the page. Maximize selects the monitor containing the largest
visible portion of the window. WSLg reads that monitor's Windows workarea
directly, avoiding the native maximize transition that can jump monitors.

Customize the shared header through `WindowOptions` (colors use `image/color`):

```go
err := ownframe.RunWithOptions(ctx, page, ownframe.WindowOptions{
    HeaderTitle:      "My workspace",
    HeaderHeight:     44,
    HeaderBackground: color.NRGBA{R: 30, G: 35, B: 45, A: 255},
    HeaderForeground: color.White,
    HeaderHover:      color.NRGBA{R: 65, G: 75, B: 90, A: 255},
    HeaderCloseHover: color.NRGBA{R: 200, G: 40, B: 40, A: 255},
})
```

An empty title follows `page.Title()`. Zero height uses 36 CSS pixels;
positive heights have a minimum of 24. Nil colors follow the page's light
or dark background. The supplied controls keep their behavior when styled.
The title uses a bundled, antialiased Go Medium font at 13 CSS pixels.
`HeaderFont` accepts an Ebitengine `text.Face` to change the typeface, size,
or weight. Long titles are measured in that font and shortened with an
ellipsis before the window controls.
`page.Window().CursorPosition()` returns page-relative mouse coordinates
for applications that read input from a tick callback.

`CustomHeader` reserves the complete header for the application, as in JMap.
Borderless, transparent, and mouse-passthrough overlays receive no shared
header. Browser previews and mobile hosts receive no desktop header.
`NativeHeader: true` selects the operating system's title bar; WSLg's native
maximize behavior still applies in that mode.

### Application-owned window chrome

`CustomHeader` removes the OS title bar so the page can draw its own
minimize, maximize, and close controls, in the style of VS Code. The window
stays resizable and keeps keyboard focus.

```go
err := ownframe.RunWithOptions(ctx, page, ownframe.WindowOptions{
    CustomHeader: true,
    Draggable:    titlebarStrip,
})
```

The page owns the buttons through the `Window` door: `Minimize`,
`ToggleMaximize`, `Maximized` (to swap the maximize/restore icon), and
`Close`, which ends `Run` with a nil error. Point `Draggable` at the
titlebar strip so the window still moves; a press released without moving
reaches the page as a normal click, so buttons in that strip keep working.
Serve, web, and mobile builds ignore the missing decorations: the methods
do nothing there, so shared button wiring is safe. After a maximized commit
the loop re-asserts the configured window size, which travels the normal
client-set presentation path; where the size already matches it is a no-op.
Under WSL, ToggleMaximize never stays in the maximized window state:
the first maximize per monitor learns the workarea with one window-manager
maximize, waits for the restore configure to land, then converts it to plain
client geometry (and restores the saved windowed rect on toggle), because
WSLg can present a maximized borderless window with an offset the client
cannot see, which misaligns pointer input while the layout itself is correct.
The workarea is cached per monitor, so a 1920-wide panel and a 2560-wide
panel each learn their own rect; moving the window to another monitor
re-probes once. A same-frame Restore followed by SetWindowSize loses the
resize on WSLg, so the apply waits for the windowed size to return instead
of stacking both calls.

`PlacementID` remembers the window rect across launches under one id: the
monitor name, the windowed position and size, and whether it closed
maximized. Set it to something like `"code-view"`; empty disables it. A
missing file, a corrupt file, a gone monitor, or a rect that no longer fits
its monitor falls back to the app size at the window manager's position, so
a workarea learned on a 2560-wide panel never reopens spanning a 1080p
panel. A close mid-probe writes nothing. Writes are best-effort and
debounced off the update path, so a read-only config never breaks the
window. Dragging the titlebar of a maximized window restores it first, so
an expanded frame stays movable.

`MousePassthrough` passes every pointer event to the application underneath,
including clicks on painted pixels. It starts the window unfocused and keeps
its frame ticks running in the background. Provide a way to quit outside the
window, such as a terminal signal. This setting does not make the cat clickable.

`BottomRight` places the window at the current monitor's bottom right, with
`Margin` CSS pixels of inset. Negative margins become zero, and each
coordinate clamps at zero, so a window that does not fit sits at the
monitor's top left. Monitor bounds include taskbars and docks, so choose a
margin that clears them. The window manager controls final placement and
stacking. Linux transparency requires a compositor. Desktop placement,
stacking, decorations, and mouse passthrough do not apply to browser
canvases or mobile views.

The [desktop cat example](https://github.com/chinmay-sawant/ownframe-examples/tree/master/desktop-cat) combines these settings
with animated transparent PNG artwork and an HTML/CSS speech bubble.

### Selective click-through

Set `WindowOptions.Interactive` to a function receiving window-local CSS
coordinates. The window reads the pointer each frame and passes input through
where the function returns false. It starts unfocused and continues ticking
in the background. The callback runs on the window update thread.
Full click-through wins when both are set: `MousePassthrough` ignores
`Interactive` and the window never accepts input. Page content cannot
toggle either setting; only app code sets `WindowOptions`. Browser input routing needs a separate DOM solution.

This setting samples pointer position each frame, so a boundary transition
may take one frame. The callback reserves input regions; it does not move
the cursor or focus the window when a notification arrives.

Set `WindowOptions.Draggable` to reserve a region for moving a desktop window.
A left press in that region starts a gesture. Movement of four CSS pixels
starts dragging; a release without dragging sends the page a normal click.
Dragging retains input until release and moves the window while preserving
the grab point. Only a user's press can begin movement. This option does not
move the cursor. Browser canvases need their own DOM drag behavior.

### Overlay trust

A transparent, always-on-top, click-through window (see
[desktop cat](https://github.com/chinmay-sawant/ownframe-examples/tree/master/desktop-cat)) sits above other apps' prompts,
so it earns extra rules:

- Never accept input while fully click-through. `MousePassthrough`
  drops every pointer event, including painted pixels.
- Reserve only visibly rendered app pixels in `Interactive`: the cat
  claims opaque sprite pixels and its open speech bubble, and empty
  margins pass through. The visible artwork is the focus and ownership
  indicator; a region the user cannot see must not capture clicks.
- Only app code sets transparency and passthrough. Page content,
  notifications, and untrusted data cannot toggle them: there is no page
  API for it, and `Interactive`/`Draggable` callbacks are fixed at
  startup. Treat a request from untrusted content to change them as a
  finding, not a feature.
