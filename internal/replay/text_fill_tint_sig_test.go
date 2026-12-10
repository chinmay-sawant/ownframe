package replay

import (
	"context"
	"testing"

	"github.com/chinmay-sawant/blinkless/layout"
	"github.com/chinmay-sawant/ownframe/internal/render"
)

// The chunk plan hashes each op to find out whether a cached chunk is still
// current. A host tint on a gradient text run changes its pixels without
// touching the image bytes, so the hash must see it.
func TestSigOpSeesTextFillTint(t *testing.T) {
	d, err := render.DisplayList(context.Background(), textFillTintHTML, textFillPageW, 130)
	if err != nil {
		t.Fatal(err)
	}

	for i := range d.Ops {
		op := &d.Ops[i]
		if _, ok := op.TextFillImage(); !ok || op.Kind != layout.DisplayOpText {
			continue
		}

		plain := sigOp(0, op)

		op.SetTextFillTint(0, 1, 0, 0.5)

		tinted := sigOp(0, op)
		if tinted == plain {
			t.Fatal("a tinted gradient run hashes like the untinted one")
		}

		op.SetTextFillTint(0, 1, 0, 0)

		if sigOp(0, op) != plain {
			t.Fatal("clearing the tint did not restore the hash")
		}

		return
	}

	t.Fatal("no gradient text run in the display")
}
