package form

import (
	"math"

	"github.com/chinmay-sawant/blinkless/layout"
	"github.com/chinmay-sawant/ownframe/internal/textrun"
)

// Text fields scroll their text instead of letting it spill. The engine has no
// scrolling for an overflow box, so the form layer does it when it paints: the
// field's text ops are moved by a per-field offset that keeps the caret inside
// the box, and each op is clipped to the box so nothing is drawn outside it,
// whether the field is focused or not. A textarea scrolls vertically, a
// one-line input horizontally; both use the same rule.

const (
	// scrollInsetPx keeps the caret this far inside the box edge, so it does not
	// sit under the border.
	scrollInsetPx = 4.0
	// caretDescentRatio is the part of a line below the baseline that the caret
	// must also keep in view.
	caretDescentRatio = 0.25
	// half is the midpoint ratio, used to collapse an inverted span to a point.
	half = 0.5
)

// Scroll is one field's text offset in display points. The text is drawn that
// far up and to the left of where layout put it.
type Scroll struct{ X, Y float64 }

// rect is an axis-aligned region in display points.
type rect struct{ left, top, right, bottom float64 }

func (r rect) w() float64 { return r.right - r.left }
func (r rect) h() float64 { return r.bottom - r.top }

// FollowCaret returns sc adjusted by the least amount that brings caret inside
// view, then clamped to [0, max] where max is how far content reaches past
// view. caret and content are in the coordinates layout gave them (unscrolled).
func FollowCaret(sc Scroll, view, caret, content rect) Scroll {
	sc.X = followAxis(sc.X, view.left, view.right, caret.left, caret.right, content.right)
	sc.Y = followAxis(sc.Y, view.top, view.bottom, caret.top, caret.bottom, content.bottom)

	return sc
}

func followAxis(off, viewLo, viewHi, caretLo, caretHi, contentHi float64) float64 {
	if caretLo-off < viewLo {
		off = caretLo - viewLo
	}

	if caretHi-off > viewHi {
		off = caretHi - viewHi
	}

	return clampOffset(off, viewHi, contentHi)
}

// clampOffset keeps off in [0, contentHi-viewHi]: never scrolled before the
// start, and never far enough to leave empty space after the content.
func clampOffset(off, viewHi, contentHi float64) float64 {
	limit := math.Max(0, contentHi-viewHi)

	return math.Max(0, math.Min(off, limit))
}

// fieldText is the text of one field, as laid out.
type fieldText struct {
	id      string
	box     layout.Box
	ops     []int // indexes into Display.Ops
	content rect  // bounds of all the text, unscrolled
	// transformed is set when any of the text is painted through a CSS
	// transform. The field's box is in layout space but such text is moved by
	// its matrix, so a clip taken from the box would not line up with it; the
	// field is left as laid out.
	transformed bool
}

// textFields groups the text ops of every editable field by the field that owns
// them, in one pass over the display.
func textFields(d *layout.Display, controls map[string]Control) []fieldText {
	if d == nil || len(d.OpOwners) == 0 || len(controls) == 0 {
		return nil
	}

	byBox := map[int]*fieldText{}

	var order []*fieldText

	for i := range d.Boxes {
		id := d.Boxes[i].ID
		if id == "" {
			continue
		}

		c, ok := controls[id]
		if !ok || !CanEdit(c) || IsFileInput(c) {
			continue
		}

		ft := &fieldText{id: id, box: d.Boxes[i]}
		byBox[i] = ft
		order = append(order, ft)
	}

	if len(order) == 0 {
		return nil
	}

	pt := d.PointsPerPixel
	for i := range d.Ops {
		op := &d.Ops[i]
		if i >= len(d.OpOwners) || (op.Kind == layout.DisplayOpText && op.Text == "") {
			continue
		}

		owner := d.OpOwners[i]
		descendant := false
		for steps := 0; owner >= 0 && owner < len(d.Boxes) && steps < len(d.Boxes); steps++ {
			if ft, ok := byBox[owner]; ok {
				if descendant || fieldContentOp(op, ft.box, pt) {
					ft.ops = append(ft.ops, i)
					ft.grow(op)

					if op.XformSet && !op.Transform().IsIdentity() {
						ft.transformed = true
					}
				}

				break
			}

			owner = d.Boxes[owner].ParentIndex
			descendant = true
		}
	}

	out := make([]fieldText, 0, len(order))

	for _, ft := range order {
		if len(ft.ops) > 0 {
			out = append(out, *ft)
		}
	}

	return out
}

// fieldContentOp reports whether op paints field content that scrolls and clips
// with the field, rather than the field's own background or border chrome.
// Inline selection backgrounds and composition underlines are owned by the
// field box itself when the inline span emits no separate box.
func fieldContentOp(op *layout.DisplayOp, box layout.Box, pt float64) bool {
	switch op.Kind {
	case layout.DisplayOpText, layout.DisplayOpImage, layout.DisplayOpBullet:
		return true
	case layout.DisplayOpFillRect:
		return !matchesBoxRect(op, box, pt)
	case layout.DisplayOpLine:
		return !lineOnBoxEdge(op, boxRect(box, pt))
	default:
		return false
	}
}

// matchesBoxRect reports whether op covers the field box exactly.
func matchesBoxRect(op *layout.DisplayOp, box layout.Box, pt float64) bool {
	r := boxRect(box, pt)
	const eps = 0.01

	return math.Abs(op.X-r.left) <= eps && math.Abs(op.Y-r.top) <= eps &&
		math.Abs(op.W-r.w()) <= eps && math.Abs(op.H-r.h()) <= eps
}

// lineOnBoxEdge reports whether a line op lies on the field's perimeter.
func lineOnBoxEdge(op *layout.DisplayOp, r rect) bool {
	const eps = 0.75

	switch {
	case math.Abs(op.H) <= eps:
		return math.Abs(op.Y-r.top) <= eps || math.Abs(op.Y-r.bottom) <= eps
	case math.Abs(op.W) <= eps:
		return math.Abs(op.X-r.left) <= eps || math.Abs(op.X-r.right) <= eps
	default:
		return false
	}
}

// opBounds is the ink box of a text op in display points.
func opBounds(op *layout.DisplayOp) rect {
	bottom := op.Y + op.InkDescent
	h := op.H

	if h <= 0 {
		h = op.Size
	}

	return rect{left: op.X, top: bottom - h, right: op.X + op.W, bottom: bottom}
}

func (ft *fieldText) grow(op *layout.DisplayOp) {
	b := opBounds(op)
	if len(ft.ops) == 1 {
		ft.content = b

		return
	}

	ft.content.left = math.Min(ft.content.left, b.left)
	ft.content.top = math.Min(ft.content.top, b.top)
	ft.content.right = math.Max(ft.content.right, b.right)
	ft.content.bottom = math.Max(ft.content.bottom, b.bottom)
}

// boxRect is a layout box in display points.
func boxRect(box layout.Box, pt float64) rect {
	return rect{left: box.X * pt, top: box.Y * pt, right: (box.X + box.W) * pt, bottom: (box.Y + box.H) * pt}
}

// viewOf is where the caret may sit: the box without a small inset.
func viewOf(box layout.Box, pt float64) rect {
	r := boxRect(box, pt)
	in := scrollInsetPx * pt

	r.left, r.right = r.left+in, r.right-in
	r.top, r.bottom = r.top+in, r.bottom-in

	if r.right < r.left {
		mid := (r.left + r.right) * half
		r.left, r.right = mid, mid
	}

	if r.bottom < r.top {
		mid := (r.top + r.bottom) * half
		r.top, r.bottom = mid, mid
	}

	return r
}

// shiftAndClip moves the field's text by sc and clips every op that is not
// wholly inside the box to the box. It reports nothing: ops fully outside the
// clip simply paint nothing in the renderers.
func shiftAndClip(d *layout.Display, ft fieldText, sc Scroll) {
	pt := d.PointsPerPixel
	clip := boxRect(ft.box, pt)

	for _, i := range ft.ops {
		op := &d.Ops[i]
		op.X -= sc.X
		op.Y -= sc.Y

		b := opBounds(op)
		if b.left >= clip.left && b.right <= clip.right && b.top >= clip.top && b.bottom <= clip.bottom {
			continue
		}

		// Clamp plain fill geometry to the field box as well as recording the
		// overflow clip. The GPU rect batcher draws fills from geometry and does
		// not consult OverflowClip, so geometry must already be inside the field.
		if op.Kind == layout.DisplayOpFillRect && !op.XformSet && op.Radius == 0 {
			clampFillToRect(op, clip)
		}

		setClip(op, clip)
	}
}

// clampFillToRect intersects a sharp rectangle fill with r. Empty fills collapse
// to zero size and paint nothing.
func clampFillToRect(op *layout.DisplayOp, r rect) {
	left := math.Max(op.X, r.left)
	top := math.Max(op.Y, r.top)
	right := math.Min(op.X+op.W, r.right)
	bottom := math.Min(op.Y+op.H, r.bottom)

	if right <= left || bottom <= top {
		op.X, op.Y, op.W, op.H = r.left, r.top, 0, 0

		return
	}

	op.X, op.Y, op.W, op.H = left, top, right-left, bottom-top
}

// setClip records r as op's overflow clip, intersected with any clip already
// recorded by an overflow ancestor.
func setClip(op *layout.DisplayOp, r rect) {
	if cx, cy, cw, ch, ok := op.OverflowClip(); ok {
		r.left, r.top = math.Max(r.left, cx), math.Max(r.top, cy)
		r.right, r.bottom = math.Min(r.right, cx+cw), math.Min(r.bottom, cy+ch)

		if r.right < r.left {
			r.right = r.left
		}

		if r.bottom < r.top {
			r.bottom = r.top
		}
	}

	op.SetOverflowClip(r.left, r.top, r.w(), r.h())
}

// PaintFields keeps every text field's text inside its box and paints the
// focused field's caret. It runs on a freshly laid-out display. For the focused
// field it scrolls the text just far enough to keep the caret in view and
// remembers the offset in st; the other fields keep the offset they last had,
// clamped so a field whose value shrank never shows empty space.
func PaintFields(d *layout.Display, st *State, v FocusView, editable, file, blinkOn bool) {
	if d == nil || st == nil {
		return
	}

	fields := textFields(d, st.ByID)

	var caretOp layout.DisplayOp

	caretOK := false
	focus := ""

	if v.FocusID != "" && editable && !file && !v.All {
		focus = v.FocusID

		if op, ok := caretSample(d, v); ok {
			caretOp, caretOK = op, true
		}
	}

	pt := d.PointsPerPixel
	caretScroll := Scroll{}

	for _, ft := range fields {
		if ft.transformed {
			delete(st.Scroll, ft.id)

			continue
		}

		sc := st.Scroll[ft.id]
		view := viewOf(ft.box, pt)

		if ft.id == focus && caretOK {
			size := caretOp.Size
			if size <= 0 {
				size = CaretFontSize
			}

			caret := rect{left: caretOp.X, right: caretOp.X + pt, top: caretOp.Y - size, bottom: caretOp.Y + size*caretDescentRatio}
			sc = FollowCaret(sc, view, caret, ft.content)
		} else {
			sc.X = clampOffset(sc.X, view.right, ft.content.right)
			sc.Y = clampOffset(sc.Y, view.bottom, ft.content.bottom)
		}

		if sc == (Scroll{}) {
			delete(st.Scroll, ft.id)
		} else {
			if st.Scroll == nil {
				st.Scroll = map[string]Scroll{}
			}

			st.Scroll[ft.id] = sc
		}

		shiftAndClip(d, ft, sc)

		if ft.id == focus {
			caretScroll = sc
		}
	}

	// A field that is gone, or no longer overflows, drops its remembered offset.
	for id := range st.Scroll {
		if _, ok := st.ByID[id]; !ok {
			delete(st.Scroll, id)
		}
	}

	if !caretOK {
		return
	}

	box, ok := CaretBox(d, focus)
	if !ok {
		return
	}

	appendCaret(d, caretOp, caretScroll, box, blinkOn, !fieldIsTransformed(fields, focus))
}

func fieldIsTransformed(fields []fieldText, id string) bool {
	for _, ft := range fields {
		if ft.id == id {
			return ft.transformed
		}
	}

	return false
}

// caretSample locates the caret in v's field at its unscrolled position. The
// returned op is a text-style sample whose X is the caret's x and whose Y is the
// baseline, in display points.
func caretSample(d *layout.Display, v FocusView) (layout.DisplayOp, bool) {
	n := RuneLen(v.Control.Value)

	start, end := RangeOf(v.Anchor, v.Caret, n)
	if start != end {
		return layout.DisplayOp{}, false
	}

	text, offset, ok := CaretText(v)
	if !ok {
		return layout.DisplayOp{}, false
	}

	box, ok := CaretBox(d, v.Control.ID)
	if !ok {
		return layout.DisplayOp{}, false
	}

	sample, x, ok := textrun.Caret(d, box, text, offset)
	if !ok {
		sample, x = EmptyCaret(d, box)
	}

	sample.X = x

	return sample, true
}

// appendCaret adds the caret rect, moved by sc and clipped to the box.
func appendCaret(d *layout.Display, sample layout.DisplayOp, sc Scroll, box layout.Box, blinkOn, clip bool) {
	if sample.Size <= 0 {
		sample.Size = CaretFontSize
	}

	caretColorOp(&sample, box)

	sample.Kind = layout.DisplayOpNoop
	if blinkOn {
		sample.Kind = layout.DisplayOpFillRect
	}

	sample.X, sample.Y = sample.X-sc.X, sample.Y-sample.Size-sc.Y
	sample.W, sample.H = d.PointsPerPixel, sample.Size
	sample.Text, sample.Font = "", nil

	if clip {
		r := boxRect(box, d.PointsPerPixel)
		sample.SetOverflowClip(r.left, r.top, r.w(), r.h())
	}

	d.Ops = append(d.Ops, sample)
	d.Order = append(d.Order, len(d.Ops)-1)
}
