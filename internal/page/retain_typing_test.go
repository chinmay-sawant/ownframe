package page

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/chinmay-sawant/blinkless/layout"
)

// Typing in a field must patch it, not lay the document out again, and the
// patched display must equal a full layout of the same state.
func TestTypingPatchesAndMatchesFullLayout(t *testing.T) {
	var rows strings.Builder
	for i := range 40 {
		fmt.Fprintf(&rows, `<div id="row-%d" class="row">row %d</div>`, i, i)
	}
	style := `<style>.row{display:flex;padding:4px}input{width:80px}</style>`
	tail := rows.String() + `</body></html>`

	for name, field := range map[string]string{
		"input":      `<input id="q" type="text">`,
		"wrapped":    `<div id="form"><input id="q" type="text"></div>`,
		"no id":      `<div><input id="q" type="text"></div>`,
		"textarea":   `<textarea id="q"></textarea>`,
		"two fields": `<input id="other" type="text" value="keep"><input id="q" type="text">`,
	} {
		t.Run(name, func(t *testing.T) {
			newPage := func(retain bool) *Page {
				p, err := New(Config{
					HTML:  `<html><head>` + style + `</head><body>` + field + tail,
					Width: 400, Height: 300, RetainState: retain,
				})
				if err != nil {
					t.Fatal(err)
				}
				if err := p.Redraw(t.Context()); err != nil {
					t.Fatal(err)
				}
				if err := p.Focus(t.Context(), "q"); err != nil {
					t.Fatal(err)
				}
				return p
			}
			p := newPage(true)

			// Longer than the field, so it scrolls, then deleted again.
			steps := []string{"a", "b", " a long value that scrolls", "", "", "c", "d"}
			var done []string
			apply := func(p *Page, step string) {
				var err error
				if step == "" {
					err = p.Backspace(t.Context())
				} else {
					err = p.Type(t.Context(), step)
				}
				if err != nil {
					t.Fatal(err)
				}
			}
			for i, step := range steps {
				full := p.stats.fullLayouts + p.stats.parses
				before, _ := p.BoxByID("q")
				apply(p, step)
				after, _ := p.BoxByID("q")
				done = append(done, step)
				// A size change moves what follows, which needs a full layout.
				if i > 0 && before.W == after.W && before.H == after.H && p.stats.fullLayouts+p.stats.parses != full {
					t.Errorf("step %d %q: full layout", i, step)
				}
				want := newPage(false)
				for _, s := range done {
					apply(want, s)
				}
				got, exp := p.draw.Display, want.draw.Display
				gotOps, gotBoxes := withoutIDs(got)
				wantOps, wantBoxes := withoutIDs(exp)
				if !reflect.DeepEqual(gotOps, wantOps) {
					t.Fatalf("step %d %q: ops differ from a full layout", i, step)
				}
				if !reflect.DeepEqual(gotBoxes, wantBoxes) {
					t.Fatalf("step %d %q: boxes differ from a full layout", i, step)
				}
			}
		})
	}
}

// withoutIDs returns d's ops and boxes with each op ID, which counts
// allocations rather than describes the picture, replaced by the position of
// the first op carrying it.
func withoutIDs(d *Display) ([]layout.DisplayOp, []layout.Box) {
	ops, boxes := slices.Clone(d.Ops), slices.Clone(d.Boxes)
	at := map[any]int{}
	for i := range ops {
		if _, ok := at[ops[i].ID]; !ok {
			at[ops[i].ID] = i
		}
		ops[i].ID = 0
	}
	for i := range boxes {
		ids := slices.Clone(boxes[i].OperationIDs)
		for n, id := range ids {
			index := at[id]
			ids[n] = 0
			for range index {
				ids[n]++
			}
		}
		boxes[i].OperationIDs = ids
	}
	return ops, boxes
}

const overlayPage = `<html><head><style>
.row{display:flex;padding:4px}.row:hover{background:#eef}
</style></head><body><div id="form"><input id="q" type="text" value="hi"></div>
<div id="list"><div class="row" id="a">one</div><div class="row" id="b">two</div></div></body></html>`

func overlayTestPage(t *testing.T, html string, retain, focus bool) *Page {
	t.Helper()
	p, err := New(Config{HTML: html, Width: 400, Height: 300, RetainState: retain})
	if err != nil {
		t.Fatal(err)
	}
	if err := p.Redraw(t.Context()); err != nil {
		t.Fatal(err)
	}
	if focus {
		if err := p.Focus(t.Context(), "q"); err != nil {
			t.Fatal(err)
		}
	}
	return p
}

func hoverID(t *testing.T, p *Page, id string) {
	t.Helper()
	box, ok := p.BoxByID(id)
	if !ok {
		t.Fatalf("no box %q", id)
	}
	if err := p.Hover(t.Context(), box.X+box.W/2, box.Y+box.H/2); err != nil {
		t.Fatal(err)
	}
}

func samePicture(t *testing.T, label string, got, want *Display) {
	t.Helper()
	gotOps, gotBoxes := withoutIDs(got)
	wantOps, wantBoxes := withoutIDs(want)
	if !reflect.DeepEqual(gotOps, wantOps) {
		t.Fatalf("%s: ops differ from a full layout (%d, want %d)", label, len(gotOps), len(wantOps))
	}
	if !reflect.DeepEqual(gotBoxes, wantBoxes) {
		t.Fatalf("%s: boxes differ from a full layout", label)
	}
}

// The first hover restyle turns retention on; later moves patch.
func TestHoverRetainsAndMatchesFullLayout(t *testing.T) {
	p := overlayTestPage(t, overlayPage, false, false)
	for i, id := range []string{"a", "b", "a", "b"} {
		full := p.stats.fullLayouts
		hoverID(t, p, id)
		if i > 0 && p.stats.fullLayouts != full {
			t.Errorf("hover %d over %q ran a full layout", i, id)
		}
		want := overlayTestPage(t, overlayPage, false, false)
		hoverID(t, want, id)
		samePicture(t, "hover "+id, p.draw.Display, want.draw.Display)
	}
}

// A subtree patch on a page with a focused field paints one caret, whether it
// comes from hover or PatchElements.
func TestPatchesOnFocusedPageKeepOneCaret(t *testing.T) {
	p := overlayTestPage(t, overlayPage, true, true)
	for _, id := range []string{"a", "b", "a"} {
		hoverID(t, p, id)
		want := overlayTestPage(t, overlayPage, false, true)
		hoverID(t, want, id)
		if got, n := len(p.draw.Display.Ops), len(want.draw.Display.Ops); got != n {
			t.Fatalf("hover %q: %d ops, want %d", id, got, n)
		}
	}
	for _, text := range []string{"uno", "dos"} {
		if err := p.PatchElements(t.Context(), []ElementPatch{
			{ID: "a", Edits: []ElementEdit{{Text: &text}}},
		}); err != nil {
			t.Fatal(err)
		}
		want := overlayTestPage(t, strings.Replace(overlayPage, ">one<", ">"+text+"<", 1), false, true)
		hoverID(t, want, "a")
		if got, n := len(p.draw.Display.Ops), len(want.draw.Display.Ops); got != n {
			t.Fatalf("patch %q: %d ops, want %d", text, got, n)
		}
	}
}
