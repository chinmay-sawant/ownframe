package main

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/chinmay-sawant/ownframe"
)

// TestProbeExportedValues lays out one snippet and prints every box with the
// values the engine exported for it, so a new example can be written against
// what the engine really says. It only runs when OWNFRAME_PROBE_HTML is set:
//
//	OWNFRAME_PROBE_HTML='<div id="a" style="block-step:24px">x</div>' go test -run TestProbeExportedValues$ -v ./examples/blinkless-all
func TestProbeExportedValues(t *testing.T) {
	snip := os.Getenv("OWNFRAME_PROBE_HTML")
	if snip == "" {
		t.Skip("set OWNFRAME_PROBE_HTML to a snippet to lay out")
	}

	m, err := navLayout(context.Background(), `<!DOCTYPE html><html><body style="margin:0;font-size:14px">`+snip+`</body></html>`, navDemoWidth)
	if err != nil {
		t.Fatal(err)
	}

	for _, it := range m.Items {
		if it.ID == "" {
			continue
		}

		var kv []string
		for k, v := range it.Declared {
			kv = append(kv, fmt.Sprintf("%s=%q", k, v))
		}

		t.Logf("%s <%s> x=%.1f y=%.1f w=%.1f h=%.1f  %s", it.ID, it.Tag, it.X, it.Y, it.W, it.H, strings.Join(kv, " "))
	}
}

// TestProbePageBox prints where a box of a tab sits on the page, so a picture
// of it can be cropped: OWNFRAME_PROBE_BOX=rhythm:ls-1-card,ls-2-card
func TestProbePageBox(t *testing.T) {
	spec := os.Getenv("OWNFRAME_PROBE_BOX")
	if spec == "" {
		t.Skip("set OWNFRAME_PROBE_BOX to tab:id,id")
	}

	tab, ids, _ := strings.Cut(spec, ":")

	page, err := newTestApp(t).NewPage(context.Background(), tab, 1000, 1000)
	if err != nil {
		t.Fatal(err)
	}

	first := true

	for _, id := range strings.Split(ids, ",") {
		for _, b := range page.Boxes() {
			if b.ID != id {
				continue
			}

			t.Logf("%s x=%.0f y=%.0f w=%.0f h=%.0f", b.ID, b.X, b.Y, b.W, b.H)

			// OWNFRAME_PROBE_PNG=file keeps a picture of the window scrolled to the first box.
			if out := os.Getenv("OWNFRAME_PROBE_PNG"); out != "" && first {
				first = false

				page.Scroll().SetScrollOffset(0, int(b.Y)-8)

				if err = os.WriteFile(out, page.Probe().PNG(), 0o600); err != nil { //nolint:gosec // dev-only dump to a path the developer names
					t.Fatal(err)
				}
			}
		}
	}
}

// TestProbeRowPicture draws one row of a tab alone, as a picture:
// OWNFRAME_PROBE_ROW=rhythm:line-snap OWNFRAME_PROBE_PNG=/tmp/row.png
func TestProbeRowPicture(t *testing.T) {
	spec, out := os.Getenv("OWNFRAME_PROBE_ROW"), os.Getenv("OWNFRAME_PROBE_PNG")
	if spec == "" || out == "" {
		t.Skip("set OWNFRAME_PROBE_ROW to tab:property and OWNFRAME_PROBE_PNG to a file")
	}

	tabID, prop, _ := strings.Cut(spec, ":")

	tab, ok := newTestApp(t).findTab(tabID)
	if !ok {
		t.Fatalf("no tab %q", tabID)
	}

	for _, p := range tab.Props {
		if p.Name != prop {
			continue
		}

		page, err := ownframe.New(ownframe.Config{HTML: navHeadCSS + exCardCSS + p.Demo(), Width: 740, Height: 700})
		if err != nil {
			t.Fatal(err)
		}

		if err = page.Redraw(context.Background()); err != nil {
			t.Fatal(err)
		}

		if err = os.WriteFile(out, page.Probe().PNGWithContext(context.Background()), 0o600); err != nil { //nolint:gosec // dev-only dump to a path the developer names
			t.Fatal(err)
		}

		return
	}

	t.Fatalf("no row %q", prop)
}

// TestProbeTabBuildTime prints how long opening each tab takes, so a change to
// the page builder can be compared: OWNFRAME_PROBE_BUILD=rhythm,speech,sizing
func TestProbeTabBuildTime(t *testing.T) {
	spec := os.Getenv("OWNFRAME_PROBE_BUILD")
	if spec == "" {
		t.Skip("set OWNFRAME_PROBE_BUILD to a comma list of tab ids")
	}

	app := newTestApp(t)

	for _, id := range strings.Split(spec, ",") {
		start := time.Now()

		page, err := app.NewPage(context.Background(), id, 1000, 800)
		if err != nil {
			t.Fatal(err)
		}

		t.Logf("%-10s opened in %6d ms, %d boxes", id, time.Since(start).Milliseconds(), len(page.Boxes()))
	}
}
