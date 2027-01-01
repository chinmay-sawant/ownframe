package page

import (
	"context"
	"strings"

	"github.com/chinmay-sawant/blinkless/css"
	"github.com/chinmay-sawant/blinkless/layout"
	"github.com/chinmay-sawant/ownframe/internal/host"
)

// resizeState is the page's CSS resize support. The engine keeps no layout
// override between calls, so the sizes a user dragged live here, by element id,
// and reach every layout as one extra style rule per element appended to the
// theme (see effectiveTheme). A hover or any other redraw then lays the
// element out at the dragged size again.
type resizeState struct {
	// sizes maps an element id to its dragged width and height in CSS pixels;
	// a negative side means the axis was never dragged.
	sizes map[string][2]float64
	// ver counts size changes; sheet is the theme built for ver and themeSrc.
	ver      int
	sheet    *css.Sheet
	sheetVer int
	sheetSrc string
	// have is true when the last painted display had a resizable box.
	have bool
	drag resizeDrag
}

// resizeDrag is the grip drag in progress.
type resizeDrag struct {
	active      bool
	id          string
	horiz, vert bool
	x, y        float64
	startW      float64
	startH      float64
}

// resizableAxes reports the axes of box, or false when the user cannot drag it.
// The engine does not export overflow, so a declared resize on any element with
// an id counts; resize: none and an undeclared resize do not.
func resizableAxes(box *layout.Box) (horiz, vert bool) {
	if box.ID == "" || box.W <= 0 || box.H <= 0 {
		return false, false
	}

	return resizeAxes(box.Declared["resize"])
}

// gripBoxAt returns the resizable box whose grip holds the point. The last
// box in document order wins, the innermost one.
func gripBoxAt(p *Page, x, y float64) (layout.Box, bool) {
	if !p.resize.have {
		return layout.Box{}, false
	}
	ensureStickyBoxes(p)

	for i := len(p.boxes) - 1; i >= 0; i-- {
		b := &p.boxes[i]
		if h, v := resizableAxes(b); (h || v) && inGrip(x, y, b.X, b.Y, b.W, b.H) {
			return *b, true
		}
	}

	return layout.Box{}, false
}

// effectiveTheme is the theme plus one size rule per dragged element. It
// returns the same sheet pointer until a size or the theme text changes, so a
// redraw that moved no size does not look like a theme change.
func effectiveTheme(p *Page) *css.Sheet {
	r := &p.resize
	if len(r.sizes) == 0 {
		return p.theme
	}

	if r.sheet != nil && r.sheetVer == r.ver && r.sheetSrc == p.themeSrc {
		return r.sheet
	}

	var b strings.Builder
	b.WriteString(p.themeSrc)
	b.WriteString("\n")

	for id, s := range r.sizes {
		b.WriteString(sizeRule(id, s[0], s[1]))
	}

	sheet, err := css.Parse(b.String())
	if err != nil {
		return p.theme
	}

	r.sheet, r.sheetVer, r.sheetSrc = sheet, r.ver, p.themeSrc

	return sheet
}

// paintGrips appends a small diagonal grip, six dots, in the bottom-right
// corner of every resizable box. The ops go after the existing ones, so the
// painted order of the page does not change.
func paintGrips(p *Page, d *layout.Display) {
	p.resize.have = false
	if !displayResizable(p, d) {
		return
	}

	for i := range d.Boxes {
		b := &d.Boxes[i]
		h, v := resizableAxes(b)
		if !h && !v {
			continue
		}

		p.resize.have = true
		pt := d.PointsPerPixel
		right, bottom := b.X+b.W-gripStep, b.Y+b.H-gripStep

		for row := 0; row < gripRows; row++ {
			for col := 0; col <= row; col++ {
				op := layout.DisplayOp{
					Kind: layout.DisplayOpFillRect,
					X:    (right - gripDot - float64(col)*gripStep) * pt,
					Y:    (bottom - gripDot - float64(gripRows-1-row)*gripStep) * pt,
					W:    gripDot * pt,
					H:    gripDot * pt,
					R:    gripShade, G: gripShade, B: gripShade, Alpha: gripAlpha,
				}
				d.Ops = append(d.Ops, op)
				d.Order = append(d.Order, len(d.Ops)-1)
			}
		}
	}
}

// Grip dot geometry in CSS pixels: a triangle of three rows of square dots,
// gripStep apart, inset gripStep from the box corner.
const (
	gripDot   = 2.0
	gripStep  = 3.0
	gripRows  = 3
	gripShade = 0.45
	gripAlpha = 0.9
)

// resizeCursor is the cursor over a grip or during a grip drag, and false when
// the pointer is not on one.
func resizeCursor(p *Page) (host.Shape, bool) {
	h, v := p.resize.drag.horiz, p.resize.drag.vert
	if !p.resize.drag.active {
		x, y := hoverPoint(p)

		b, ok := gripBoxAt(p, x, y)
		if !ok {
			return host.ShapeDefault, false
		}

		h, v = resizableAxes(&b)
	}

	switch gripShape(h, v) {
	case gripEW:
		return host.ShapeResizeEW, true
	case gripNS:
		return host.ShapeResizeNS, true
	case gripBoth:
		return host.ShapeResizeNWSE, true
	}

	return host.ShapeDefault, false
}

// beginResize starts a grip drag when the press lands on a grip.
func beginResize(p *Page, x, y float64) bool {
	b, ok := gripBoxAt(p, x, y)
	if !ok {
		return false
	}

	h, v := resizableAxes(&b)
	p.resize.drag = resizeDrag{active: true, id: b.ID, horiz: h, vert: v, x: x, y: y, startW: b.W, startH: b.H}

	return true
}

// moveResize sets the dragged element's size from the pointer and redraws.
func moveResize(ctx context.Context, p *Page, x, y float64) error {
	d := p.resize.drag
	size := [2]float64{-1, -1}
	if prev, ok := p.resize.sizes[d.id]; ok {
		size = prev
	}

	if d.horiz {
		size[0] = clampSize(d.startW, x-d.x)
	}

	if d.vert {
		size[1] = clampSize(d.startH, y-d.y)
	}

	return setElementSize(ctx, p, d.id, size)
}

// setElementSize records the size for id and lays the page out again with it.
func setElementSize(ctx context.Context, p *Page, id string, size [2]float64) error {
	if prev, ok := p.resize.sizes[id]; ok && prev == size {
		return nil
	}

	if p.resize.sizes == nil {
		p.resize.sizes = map[string][2]float64{}
	}

	p.resize.sizes[id] = size
	p.resize.ver++
	invalidateCache(p)
	markFull(p)

	return p.Redraw(ctx)
}
