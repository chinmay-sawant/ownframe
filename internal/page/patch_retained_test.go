package page

import (
	"bytes"
	"context"
	"errors"
	"strconv"
	"strings"
	"testing"
)

func renderParityPNG(t *testing.T, htmlSrc string, w, h int) []byte {
	t.Helper()
	p, err := New(Config{
		HTML:        htmlSrc,
		Width:       w,
		Height:      h,
		RetainState: true,
	})
	if err != nil {
		t.Fatalf("New parity page: %v", err)
	}
	if err := p.Redraw(context.Background()); err != nil {
		t.Fatalf("Redraw parity page: %v", err)
	}
	return p.PNG()
}

func TestPatchElementClassMutationsParity(t *testing.T) {
	ctx := context.Background()
	style := `<style>
		#box { box-sizing: border-box; width: 120px; height: 40px; background: #cccccc; color: #111111; }
		#box.active { background: #2255cc; color: #ffffff; }
		#box.bordered { border: 2px solid #ff0000; }
	</style>`
	initial := `<html><head>` + style + `</head><body><div id="box">hello</div></body></html>`

	p, err := New(Config{HTML: initial, Width: 200, Height: 100, RetainState: true})
	if err != nil {
		t.Fatal(err)
	}
	if err := p.Redraw(ctx); err != nil {
		t.Fatal(err)
	}

	// AddClass: adds "active".
	if err := p.PatchElement(ctx, "box", ElementEdit{AddClass: "active"}); err != nil {
		t.Fatalf("AddClass active: %v", err)
	}
	got := p.PNG()
	want := renderParityPNG(t, `<html><head>`+style+`</head><body><div id="box" class="active">hello</div></body></html>`, 200, 100)
	if !bytes.Equal(got, want) {
		t.Fatal("AddClass PNG mismatch vs cold Redraw")
	}

	// No-op AddClass on already-present class must be refused with ErrPatchRefused.
	if err := p.PatchElement(ctx, "box", ElementEdit{AddClass: "active"}); !errors.Is(err, ErrPatchRefused) {
		t.Fatalf("duplicate AddClass err = %v, want ErrPatchRefused", err)
	}

	// ToggleClass: adds "bordered", then removes "active".
	if err := p.PatchElement(ctx, "box", ElementEdit{ToggleClass: "bordered"}, ElementEdit{RemoveClass: "active"}); err != nil {
		t.Fatalf("ToggleClass + RemoveClass: %v", err)
	}
	got = p.PNG()
	want = renderParityPNG(t, `<html><head>`+style+`</head><body><div id="box" class="bordered">hello</div></body></html>`, 200, 100)
	if !bytes.Equal(got, want) {
		t.Fatal("ToggleClass + RemoveClass PNG mismatch vs cold Redraw")
	}

	// No-op RemoveClass on absent class must be refused.
	if err := p.PatchElement(ctx, "box", ElementEdit{RemoveClass: "active"}); !errors.Is(err, ErrPatchRefused) {
		t.Fatalf("absent RemoveClass err = %v, want ErrPatchRefused", err)
	}
}

func TestPatchElementRemoveAttributeParity(t *testing.T) {
	ctx := context.Background()
	style := `<style>
		#box { width: 120px; height: 40px; background: #cccccc; }
		#box[data-on="1"] { background: #00aa44; }
	</style>`
	initial := `<html><head>` + style + `</head><body><div id="box" data-on="1">ok</div></body></html>`

	p, err := New(Config{HTML: initial, Width: 200, Height: 100, RetainState: true})
	if err != nil {
		t.Fatal(err)
	}
	if err := p.Redraw(ctx); err != nil {
		t.Fatal(err)
	}

	if err := p.PatchElement(ctx, "box", ElementEdit{RemoveAttribute: "data-on"}); err != nil {
		t.Fatalf("RemoveAttribute: %v", err)
	}
	got := p.PNG()
	want := renderParityPNG(t, `<html><head>`+style+`</head><body><div id="box">ok</div></body></html>`, 200, 100)
	if !bytes.Equal(got, want) {
		t.Fatal("RemoveAttribute PNG mismatch vs cold Redraw")
	}

	// Removing an already-absent attribute must be refused.
	if err := p.PatchElement(ctx, "box", ElementEdit{RemoveAttribute: "data-on"}); !errors.Is(err, ErrPatchRefused) {
		t.Fatalf("second RemoveAttribute err = %v, want ErrPatchRefused", err)
	}
}

func TestPatchElementStructuralMutationsParityAndA11y(t *testing.T) {
	ctx := context.Background()
	style := `<style>
		#list { width: 180px; height: 120px; overflow: hidden; background: #f0f0f0; }
		.row { display: block; width: 160px; height: 24px; background: #ddeeff; }
	</style>`
	initial := `<html><head>` + style + `</head><body><div id="list"><button id="r1" class="row">one</button></div></body></html>`

	p, err := New(Config{HTML: initial, Width: 220, Height: 160, RetainState: true})
	if err != nil {
		t.Fatal(err)
	}
	if err := p.Redraw(ctx); err != nil {
		t.Fatal(err)
	}

	// Attach accessibility tree before patching so refreshAccessibility mutates it in place.
	if _, err := p.AccessibilityTree(); err != nil {
		t.Fatalf("initial AccessibilityTree: %v", err)
	}

	// AppendHTML adds #r2 inside fixed-size #list.
	if err := p.PatchElement(ctx, "list", ElementEdit{AppendHTML: `<button id="r2" class="row">two</button>`}); err != nil {
		t.Fatalf("AppendHTML: %v", err)
	}
	got := p.PNG()
	want := renderParityPNG(t, `<html><head>`+style+`</head><body><div id="list"><button id="r1" class="row">one</button><button id="r2" class="row">two</button></div></body></html>`, 220, 160)
	if !bytes.Equal(got, want) {
		t.Fatal("AppendHTML PNG mismatch vs cold Redraw")
	}

	// RemoveElement detaches #r1 while #list stays the patch root.
	if err := p.PatchElement(ctx, "list", ElementEdit{ID: "r1", Remove: true}); err != nil {
		t.Fatalf("RemoveElement: %v", err)
	}
	got = p.PNG()
	want = renderParityPNG(t, `<html><head>`+style+`</head><body><div id="list"><button id="r2" class="row">two</button></div></body></html>`, 220, 160)
	if !bytes.Equal(got, want) {
		t.Fatal("RemoveElement PNG mismatch vs cold Redraw")
	}

	// SetInnerHTML replaces #list children with #r3.
	frag := `<button id="r3" class="row">three</button>`
	if err := p.PatchElement(ctx, "list", ElementEdit{InnerHTML: &frag}); err != nil {
		t.Fatalf("SetInnerHTML: %v", err)
	}
	got = p.PNG()
	want = renderParityPNG(t, `<html><head>`+style+`</head><body><div id="list"><button id="r3" class="row">three</button></div></body></html>`, 220, 160)
	if !bytes.Equal(got, want) {
		t.Fatal("SetInnerHTML PNG mismatch vs cold Redraw")
	}

	// Verify the accessibility tree reflects the final retained structure.
	tree, err := p.AccessibilityTree()
	if err != nil {
		t.Fatalf("final AccessibilityTree: %v", err)
	}
	foundR3 := false
	for _, n := range tree.Nodes {
		if n.ElementID == "r1" || n.ElementID == "r2" {
			t.Fatalf("stale removed node %q still present in AccessibilityTree", n.ElementID)
		}
		if n.ElementID == "r3" {
			foundR3 = true
		}
	}
	if !foundR3 {
		t.Fatal("expected node r3 in AccessibilityTree after SetInnerHTML")
	}
}

func renderTemplateParityPNG(t *testing.T, ctx context.Context, tplHTML string, data any, w, h int) []byte {
	t.Helper()
	p, err := New(Config{
		HTML:        tplHTML,
		Width:       w,
		Height:      h,
		RetainState: true,
	})
	if err != nil {
		t.Fatalf("New parity template page: %v", err)
	}
	p.SetData(data)
	if err := p.Redraw(ctx); err != nil {
		t.Fatalf("Redraw parity template page: %v", err)
	}
	return p.PNGWithContext(ctx)
}

func TestRedrawSubtreeReuseParity(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	type row struct {
		ID    int
		Title string
	}
	type view struct {
		Selected int
		Rows     []row
	}

	const tpl = `<style>` +
		`#app{width:360px;font-family:sans-serif}` +
		`.row{height:20px;padding:4px 8px;background:#ffffff;color:#111111}` +
		`.on{background:#dce8ff;color:#0b3b91}` +
		`.muted{height:20px;color:#555555}` +
		`</style><div id="app">` +
		`{{$sel := .Selected}}<p id="status" class="muted">selected {{$sel}}</p>` +
		`{{range .Rows}}` +
		`<div id="row-{{.ID}}" class="row{{if eq $sel .ID}} on{{end}}">{{.Title}}</div>` +
		`{{end}}</div>`

	rows := make([]row, 40)
	for i := range rows {
		rows[i] = row{ID: i, Title: "Row " + strconv.Itoa(i)}
	}

	p, err := New(Config{HTML: tpl, Width: 400, Height: 300, RetainState: true, Perf: true})
	if err != nil {
		t.Fatal(err)
	}
	v := view{Selected: -1, Rows: rows}
	p.SetData(v)
	if err := p.Redraw(ctx); err != nil {
		t.Fatal(err)
	}
	p.TakeDirtyRects()

	initial := p.Stats()
	if initial.Parses != 1 || initial.FullLayouts != 1 {
		t.Fatalf("initial parses=%d fullLayouts=%d, want 1 and 1", initial.Parses, initial.FullLayouts)
	}

	// Step 1: Select row 3 (updates #row-3 class and #status text).
	v.Selected = 3
	p.SetData(v)
	if err := p.Redraw(ctx); err != nil {
		t.Fatal(err)
	}

	s1 := p.Stats()
	if s1.Parses != 1 || s1.FullLayouts != 1 {
		t.Fatalf("step 1 reparsed or ran full layout: parses=%d fullLayouts=%d", s1.Parses, s1.FullLayouts)
	}
	if s1.Redraws != 2 || s1.Layouts != 2 || s1.Repaints != 2 || p.Generation() != 2 {
		t.Fatalf("step 1 counters = %+v gen=%d", s1, p.Generation())
	}
	sum := s1.LastTemplate + s1.StyleTime + s1.LayoutTime + s1.PaintTime + s1.OtherTime
	if sum != s1.LastRedraw {
		t.Fatalf("step 1 stage sum %s != LastRedraw %s", sum, s1.LastRedraw)
	}
	if p.dirty.Full {
		t.Fatal("step 1 marked entire page dirty instead of patched subtrees")
	}
	if rects, ok := p.TakeDirtyRects(); !ok || len(rects) == 0 {
		t.Fatalf("step 1 TakeDirtyRects = %v, %v; want non-empty partial rects", rects, ok)
	}

	got := p.PNGWithContext(ctx)
	want := renderTemplateParityPNG(t, ctx, tpl, v, 400, 300)
	if !bytes.Equal(got, want) {
		t.Fatal("step 1 PNG mismatch vs cold Redraw")
	}

	// Step 2: Move selection to row 7 and update row 1's text.
	v.Selected = 7
	rows[1].Title = "Updated Row 1"
	p.SetData(v)
	if err := p.Redraw(ctx); err != nil {
		t.Fatal(err)
	}

	s2 := p.Stats()
	if s2.Parses != 1 || s2.FullLayouts != 1 {
		t.Fatalf("step 2 reparsed or ran full layout: parses=%d fullLayouts=%d", s2.Parses, s2.FullLayouts)
	}
	got = p.PNGWithContext(ctx)
	want = renderTemplateParityPNG(t, ctx, tpl, v, 400, 300)
	if !bytes.Equal(got, want) {
		t.Fatal("step 2 PNG mismatch vs cold Redraw")
	}
}

func TestRedrawSubtreeReuseAttributesAndInnerHTML(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	type view struct {
		BadgeClass string
		DataOn     bool
		TitleAttr  string
		Items      []string
		Combined   bool
	}

	const tpl = `<style>` +
		`#wrap{width:300px;background:#ffffff}` +
		`#badge{box-sizing:border-box;width:120px;height:28px;background:#cccccc;color:#111111}` +
		`#badge[data-on="1"]{background:#00aa44;color:#ffffff}` +
		`#badge.hi{border:2px solid #2255cc}` +
		`#list{width:240px;height:90px;overflow:hidden;background:#f4f4f4}` +
		`.it{height:20px}` +
		`#combo{width:180px;height:30px;background:#eeeeee}` +
		`#combo.alt{background:#ffeedd}` +
		`</style><div id="wrap">` +
		`<div id="badge" class="{{.BadgeClass}}"{{if .DataOn}} data-on="1"{{end}} title="{{.TitleAttr}}">tag</div>` +
		`<div id="list">{{range .Items}}<div class="it">{{.}}</div>{{end}}</div>` +
		`<div id="combo"{{if .Combined}} class="alt"{{end}}>{{if .Combined}}<b>yes</b>{{else}}no{{end}}</div>` +
		`</div>`

	v := view{
		BadgeClass: "",
		DataOn:     true,
		TitleAttr:  "A & B",
		Items:      []string{"one", "two"},
		Combined:   false,
	}

	p, err := New(Config{HTML: tpl, Width: 320, Height: 220, RetainState: true})
	if err != nil {
		t.Fatal(err)
	}
	p.SetData(v)
	if err := p.Redraw(ctx); err != nil {
		t.Fatal(err)
	}

	// Mutate attributes (remove data-on, add class, update escaped title),
	// replace #list children structurally, and change both attr + innerHTML on #combo.
	v = view{
		BadgeClass: "hi",
		DataOn:     false,
		TitleAttr:  "X & Y",
		Items:      []string{"alpha", "beta", "gamma"},
		Combined:   true,
	}
	p.SetData(v)
	if err := p.Redraw(ctx); err != nil {
		t.Fatal(err)
	}
	if s := p.Stats(); s.Parses != 1 || s.FullLayouts != 1 {
		t.Fatalf("expected subtree reuse without reparse/full layout, got %+v", s)
	}
	got := p.PNGWithContext(ctx)
	want := renderTemplateParityPNG(t, ctx, tpl, v, 320, 220)
	if !bytes.Equal(got, want) {
		t.Fatal("attributes + innerHTML subtree reuse PNG mismatch vs cold Redraw")
	}

	// Clear #list to empty text.
	v.Items = nil
	v.Combined = false
	p.SetData(v)
	if err := p.Redraw(ctx); err != nil {
		t.Fatal(err)
	}
	if s := p.Stats(); s.Parses != 1 || s.FullLayouts != 1 {
		t.Fatalf("expected subtree reuse on empty clear, got %+v", s)
	}
	got = p.PNGWithContext(ctx)
	want = renderTemplateParityPNG(t, ctx, tpl, v, 320, 220)
	if !bytes.Equal(got, want) {
		t.Fatal("empty clear subtree reuse PNG mismatch vs cold Redraw")
	}
}

func TestRedrawSubtreeReuseFallbackCases(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	t.Run("style_change_falls_back", func(t *testing.T) {
		type view struct {
			Color string
			Label string
		}
		const tpl = `<style>#b{width:120px;height:30px;background:{{.Color}}}</style><div id="b">{{.Label}}</div>`
		p, err := New(Config{HTML: tpl, Width: 200, Height: 100, RetainState: true})
		if err != nil {
			t.Fatal(err)
		}
		v := view{Color: "#cccccc", Label: "a"}
		p.SetData(v)
		if err := p.Redraw(ctx); err != nil {
			t.Fatal(err)
		}
		v = view{Color: "#2255cc", Label: "b"}
		p.SetData(v)
		if err := p.Redraw(ctx); err != nil {
			t.Fatal(err)
		}
		if got := p.Stats().Parses; got != 2 {
			t.Fatalf("parses = %d, want 2 on <style> change", got)
		}
		if !bytes.Equal(p.PNGWithContext(ctx), renderTemplateParityPNG(t, ctx, tpl, v, 200, 100)) {
			t.Fatal("style fallback PNG mismatch")
		}
	})

	t.Run("unidentified_sibling_falls_back", func(t *testing.T) {
		type view struct{ Text string }
		const tpl = `<div id="a">ok</div><p>{{.Text}}</p>`
		p, err := New(Config{HTML: tpl, Width: 200, Height: 100, RetainState: true})
		if err != nil {
			t.Fatal(err)
		}
		p.SetData(view{Text: "one"})
		if err := p.Redraw(ctx); err != nil {
			t.Fatal(err)
		}
		v := view{Text: "two"}
		p.SetData(v)
		if err := p.Redraw(ctx); err != nil {
			t.Fatal(err)
		}
		if got := p.Stats().Parses; got != 2 {
			t.Fatalf("parses = %d, want 2 on un-ID'd sibling change", got)
		}
		if !bytes.Equal(p.PNGWithContext(ctx), renderTemplateParityPNG(t, ctx, tpl, v, 200, 100)) {
			t.Fatal("un-ID'd sibling fallback PNG mismatch")
		}
	})

	t.Run("sibling_combinator_css_falls_back", func(t *testing.T) {
		type view struct{ On bool }
		const tpl = `<style>#a.on + #b{background:#ff0000}#a,#b{width:80px;height:24px;background:#cccccc}</style>` +
			`<div id="a"{{if .On}} class="on"{{end}}>a</div><div id="b">b</div>`
		p, err := New(Config{HTML: tpl, Width: 200, Height: 100, RetainState: true})
		if err != nil {
			t.Fatal(err)
		}
		p.SetData(view{On: false})
		if err := p.Redraw(ctx); err != nil {
			t.Fatal(err)
		}
		v := view{On: true}
		p.SetData(v)
		if err := p.Redraw(ctx); err != nil {
			t.Fatal(err)
		}
		if got := p.Stats().Parses; got != 2 {
			t.Fatalf("parses = %d, want 2 when CSS uses + combinator", got)
		}
		if !bytes.Equal(p.PNGWithContext(ctx), renderTemplateParityPNG(t, ctx, tpl, v, 200, 100)) {
			t.Fatal("sibling combinator fallback PNG mismatch")
		}
	})

	t.Run("refused_reflow_falls_back_cleanly", func(t *testing.T) {
		type view struct{ Text string }
		// Auto-sized #a grows taller; #b below it shifts. RelayoutElements
		// widens or refuses, and Redraw must still succeed with exact PNG.
		const tpl = `<style>#a{background:#ddeeff}#b{background:#eeffdd}</style>` +
			`<div id="a">{{.Text}}</div><div id="b">below</div>`
		p, err := New(Config{HTML: tpl, Width: 140, Height: 120, RetainState: true})
		if err != nil {
			t.Fatal(err)
		}
		p.SetData(view{Text: "short"})
		if err := p.Redraw(ctx); err != nil {
			t.Fatal(err)
		}
		v := view{Text: strings.Repeat("wrapped line ", 8)}
		p.SetData(v)
		if err := p.Redraw(ctx); err != nil {
			t.Fatalf("Redraw returned error on reflow fallback: %v", err)
		}
		if !bytes.Equal(p.PNGWithContext(ctx), renderTemplateParityPNG(t, ctx, tpl, v, 140, 120)) {
			t.Fatal("reflow fallback PNG mismatch")
		}
	})

	t.Run("preserves_form_input_state", func(t *testing.T) {
		type view struct{ Status string }
		const tpl = `<style>#status{height:24px}</style>` +
			`<input id="q" type="text" value="init">` +
			`<p id="status">{{.Status}}</p>`
		p, err := New(Config{HTML: tpl, Width: 240, Height: 120, RetainState: true})
		if err != nil {
			t.Fatal(err)
		}
		p.SetData(view{Status: "ready"})
		if err := p.Redraw(ctx); err != nil {
			t.Fatal(err)
		}
		if err := p.Focus(ctx, "q"); err != nil {
			t.Fatal(err)
		}
		if err := p.Type(ctx, "!"); err != nil {
			t.Fatal(err)
		}
		before := p.Stats().Parses
		p.SetData(view{Status: "done"})
		if err := p.Redraw(ctx); err != nil {
			t.Fatal(err)
		}
		if c, ok := control(p, "q"); !ok || c.Value != "init!" {
			t.Fatalf("form value = %q (ok=%v), want %q", c.Value, ok, "init!")
		}
		if s := p.Stats(); s.Parses != before {
			t.Fatalf("parses = %d, want %d when #status updates beside unchanged form", s.Parses, before)
		}
	})
}

func TestDiffIDSubtreesUnit(t *testing.T) {
	t.Parallel()

	t.Run("disjoint_ids", func(t *testing.T) {
		prev := `<div id="app"><!-- <div id="fake"> --><div id="r1" class="row">one</div><div id="r2" class="row">two</div><p id="st">0</p></div>`
		next := `<div id="app"><!-- <div id="fake"> --><div id="r1" class="row on">one</div><div id="r2" class="row">two</div><p id="st">1</p></div>`
		got, ok := diffIDSubtrees(prev, next)
		if !ok || len(got) != 2 {
			t.Fatalf("diffIDSubtrees ok=%v len=%d, want true and 2", ok, len(got))
		}
		if got[0].id != "r1" || got[1].id != "st" {
			t.Fatalf("got ids = %q, %q; want r1, st", got[0].id, got[1].id)
		}
	})

	t.Run("duplicate_id_rejected", func(t *testing.T) {
		prev := `<div id="dup">a</div><div id="dup">b</div>`
		next := `<div id="dup">x</div><div id="dup">b</div>`
		if _, ok := diffIDSubtrees(prev, next); ok {
			t.Fatal("expected duplicate id to be rejected")
		}
	})

	t.Run("subsumed_child_patch", func(t *testing.T) {
		prev := `<div id="card"><span id="a">1</span><p>old</p></div>`
		next := `<div id="card"><span id="a">2</span><p>new</p></div>`
		got, ok := diffIDSubtrees(prev, next)
		if !ok || len(got) != 1 || got[0].id != "card" {
			t.Fatalf("got = %+v, ok = %v; want single patch for card", got, ok)
		}
	})

	t.Run("empty_to_children_and_back", func(t *testing.T) {
		empty := `<div id="list"></div>`
		full := `<div id="list"><div class="it">alpha</div></div>`
		if got, ok := diffIDSubtrees(empty, full); !ok || len(got) != 1 || got[0].id != "list" {
			t.Fatalf("empty->full got = %+v, ok = %v; want list patch", got, ok)
		}
		if got, ok := diffIDSubtrees(full, empty); !ok || len(got) != 1 || got[0].id != "list" {
			t.Fatalf("full->empty got = %+v, ok = %v; want list patch", got, ok)
		}
	})
}
