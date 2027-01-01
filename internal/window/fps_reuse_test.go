//go:build !js && !android && !ios

package window

import (
	"context"
	"math"
	"reflect"
	"slices"
	"testing"

	"github.com/chinmay-sawant/ownframe/internal/page"
)

// fpsFresh draws the model on a page that has never drawn anything else.
func fpsFresh(t *testing.T, app fpsApp, model fpsModel) *page.Display {
	t.Helper()
	p, err := page.New(page.Config{HTML: app.html, Width: fpsWidth, Height: fpsHeight, RetainState: true})
	if err != nil {
		t.Fatal(err)
	}
	p.SetData(model)
	if err := p.Redraw(context.Background()); err != nil {
		t.Fatal(err)
	}
	return p.Display()
}

// fpsSameDisplay compares everything a host paints or hit tests.
func fpsSameDisplay(t *testing.T, name string, got, want *page.Display) {
	t.Helper()
	near := func(pairs ...[2]float64) bool {
		for _, pair := range pairs {
			if math.Abs(pair[0]-pair[1]) > 1e-6 {
				return false
			}
		}
		return true
	}
	if got.Width != want.Width || got.Height != want.Height || len(got.Ops) != len(want.Ops) || len(got.Boxes) != len(want.Boxes) {
		t.Fatalf("%s: canvas %dx%d with %d operations and %d boxes, want %dx%d, %d and %d", name,
			got.Width, got.Height, len(got.Ops), len(got.Boxes), want.Width, want.Height, len(want.Ops), len(want.Boxes))
	}
	if !slices.Equal(got.Order, want.Order) || !slices.Equal(got.OpOwners, want.OpOwners) {
		t.Fatalf("%s: paint order or operation owners differ", name)
	}
	for i := range want.Ops {
		l, r := got.Ops[i], want.Ops[i]
		if !near([2]float64{l.X, r.X}, [2]float64{l.Y, r.Y}, [2]float64{l.W, r.W}, [2]float64{l.H, r.H}) {
			t.Fatalf("%s: operation %d %q is at %v,%v, want %v,%v", name, i, r.Text, l.X, l.Y, r.X, r.Y)
		}
		if same, _ := l.SameExtra(&r); !same || l.Font != r.Font {
			t.Fatalf("%s: operation %d %q has another payload", name, i, r.Text)
		}
		if (l.Grid == nil) != (r.Grid == nil) {
			t.Fatalf("%s: operation %d grid", name, i)
		}
		if r.Grid != nil {
			if len(l.Grid.Segs) != len(r.Grid.Segs) {
				t.Fatalf("%s: operation %d grid segments", name, i)
			}
			for s := range r.Grid.Segs {
				a, b := l.Grid.Segs[s], r.Grid.Segs[s]
				if !near([2]float64{a.X, b.X}, [2]float64{a.Y, b.Y}, [2]float64{a.W, b.W}, [2]float64{a.H, b.H}) ||
					a.R != b.R || a.G != b.G || a.B != b.B || a.Width != b.Width {
					t.Fatalf("%s: operation %d grid segment %d", name, i, s)
				}
			}
		}
		if l.ID != r.ID || l.Kind != r.Kind || l.Text != r.Text || l.R != r.R || l.G != r.G || l.B != r.B || l.Alpha != r.Alpha ||
			l.Size != r.Size || l.Bold != r.Bold || l.Width != r.Width || l.Radius != r.Radius || l.ZIndex != r.ZIndex ||
			l.ZIndexSet != r.ZIndexSet || l.Positioned != r.Positioned || l.PositionedSeq != r.PositionedSeq || l.StickyID != r.StickyID {
			t.Fatalf("%s: operation %d %q (color %v %v %v) differs, want %q (color %v %v %v)", name, i,
				l.Text, l.R, l.G, l.B, r.Text, r.R, r.G, r.B)
		}
	}
	for i := range want.Boxes {
		l, r := got.Boxes[i], want.Boxes[i]
		if !near([2]float64{l.X, r.X}, [2]float64{l.Y, r.Y}, [2]float64{l.W, r.W}, [2]float64{l.H, r.H}) ||
			l.ID != r.ID || l.Tag != r.Tag || l.ParentIndex != r.ParentIndex {
			t.Fatalf("%s: box %d %s#%s at %v,%v, want %s#%s at %v,%v", name, i, l.Tag, l.ID, l.X, l.Y, r.Tag, r.ID, r.X, r.Y)
		}
		lv, rv := reflect.ValueOf(l), reflect.ValueOf(r)
		for f := range lv.NumField() {
			field := lv.Type().Field(f)
			if field.Type.Kind() == reflect.Float64 || !field.IsExported() {
				continue
			}
			if !reflect.DeepEqual(lv.Field(f).Interface(), rv.Field(f).Interface()) {
				t.Fatalf("%s: box %d %s#%s: %s differs", name, i, r.Tag, r.ID, field.Name)
			}
		}
	}
}

// TestFPSShapesReuseLayout drives the data and theme changes of the FPS suite
// and compares every frame with a page drawn from nothing. The counters prove
// that the layout copied what did not change.
func TestFPSShapesReuseLayout(t *testing.T) {
	t.Parallel()
	// least is the smallest share of the page's boxes a frame has to copy. A
	// table that gets a row is laid out again and copies the content of its
	// cells, which count like boxes.
	least := map[string]map[string]float64{
		"feed":      {"stream": 0.95, "restyle": 0.95},
		"table":     {"stream": 0.95, "restyle": 0.95},
		"dashboard": {"restyle": 0.9},
		"editor":    {"innerScroll": 0.9, "restyle": 0.9},
		"chat":      {"innerScroll": 0.8, "restyle": 0.9},
		"form":      {"restyle": 0.9},
		"glass":     {"restyle": 0}, // backdrop filters over absolute panels
	}
	for _, app := range fpsApps() {
		wants, ok := least[app.name]
		if !ok {
			continue
		}
		t.Run(app.name, func(t *testing.T) {
			t.Parallel()
			p, model := newFPSPage(t, app)
			step := func(scenario string, i int) {
				switch scenario {
				case "stream":
					rows := slices.Clone(model.Rows[1:])
					model.Rows = append(rows, model.Rows[0])
				case "innerScroll":
					model.View = model.Rows[i+1 : i+1+app.view]
				case "restyle":
					model.Dark = !model.Dark
				}
			}
			for _, scenario := range []string{"stream", "innerScroll", "restyle"} {
				least, ok := wants[scenario]
				if !ok {
					continue
				}
				for i := range 3 {
					name := app.name + "/" + scenario
					step(scenario, i)
					p.SetData(*model)
					before := p.Stats().FullLayouts
					if err := p.RedrawIfChanged(context.Background()); err != nil {
						t.Fatal(err)
					}
					if p.Stats().FullLayouts != before+1 {
						t.Fatalf("%s: step %d took another path than a full layout", name, i)
					}
					d := p.Display()
					fpsSameDisplay(t, name, d, fpsFresh(t, app, *model))
					counts := d.ReuseCounts()
					share := float64(counts.Boxes+counts.Cells) / float64(len(d.Boxes))
					t.Logf("%s: %+v, %.0f%% of %d boxes", name, counts, share*100, len(d.Boxes))
					if share < least {
						t.Fatalf("%s: step %d copied %.0f%% of the boxes, want %.0f%%", name, i, share*100, least*100)
					}
				}
			}
		})
	}
}
