package page

import (
	"context"
	"testing"

	"github.com/chinmay-sawant/ownframe/internal/motion"
)

// paddedHTML has an element whose border box (124 x 64) is larger than its CSS
// width and height (100 x 40): 10 px of padding and a 2 px border on each side.
const paddedHTML = `<html><body style="margin:0"><div style="display:flex;width:600px;height:200px;align-items:flex-start">
<div id="pad" style="width:100px;height:40px;padding:10px;border:2px solid #000;background:#2563eb"></div>
<div id="next" style="width:40px;height:30px;background:#dc2626"></div></div></body></html>`

func newPaddedPage(t *testing.T) *Page {
	t.Helper()
	p, err := New(Config{HTML: paddedHTML, Width: 700, Height: 300})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if err := p.Redraw(ctx); err != nil {
		t.Fatal(err)
	}
	p.retainState = true
	if err := p.Redraw(ctx); err != nil {
		t.Fatal(err)
	}
	p.restampRedraw = false

	return p
}

// A box reports its border box, but the width and height overrides set the CSS
// size, which a content-box element draws inside its padding and border. A
// caller that wants a border-box size must subtract the difference itself.
func TestSetElementOverridesSetTheContentSizeNotTheBorderBox(t *testing.T) {
	p := newPaddedPage(t)
	ctx := context.Background()
	b, _ := p.BoxByID("pad")
	if b.W != 124 || b.H != 64 {
		t.Fatalf("declared border box is %v x %v, want 124 x 64", b.W, b.H)
	}
	if ok, err := p.SetElementOverrides(ctx, "pad", []motion.LayoutOverride{
		{Property: "width", Value: "100px"}, {Property: "height", Value: "40px"},
	}); !ok || err != nil {
		t.Fatalf("override = %v, %v", ok, err)
	}
	if b, _ = p.BoxByID("pad"); b.W != 124 || b.H != 64 {
		t.Fatalf("the declared size as an override gave %v x %v, want the border box 124 x 64 unchanged", b.W, b.H)
	}
	if ok, err := p.SetElementOverrides(ctx, "pad", []motion.LayoutOverride{
		{Property: "width", Value: "124px"}, {Property: "height", Value: "64px"},
	}); !ok || err != nil {
		t.Fatalf("override = %v, %v", ok, err)
	}
	if b, _ = p.BoxByID("pad"); b.W != 148 || b.H != 88 {
		t.Fatalf("the border-box size as an override gave %v x %v, want 148 x 88 (padding and border added again)", b.W, b.H)
	}
}

// The engine drops overrides when the call returns, so a later call that names
// only one property puts the other back to its declared value.
func TestSetElementOverridesAreNotCumulative(t *testing.T) {
	p := newPaddedPage(t)
	ctx := context.Background()
	if ok, err := p.SetElementOverrides(ctx, "pad", []motion.LayoutOverride{
		{Property: "width", Value: "200px"}, {Property: "height", Value: "80px"},
	}); !ok || err != nil {
		t.Fatalf("both = %v, %v", ok, err)
	}
	b, _ := p.BoxByID("pad")
	if b.W != 224 || b.H != 104 {
		t.Fatalf("both overrides gave %v x %v, want 224 x 104", b.W, b.H)
	}
	if ok, err := p.SetElementOverrides(ctx, "pad", px("height", "60px")); !ok || err != nil {
		t.Fatalf("height only = %v, %v", ok, err)
	}
	if b, _ = p.BoxByID("pad"); b.W != 124 || b.H != 84 {
		t.Fatalf("height only gave %v x %v, want the width back at 124 and height 84", b.W, b.H)
	}
}
