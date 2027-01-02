package window

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/chinmay-sawant/blinkless/layout"
	"github.com/chinmay-sawant/ownframe/internal/page"
)

// A label patched inside a sticky header builds a new display without a full
// layout. Every cached projection of the old one has to go with it, on the
// composited overlay and on the whole-page fallback, at rest and scrolled.
func TestPatchedStickyLabelReachesTheWindow(t *testing.T) {
	t.Setenv("AT_SPI_BUS_ADDRESS", "disabled")

	for _, mode := range []struct {
		name, above string
		scrolled    paintSurface
	}{
		{"overlay", "", surfaceViewport},
		{"fallback", `<div style="position:absolute;left:150px;top:60px;width:50px;height:20px;background:#00ff00;z-index:3"></div>`, surfaceSticky},
	} {
		t.Run(mode.name, func(t *testing.T) {
			p, err := page.New(page.Config{Width: 200, Height: 100, RetainState: true, HTML: `<style>body{margin:0}
#head{position:sticky;top:0;height:40px;background:#ffcc00;z-index:2}
#label{width:120px;height:20px}#body{height:1000px;background:#0000ff}
</style><div id="head"><div id="label">v0</div></div><div id="body"></div>` + mode.above})
			if err != nil {
				t.Fatal(err)
			}
			if err := p.Redraw(context.Background()); err != nil {
				t.Fatal(err)
			}

			s := newShell(context.Background(), p)
			defer s.cancel()
			defer s.closeA11y()
			defer s.disposeSurfaces()

			s.screenW, s.screenH = 200, 100
			s.setDisplay(p.Display())
			dst := partialBuf(200, 100)
			s.drawContent(dst)
			full := p.Stats().FullLayouts

			for i, scroll := range []int{0, 30, 30, 90, 0, 90} {
				s.scrollY = scroll
				s.drawContent(dst) // fills the caches with the old label

				label := "v" + strings.Repeat("1", i+1)
				if err := p.PatchElement(context.Background(), "label", page.ElementEdit{Text: &label}); err != nil {
					t.Fatal(err)
				}
				s.setDisplay(p.Display())
				s.drawContent(dst)

				if scroll > 0 && s.surface != mode.scrolled {
					t.Fatalf("scroll %d: surface %v, want %v", scroll, s.surface, mode.scrolled)
				}
				painted := s.stickyComp.overlay
				if painted == nil {
					painted = s.stickyDisplay()
				}
				at := slices.IndexFunc(painted.Ops, func(op layout.DisplayOp) bool { return op.Kind == layout.DisplayOpText })
				if at < 0 || painted.Ops[at].Text != label {
					t.Fatalf("scroll %d: the sticky projection does not paint %q", scroll, label)
				}
				moved := 0.0
				if op := &painted.Ops[at]; op.XformSet {
					moved = op.XformValue().F / painted.PointsPerPixel
				}
				if moved < float64(scroll)-0.01 || moved > float64(scroll)+0.01 {
					t.Fatalf("scroll %d: the label moved %g", scroll, moved)
				}
				if s.viewport.blitOnly {
					t.Fatalf("scroll %d: the patched frame counts as unchanged", scroll)
				}
				if box, ok := p.BoxAt(5, float64(scroll+5)); !ok || box.ID != "label" || box.Text != label {
					t.Fatalf("scroll %d: the pointer hits %q %q", scroll, box.ID, box.Text)
				}
			}

			if got := p.Stats().FullLayouts; got != full {
				t.Fatalf("the patches ran %d full layouts", got-full)
			}
		})
	}
}
