package replay

import (
	"testing"

	"github.com/chinmay-sawant/blinkless/layout"
)

// TestTextRasterKeyChangesWithZoom checks one run at two pixel scales names two
// rasters, so a raster baked at one zoom is never drawn at another.
func TestTextRasterKeyChangesWithZoom(t *testing.T) {
	op := &layout.DisplayOp{Size: 13.5}

	at := func(zoom float64) textRasterKey {
		pxPerPt = basePxPerPt * zoom
		defer func() { pxPerPt = basePxPerPt }()

		return newTextRasterKey(op, "Description:", 0, 0)
	}

	if at(1) == at(2) {
		t.Fatal("a run at 100% and at 200% share one raster key")
	}
	if at(1) != at(1) {
		t.Fatal("a run at one zoom gets two different keys")
	}
}
