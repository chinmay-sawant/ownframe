package page

import (
	"context"
	"math"
	"testing"

	"github.com/chinmay-sawant/blinkless/layout"
)

func TestSelectAllClipsSelectionHighlightToField(t *testing.T) {
	const long = "sddddddddddddddddddddddddddddddddddddddddddddddddddddddddddddd"
	p, err := New(Config{
		HTML:   `<input id="q" type="text" style="display:block;width:120px;height:28px" value="` + long + `">`,
		Width:  320,
		Height: 240,
	})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if err := p.Redraw(ctx); err != nil {
		t.Fatal(err)
	}
	clickBox(t, p, "q")
	if err := p.SelectAll(ctx); err != nil {
		t.Fatal(err)
	}
	box, ok := p.BoxByID("q")
	if !ok {
		t.Fatal("missing q box")
	}
	d := p.Display()
	pt := d.PointsPerPixel
	left, top := box.X*pt, box.Y*pt
	right, bottom := (box.X+box.W)*pt, (box.Y+box.H)*pt
	selectionPainted := false
	for i := range d.Ops {
		op := &d.Ops[i]
		if op.Kind != layout.DisplayOpFillRect || math.Abs(op.R-0xd6/255.0) > 0.01 ||
			math.Abs(op.G-0xe2/255.0) > 0.01 || math.Abs(op.B-1) > 0.01 {
			continue
		}
		selectionPainted = true
		if op.X < left-0.01 || op.Y < top-0.01 || op.X+op.W > right+0.01 || op.Y+op.H > bottom+0.01 {
			t.Fatalf("selection highlight geometry (%.2f,%.2f,%.2f,%.2f) exceeds field box (%.2f,%.2f,%.2f,%.2f)",
				op.X, op.Y, op.W, op.H, left, top, right-left, bottom-top)
		}
		cx, cy, cw, ch, clipped := op.OverflowClip()
		if !clipped {
			t.Fatalf("selection highlight is not clipped: x=%.2f w=%.2f", op.X, op.W)
		}
		if cx < left-0.01 || cy < top-0.01 || cx+cw > right+0.01 || cy+ch > bottom+0.01 {
			t.Fatalf("selection clip (%.2f,%.2f,%.2f,%.2f) exceeds field box (%.2f,%.2f,%.2f,%.2f)",
				cx, cy, cw, ch, left, top, right-left, bottom-top)
		}
	}
	if !selectionPainted {
		t.Fatal("no selection highlight op found")
	}
}
