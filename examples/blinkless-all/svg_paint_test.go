package main

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/chinmay-sawant/blinkless/layout"
)

// svgPaintPanels lays out one row's demo and returns the picture of every svg
// in it, in document order. Reading the decoded pictures checks what is
// painted, not the readout text.
func svgPaintPanels(t *testing.T, row string) []image.Image {
	t.Helper()

	var demo func() string

	for _, p := range svgPaintTab().Props {
		if p.Name == row {
			demo = p.Demo
		}
	}

	if demo == nil {
		t.Fatalf("no row %s", row)
	}

	d, err := shapesLayout(context.Background(), demo())
	if err != nil {
		t.Fatal(err)
	}

	var out []image.Image

	for _, op := range d.Ops {
		if op.Kind != layout.DisplayOpImage {
			continue
		}

		data, _, _ := op.ImageBytes()

		img, err := png.Decode(bytes.NewReader(data))
		if err != nil {
			t.Fatalf("decode picture %d: %v", len(out), err)
		}

		if dir := os.Getenv("SVGPAINT_DUMP"); dir != "" {
			name := filepath.Join(dir, fmt.Sprintf("%s-%d.png", row, len(out)))
			_ = os.WriteFile(name, data, 0o600) //nolint:gosec // dev-only dump into a directory the developer names
		}

		out = append(out, img)
	}

	return out
}

// svgPixel reads the picture at a point given in svg units, for a picture
// that is w units wide.
func svgPixel(img image.Image, w, x, y float64) color.NRGBA {
	b := img.Bounds()
	scale := float64(b.Dx()) / w

	px, _ := color.NRGBAModel.Convert(img.At(b.Min.X+int(x*scale), b.Min.Y+int(y*scale))).(color.NRGBA)

	return px
}

func svgPainted(img image.Image, w, x, y float64) bool { return svgPixel(img, w, x, y).A > 128 }

func svgRed(img image.Image, w, x, y float64) bool {
	c := svgPixel(img, w, x, y)

	return c.A > 200 && c.R > 180 && c.G < 90 && c.B < 90
}

// svgBluish and svgGreenish read the blue to green gradient.
func svgBluish(img image.Image, w, x, y float64) bool {
	c := svgPixel(img, w, x, y)

	return c.A > 200 && int(c.B) > int(c.G)+60
}

func svgGreenish(img image.Image, w, x, y float64) bool {
	c := svgPixel(img, w, x, y)

	return c.A > 200 && int(c.G) > int(c.B)+20
}

func TestSvgPaintTabShape(t *testing.T) {
	tab := svgPaintTab()
	if tab.Count() != 20 || len(tab.Props) != 8 {
		t.Fatalf("svg-paint covers %d properties in %d rows, want 20 in 8", tab.Count(), len(tab.Props))
	}

	for _, p := range tab.Props {
		if p.Note == "" || p.Validate == "" || p.Description == "" || p.Demo == nil {
			t.Errorf("row %s lacks a note, description, validate text or demo", p.Name)
		}
	}
}

// TestSvgPaintBadges: every property but the two breaks is painted, so none of
// them may wear the exported badge; the breaks have no picture and keep it.
func TestSvgPaintBadges(t *testing.T) {
	app := newTestApp(t)

	for _, p := range svgPaintTab().Props {
		want := StatusImplemented
		if p.Name == "fill-break" {
			want = StatusExported
		}

		for _, name := range p.Names() {
			if exportedOnly[name] != (want == StatusExported) {
				t.Errorf("%s: exportedOnly = %v, want %v", name, exportedOnly[name], want == StatusExported)
			}
		}

		if got := app.rowStatus(p.Name); got != want {
			t.Errorf("row %s badge = %q, want %q", p.Name, got, want)
		}
	}
}

func TestSvgPaintFillAndStrokeRows(t *testing.T) {
	fill := svgPaintPanels(t, "fill-color")
	if len(fill) != 3 {
		t.Fatalf("fill row has %d pictures, want 3", len(fill))
	}

	const w = 168

	if !svgRed(fill[0], w, 84, 52) {
		t.Error("fill-color alone should paint red")
	}

	if !svgBluish(fill[1], w, 30, 52) || !svgGreenish(fill[1], w, 138, 52) {
		t.Error("fill-image should win over fill-color: blue at the left, green at the right")
	}

	if c := svgPixel(fill[2], w, 84, 52); c.G < 140 || c.R > 60 {
		t.Errorf("ordinary fill should win over both, got %+v", c)
	}

	stroke := svgPaintPanels(t, "stroke-color")
	if len(stroke) != 3 || svgPainted(stroke[0], w, 84, 52) {
		t.Fatal("stroke row should have 3 pictures with an empty inside")
	}

	if !svgBluish(stroke[1], w, 30, 22) || !svgGreenish(stroke[1], w, 138, 22) {
		t.Error("stroke-image should win over stroke-color: blue at the left, green at the right")
	}
}

func TestSvgPaintAlignRow(t *testing.T) {
	const w = 168

	pics := svgPaintPanels(t, "stroke-align")
	if len(pics) != 5 {
		t.Fatalf("align row has %d pictures, want 5", len(pics))
	}

	// The left edge is x=22; the stroke is 16 wide. x=16 is 6 outside and x=28
	// is 6 inside the edge. y=52 is mid-height.
	for i, want := range [5][2]bool{{true, true}, {false, true}, {true, false}, {false, true}, {true, false}} {
		outside, inside := svgRed(pics[i], w, 16, 52), svgRed(pics[i], w, 28, 52)
		if outside != want[0] || inside != want[1] {
			t.Errorf("picture %d: red outside the edge = %v, inside = %v, want %v", i, outside, inside, want)
		}
	}
}

func TestSvgPaintJustifyRow(t *testing.T) {
	const w = 340

	pics := svgPaintPanels(t, "stroke-dash-justify")
	if len(pics) != 6 {
		t.Fatalf("justify row has %d pictures, want 6", len(pics))
	}

	// Units are doubled by the group scale, so svg units x become x*2 here. The
	// line ends at x=167; 165.5 is 1.5 before the end.
	atEnd := func(i int) bool { return svgPainted(pics[i], w, 165.5*2, 18) }

	if atEnd(0) {
		t.Error("control: the line should end in a gap, nothing painted just before the end")
	}

	for i := 1; i < 6; i++ {
		if !atEnd(i) {
			t.Errorf("picture %d: the fitted line should end on a dash", i)
		}
	}

	// The fitted lines start on a dash too, and the gap-only and dash-only
	// variants differ from each other in the middle of the line.
	if svgPainted(pics[1], w, 90*2, 18) == svgPainted(pics[4], w, 90*2, 18) &&
		svgPainted(pics[1], w, 100*2, 18) == svgPainted(pics[4], w, 100*2, 18) &&
		svgPainted(pics[1], w, 110*2, 18) == svgPainted(pics[4], w, 110*2, 18) {
		t.Error("stretch gaps and compress dashes drew the same dashes")
	}
}

func TestSvgPaintCornerRow(t *testing.T) {
	const w = 170

	pics := svgPaintPanels(t, "stroke-dash-corner")
	if len(pics) != 3 {
		t.Fatalf("corner row has %d pictures, want 3", len(pics))
	}

	// Corners at (64,8) top right and (64,32) bottom right, in svg units
	// doubled by the group scale.
	for _, pt := range [][2]float64{{64.2, 8}, {64.2, 32}} {
		if svgPainted(pics[0], w, pt[0]*2, pt[1]*2) {
			t.Errorf("control: corner %v should be bare", pt)
		}

		for i := 1; i < 3; i++ {
			if !svgPainted(pics[i], w, pt[0]*2, pt[1]*2) {
				t.Errorf("picture %d: corner %v should be covered by a dash", i, pt)
			}
		}
	}
}

func TestSvgPaintFillTilesRow(t *testing.T) {
	const w = 168

	pics := svgPaintPanels(t, "fill-repeat")
	if len(pics) != 7 {
		t.Fatalf("fill tile row has %d pictures, want 7", len(pics))
	}

	// The rect is 22..146 by 22..82 under a 12 wide gray stroke, so the fill
	// shows from x=28. y=52 is mid-height.
	if !svgBluish(pics[0], w, 30, 52) || !svgGreenish(pics[0], w, 138, 52) || svgGreenish(pics[0], w, 50.5, 52) {
		t.Error("control: one fade, still blue at x=50")
	}

	if !svgGreenish(pics[1], w, 50.5, 52) || !svgBluish(pics[1], w, 55, 52) {
		t.Error("31px tiles: green at the end of the first tile (x=53), blue again at the start of the next")
	}

	if !svgBluish(pics[2], w, 40, 40) || svgPainted(pics[2], w, 100, 52) {
		t.Error("no-repeat 50x40: one tile in the corner, nothing to its right")
	}

	if svgPainted(pics[3], w, 30, 52) || !svgPainted(pics[3], w, 80, 52) || svgPainted(pics[3], w, 125, 52) {
		t.Error("position center: the lone tile spans x=59..109 only")
	}

	if svgPainted(pics[4], w, 63, 52) || !svgPainted(pics[4], w, 40, 52) || !svgPainted(pics[4], w, 84, 52) {
		t.Error("space: three tiles with a gap at x=62..64")
	}

	if !svgGreenish(pics[5], w, 62.5, 52) || !svgBluish(pics[5], w, 64.5, 52) {
		t.Error("round: three tiles of 41.3, the second starts at x=63.3")
	}

	if !svgGreenish(pics[6], w, 56, 52) || !svgBluish(pics[6], w, 58, 52) {
		t.Error("stroke-box: tiles start at x=16, so the second starts at x=57")
	}
}

func TestSvgPaintStrokeTilesRow(t *testing.T) {
	const w = 168

	pics := svgPaintPanels(t, "stroke-repeat")
	if len(pics) != 5 {
		t.Fatalf("stroke tile row has %d pictures, want 5", len(pics))
	}

	orange := func(img image.Image, x, y float64) bool {
		c := svgPixel(img, w, x, y)

		return c.A > 200 && int(c.R) > int(c.B)+40
	}
	purple := func(img image.Image, x, y float64) bool {
		c := svgPixel(img, w, x, y)

		return c.A > 200 && int(c.B) > int(c.R)+40
	}

	// Left edge of the stroke is x=15..29.
	if !orange(pics[0], 22, 48) {
		t.Error("control: the fade is only half way at y=48")
	}

	if !purple(pics[1], 22, 48) || !orange(pics[1], 22, 52) {
		t.Error("28px tiles: purple at the end of the tile (y=50), orange again at the start of the next")
	}

	if svgPainted(pics[1], w, 84, 52) {
		t.Error("the stroke must not paint inside the shape")
	}

	if !svgPainted(pics[2], w, 50, 22) || svgPainted(pics[2], w, 120, 22) || svgPainted(pics[2], w, 22, 70) {
		t.Error("no-repeat 60x40: only the corner of the stroke inside the tile paints")
	}

	if svgPainted(pics[3], w, 50, 22) || !svgPainted(pics[3], w, 120, 78) {
		t.Error("position right bottom: the tile moves to the opposite corner")
	}

	if !orange(pics[4], 22, 43.5) || orange(pics[1], 22, 43.5) {
		t.Error("stroke-box: tile rows start at y=15, so a new tile starts at y=43; fill-box rows start at y=22")
	}
}

func TestSvgPaintBreakRowDrawsNothingNew(t *testing.T) {
	pics := svgPaintPanels(t, "fill-break")
	if len(pics) != 2 {
		t.Fatalf("break row has %d pictures, want 2", len(pics))
	}

	a, b := pics[0].Bounds(), pics[1].Bounds()
	if a != b {
		t.Fatal("pictures differ in size")
	}

	for y := a.Min.Y; y < a.Max.Y; y++ {
		for x := a.Min.X; x < a.Max.X; x++ {
			if pics[0].At(x, y) != pics[1].At(x, y) {
				t.Fatalf("fill-break and stroke-break changed the picture at %d,%d", x, y)
			}
		}
	}
}

// TestSvgPaintPagePicture builds the real tab page and checks it paints one
// picture per panel. With SVGPAINT_DUMP set it also writes the page PNG there.
func TestSvgPaintPagePicture(t *testing.T) {
	app := newTestApp(t)

	page, err := app.NewPage(context.Background(), "svg-paint", 1000, 1200)
	if err != nil {
		t.Fatal(err)
	}

	images := 0

	for _, op := range page.Probe().Display().Ops {
		if op.Kind == layout.DisplayOpImage {
			images++
		}
	}

	if want := 3 + 3 + 5 + 6 + 3 + 7 + 5 + 2; images != want {
		t.Errorf("page paints %d svg pictures, want %d", images, want)
	}

	data := page.Probe().PNG()
	if len(data) == 0 {
		t.Fatal("empty page picture")
	}

	if dir := os.Getenv("SVGPAINT_DUMP"); dir != "" {
		_ = os.WriteFile(filepath.Join(dir, "page.png"), data, 0o600) //nolint:gosec // dev-only dump into a directory the developer names
	}
}
