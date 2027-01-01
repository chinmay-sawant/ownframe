# Interaction

The window owns the focus keys, the pointer gestures, the context menu, the cursor shape, touch gestures, fullscreen, and the scroll offset. The page owns the caret, the selection range, the focus order, and the scroll requests. A page that implements none of the optional surfaces keeps the v0.0.1 behavior.

## Focus

Tab and Shift+Tab move focus in document order when the screen implements `host.Focuser` and a control takes the focus. The window calls `FocusNext` or `FocusPrev`, then reads `FocusID`. An empty id means no control moved, so the key reaches the page handler as before. When a control moves, the window consumes the press and its release, so `Handlers.KeyDown` does not see `"tab"`.

The page sets the same `:focus-visible` host state a click sets, so the focus ring draws at each stop. Escape closes the context menu first. With the menu closed it calls `Focus(ctx, "")` and clears the ring. An Escape press that closed the menu is consumed; its release still reaches the handler, as does both edges when no menu was open. `internal/window/keys.go` holds the window side.

Buttons with an id join the focus order. Disabled buttons are skipped and ignore clicks. Focusing an offscreen button requests a scroll to reveal it. `FocusID` reports button focus. `page.Edit().FocusedField` reports fields only. `Page.Edit().KeyDown` (for Space) and `Page.Edit().Submit` (for Enter) activate a focused button automatically; enabled buttons keep their `data-action` routes.

## Caret and selection

A mouse press in a field calls `page.Testing().SelectAt(ctx, x, y)`, which focuses the field under the point and puts the caret at the glyph. The window calls the inner screen. It runs before the click handler, so a handler that focuses or selects a field keeps it. A move with the button down calls `Drag(ctx, x, y)`, so one press, move, release selects a span. Dragging past the top or bottom edge scrolls one wheel step per frame, clamped to the content.

Two rapid presses at one spot call `SelectWordAt`; a third calls `SelectLineAt`. The gap is 400 ms and the spot may move 4 px. `internal/window/pointer.go` holds the window side (`pressAt`, `dragAt`, `releaseAt`, and `clickWatch`). The page holds the caret and the range ([editing.md](editing.md)).

A press held within 8 px for 450 ms calls the inner screen's `LongPress`. A text field under the point selects its word, the same selection a double click makes, and claims the press. Any other box reaches `Handlers.LongPress`, which receives the innermost box under the point the way `page.Click` finds it. A claim keeps the gesture: each move until release calls `Drag`, and the lift is not a tap, so a phone can hold a word and then extend the selection. A press that moves past the slop before the delay never fires. `internal/window/pointer.go` holds the delay, slop, and per-frame check (`longPressWatch`, `holdCheck`).

## Context menu

A right click asks the page for rows with `ContextMenu() []host.MenuItem`. The shell draws those rows at the cursor. A screen that implements `PresentMenu` and returns true paints the rows in its own template, and the window skips its chrome. The built-in row ids are `cut`, `copy`, `paste`, `select-all`, `undo`, and `redo`. On the shell menu, an action calls the matching method on the inner screen. A page that paints the rows itself runs the action from its own click handler, including those built-in ids. Tests use `page` for `Copy`, `Cut`, `Paste`, `SelectAll`, `Undo`, and `Redo`. Paste reads the clipboard the way the Ctrl+V chord does. A disabled row draws grey and does nothing.

A left click on a row runs the action and closes the menu. A left click elsewhere, or Escape, closes it, and a new right click reopens it at the new point. The shell menu is chrome. `drawMenu` in `internal/window/context_menu.go` paints it after the page, so that chrome stays out of `page.Probe().PNG`, the display list, and a `Redraw`. Rows a page presents are part of the page picture. The page is asked for its rows when the menu opens.

## Hover

After the first frame, the window sends the element under the pointer with `Hover(ctx, x, y)` when the point moves, and again after a redraw that changed the built generation. The second pass is skipped when the screen implements `host.Hoverer` and paints an element other than the one the window set. That means the page moved its hover itself, so the window leaves the new hover until the pointer moves. One frame pays for one layout, not two.

## Cursor shape

When the screen implements `host.CursorShape`, the window reads `CursorShape()` after each hover and sets the Ebiten cursor only when the shape changed. Text fields, textareas, and selectable page text map to the I-beam, links and controls to the hand, and everything else to the default arrow. wasm and mobile keep their own cursor and ignore the call. The last shape stays on the shell for tests.

## Touch

`page.Probe().PressedID()` returns the control held by the current pointer gesture, or an empty string after `page.Edit().Release`. A frame callback can use it to stop application-specific hold repeats when the pointer releases.

A finger that lifts without moving sends press, click, and release as a tap. A finger held within 8 px for 450 ms is a long press: a text field under the point selects its word and any other box reaches `Handlers.LongPress`, after which the finger drags the selection instead of the page and the lift is not a tap. A second finger cancels the hold. A finger that moves past 8 px drags the page instead: the content follows the finger, clamped to the content ends. Two fingers pinch a zoom that starts at the span of the first two fingers and stays between 0.25 and 4. `Ctrl+=`, `Ctrl+-`, `Ctrl+0`, and Ctrl+wheel change the same zoom. The zoom is a layout zoom: the page lays out again at the window size divided by the zoom. `Config.DisableWheelZoom` keeps the wheel for scrolling. `Config.DisableKeyZoom` leaves those keyboard chords to the page and does not change the layout. The keyboard steps are in [keys.md](keys.md). The pointer is divided by the zoom before it reaches the page, so scroll, hit testing, and `contentPoint` all work in layout pixels, and a click under a pinch lands on the same box. A tap that the system also reports as a mouse click does not tap twice.

## Captured pointer gestures

`Handlers.DragStart(ctx, box)` can return `true` to claim a mouse or single-finger gesture that begins inside that box. `DragMove(ctx, dx, dy)` then receives movement in CSS pixels as the pointer moves, including movement outside the starting box. `DragEnd(ctx)` ends the capture on release or when a second finger appears. These callbacks do not automatically redraw after movement; redraw explicitly when they change the page.

A captured drag suppresses page scrolling and long press. A stationary press still clicks on release. An unclaimed gesture keeps the normal selection and scrolling behavior. `ownframe-examples/lg-remote` uses capture only inside its Wi-Fi pointer pad. `Handlers.Swipe` remains the whole-page callback for a completed touch swipe.

## Programmatic scroll

`Page.ScrollTo(x, y)` and `Page.ScrollBy(dx, dy)` store one request. The window consumes it through `host.ScrollRequester`, clamps it to the content size, and clears it. The offset stays owned by the shell, so the wheel, a touch drag, and a page request all move the same value ([scrolling.md](scrolling.md)).

## Fullscreen

F11 toggles `ebiten.SetFullscreen` on desktop and the window consumes the key. wasm and mobile keep their own fullscreen, the call is a no-op there, and F11 reaches the page. `internal/window/chrome.go` holds the window side.

## Limits

- In a `textarea`, Up and Down move across hard newlines and soft-wrapped visual lines; selection beyond the visible scroll of a field remains out of scope.
- IME uses Ebiten's experimental `exp/textinput` on Android, iOS, and desktop builds. A phone shows its soft keyboard. Desktop preedit is drawn as a temporary underlined run; it leaves the stored value alone until commit. Commits use `page.Edit().Type` or `page.Testing().IMEReplace`, and the window skips its own typing on ticks the IME consumed. The window calls the inner screen. The Android and iOS adapter still displays preedit through the field edit path. On Windows, Ebiten's IMM32 backend reads the composition string and places the candidate window from the session's caret bounds (`CFS_EXCLUDE`), which the window sets from the glyph caret (`IMEAnchor`) when a session starts. Ebiten does not move those bounds mid-session, so the window restarts an idle session when the caret moves more than 4 px, but never while a composition is live, because a restart commits the half-typed preedit. The candidate window therefore stays where the composition began. Headless tests cover preedit forwarding, cancel, commit, stale-focus rejection, and the restart rule (`internal/window/ime_desktop_test.go`, `internal/page/ime_composition_test.go`). Native desktop composition still needs a live session with each supported OS input method. wasm uses browser key input. On Windows a caret that moved without typed text, such as a scroll or a held arrow key, reaches the input method after it rests for 80 ms, because restarting the session blocks the frame.
- The page exposes a semantic accessibility tree and actions for supported controls. Preview native bridges exist for Linux AT-SPI, Windows UIA (`amd64` and `arm64`), and Android TalkBack (macOS VoiceOver remains unshipped), and the tree does not filter content hidden only by CSS. See [accessibility.md](accessibility.md) and [accessibility-native.md](accessibility-native.md).
- The context menu is not a native OS menu. The shell draws a rectangle with the badge face, unless the page presents the rows in its own template.
