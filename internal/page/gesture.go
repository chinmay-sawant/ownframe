package page

import (
	"context"
	"strings"

	"github.com/chinmay-sawant/blinkless/layout"
	"github.com/chinmay-sawant/ownframe/internal/host"
	"github.com/chinmay-sawant/ownframe/internal/page/form"
	"github.com/chinmay-sawant/ownframe/internal/page/gesture"
	"github.com/chinmay-sawant/ownframe/internal/page/hit"
)

// pageDrag is the claimed pointer capture stored on the page.
type pageDrag = gesture.Drag

// Drop is one file or directory dropped on the window.
type Drop = host.Drop

// HoverHandler may paint a hover change directly into the retained display.
// Returning true skips CSS relayout; the page invalidates both boxes. Return
// false for any change that needs layout or ordinary CSS state handling.
// The handler must not change box geometry. An error leaves hover unchanged.
type HoverHandler func(ctx context.Context, previous, next Box) (handled bool, err error)

// KeyDown calls the key-down handler. When a text field is focused, Escape
// clears the focus and the caret keys move the caret; both draw. A nil
// handler does nothing else.
func (p *Page) KeyDown(ctx context.Context, key string) error {
	if err := useContext(ctx); err != nil {
		return err
	}

	p.suppressSubmit = false

	scoped := len(p.ff.scope) != 0
	if p.handlers.KeyDown != nil {
		if err := p.handlers.KeyDown(ctx, key); err != nil {
			return err
		}
		markFormDirty(p)
	}

	var field Control
	if fs := formState(p); fs != nil {
		field, _ = control(p, fs.FocusID)
	}

	if activationKey(key) && activationTarget(p, field) {
		_, err := fireTriggers(ctx, p, boxByID(p, field.ID), true)
		if err != nil {
			return err
		}
		if key == "space" {
			if handled, err := activateKeyboardButton(ctx, p); handled || err != nil {
				return err
			}
		}
	}

	switch gesture.KeyDown(field, field.Value, key) {
	case gesture.EffectBlur:
		// A closing modal owns focus restoration, including a queued request.
		if scoped && len(p.ff.scope) == 0 {
			return nil
		}
		return p.Focus(ctx, "")
	case gesture.EffectCaret:
		return caretKey(ctx, p, key)
	case gesture.EffectNewline:
		p.suppressSubmit = true
		return editField(ctx, p, nil, func(c Control, caret, anchor int) (Control, int, int, bool) {
			return gesture.Edit(c, "\n", gesture.OpInsert, caret, anchor)
		})
	case gesture.EffectSubmit:
		p.suppressSubmit = true
		return p.submitNow(ctx)
	default:
		return nil
	}
}

// ClaimKey asks the ClaimKey handler whether this Tab or Escape press is
// the page's own. A nil handler claims nothing.
func (p *Page) ClaimKey(key string) bool {
	return p != nil && p.handlers.ClaimKey != nil && p.handlers.ClaimKey(key)
}

// KeyUp calls the key-up handler. It does not draw. A nil handler does
// nothing.
func (p *Page) KeyUp(ctx context.Context, key string) error {
	if err := useContext(ctx); err != nil {
		return err
	}

	p.suppressSubmit = false

	if p.handlers.KeyUp == nil {
		return nil
	}

	if err := p.handlers.KeyUp(ctx, key); err != nil {
		return err
	}
	markFormDirty(p)

	return nil
}

// Type calls the type handler and edits a focused text field.
// It draws when the handler ran or the field changed.
// A nil handler with nothing to edit does nothing.
// The mobile window shows a preedit by typing and backspacing around it,
// so a platform text input session leaves its committed text here.
func (p *Page) Type(ctx context.Context, text string) error {
	var fn func() error
	if p.handlers.Type != nil {
		fn = func() error {
			return p.handlers.Type(ctx, text)
		}
	}

	return editField(ctx, p, fn, func(c Control, caret, anchor int) (Control, int, int, bool) {
		return gesture.Edit(c, text, gesture.OpInsert, caret, anchor)
	})
}

// Backspace calls the backspace handler and edits a focused text field.
// It draws when the handler ran or the field changed.
// A nil handler with nothing to edit does nothing.
func (p *Page) Backspace(ctx context.Context) error {
	var fn func() error
	if p.handlers.Backspace != nil {
		fn = func() error {
			return p.handlers.Backspace(ctx)
		}
	}

	return editField(ctx, p, fn, func(c Control, caret, anchor int) (Control, int, int, bool) {
		return gesture.Edit(c, "", gesture.OpBackspace, caret, anchor)
	})
}

// DeleteWord calls the delete-word handler and edits a focused text field.
// It draws when the handler ran or the field changed.
// A nil handler with nothing to edit does nothing.
func (p *Page) DeleteWord(ctx context.Context) error {
	var fn func() error
	if p.handlers.DeleteWord != nil {
		fn = func() error {
			return p.handlers.DeleteWord(ctx)
		}
	}

	return editField(ctx, p, fn, func(c Control, caret, anchor int) (Control, int, int, bool) {
		return gesture.Edit(c, "", gesture.OpDeleteWord, caret, anchor)
	})
}

// Delete edits a focused text field by removing the selection or the rune
// after the caret. It draws when the field changed.
func (p *Page) Delete(ctx context.Context) error {
	return editField(ctx, p, nil, func(c Control, caret, anchor int) (Control, int, int, bool) {
		return gesture.Edit(c, "", gesture.OpDelete, caret, anchor)
	})
}

// DeleteWordForward edits a focused text field by removing the selection or
// the word after the caret. It draws when the field changed.
func (p *Page) DeleteWordForward(ctx context.Context) error {
	return editField(ctx, p, nil, func(c Control, caret, anchor int) (Control, int, int, bool) {
		return gesture.Edit(c, "", gesture.OpDeleteWordForward, caret, anchor)
	})
}

var _ host.ForwardDeleter = (*Page)(nil)

// Copy returns the text the page wants on the clipboard.
// A focused text field returns its selected range, or its whole value when
// the range is empty, and does not call the handler.
// ok is false when there is nothing to copy. Copy does not draw.
func (p *Page) Copy(ctx context.Context) (string, bool, error) {
	if err := useContext(ctx); err != nil {
		return "", false, err
	}

	if c, ok := focusedEditable(p); ok {
		if strings.EqualFold(c.Type, "password") {
			return "", false, nil
		}

		return gesture.Selected(c.Value, formState(p).Anchor, formState(p).Caret), true, nil
	}

	if p.handlers.Copy == nil {
		return "", false, nil
	}

	return p.handlers.Copy(ctx)
}

// Cut returns the text the page wants on the clipboard and draws again.
// A focused text field returns its selected range, or its whole value when
// the range is empty, removes that text, writes the bound field, and fires
// Change before the redraw. It does not call the handler.
// ok is false when there is nothing to cut.
func (p *Page) Cut(ctx context.Context) (string, bool, error) {
	if err := useContext(ctx); err != nil {
		return "", false, err
	}

	if c, ok := focusedEditable(p); ok {
		if strings.EqualFold(c.Type, "password") {
			return "", false, nil
		}

		fs := formState(p)
		id := fs.FocusID
		before := form.EditSnapshot{
			Value:  c.Value,
			Caret:  fs.Caret,
			Anchor: fs.Anchor,
			All:    fs.All,
		}
		if err := beforeEdit(ctx, p, id); err != nil {
			return "", false, err
		}

		fs = formState(p)
		next, text, pos := gesture.Cut(c, fs.Anchor, fs.Caret)
		if next.Value != c.Value {
			fs.PushUndo(id, before)
		}
		fs.Caret, fs.Anchor = pos, pos
		fs.All = false
		fs.HasDesiredX = false
		resetCaretBlink(p)
		fs.ByID[id] = next
		markPending(p, id)
		bindWrite(p, next)
		if err := change(ctx, p, id); err != nil {
			return text, true, err
		}

		err := p.Redraw(ctx)

		return text, true, err
	}

	if p.handlers.Cut == nil {
		return "", false, nil
	}

	text, ok, err := p.handlers.Cut(ctx)
	if err != nil || !ok {
		return text, ok, err
	}

	if err := p.Redraw(ctx); err != nil {
		return text, ok, err
	}

	return text, ok, nil
}

// Paste calls the paste handler and edits a focused text field.
// It draws when the handler ran or the field changed.
// A nil handler with nothing to edit does nothing.
func (p *Page) Paste(ctx context.Context, text string) error {
	var fn func() error
	if p.handlers.Paste != nil {
		fn = func() error {
			return p.handlers.Paste(ctx, text)
		}
	}

	// GEN-28: cap the paste before it merges into the field. The handler
	// closure reads text, so the cap has to land before editField runs it.
	text = gesture.ClampPaste(text)

	return editField(ctx, p, fn, func(c Control, caret, anchor int) (Control, int, int, bool) {
		return gesture.Edit(c, text, gesture.OpPaste, caret, anchor)
	})
}

// SelectAll selects the whole value of a focused text field, or calls the
// select-all handler. A focused field does not call the handler. It draws
// after selecting. It does nothing when no field is focused and no handler
// is registered.
func (p *Page) SelectAll(ctx context.Context) error {
	if err := useContext(ctx); err != nil {
		return err
	}

	if c, ok := typingTarget(p); ok {
		sel := gesture.SelectAll(c.Value)
		formState(p).Anchor, formState(p).Caret = sel.Anchor, sel.Caret
		formState(p).All = sel.All
		formState(p).HasDesiredX = false
		resetCaretBlink(p)

		return p.Redraw(ctx)
	}

	return after(ctx, p, p.handlers.SelectAll == nil, func() error {
		return p.handlers.SelectAll(ctx)
	})
}

// Undo restores the previous edit of a focused editable field, or falls back
// to the undo handler and draws the page again.
// It does nothing when no field has undo history and no handler is registered.
func (p *Page) Undo(ctx context.Context) error {
	if err := useContext(ctx); err != nil {
		return err
	}

	if handled, err := restoreFieldHistory(ctx, p, false); handled || err != nil {
		return err
	}

	return after(ctx, p, p.handlers.Undo == nil, func() error {
		return p.handlers.Undo(ctx)
	})
}

// Redo reapplies an undone edit of a focused editable field, or falls back
// to the redo handler and draws the page again.
// It does nothing when no field has redo history and no handler is registered.
func (p *Page) Redo(ctx context.Context) error {
	if err := useContext(ctx); err != nil {
		return err
	}

	if handled, err := restoreFieldHistory(ctx, p, true); handled || err != nil {
		return err
	}

	return after(ctx, p, p.handlers.Redo == nil, func() error {
		return p.handlers.Redo(ctx)
	})
}

// Submit activates a focused button. Otherwise it calls the submit handler
// and draws the page again, or does nothing when no handler is registered.
// When KeyDown already consumed Enter on a focused textarea (to insert a
// newline or submit via Ctrl/Cmd+Enter), the immediate host follow-up Submit
// is suppressed while direct programmatic Submit calls still fire normally.
func (p *Page) Submit(ctx context.Context) error {
	if err := useContext(ctx); err != nil {
		return err
	}
	if p.suppressSubmit {
		p.suppressSubmit = false
		return nil
	}
	return p.submitNow(ctx)
}

func (p *Page) submitNow(ctx context.Context) error {
	if handled, err := activateKeyboardButton(ctx, p); handled || err != nil {
		return err
	}
	return after(ctx, p, p.handlers.Submit == nil, func() error {
		return p.handlers.Submit(ctx)
	})
}

// activateKeyboardButton uses the focused control rather than pointer hit
// testing, so a child icon or an overlapping element cannot redirect the key.
func activateKeyboardButton(ctx context.Context, p *Page) (bool, error) {
	field, ok := control(p, p.FocusID())
	if !ok || field.Tag != "button" {
		return false, nil
	}
	if field.Disabled {
		return true, nil
	}
	box := boxByID(p, field.ID)
	if box.ID == "" {
		return false, nil
	}
	if box.Action != "" {
		if source, ok := p.nav.Lookup(box.Action); ok {
			return true, p.Load(ctx, source)
		}
	}
	if field.Type == "submit" && box.Action == "" {
		return true, after(ctx, p, p.handlers.Submit == nil, func() error { return p.handlers.Submit(ctx) })
	}
	return true, clickControl(ctx, p, box)
}

func after(ctx context.Context, p *Page, skip bool, fn func() error) error {
	if err := useContext(ctx); err != nil {
		return err
	}

	if skip {
		return nil
	}

	if err := fn(); err != nil {
		return err
	}

	// The handler can mutate the template data in place through the
	// SetData pointer, so force the next Redraw to re-execute.
	markFormDirty(p)

	return p.Redraw(ctx)
}

// BeginDrag offers the box under the point to Handlers.DragStart.
func (p *Page) BeginDrag(ctx context.Context, x, y float64) (bool, error) {
	if err := useContext(ctx); err != nil {
		return false, err
	}

	if beginResize(p, x, y) {
		return true, nil
	}

	if p.handlers.DragStart == nil {
		return false, nil
	}

	box := boxByID(p, boxIDAt(p, x, y))
	claimed, err := p.handlers.DragStart(ctx, box)
	if gesture.Claimed(err, claimed) {
		markFormDirty(p)
		p.gesture = p.gesture.Begin(x, y)
		err = p.Press(ctx, x, y)
	}

	return claimed, err
}

// MoveDrag sends movement while a claimed gesture is active.
func (p *Page) MoveDrag(ctx context.Context, x, y float64) error {
	if err := useContext(ctx); err != nil {
		return err
	}

	if p.resize.drag.active {
		return moveResize(ctx, p, x, y)
	}

	next, dx, dy, send := p.gesture.Move(x, y)
	p.gesture = next
	if p.handlers.DragMove == nil || !send {
		return nil
	}

	if err := p.handlers.DragMove(ctx, dx, dy); err != nil {
		return err
	}
	markFormDirty(p)

	return nil
}

// EndDrag releases the claimed gesture without synthesizing a click.
func (p *Page) EndDrag(ctx context.Context) error {
	if err := useContext(ctx); err != nil {
		return err
	}

	if p.resize.drag.active {
		p.resize.drag = resizeDrag{}

		return nil
	}

	next, active := p.gesture.End()
	p.gesture = next
	if !active {
		return nil
	}

	if p.handlers.DragEnd != nil {
		if err := p.handlers.DragEnd(ctx); err != nil {
			return err
		}
		markFormDirty(p)
	}

	return p.Release(ctx)
}

// Swipe reports a one-finger swipe after the finger lifts. A page without
// a Swipe handler ignores the gesture. It does not draw: change state and
// let a SetTick callback paint, or call Redraw.
func (p *Page) Swipe(ctx context.Context, dx, dy float64) error {
	if err := useContext(ctx); err != nil {
		return err
	}

	dx, dy, ok := gesture.Swipe(p.handlers.Swipe != nil, dx, dy)
	if !ok {
		return nil
	}

	if err := p.handlers.Swipe(ctx, dx, dy); err != nil {
		return err
	}
	markFormDirty(p)

	return nil
}

// LongPress handles a press held in place at a point. A text control under
// the point selects the word there, the way a double click does, and claims
// the press. Otherwise a Handlers.LongPress runs on the innermost box under
// the point, found the way Click finds it, and the press is claimed. A nil
// handler reports false, so the window keeps its ordinary gesture.
func (p *Page) LongPress(ctx context.Context, x, y float64) (bool, error) {
	if err := useContext(ctx); err != nil {
		return false, err
	}

	id := boxIDAt(p, x, y)
	if c, ok := control(p, id); gesture.ClaimsWord(c, ok) {
		return true, p.SelectWordAt(ctx, x, y)
	}

	box, ok := hitBox(p, x, y)
	if !ok || p.handlers.LongPress == nil {
		return false, nil
	}

	if box.ID == "" {
		if id := boxIDAt(p, x, y); id != "" {
			box = boxByID(p, id)
		}
	}

	if err := p.handlers.LongPress(ctx, box); err != nil {
		return true, err
	}
	markFormDirty(p)

	return true, p.Redraw(ctx)
}

// Drop calls the drop handler with the files dropped on the window and runs
// the redraw sequence again. An error returns before the redraw. When the
// handler changed no page input, the frame is identical and the redraw
// commits nothing.
func (p *Page) Drop(ctx context.Context, files []Drop) error {
	if err := useContext(ctx); err != nil {
		return err
	}

	files = gesture.Limit(files)
	if p.handlers.Drop != nil {
		if err := p.handlers.Drop(ctx, files); err != nil {
			return err
		}
		markFormDirty(p)
	}

	return p.Redraw(ctx)
}

// Hover sets the hovered element from a point and draws when it changed.
// The innermost box with an id under the point wins; an empty point clears it.
// The id scan runs innermost-first and stops at the first id-bearing box,
// so a hover over a deep leaf skips the prefix Press and Click still walk.
// A table row has no box, so a cell without an id hovers the row it is in.
func (p *Page) Hover(ctx context.Context, x, y float64) error {
	if err := useContext(ctx); err != nil {
		return err
	}

	setHoverPoint(p, x, y)

	return setHover(ctx, p, hoverIDAt(p, x, y))
}

// Press sets the pressed element from a point and draws when it changed.
func (p *Page) Press(ctx context.Context, x, y float64) error {
	if err := useContext(ctx); err != nil {
		return err
	}

	id := boxIDAt(p, x, y)
	if gesture.SameHit(activeID(p), id) {
		return nil
	}

	if box, ok := activationBox(p, x, y); ok {
		if err := pressTriggers(ctx, p, box); err != nil {
			return err
		}
	}

	markPair(p, activeID(p), id)
	setActiveID(p, id)
	setPressUsed(p, false)
	c, ok := control(p, id)
	if gesture.RunPress(p.handlers.Press != nil, ok, c.Disabled) {
		used, err := p.handlers.Press(ctx, boxByID(p, id), x, y)
		if err != nil {
			return err
		}
		markFormDirty(p)

		setPressUsed(p, used)
	}

	// No :active paint to show, so wait for the click handler's redraw.
	if !p.statePseudos.Active {
		return nil
	}

	return p.Redraw(ctx)
}

// Release clears the pressed element and draws when it changed.
func (p *Page) Release(ctx context.Context) error {
	if err := useContext(ctx); err != nil {
		return err
	}

	if err := releaseTriggers(ctx, p); err != nil {
		return err
	}

	old := takePress(p)
	if old == "" {
		return nil
	}

	markPair(p, old, "")
	if !p.statePseudos.Active {
		return nil
	}

	return p.Redraw(ctx)
}

func setHover(ctx context.Context, p *Page, id string) error {
	if gesture.SameHit(p.HoverID(), id) {
		return nil
	}

	// The hover id moves before the handler runs, so a handler patch
	// cascades with the new hover state. The Redraw below then reuses that
	// styled document instead of cascading a second time for the same
	// state. On a handler error the previous id is restored, so a failed
	// hover changes neither the id nor the generation.
	prev := p.HoverID()
	setHoverID(p, id)
	handled, err := paintHover(ctx, p, prev, id)
	if err != nil {
		setHoverID(p, prev)
		return err
	}

	markPair(p, prev, id)
	if gesture.SkipHoverRedraw(handled, p.statePseudos.Hover) {
		return nil
	}

	return p.Redraw(ctx)
}

func paintHover(ctx context.Context, p *Page, prev, id string) (bool, error) {
	if !gesture.CanPaintHover(p.handlers.Hover != nil, p.draw.Display != nil) {
		return false, nil
	}

	handled, err := p.handlers.Hover(ctx, hoverBox(p, prev), hoverBox(p, id))
	if err != nil {
		return false, err
	}
	// Only force a template re-execution when the handler reported handling
	// the hover (or already called SetData/PatchElement itself). An unhandled
	// hover on an unrelated control must not re-execute the whole template on
	// every pointer move.
	if handled {
		markFormDirty(p)
	}

	return handled, nil
}

// boxIDAt returns the innermost box with an id that contains the point, or
// "". It delegates to the shared boxAt scan so Hover and Press agree with
// Click on overlapping boxes.
func boxIDAt(p *Page, x, y float64) string {
	return boxAt(p, x, y).id
}

// hoverIDAt answers the Hover point query only: the innermost id-bearing
// box under the point, or "". Press and Click keep the shared boxAt scan,
// so their overlapping-box winner never changes. Without a fixed layer the
// innermost id wins, which is the first id-bearing box walking innermost
// first; the walk stops there instead of scanning the whole prefix. With a
// fixed layer the pinned layer wins exactly like boxAt, so Hover delegates
// to the shared scan. The reject form below is the hit rule: a NaN
// comparison is false, so NaN is not thrown out.
func hoverIDAt(p *Page, x, y float64) string {
	ensureStickyBoxes(p)
	if len(p.hits) != 0 {
		return boxAt(p, x, y).hover
	}

	for i := len(p.boxes) - 1; i >= 0; i-- {
		b := &p.boxes[i]
		id := hit.HoverID(b)
		if id == "" {
			continue
		}
		if x < b.X || y < b.Y || x > b.X+b.W || y > b.Y+b.H {
			continue
		}

		return id
	}

	return ""
}

// hoverBox returns the box of a hovered id. A table row has none, so the cells
// that name it stand in: their union, with what the first one inherits.
func hoverBox(p *Page, id string) Box {
	box := boxByID(p, id)
	if id == "" || hasBox(p, id) {
		return box
	}

	for i := range p.boxes {
		cell := &p.boxes[i]
		if cell.RowID != id {
			continue
		}
		if box.Declared == nil && box.W == 0 {
			box = Box{
				ID: id, ParentIndex: cell.ParentIndex, Declared: cell.Declared, Fixed: cell.Fixed,
				X: cell.X, Y: cell.Y, W: cell.W, H: cell.H,
			}

			continue
		}
		right, bottom := max(box.X+box.W, cell.X+cell.W), max(box.Y+box.H, cell.Y+cell.H)
		box.X, box.Y = min(box.X, cell.X), min(box.Y, cell.Y)
		box.W, box.H = right-box.X, bottom-box.Y
	}

	return box
}

// PressedID is the control held by the current pointer gesture.
// It is empty after Release.
func (p *Page) PressedID() string { return activeID(p) }

// CancelTouches queues gesture cancellation for the window loop. A native
// host may call it from its UI thread before clearing platform touch IDs.
func (p *Page) CancelTouches() { gesture.QueueCancel(&p.touchCancel) }

// TakeTouchCancel consumes a queued cancellation. Custom screens can expose
// this method to let the window drop active gestures without delivering a tap.
func (p *Page) TakeTouchCancel() bool { return gesture.TakeCancel(&p.touchCancel) }

// SetTouchZoomAllowed controls whether two-finger touch gestures zoom the page.
// It does not change scrolling, wheel zoom, keyboard zoom, or fitting.
func (p *Page) SetTouchZoomAllowed(on bool) {
	if p != nil {
		p.allowTouchZoom = on
	}
}

// TouchZoomAllowed reports whether two-finger touch gestures may zoom the page.
func (p *Page) TouchZoomAllowed() bool {
	return gesture.TouchZoom(p == nil, p != nil && p.allowTouchZoom)
}

// WheelZoomAllowed reports whether Ctrl+wheel or Command+wheel may scale the
// page. A nil page keeps the default, which is on.
func (p *Page) WheelZoomAllowed() bool {
	return p == nil || !p.disableWheelZoom
}

var _ host.WheelZoomPolicy = (*Page)(nil)

// KeyZoomAllowed reports whether Ctrl+=, Ctrl++, Ctrl+-, and Ctrl+0 may
// scale the page. A nil page keeps the default, which is on.
func (p *Page) KeyZoomAllowed() bool {
	return p == nil || !p.disableKeyZoom
}

var _ host.KeyZoomPolicy = (*Page)(nil)

// ContextMenu returns the context-menu rows for the current state. Cut and
// copy need a selection, paste needs a focused editable field, select all
// needs either, and undo and redo need their handler.
func (p *Page) ContextMenu() []host.MenuItem {
	_, editable := typingTarget(p)

	return gesture.ContextMenu(gesture.Menu{
		Selection: hasSelection(p),
		Editable:  editable,
		SelectAll: editable || p.handlers.SelectAll != nil,
		Undo:      canUndoField(p) || p.handlers.Undo != nil,
		Redo:      canRedoField(p) || p.handlers.Redo != nil,
	})
}

// CursorShape returns the shape for the hovered box: an I-beam over a text
// control, a hand over a link, a button, or another control, and the default
// arrow everywhere else. A disabled control keeps the default arrow. The link
// scan runs only when the hovered box leaves the default arrow: a hovered box
// that already names the I-beam or the hand decides the shape without walking
// the display operations.
func (p *Page) CursorShape() host.Shape {
	if shape, ok := resizeCursor(p); ok {
		return shape
	}

	in := gesture.Cursor{}
	if id := p.HoverID(); id != "" {
		if shape, ok := gesture.DeclaredCursor(hoverBox(p, id).Declared["cursor"]); ok {
			return shape
		}

		in.HoverID = id
		if c, ok := control(p, id); ok {
			in.Control = true
			in.Editable = canEdit(c)
			in.Disabled = c.Disabled
		} else {
			b := boxByID(p, id)
			in.Tag = b.Tag
			in.Action = b.Action
		}
	}

	if gesture.CursorShape(in) != host.ShapeDefault {
		return gesture.CursorShape(in)
	}

	x, y := hoverPoint(p)
	_, in.Link = linkTargetAt(p, x, y)

	return gesture.CursorShape(in)
}

// Page is an IME target for the window.
var _ host.IME = (*Page)(nil)

// IMEContext returns the focused text control's box, the caret as a byte
// offset into the value, and the value around the caret. ok is false when
// no text control is focused.
func (p *Page) IMEContext() (layout.Box, int, string, string, bool) {
	c, ok := typingTarget(p)
	if !ok {
		return layout.Box{}, 0, "", "", false
	}

	// The window reports the caret to the platform in screen coordinates,
	// so take the scroll offset out of the box. Ebiten pans the canvas when
	// the keyboard would cover this rectangle.
	before, after, n := gesture.SplitCaret(c.Value, formState(p).Caret)
	box := gesture.Unscroll(boxByID(p, c.ID), float64(p.scroll.Windowing.X), float64(p.scroll.Windowing.Y))

	return box, n, before, after, true
}

var _ host.IMECaretAnchor = (*Page)(nil)

// IMEAnchor returns the focused glyph caret in CSS pixels, adjusted for page
// scrolling. False means the current display cannot measure the caret.
func (p *Page) IMEAnchor() (layout.Box, bool) {
	c, ok := typingTarget(p)
	if !ok {
		return layout.Box{}, false
	}

	fs := formState(p)
	pre := gesture.Preedit{
		ID:    fs.PreeditID,
		Text:  fs.Preedit,
		Start: fs.PreeditStart,
		End:   fs.PreeditEnd,
	}

	return gesture.Anchor(
		p.draw.Display,
		c,
		c.Value,
		fs.Caret,
		fs.Anchor,
		pre,
		float64(p.scroll.Windowing.X),
		float64(p.scroll.Windowing.Y),
	)
}

// SetIMEComposition paints temporary IME text without storing or notifying
// the field value. start and end select bytes within text.
func (p *Page) SetIMEComposition(ctx context.Context, text string, start, end int) error {
	if err := useContext(ctx); err != nil {
		return err
	}

	fs := formState(p)
	if fs == nil {
		return nil
	}

	_, has := typingTarget(p)
	cur := gesture.Preedit{
		ID:    fs.PreeditID,
		Text:  fs.Preedit,
		Start: fs.PreeditStart,
		End:   fs.PreeditEnd,
	}
	next, redraw := gesture.Compose(cur, fs.FocusID, text, start, end, has)
	if !redraw {
		return nil
	}

	fs.PreeditID, fs.Preedit = next.ID, next.Text
	fs.PreeditStart, fs.PreeditEnd = next.Start, next.End

	return p.Redraw(ctx)
}

// IMEReplace replaces the focused value's bytes [start, end) with insert
// and puts the caret at the byte offset caret within insert. It draws when
// the value changed.
func (p *Page) IMEReplace(ctx context.Context, start, end int, insert string, caret int) error {
	c, ok := typingTarget(p)
	if !ok {
		return nil
	}

	value, pos, changed := gesture.Replace(c, insert, start, end, caret)
	if !changed {
		return nil
	}

	return editField(ctx, p, nil, func(cur Control, _, _ int) (Control, int, int, bool) {
		cur.Value = value

		return cur, pos, pos, true
	})
}

func useContext(ctx context.Context) error {
	if ctx == nil {
		return errNilContext
	}

	return ctx.Err()
}

var _ host.Dropper = (*Page)(nil)
