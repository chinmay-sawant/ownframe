package page

import (
	"fmt"
	"strings"
	"testing"

	"github.com/chinmay-sawant/blinkless/layout"
)

// stickyPatchHTML is a page whose sticky header holds a label of its own, next
// to a sticky box below it and a pinned bar.
func stickyPatchHTML(label, note, side string, hot bool) string {
	class := "row"
	if hot {
		class = "row hot"
	}

	return `<style>body{margin:0}
#head{position:sticky;top:0;height:60px;background:#223344;z-index:3}
#label{width:160px;height:20px} #btn{width:80px;height:20px;background:#556677}
#btn:hover{background:#ff0000}
#group{height:900px} #side{position:sticky;top:50px;height:30px;background:#334455}
#bar{position:fixed;bottom:0;left:0;width:60px;height:20px;background:#000000}
.row{height:30px;background:#eeeeee} .row.hot{background:#cc3300}
</style><div id="head"><div id="label">` + label + `</div><div id="btn">go</div><span id="note">` + note + `</span></div>
<div id="group"><div id="side">` + side + `</div><div id="first" class="` + class + `">first</div>` +
		strings.Repeat(`<div class="row">row</div>`, 20) + `</div><div id="bar">bar</div>` +
		strings.Repeat(`<div class="row">tail</div>`, 40)
}

func stickyPatchPage(t *testing.T, source string, scroll float64) *Page {
	t.Helper()

	p, err := New(Config{Width: 400, Height: 300, HTML: source, RetainState: true})
	if err != nil {
		t.Fatal(err)
	}

	if err := p.Redraw(t.Context()); err != nil {
		t.Fatal(err)
	}

	p.SetScrollViewport(0, scroll, 400, 300)

	return p
}

// assertSamePage compares what the two pages draw and hit at one scroll offset.
func assertSamePage(t *testing.T, name string, got, want *Page, scroll float64) {
	t.Helper()

	left := layout.StickyView(got.Display(), 0, scroll, 400, 300)
	right := layout.StickyView(want.Display(), 0, scroll, 400, 300)

	if len(left.Ops) != len(right.Ops) || fmt.Sprint(left.Order) != fmt.Sprint(right.Order) ||
		fmt.Sprint(left.OpOwners) != fmt.Sprint(right.OpOwners) {
		t.Fatalf("%s: %d ops in order %v, want %d in %v", name, len(left.Ops), left.Order, len(right.Ops), right.Order)
	}

	for i := range left.Ops {
		a, b := left.Ops[i], right.Ops[i]
		if a.Text != b.Text || a.R != b.R || a.G != b.G || a.B != b.B || a.X != b.X || a.Y != b.Y ||
			a.XformValue() != b.XformValue() || (a.StickyID == 0) != (b.StickyID == 0) {
			t.Fatalf("%s: op %d = %+v, want %+v", name, i, a, b)
		}
	}

	// The fixed bar is hit where the viewport holds it.
	for _, offset := range []float64{2, 12, 24, 38, 44, 60, 75, 120, 200, 285} {
		for _, x := range []float64{10, 100, 300} {
			a, aok := got.BoxAt(x, scroll+offset)
			b, bok := want.BoxAt(x, scroll+offset)
			// #note is inline and has no box of its own; the engine leaves the
			// Text of the boxes around such an element as it was.
			sameText := a.Text == b.Text || a.ID == "head"
			if aok != bok || a.ID != b.ID || a.Y != b.Y || !sameText {
				t.Fatalf("%s: box at %g,%g = %q %q y %g, want %q %q y %g",
					name, x, scroll+offset, a.ID, a.Text, a.Y, b.ID, b.Text, b.Y)
			}
		}
	}
}

// TestPatchStickyLabel patches the label of a sticky header over and over, with
// other edits in between, and compares paint and hit testing with a page that
// was laid out from the final source.
func TestPatchStickyLabel(t *testing.T) {
	t.Parallel()

	for _, scroll := range []float64{0, 1, 60, 320, 900, 1500} {
		t.Run(fmt.Sprintf("scroll %g", scroll), func(t *testing.T) {
			t.Parallel()

			p := stickyPatchPage(t, stickyPatchHTML("v0", "note", "side", false), scroll)
			full := p.Stats().FullLayouts

			for round := range 4 {
				label, note, side := fmt.Sprintf("v%d", round+1), fmt.Sprintf("note %d", round), fmt.Sprintf("side %d", round)
				hot := round%2 == 0

				class := "row"
				if hot {
					class = "row hot"
				}

				for _, edit := range []struct {
					id   string
					edit ElementEdit
				}{
					{"label", ElementEdit{Text: &label}},
					{"first", ElementEdit{Attribute: "class", Value: class}},
					{"side", ElementEdit{Text: &side}},
					{"note", ElementEdit{Text: &note}},
				} {
					if err := p.PatchElement(t.Context(), edit.id, edit.edit); err != nil {
						t.Fatalf("round %d, %s: %v", round, edit.id, err)
					}
				}

				if got := p.Stats().FullLayouts; got != full {
					t.Fatalf("round %d ran %d full layouts", round, got-full)
				}

				want := stickyPatchPage(t, stickyPatchHTML(label, note, side, hot), scroll)
				assertSamePage(t, fmt.Sprintf("round %d", round), p, want, scroll)
			}

			// The page keeps following the scroll after the patches.
			want := stickyPatchPage(t, stickyPatchHTML("v4", "note 3", "side 3", false), scroll+45)
			p.SetScrollViewport(0, scroll+45, 400, 300)
			assertSamePage(t, "scrolled on", p, want, scroll+45)
		})
	}
}
