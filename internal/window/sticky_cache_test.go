package window

import (
	"context"
	"os"
	"slices"
	"testing"

	"github.com/chinmay-sawant/blinkless/layout"
	"github.com/chinmay-sawant/ownframe/internal/page"
)

// Copying the display on every frame allocated hundreds of MB a second.
func TestStickyDisplayReusedUntilScroll(t *testing.T) {
	t.Setenv("AT_SPI_BUS_ADDRESS", "disabled")
	fixture, err := os.ReadFile("testdata/sticky.html")
	if err != nil {
		t.Fatal(err)
	}
	p, err := page.New(page.Config{Width: 200, Height: 100, HTML: string(fixture)})
	if err != nil {
		t.Fatal(err)
	}
	p.SetData("red")
	if err := p.Redraw(context.Background()); err != nil {
		t.Fatal(err)
	}
	s := newShell(context.Background(), p)
	defer s.cancel()
	defer s.closeA11y()
	s.display, s.screenW, s.screenH, s.scrollY = p.Display(), 200, 100, 100

	first := s.stickyDisplay()
	if first == s.display {
		t.Fatal("fixture did not stick")
	}
	if s.stickyDisplay() != first {
		t.Fatal("unchanged frame copied the display again")
	}
	s.scrollY = 120
	stuck := slices.IndexFunc(first.Boxes, func(b layout.Box) bool { return b.Sticky != nil })
	ops, y := &first.Ops[0], first.Boxes[stuck].Y
	moved := s.stickyDisplay()
	if moved != first || &moved.Ops[0] != ops {
		t.Fatal("scroll copied the display into new buffers")
	}
	if got := moved.Boxes[stuck].Y; got != y+20 {
		t.Fatalf("stuck element at %v after scrolling 20px from %v", got, y)
	}
}
