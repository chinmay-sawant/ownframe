package page

import (
	"context"
	"net/url"
	"testing"
)

// A link in a pinned header must open where the reader sees it after scrolling.
func TestPinnedLinkClickAfterScroll(t *testing.T) {
	for _, position := range []string{"fixed", "sticky"} {
		t.Run(position, func(t *testing.T) {
			var got string
			p, err := New(Config{
				Width: 400, Height: 300,
				HTML: `<style>body{margin:0}header{position:` + position + `;top:0;height:40px;background:#fff;width:100%}
a{display:block;width:100px;height:40px}main{height:2000px}main a{width:400px;height:2000px}</style>
<header><a href="https://example.com/top">Top</a></header><main><a href="https://example.com/under">Under</a></main>`,
			})
			if err != nil {
				t.Fatal(err)
			}
			p.SetWindowing(true)
			if err := p.Redraw(t.Context()); err != nil {
				t.Fatal(err)
			}
			var tab string
			p.Handle(Handlers{
				OpenLink:       func(_ context.Context, u *url.URL) error { got = u.String(); return nil },
				OpenLinkNewTab: func(_ context.Context, u *url.URL) error { tab = u.String(); return nil },
			})
			for _, scroll := range []float64{0, 500} {
				got = ""
				p.SetScrollOffset(0, int(scroll))
				p.SetScrollViewport(0, scroll, 400, 300)
				// Click takes content coordinates, so the header is at scroll+10.
				if err := p.Click(t.Context(), 10, scroll+10); err != nil {
					t.Fatal(err)
				}
				if got != "https://example.com/top" {
					t.Errorf("scroll %v opened %q", scroll, got)
				}
				tab = ""
				if err := p.OpenLinkNewTab(t.Context(), 10, scroll+10); err != nil {
					t.Fatal(err)
				}
				if tab != "https://example.com/top" {
					t.Errorf("scroll %v opened %q in a new tab", scroll, tab)
				}
				// The bare part of the header must not open a link under it.
				got = ""
				if err := p.Click(t.Context(), 300, scroll+10); err != nil {
					t.Fatal(err)
				}
				if got != "" {
					t.Errorf("scroll %v opened %q through the header", scroll, got)
				}
			}
		})
	}
}

// Scrolling a sticky page must defer hit-box projection until a pointer/box
// query runs, and then reuse both stickyBuf and the paint-order hit list.
func TestStickyScrollLazyBoxesAndBufferReuse(t *testing.T) {
	p, err := New(Config{
		Width: 400, Height: 300,
		HTML: `<style>body{margin:0}header{position:sticky;top:0;height:40px;background:#fff;width:100%}
a{display:block;width:100px;height:40px}main{height:2000px}</style>
<header id="hdr"><a id="top" href="https://example.com/top">Top</a></header><main><p id="body">Body</p></main>`,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := p.Redraw(t.Context()); err != nil {
		t.Fatal(err)
	}

	// Scrolling updates stickyViewport and marks dirty without allocating stickyBuf.
	p.SetScrollViewport(0, 120, 400, 300)
	if !p.stickyBoxesDirty {
		t.Fatal("SetScrollViewport did not defer sticky box refresh")
	}
	if p.stickyBuf != nil {
		t.Fatal("SetScrollViewport eagerly allocated stickyBuf during scroll")
	}

	// First box query materializes stickyBuf and refreshes hits in place.
	hitsHead := &p.hits[0]
	box, ok := p.BoxAt(10, 130)
	if !ok || box.ID != "top" {
		t.Fatalf("BoxAt(10, 130) = (%+v, %v), want #top", box, ok)
	}
	if p.stickyBoxesDirty {
		t.Fatal("stickyBoxesDirty still set after BoxAt")
	}
	if p.stickyBuf == nil {
		t.Fatal("stickyBuf was not populated after BoxAt at scrolled position")
	}
	firstBuf, firstOps := p.stickyBuf, &p.stickyBuf.Ops[0]

	// Second scroll reuses stickyBuf, its Ops slice, and the hits backing array.
	p.SetScrollViewport(0, 260, 400, 300)
	if !p.stickyBoxesDirty {
		t.Fatal("second SetScrollViewport did not mark stickyBoxesDirty")
	}
	if err := p.Hover(t.Context(), 10, 270); err != nil {
		t.Fatal(err)
	}
	if p.HoverID() != "top" {
		t.Fatalf("HoverID() = %q, want top", p.HoverID())
	}
	if p.stickyBuf != firstBuf || &p.stickyBuf.Ops[0] != firstOps {
		t.Fatal("subsequent sticky scroll reallocated stickyBuf")
	}
	if &p.hits[0] != hitsHead {
		t.Fatal("subsequent sticky scroll reallocated p.hits instead of updating in place")
	}
}
