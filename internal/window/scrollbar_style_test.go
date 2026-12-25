package window

import (
	"context"
	"image/color"
	"testing"

	"github.com/chinmay-sawant/blinkless/layout"
)

func TestResolveScrollbarStyleDefaults(t *testing.T) {
	t.Parallel()

	st := resolveScrollbarStyle(nil)
	if st.width != scrollbarThickness {
		t.Fatalf("width = %d, want %d", st.width, scrollbarThickness)
	}
	if st.thumbColor != scrollThumb {
		t.Fatalf("thumbColor = %+v, want %+v", st.thumbColor, scrollThumb)
	}
	if st.hasTrack || st.gutterStable || st.gutterBoth {
		t.Fatalf("unexpected defaults: %+v", st)
	}
}

func TestResolveScrollbarStyleProperties(t *testing.T) {
	t.Parallel()

	boxes := []layout.Box{
		{
			Tag: "html",
			Declared: map[string]string{
				"scrollbar-color":  "#1e40af #e2e8f0",
				"scrollbar-width":  "thin",
				"scrollbar-gutter": "stable both-edges",
			},
		},
	}

	st := resolveScrollbarStyle(boxes)
	if st.width != scrollbarThinThickness {
		t.Errorf("width = %d, want %d", st.width, scrollbarThinThickness)
	}

	wantThumb := color.RGBA{R: 0x1e, G: 0x40, B: 0xaf, A: 0xff}
	wantTrack := color.RGBA{R: 0xe2, G: 0xe8, B: 0xf0, A: 0xff}
	if st.thumbColor != wantThumb {
		t.Errorf("thumbColor = %+v, want %+v", st.thumbColor, wantThumb)
	}
	if st.trackColor != wantTrack || !st.hasTrack {
		t.Errorf("trackColor = %+v (hasTrack=%v), want %+v", st.trackColor, st.hasTrack, wantTrack)
	}
	if !st.gutterStable || !st.gutterBoth {
		t.Errorf("gutter = stable:%v both:%v, want true/true", st.gutterStable, st.gutterBoth)
	}
}

func TestResolveScrollbarStyleHTMLOverridesBody(t *testing.T) {
	t.Parallel()

	boxes := []layout.Box{
		{Tag: "html", Declared: map[string]string{"scrollbar-width": "thin"}},
		{Tag: "body", Declared: map[string]string{"scrollbar-width": "none", "scrollbar-color": "red blue"}},
	}

	st := resolveScrollbarStyle(boxes)
	if st.width != scrollbarThinThickness {
		t.Errorf("width = %d, want %d (html wins over body)", st.width, scrollbarThinThickness)
	}
	if st.thumbColor != (color.RGBA{R: 0xff, A: 0xff}) {
		t.Errorf("thumbColor = %+v, want red from body", st.thumbColor)
	}
	if st.trackColor != (color.RGBA{B: 0xff, A: 0xff}) {
		t.Errorf("trackColor = %+v, want blue from body", st.trackColor)
	}
}

func TestParseScrollbarColorsFormats(t *testing.T) {
	t.Parallel()

	cases := []struct {
		raw   string
		thumb color.RGBA
		track color.RGBA
		ok    bool
	}{
		{"#f00 #0f0", color.RGBA{R: 0xff, A: 0xff}, color.RGBA{G: 0xff, A: 0xff}, true},
		{"rgb(10, 20, 30) rgba(40, 50, 60, 0.5)", color.RGBA{R: 10, G: 20, B: 30, A: 0xff}, color.RGBA{R: 40, G: 50, B: 60, A: 128}, true},
		{"rebeccapurple transparent", color.RGBA{R: 0x66, G: 0x33, B: 0x99, A: 0xff}, color.RGBA{}, true},
		{"auto", color.RGBA{}, color.RGBA{}, false},
		{"#123456", color.RGBA{}, color.RGBA{}, false},
	}

	for _, tc := range cases {
		thumb, track, ok := parseScrollbarColors(tc.raw)
		if ok != tc.ok {
			t.Errorf("parseScrollbarColors(%q) ok = %v, want %v", tc.raw, ok, tc.ok)
			continue
		}
		if ok && (thumb != tc.thumb || track != tc.track) {
			t.Errorf("parseScrollbarColors(%q) = (%+v, %+v), want (%+v, %+v)", tc.raw, thumb, track, tc.thumb, tc.track)
		}
	}
}

func TestScrollbarGrabRespectsWidthAndNone(t *testing.T) {
	t.Parallel()

	newShellWithWidth := func(w string) *shell {
		app := &fakeScreen{
			width:  200,
			height: 200,
			boxes: []layout.Box{
				{Tag: "html", Declared: map[string]string{"scrollbar-width": w}, X: 0, Y: 0, W: 200, H: 600},
			},
		}
		return &shell{app: app, ctx: context.Background(), screenW: 200, screenH: 200}
	}

	// scrollbar-width: none hides the thumb from hit testing.
	sNone := newShellWithWidth("none")
	if _, _, ok := sNone.scrollbarGrab(199, 10); ok {
		t.Fatal("scrollbar-width:none should not be grabbable")
	}

	// scrollbar-width: thin narrows the hit zone to 5 px (x >= 195).
	sThin := newShellWithWidth("thin")
	if _, _, ok := sThin.scrollbarGrab(193, 10); ok {
		t.Fatal("x=193 should miss thin scrollbar (width 5)")
	}
	if axis, _, ok := sThin.scrollbarGrab(196, 10); !ok || axis != dragVertical {
		t.Fatalf("x=196 should hit thin vertical scrollbar, got ok=%v axis=%d", ok, axis)
	}
}

func TestScrollbarGutterInsets(t *testing.T) {
	t.Parallel()

	app := &fakeScreen{
		width:  200,
		height: 200,
		boxes: []layout.Box{
			{Tag: "html", Declared: map[string]string{"scrollbar-gutter": "stable both-edges", "scrollbar-width": "thin"}},
		},
	}
	s := &shell{app: app, ctx: context.Background(), screenW: 200, screenH: 200}

	left, right := s.scrollbarGutterInsets()
	if left != scrollbarThinThickness || right != scrollbarThinThickness {
		t.Fatalf("insets = (%d, %d), want (%d, %d)", left, right, scrollbarThinThickness, scrollbarThinThickness)
	}
}

func TestViewportDeclaredStopsAtBody(t *testing.T) {
	box := func(tag, prop, val string) layout.Box {
		b := layout.Box{Tag: tag}
		if prop != "" {
			b.Declared = map[string]string{prop: val}
		}

		return b
	}

	for _, tc := range []struct {
		name  string
		boxes []layout.Box
		want  string
	}{
		{"html wins over body", []layout.Box{box("#document", "", ""), box("html", "scrollbar-width", "thin"), box("body", "scrollbar-width", "none")}, "thin"},
		{"body when html has none", []layout.Box{box("html", "", ""), box("body", "scrollbar-width", "none"), box("div", "scrollbar-width", "thin")}, "none"},
		{"a descendant of body does not count", []layout.Box{box("html", "", ""), box("body", "", ""), box("div", "scrollbar-width", "thin")}, ""},
		{"untagged root when there is no body", []layout.Box{box("", "scrollbar-width", "thin"), box("div", "", "")}, "thin"},
		{"untagged root before body is the fallback", []layout.Box{box("", "scrollbar-width", "thin"), box("body", "", "")}, "thin"},
		{"upper-case tags", []layout.Box{box("HTML", "scrollbar-width", "thin")}, "thin"},
		{"nothing declared", []layout.Box{box("html", "", ""), box("body", "", "")}, ""},
	} {
		if got := viewportDeclared(tc.boxes, "scrollbar-width"); got != tc.want {
			t.Errorf("%s: got %q, want %q", tc.name, got, tc.want)
		}
	}
}

func TestScrollbarRespectsScrollPaddingTopAndTrackPress(t *testing.T) {
	t.Parallel()

	app := &fakeScreen{
		width:  400,
		height: 500,
		boxes: []layout.Box{
			{Tag: "html", Declared: map[string]string{"scroll-padding-top": "78px"}, X: 0, Y: 0, W: 400, H: 2000},
		},
	}
	s := newShell(context.Background(), app)
	s.screenW, s.screenH = 400, 500

	// Above scroll-padding-top (inside a fixed header): neither thumb nor track grabs.
	if _, _, ok := s.scrollbarGrab(396, 20); ok {
		t.Fatal("scrollbarGrab should ignore y < scroll-padding-top")
	}
	if s.pointerScrollbar(396, 20, true, true) {
		t.Fatal("pointerScrollbar should not consume header-region press")
	}

	// Just below scroll-padding-top: thumb starts at y=78 and is grabbable.
	if axis, _, ok := s.scrollbarGrab(396, 82); !ok || axis != dragVertical {
		t.Fatalf("expected vertical thumb grab at y=82, got ok=%v axis=%d", ok, axis)
	}

	// Clicking lower on the track jumps scrollY and begins dragging.
	if !s.pointerScrollbar(396, 400, true, true) {
		t.Fatal("expected track press at y=400 to be consumed")
	}
	if s.dragAxis != dragVertical || s.scrollY <= 0 {
		t.Fatalf("track press did not start vertical drag / scroll: axis=%d scrollY=%d", s.dragAxis, s.scrollY)
	}
}
