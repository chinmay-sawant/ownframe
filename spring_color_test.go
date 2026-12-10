package ownframe_test

import (
	"bytes"
	"context"
	"image/color"
	"math"
	"testing"
	"time"

	"github.com/chinmay-sawant/blinkless/layout"
	"github.com/chinmay-sawant/ownframe"
)

const springColorHTML = `<html><body style="margin:0;background:#fff">
<div id="chip" style="position:absolute;left:20px;top:20px;width:140px;height:50px;background:#2563eb;color:#ffffff;border:3px solid #1e3a8a">Chip</div>
<div id="plain" style="position:absolute;left:20px;top:100px;width:60px;height:30px;background:#16a34a"></div>
</body></html>`

func newColorPage(t *testing.T) *ownframe.Page {
	t.Helper()
	p, err := ownframe.New(ownframe.Config{HTML: springColorHTML, Width: 320, Height: 220})
	if err != nil {
		t.Fatal(err)
	}
	if err := p.Redraw(context.Background()); err != nil {
		t.Fatal(err)
	}

	return p
}

// The op kind type lives in an internal package and cannot be named here, so a
// kind is picked with a test on the op.
var (
	isFill = func(o *ownframe.DisplayOp) bool { return o.Kind == layout.DisplayOpFillRect }
	isInk  = func(o *ownframe.DisplayOp) bool { return o.Kind == layout.DisplayOpText }
	// A border is four line segments; a uniform rounded border is one stroked rectangle.
	isEdge = func(o *ownframe.DisplayOp) bool {
		return o.Kind == layout.DisplayOpLine || o.Kind == layout.DisplayOpStrokeRect
	}
)

// opOfKind returns the first retained op of the element that match accepts.
func opOfKind(t *testing.T, p *ownframe.Page, id string, match func(*ownframe.DisplayOp) bool) *ownframe.DisplayOp {
	t.Helper()
	for _, op := range elementOps(t, p, id) {
		if match(op) {
			return op
		}
	}
	t.Fatalf("element %q painted no matching op", id)

	return nil
}

func rgbOf(op *ownframe.DisplayOp) [3]float64 { return [3]float64{op.R, op.G, op.B} }

func near3(a, b [3]float64) bool {
	for i := range a {
		if math.Abs(a[i]-b[i]) > 1e-6 {
			return false
		}
	}

	return true
}

func TestSpringsColorsMixAndReturn(t *testing.T) {
	p := newColorPage(t)
	s := ownframe.NewSprings(p, ownframe.SpringConfig{})
	fill := opOfKind(t, p, "chip", isFill)
	ink := opOfKind(t, p, "chip", isInk)
	edge := opOfKind(t, p, "chip", isEdge)
	fill0, ink0, edge0 := rgbOf(fill), rgbOf(ink), rgbOf(edge)
	gen := p.Probe().Generation()

	if !s.BackgroundTo("chip", color.RGBA{R: 255, A: 255}) ||
		!s.TextColorTo("chip", color.RGBA{G: 255, A: 255}) ||
		!s.BorderColorTo("chip", color.RGBA{B: 255, A: 255}) {
		t.Fatal("a color target was refused")
	}
	now := runSprings(t, s, time.Unix(100, 0))
	type check struct{ got, want [3]float64 }
	for name, c := range map[string]check{
		"background": {rgbOf(fill), [3]float64{1, 0, 0}},
		"text":       {rgbOf(ink), [3]float64{0, 1, 0}},
		"border":     {rgbOf(edge), [3]float64{0, 0, 1}},
	} {
		if !near3(c.got, c.want) {
			t.Fatalf("%s settled at %v, want %v", name, c.got, c.want)
		}
	}
	for _, op := range elementOps(t, p, "chip") {
		if isEdge(op) && !near3(rgbOf(op), [3]float64{0, 0, 1}) {
			t.Fatalf("a border side settled at %v, want every side recolored", rgbOf(op))
		}
	}
	if p.Probe().Generation() != gen || s.Stats().Relayouts != 0 {
		t.Fatal("color springs caused a redraw or relayout")
	}

	s.RestoreColors("chip")
	runSprings(t, s, now)
	if !near3(rgbOf(fill), fill0) || !near3(rgbOf(ink), ink0) || !near3(rgbOf(edge), edge0) {
		t.Fatalf("restore left %v %v %v, want %v %v %v", rgbOf(fill), rgbOf(ink), rgbOf(edge), fill0, ink0, edge0)
	}
	if s.Tracked() != 0 {
		t.Fatalf("restored colors still hold %d elements", s.Tracked())
	}
}

func TestSpringsColorLeavesOtherElementsAndPaintAlone(t *testing.T) {
	p := newColorPage(t)
	s := ownframe.NewSprings(p, ownframe.SpringConfig{})
	other := rgbOf(opOfKind(t, p, "plain", isFill))
	s.BackgroundTo("chip", color.White)
	runSprings(t, s, time.Unix(100, 0))
	if got := rgbOf(opOfKind(t, p, "plain", isFill)); !near3(got, other) {
		t.Fatalf("another element's fill changed to %v", got)
	}
	if got := rgbOf(opOfKind(t, p, "chip", isInk)); !near3(got, [3]float64{1, 1, 1}) {
		t.Fatalf("a background spring changed the text to %v", got)
	}
}

func TestSpringsColorChangesThePictureAndRestoresIt(t *testing.T) {
	p := newColorPage(t)
	s := ownframe.NewSprings(p, ownframe.SpringConfig{})
	before := p.Probe().PNG()
	s.BackgroundTo("chip", color.RGBA{R: 255, A: 255})
	now := runSprings(t, s, time.Unix(100, 0))
	if string(p.Probe().PNG()) == string(before) {
		t.Fatal("the picture did not change")
	}
	s.RestoreColors("chip")
	runSprings(t, s, now)
	if string(p.Probe().PNG()) != string(before) {
		t.Fatal("restoring the colors did not restore the picture")
	}
}

func TestSpringsColorRefusals(t *testing.T) {
	p := newColorPage(t)
	s := ownframe.NewSprings(p, ownframe.SpringConfig{})
	if s.TextColorTo("plain", color.Black) || s.BorderColorTo("plain", color.Black) {
		t.Fatal("recolored text or a border the element does not paint")
	}
	if s.BackgroundTo("missing", color.Black) || s.BackgroundTo("chip", nil) {
		t.Fatal("accepted a missing element or a nil color")
	}
	var nilSprings *ownframe.Springs
	if nilSprings.BackgroundTo("chip", color.Black) {
		t.Fatal("nil springs accepted a color")
	}
	nilSprings.RestoreColors("chip")
	if s.Tracked() != 0 || s.Active() {
		t.Fatalf("refusals left state: tracked=%d active=%v", s.Tracked(), s.Active())
	}
}

func TestSpringsColorSurvivesRedraw(t *testing.T) {
	p := newColorPage(t)
	s := ownframe.NewSprings(p, ownframe.SpringConfig{})
	s.BackgroundTo("chip", color.RGBA{R: 255, A: 255})
	now := runSprings(t, s, time.Unix(100, 0))
	if err := p.Redraw(context.Background()); err != nil {
		t.Fatal(err)
	}
	now = now.Add(springFrame)
	s.Step(now)
	if got := rgbOf(opOfKind(t, p, "chip", isFill)); !near3(got, [3]float64{1, 0, 0}) {
		t.Fatalf("fill after a redraw is %v, want the mixed color back", got)
	}
}

// Retargeting a color spring to another tint while the mix is away from 0
// blends to it: the picture and the fill do not change on the retarget call,
// each frame moves a little, and the new tint and the declared color are both
// reached.
func TestSpringsColorRetargetToAnotherTintDoesNotJump(t *testing.T) {
	p := newColorPage(t)
	s := ownframe.NewSprings(p, ownframe.SpringConfig{})
	fill := opOfKind(t, p, "chip", isFill)
	fill0 := rgbOf(fill)
	s.BackgroundTo("chip", color.RGBA{R: 255, A: 255})
	now := time.Unix(100, 0)
	for range 8 {
		now = now.Add(springFrame)
		s.Step(now)
	}
	if mix := s.Value("chip", ownframe.SpringBackground); mix < 0.05 || mix > 0.95 {
		t.Fatalf("setup: the mix %v is not mid-flight", mix)
	}
	before, pngBefore := rgbOf(fill), p.Probe().PNG()

	if !s.BackgroundTo("chip", color.RGBA{B: 255, A: 255}) {
		t.Fatal("retarget was refused")
	}
	if got := rgbOf(fill); !near3(got, before) {
		t.Fatalf("retarget jumped the fill from %v to %v", before, got)
	}
	if !bytes.Equal(p.Probe().PNG(), pngBefore) {
		t.Fatal("the picture changed on the retarget call")
	}

	prev := before
	for i := 0; s.Active(); i++ {
		if i > 1200 {
			t.Fatal("springs never settled")
		}
		now = now.Add(springFrame)
		s.Step(now)
		got := rgbOf(fill)
		for c := range got {
			if math.Abs(got[c]-prev[c]) > 0.2 {
				t.Fatalf("frame %d: component %d stepped %v -> %v", i, c, prev[c], got[c])
			}
		}
		prev = got
	}
	if !near3(prev, [3]float64{0, 0, 1}) {
		t.Fatalf("fill settled at %v, want the new tint", prev)
	}
	s.RestoreColors("chip")
	runSprings(t, s, now)
	if got := rgbOf(fill); !near3(got, fill0) {
		t.Fatalf("restore left %v, want the declared %v", got, fill0)
	}
	if s.Tracked() != 0 {
		t.Fatalf("restored colors still hold %d elements", s.Tracked())
	}
}

func TestSpringsSkewShearsAboutTheCenter(t *testing.T) {
	p := newColorPage(t)
	s := ownframe.NewSprings(p, ownframe.SpringConfig{})
	if !s.SkewTo("plain", 20, -10) {
		t.Fatal("SkewTo did not find the element")
	}
	runSprings(t, s, time.Unix(100, 0))
	m := opOfKind(t, p, "plain", isFill).Transform()
	if math.Abs(m.C-math.Tan(20*math.Pi/180)) > 1e-3 || math.Abs(m.B-math.Tan(-10*math.Pi/180)) > 1e-3 {
		t.Fatalf("settled shear C=%v B=%v, want tan(20) and tan(-10)", m.C, m.B)
	}
	if s.Stats().Relayouts != 0 {
		t.Fatalf("a skew caused %d relayouts", s.Stats().Relayouts)
	}
	if math.Abs(s.Value("plain", ownframe.SpringSkewX)-20) > 0.1 {
		t.Fatalf("skew value %v, want 20", s.Value("plain", ownframe.SpringSkewX))
	}
}

// color.Color is premultiplied; a half-transparent red is still full red, and a
// fully transparent color has no hue, so it reads as black.
func TestSpringsColorUnpremultipliesTheTint(t *testing.T) {
	cases := []struct {
		name string
		c    color.Color
		want [3]float64
	}{
		{"half transparent red", color.NRGBA{R: 255, A: 128}, [3]float64{1, 0, 0}},
		{"transparent", color.NRGBA{R: 255, G: 255, B: 255}, [3]float64{0, 0, 0}},
		{"opaque gray", color.Gray{Y: 255}, [3]float64{1, 1, 1}},
	}
	for _, tc := range cases {
		p := newColorPage(t)
		s := ownframe.NewSprings(p, ownframe.SpringConfig{})
		if !s.BackgroundTo("chip", tc.c) {
			t.Fatalf("%s: refused", tc.name)
		}
		runSprings(t, s, time.Unix(100, 0))
		if got := rgbOf(opOfKind(t, p, "chip", isFill)); !near3(got, tc.want) {
			t.Errorf("%s: fill settled at %v, want %v", tc.name, got, tc.want)
		}
	}
}
