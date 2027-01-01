//go:build !js && !android && !ios

package window

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/chinmay-sawant/ownframe/internal/page"
)

// TestScrollUnderStillPointerDefersHover scrolls one row per frame under a
// resting pointer. The rows restyle on hover, so resolving every one lays the
// page out on every frame. The row the scroll stops on must still get it.
func TestScrollUnderStillPointerDefersHover(t *testing.T) {
	const rowH, steps = 40, 20
	var rows strings.Builder
	for i := range 60 {
		fmt.Fprintf(&rows, `<div class="r" id="r%d">Row %d</div>`, i, i)
	}
	p, err := page.New(page.Config{Width: 300, Height: 200,
		HTML: `<html><head><style>body{margin:0}.r{height:40px}.r:hover{background:#00f}</style></head><body>` + rows.String() + `</body></html>`})
	if err != nil {
		t.Fatal(err)
	}
	if err := p.Redraw(context.Background()); err != nil {
		t.Fatal(err)
	}
	s := newShell(context.Background(), p)
	defer s.cancel()
	update := func() {
		t.Helper()
		if err := s.Update(); err != nil {
			t.Fatal(err)
		}
	}
	update()
	s.frameCommit()
	update()
	if got := p.HoverID(); got != "r0" {
		t.Fatalf("hover before the scroll = %q, want r0", got)
	}

	before := p.Generation()
	start := time.Now()
	for i := 1; i <= steps; i++ {
		p.ScrollTo(0, i*rowH)
		update()
	}
	// A slow host may pause longer than the settle time between two steps.
	spent := time.Since(start)
	if got := p.Generation() - before; got > 1+uint64(spent/(50*time.Millisecond)) {
		t.Errorf("%d scrolled frames in %v redrew the page %d times", steps, spent, got)
	}

	want := fmt.Sprintf("r%d", steps)
	for deadline := time.Now().Add(2 * time.Second); p.HoverID() != want; {
		if time.Now().After(deadline) {
			t.Fatalf("hover after the scroll = %q, want %s", p.HoverID(), want)
		}
		time.Sleep(5 * time.Millisecond)
		update()
	}
}
