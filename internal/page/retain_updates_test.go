package page

import (
	"fmt"
	"reflect"
	"testing"
)

func TestDataUpdateRetainsAndMatchesFullLayout(t *testing.T) {
	const html = `<html><head><style>
.row{display:flex;gap:8px;padding:4px}.body{width:120px}
</style></head><body>{{range $i, $v := .}}<div id="row-{{$i}}" class="row"><span>{{$i}}</span><span class="body">{{$v}}</span></div>{{end}}</body></html>`
	newPage := func(rows []string) *Page {
		p, err := New(Config{HTML: html, Width: 400, Height: 300})
		if err != nil {
			t.Fatal(err)
		}
		p.SetData(rows)
		if err := p.Redraw(t.Context()); err != nil {
			t.Fatal(err)
		}
		return p
	}

	rows := make([]string, 50)
	for i := range rows {
		rows[i] = fmt.Sprintf("body %d", i)
	}
	p := newPage(rows)
	if p.retainState {
		t.Fatal("a page that never changed retains state")
	}

	// The last two wrap onto more lines and shrink back, moving later rows.
	for _, text := range []string{"one", "two", "a much longer body that has to wrap onto several lines", "short"} {
		rows[3] = text
		full := p.stats.fullLayouts
		p.SetData(rows)
		if err := p.Redraw(t.Context()); err != nil {
			t.Fatal(err)
		}
		// The first update turns retention on. A same-height edit after it patches.
		if text == "two" && p.stats.fullLayouts != full {
			t.Fatal("same-height update ran a full layout")
		}
		want := newPage(rows).draw.Display
		got := p.draw.Display
		if !reflect.DeepEqual(got.Ops, want.Ops) {
			t.Fatalf("%q: patched ops differ from a full layout", text)
		}
		if !reflect.DeepEqual(got.Boxes, want.Boxes) {
			t.Fatalf("%q: patched boxes differ from a full layout", text)
		}
	}
	if !p.retainState {
		t.Fatal("updates did not turn retention on")
	}
}
