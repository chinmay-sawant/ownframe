package page

import (
	"context"
	"testing"

	"github.com/chinmay-sawant/ownframe/internal/motion"
)

const elementWidthHTML = `<html><body style="margin:0"><div style="display:flex;width:400px"><div id="bar" style="width:100px;height:30px;background:#2563eb"></div><div id="next" style="width:40px;height:30px;background:#dc2626"></div></div></body></html>`

func px(property, value string) []motion.LayoutOverride {
	return []motion.LayoutOverride{{Property: property, Value: value}}
}

func TestSetElementOverridesOwesOneRedrawThenReflowsSiblings(t *testing.T) {
	p, err := New(Config{HTML: elementWidthHTML, Width: 320, Height: 220})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if err := p.Redraw(ctx); err != nil {
		t.Fatal(err)
	}
	ok, err := p.SetElementOverrides(ctx, "bar", px("width", "180px"))
	if ok || err != nil || !p.restampRedraw {
		t.Fatalf("first call = %v, %v, debt %v: want it to owe the retained-state redraw", ok, err, p.restampRedraw)
	}
	if err := p.Redraw(ctx); err != nil {
		t.Fatal(err)
	}
	p.restampRedraw = false
	if ok, err := p.SetElementOverrides(ctx, "bar", px("width", "180px")); !ok || err != nil {
		t.Fatalf("second call = %v, %v", ok, err)
	}
	bar, _ := p.BoxByID("bar")
	next, _ := p.BoxByID("next")
	if bar.W != 180 || next.X != 180 {
		t.Fatalf("bar W=%v next X=%v, want 180 and 180", bar.W, next.X)
	}
}

// Two elements of one container hold both sizes through one call, which two
// SetElementOverrides calls cannot do: the engine keeps no override between them.
func TestSetElementsOverridesHoldsTwoSiblings(t *testing.T) {
	p, err := New(Config{HTML: elementWidthHTML, Width: 320, Height: 220})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if err := p.Redraw(ctx); err != nil {
		t.Fatal(err)
	}
	requests := []motion.LayoutRequest{
		{ElementID: "bar", Overrides: px("width", "180px")},
		{ElementID: "next", Overrides: px("width", "90px")},
	}
	if ok, err := p.SetElementsOverrides(ctx, requests); ok || err != nil || !p.restampRedraw {
		t.Fatalf("first call = %v, %v, debt %v: want it to owe the retained-state redraw", ok, err, p.restampRedraw)
	}
	if err := p.Redraw(ctx); err != nil {
		t.Fatal(err)
	}
	p.restampRedraw = false
	if ok, err := p.SetElementsOverrides(ctx, requests); !ok || err != nil {
		t.Fatalf("second call = %v, %v", ok, err)
	}
	bar, _ := p.BoxByID("bar")
	next, _ := p.BoxByID("next")
	if bar.W != 180 || next.W != 90 || next.X != 180 {
		t.Fatalf("bar W=%v next W=%v X=%v, want 180, 90 and 180", bar.W, next.W, next.X)
	}
}

func TestSetElementsOverridesRefusalKeepsTheDisplay(t *testing.T) {
	p, err := New(Config{HTML: elementWidthHTML, Width: 320, Height: 220})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if err := p.Redraw(ctx); err != nil {
		t.Fatal(err)
	}
	p.retainState, p.restampRedraw = true, false
	if err := p.Redraw(ctx); err != nil {
		t.Fatal(err)
	}
	before := p.draw.Display
	ok, err := p.SetElementsOverrides(ctx, []motion.LayoutRequest{
		{ElementID: "bar", Overrides: px("width", "180px")},
		{ElementID: "next", Overrides: px("flibbertigibbet", "1")},
	})
	if ok || err == nil {
		t.Fatalf("call = %v, %v, want a refusal", ok, err)
	}
	if p.draw.Display != before {
		t.Fatal("a refused batch replaced the display")
	}
	if bar, _ := p.BoxByID("bar"); bar.W != 100 {
		t.Fatalf("bar W=%v after a refused batch, want its declared 100", bar.W)
	}
}

func TestSetElementOverridesRejectsWhatItCannotApply(t *testing.T) {
	p, err := New(Config{HTML: elementWidthHTML, Width: 320, Height: 220})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if ok, err := p.SetElementOverrides(ctx, "", px("width", "10px")); ok || err != nil {
		t.Fatalf("empty id = %v, %v, want false and no error", ok, err)
	}
	if ok, err := p.SetElementOverrides(ctx, "bar", nil); ok || err != nil {
		t.Fatalf("no overrides = %v, %v, want false and no error", ok, err)
	}
}
