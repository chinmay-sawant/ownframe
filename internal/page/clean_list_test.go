package page

import (
	"context"
	"testing"
)

func TestCleanListReusesPrivateStorage(t *testing.T) {
	p, err := New(Config{HTML: `<input id="q"><span id="label">first</span>`, Width: 400, Height: 200, RetainState: true})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if err := p.Redraw(ctx); err != nil {
		t.Fatal(err)
	}
	first := &p.clean.ops.Ops[0]
	text := "other"
	if err := p.PatchElements(ctx, []ElementPatch{{ID: "label", Edits: []ElementEdit{{Text: &text}}}}); err != nil {
		t.Fatal(err)
	}
	base, ok := spliceBase(p)
	if !ok || base == nil || len(base.Ops) == 0 {
		t.Fatal("missing clean operations")
	}
	if first != &base.Ops[0] {
		t.Error("same-size patch allocated new overlay storage")
	}
	if &base.Ops[0] == &p.draw.Display.Ops[0] {
		t.Fatal("shared painted operations")
	}
	for _, op := range base.Ops {
		if op.Text == text {
			return
		}
	}
	t.Fatal("stale clean list")
}
