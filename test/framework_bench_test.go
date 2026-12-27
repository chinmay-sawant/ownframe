package test_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/chinmay-sawant/ownframe"
)

// Framework benchmarks: one per user-visible operation, through the public API,
// at two page sizes so work that grows with the page is visible.

const listPage = `<!doctype html><html><head><style>
body{margin:0;font:14px sans-serif}
.row{display:flex;gap:8px;padding:4px;border-bottom:1px solid #ddd}
.row:hover{background:#eef}
</style></head><body>
<div id="form"><input id="q" type="text"></div>
<div id="list">{{range .}}<div class="row" id="r{{.ID}}"><span>{{.ID}}</span><span id="t{{.ID}}">{{.Text}}</span></div>{{end}}</div>
</body></html>`

type listRow struct {
	ID   int
	Text string
}

func listRows(n int) []listRow {
	rows := make([]listRow, n)
	for i := range rows {
		rows[i] = listRow{ID: i, Text: fmt.Sprintf("Item number %d", i)}
	}
	return rows
}

// newListPage draws a list page. PatchElement requires retain, and hover
// patches only the hovered rows with it.
func newListPage(b *testing.B, rows []listRow, retain bool) *ownframe.Page {
	b.Helper()
	p, err := ownframe.New(ownframe.Config{HTML: listPage, Width: 800, Height: 600, RetainState: retain})
	if err != nil {
		b.Fatal(err)
	}
	p.SetData(rows)
	if err := p.Redraw(context.Background()); err != nil {
		b.Fatal(err)
	}
	return p
}

type listOp func(b *testing.B, p *ownframe.Page, rows []listRow) func(i int) error

// eachSize runs op against a fresh, already drawn list page with retained state.
func eachSize(b *testing.B, op listOp) {
	eachSizeRetain(b, true, op)
}

func eachSizeRetain(b *testing.B, retain bool, op listOp) {
	for _, n := range []int{100, 1000} {
		b.Run(fmt.Sprintf("Rows%d", n), func(b *testing.B) {
			rows := listRows(n)
			step := op(b, newListPage(b, rows, retain), rows)
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				if err := step(i); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func BenchmarkFramework_ColdLoad(b *testing.B) {
	eachSize(b, func(b *testing.B, _ *ownframe.Page, rows []listRow) func(int) error {
		return func(int) error {
			newListPage(b, rows, false)
			return nil
		}
	})
}

func BenchmarkFramework_DataUpdate(b *testing.B) {
	eachSize(b, func(_ *testing.B, p *ownframe.Page, rows []listRow) func(int) error {
		texts := [2]string{"Changed text A", "Changed text B"}
		return func(i int) error {
			rows[len(rows)/2].Text = texts[i%2]
			p.SetData(rows)
			return p.Redraw(context.Background())
		}
	})
}

func BenchmarkFramework_DataUnchanged(b *testing.B) {
	eachSize(b, func(_ *testing.B, p *ownframe.Page, rows []listRow) func(int) error {
		return func(int) error {
			p.SetData(rows)
			return p.RedrawIfChanged(context.Background())
		}
	})
}

func BenchmarkFramework_PatchElement(b *testing.B) {
	eachSize(b, func(_ *testing.B, p *ownframe.Page, rows []listRow) func(int) error {
		id := fmt.Sprintf("t%d", len(rows)/2)
		texts := [2]string{"Changed text A", "Changed text B"}
		return func(i int) error {
			return p.PatchElement(context.Background(), id, ownframe.ElementEdit{Text: &texts[i%2]})
		}
	})
}

func BenchmarkFramework_Resize(b *testing.B) {
	eachSize(b, func(_ *testing.B, p *ownframe.Page, _ []listRow) func(int) error {
		widths := [2]int{700, 800}
		return func(i int) error {
			p.SetSize(widths[i%2], 600)
			return p.Redraw(context.Background())
		}
	})
}

// Typing is one character typed and then removed.
func BenchmarkFramework_Typing(b *testing.B) {
	eachSize(b, func(b *testing.B, p *ownframe.Page, _ []listRow) func(int) error {
		ctx := context.Background()
		if err := p.Form().Focus(ctx, "q"); err != nil {
			b.Fatal(err)
		}
		return func(int) error {
			if err := p.Edit().Type(ctx, "a"); err != nil {
				return err
			}
			return p.Edit().Backspace(ctx)
		}
	})
}

// Hover moves the pointer between two rows that have a :hover style.
func hoverRows(b *testing.B, p *ownframe.Page, _ []listRow) func(int) error {
	var ys [2]float64
	for i, id := range []string{"r2", "r3"} {
		box, ok := p.BoxByID(id)
		if !ok {
			b.Fatalf("no box for %s", id)
		}
		ys[i] = box.Y + box.H/2
	}
	return func(i int) error {
		return p.Edit().Hover(context.Background(), 400, ys[i%2])
	}
}

func BenchmarkFramework_Hover(b *testing.B) { eachSize(b, hoverRows) }

// HoverDefault is the same move on a page that did not set RetainState.
func BenchmarkFramework_HoverDefault(b *testing.B) { eachSizeRetain(b, false, hoverRows) }

func BenchmarkFramework_AccessibilityTree(b *testing.B) {
	eachSize(b, func(_ *testing.B, p *ownframe.Page, _ []listRow) func(int) error {
		return func(int) error {
			_, err := p.Access().AccessibilityTree()
			return err
		}
	})
}
