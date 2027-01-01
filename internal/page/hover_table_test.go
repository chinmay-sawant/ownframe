package page

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/chinmay-sawant/blinkless/layout"
)

const hoverTableRows = `<p id="above">above</p><table id="grid">
<thead><tr id="h"><th id="h1">A</th><th>B</th></tr></thead>
<tbody>
<tr id="r1"><td id="a1">a1</td><td>b1</td></tr>
<tr id="r2"><td id="a2" rowspan="2">a2</td><td>b2</td></tr>
<tr id="r3"><td>b3</td></tr>
<tr><td id="a4">a4</td><td>b4</td></tr>
<tr id="r5"><td id="a5"><table><tr id="n1"><td id="n1a">x</td><td>y</td></tr><tr><td>z</td><td>w</td></tr></table></td><td>b5</td></tr>
</tbody>
<tfoot><tr id="f"><td id="f1">f</td><td>g</td></tr></tfoot></table>%s`

func newHoverTablePage(t *testing.T, css, more string) *Page {
	t.Helper()
	p, err := New(Config{
		HTML: `<style>table{border-collapse:collapse}td,th{padding:4px;border-bottom:1px solid #123456}` + css +
			`</style>` + fmt.Sprintf(hoverTableRows, more),
		Width: 400, Height: 700, RetainState: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := p.Redraw(t.Context()); err != nil {
		t.Fatal(err)
	}

	return p
}

// hoverText moves the pointer to the centre of the cell with the text, or off
// the page when there is none.
func hoverText(t *testing.T, p *Page, text string) {
	t.Helper()
	x, y := -5.0, -5.0
	if text != "" {
		at := slices.IndexFunc(p.Boxes(), func(b Box) bool { return b.Text == text && (b.Tag == "td" || b.Tag == "th" || b.Tag == "p") })
		if at < 0 {
			t.Fatalf("no cell %q", text)
		}
		box := p.Boxes()[at]
		x, y = box.X+box.W/2, box.Y+box.H/2
	}
	if err := p.Hover(t.Context(), x, y); err != nil {
		t.Fatal(err)
	}
}

// redCellTexts returns the cells that paint red, in document order.
func redCellTexts(p *Page) []string {
	red := map[uint64]bool{}
	display := p.Display()
	for i := range display.Ops {
		if op := &display.Ops[i]; op.Kind == layout.DisplayOpFillRect && op.R == 1 && op.G == 0 && op.B == 0 {
			red[op.ID] = true
		}
	}
	var cells []string
	for _, box := range slices.Backward(display.Boxes) {
		if (box.Tag == "td" || box.Tag == "th") && len(box.OperationIDs) > 0 && red[box.OperationIDs[0]] {
			red[box.OperationIDs[0]] = false
			cells = append(cells, strings.Join(strings.Fields(box.Text), ""))
		}
	}
	slices.Reverse(cells)

	return cells
}

// TestHoverTableRows moves the pointer over the cells of a table, from row to
// row and off it, and compares every frame with a page drawn from nothing.
func TestHoverTableRows(t *testing.T) {
	t.Parallel()

	steps := []struct {
		over, hover string
		red         []string
	}{
		{"a1", "a1", []string{"a1", "b1"}},
		{"b1", "r1", []string{"a1", "b1"}},
		{"b2", "r2", []string{"a2", "b2"}},
		{"b3", "r3", []string{"b3"}},
		{"a4", "a4", []string{"a4", "b4"}},
		{"B", "h", []string{"A", "B"}},
		{"x", "n1a", []string{"xyzw", "x", "y", "b5"}},
		{"y", "n1", []string{"xyzw", "x", "y", "b5"}},
		{"b5", "r5", []string{"xyzw", "b5"}},
		{"g", "f", []string{"f", "g"}},
		{"above", "above", nil},
		{"b1", "r1", []string{"a1", "b1"}},
		{"", "", nil},
	}
	wide := strings.Repeat(`<p>filler</p>`, 60)

	for _, css := range []string{"tr:hover{background:#f00}", "tr:hover>td,tr:hover>th{background:#f00;color:#00f}"} {
		for name, more := range map[string]string{"most of the page": "", "small part": wide, "fixed layer": wide + `<div id="pin" style="position:fixed;right:0;top:0">pin</div>`} {
			t.Run(name+" "+css, func(t *testing.T) {
				t.Parallel()
				p := newHoverTablePage(t, css, more)
				for _, step := range steps {
					hoverText(t, p, step.over)
					if got := p.HoverID(); got != step.hover {
						t.Fatalf("over %q the hovered id is %q, want %q", step.over, got, step.hover)
					}
					if got := redCellTexts(p); !slices.Equal(got, step.red) {
						t.Fatalf("over %q: red cells %q, want %q", step.over, got, step.red)
					}
					fresh := newHoverTablePage(t, css, more)
					hoverText(t, fresh, step.over)
					assertSameDisplay(t, p, fresh)
				}
				t.Logf("%d patches, %d full layouts", p.Stats().HoverPatches, p.Stats().FullLayouts)
			})
		}
	}
}

// TestHoverInsideStaysHovered checks that an element stays hovered while the
// pointer is over a child with an id, and that no frame is drawn for a move
// that changes nothing.
func TestHoverInsideStaysHovered(t *testing.T) {
	t.Parallel()
	p, err := New(Config{
		HTML: `<style>.card{padding:20px;width:200px}.card:hover{background:#f00}</style>` +
			`<div class="card" id="c1"><p id="t1">one</p></div><div class="card" id="c2"><p id="t2">two</p></div>` +
			strings.Repeat("<p>filler</p>", 20),
		Width: 400, Height: 700, RetainState: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := p.Redraw(t.Context()); err != nil {
		t.Fatal(err)
	}
	reds := func() (n int) {
		for i := range p.Display().Ops {
			if op := &p.Display().Ops[i]; op.Kind == layout.DisplayOpFillRect && op.R == 1 && op.G == 0 {
				n++
			}
		}

		return n
	}
	hoverAt(t, p, "c1")
	hoverText(t, p, "one")
	if p.HoverID() != "t1" || reds() != 1 {
		t.Fatalf("hover %q paints %d red cards, want 1", p.HoverID(), reds())
	}
	display := p.Display()
	full := p.Stats().FullLayouts
	if err := p.Hover(t.Context(), 12, 12); err != nil {
		t.Fatal(err)
	}
	if p.HoverID() != "c1" || p.Display() != display || p.Stats().FullLayouts != full {
		t.Fatalf("moving inside the card drew it again (hover %q)", p.HoverID())
	}
	hoverText(t, p, "two")
	if reds() != 1 || p.Stats().FullLayouts != full {
		t.Fatalf("%d red cards and %d full layouts, want 1 and %d", reds(), p.Stats().FullLayouts, full)
	}
}

// The hover handler gets the area of a row from its cells.
func TestHoverRowBox(t *testing.T) {
	t.Parallel()
	p := newHoverTablePage(t, "tr:hover{background:#f00}", "")
	row := hoverBox(p, "r1")
	cells := boxByID(p, "a1")
	if row.ID != "r1" || row.X != cells.X || row.Y != cells.Y || row.H != cells.H || row.W <= cells.W {
		t.Fatalf("row box %+v, first cell %+v", row, cells)
	}
	if got := hoverBox(p, "none"); got.W != 0 || got.ID != "none" {
		t.Fatalf("box of an unknown id %+v", got)
	}
}
