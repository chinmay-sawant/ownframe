package player

import (
	"math"
	"testing"

	"github.com/chinmay-sawant/blinkless/layout"
	"github.com/chinmay-sawant/ownframe"
)

func TestSearchFieldFocusHidesFocusOutline(t *testing.T) {
	app := mustApp(t)
	redraw(t, app)
	page := app.Page()
	q, ok := page.BoxByID("q")
	if !ok {
		t.Fatal("no q box")
	}
	if err := page.Click(t.Context(), q.X+q.W/2, q.Y+q.H/2); err != nil {
		t.Fatal(err)
	}
	redraw(t, app)
	d := page.Probe().Display()
	for _, op := range d.Ops {
		if op.Kind == layout.DisplayOpStrokeRect && op.X >= 340 && op.X <= 610 && op.Y <= 60 {
			t.Fatalf("search field focus outline still painted: %+v", op)
		}
	}
}

func TestSearchPlaceholderDoesNotMoveOnFocus(t *testing.T) {
	app := mustApp(t)
	redraw(t, app)
	page := app.Page()
	placeholderY := func() float64 {
		t.Helper()
		for _, op := range page.Probe().Display().Ops {
			if op.Kind == layout.DisplayOpText && op.Text == "What do you want to play?" {
				return op.Y
			}
		}
		t.Fatal("placeholder text op not found")
		return 0
	}
	before := placeholderY()
	q, ok := page.BoxByID("q")
	if !ok {
		t.Fatal("no q box")
	}
	if err := page.Click(t.Context(), q.X+q.W/2, q.Y+q.H/2); err != nil {
		t.Fatal(err)
	}
	redraw(t, app)
	after := placeholderY()
	if math.Abs(after-before) > 1e-6 {
		t.Fatalf("placeholder Y moved on focus: before %.6f after %.6f", before, after)
	}
}

func TestAvatarHoverDoesNotTransformSearchButton(t *testing.T) {
	app := mustApp(t)
	app.Page().SetSize(1100, 960)
	redraw(t, app)
	page := app.Page()
	av, ok := page.BoxByID("avatar")
	if !ok {
		t.Fatal("no avatar box")
	}
	if err := page.Click(t.Context(), av.X+av.W/2, av.Y+av.H/2); err != nil {
		t.Fatal(err)
	}
	redraw(t, app)
	av, _ = page.BoxByID("avatar")
	if err := page.Edit().Hover(t.Context(), av.X+av.W/2, av.Y+av.H/2); err != nil {
		t.Fatal(err)
	}
	for range 5 {
		if err := page.Testing().Tick(t.Context()); err != nil {
			t.Fatal(err)
		}
	}
	d := page.Probe().Display()
	searchBox, ok := page.BoxByID("search")
	if !ok {
		t.Fatal("no search box")
	}
	x, y, w, h := ownframe.BoxUnits(d, searchBox)
	for _, op := range d.Ops {
		cx, cy := op.X+op.W/2, op.Y+op.H/2
		if cx < x || cx > x+w || cy < y || cy > y+h || !op.XformSet {
			continue
		}
		m := op.Transform()
		if math.Abs(m.A-1) > 1e-6 || math.Abs(m.D-1) > 1e-6 || math.Abs(m.E) > 1e-6 || math.Abs(m.F) > 1e-6 {
			t.Fatalf("search button op inherited avatar transform: %+v", m)
		}
	}
}
