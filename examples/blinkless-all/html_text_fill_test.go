package main

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"sort"
	"testing"

	"github.com/chinmay-sawant/blinkless/layout"
	"github.com/chinmay-sawant/ownframe"
)

// The fill-image row paints wrapped HTML text with a gradient. These tests lay
// the row's demo out as a page, rasterize it, and read the pixels of each
// paragraph, so they check the painted picture and not the caption.

// htmlFillPageW is wide enough for four 214px paragraphs in a row.
const htmlFillPageW, htmlFillPageH = 1000, 1500

// htmlFillPicture renders the row's demo and returns the page picture and the
// box of every paragraph by id, in picture pixels.
func htmlFillPicture(t *testing.T) (*image.NRGBA, map[string]image.Rectangle) {
	t.Helper()

	page, err := ownframe.New(ownframe.Config{
		HTML: shapesHead() + `<body style="margin:8px">` + demoHTMLTextFill() + `</body>`, Width: htmlFillPageW, Height: htmlFillPageH,
	})
	if err != nil {
		t.Fatal(err)
	}

	// The demo's url() cells name a virtual image, as NewPage registers it.
	stripes, err := fillStripesPNG()
	if err != nil {
		t.Fatal(err)
	}

	page.SetImage(fillStripesAsset, stripes)

	if err = page.Redraw(context.Background()); err != nil {
		t.Fatal(err)
	}

	data := page.Probe().PNG()
	if len(data) == 0 {
		t.Fatal("page has no picture")
	}

	if dir := os.Getenv("HTMLFILL_DUMP"); dir != "" {
		_ = os.WriteFile(filepath.Join(dir, "html-text-fill.png"), data, 0o600) //nolint:gosec // dev-only dump into a directory the developer names
	}

	decoded, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}

	img := image.NewNRGBA(decoded.Bounds())
	for y := img.Bounds().Min.Y; y < img.Bounds().Max.Y; y++ {
		for x := img.Bounds().Min.X; x < img.Bounds().Max.X; x++ {
			img.SetNRGBA(x, y, color.NRGBAModel.Convert(decoded.At(x, y)).(color.NRGBA))
		}
	}

	d := page.Probe().Display()
	scale := float64(img.Bounds().Dx()) / float64(d.Width)
	boxes := map[string]image.Rectangle{}

	for _, b := range d.Boxes {
		if b.ID != "" {
			boxes[b.ID] = image.Rect(int(math.Round(b.X*scale)), int(math.Round(b.Y*scale)),
				int(math.Round((b.X+b.W)*scale)), int(math.Round((b.Y+b.H)*scale)))
		}
	}

	return img, boxes
}

// htmlFillBG is the pale box behind every paragraph.
var htmlFillBG = color.NRGBA{R: 0xf8, G: 0xfa, B: 0xfc, A: 0xff}

// htmlFillInk reports whether a pixel is text: far enough from the box.
func htmlFillInk(c color.NRGBA) bool {
	d := func(a, b uint8) float64 { return math.Abs(float64(a) - float64(b)) }

	return d(c.R, htmlFillBG.R)+d(c.G, htmlFillBG.G)+d(c.B, htmlFillBG.B) > 150
}

// htmlFillLine is the ink of one wrapped line: where it starts and ends, and
// the gradient position of the gradient pixels at each end.
type htmlFillLine struct {
	left, right int
	y0, y1      int
	atLeft      float64
	atRight     float64
}

// htmlFillLines reads the lines of a paragraph box: runs of pixel rows that
// hold ink. Each line's ends are read on the red to blue gradient.
func htmlFillLines(t *testing.T, img *image.NRGBA, box image.Rectangle, win int) []htmlFillLine {
	t.Helper()

	var (
		lines    []htmlFillLine
		bandFrom = -1
	)

	rowInk := func(y int) bool {
		for x := box.Min.X; x < box.Max.X; x++ {
			if htmlFillInk(img.NRGBAAt(x, y)) {
				return true
			}
		}

		return false
	}

	for y := box.Min.Y; y <= box.Max.Y; y++ {
		ink := y < box.Max.Y && rowInk(y)

		switch {
		case ink && bandFrom < 0:
			bandFrom = y
		case !ink && bandFrom >= 0:
			lines = append(lines, htmlFillBand(img, box, bandFrom, y, win))
			bandFrom = -1
		}
	}

	return lines
}

func htmlFillBand(img *image.NRGBA, box image.Rectangle, y0, y1, win int) htmlFillLine {
	line := htmlFillLine{left: -1, y0: y0, y1: y1}

	for x := box.Min.X; x < box.Max.X; x++ {
		for y := y0; y < y1; y++ {
			if htmlFillInk(img.NRGBAAt(x, y)) {
				if line.left < 0 {
					line.left = x
				}

				line.right = x

				break
			}
		}
	}

	mean := func(x0, x1 int) float64 {
		sum, n := 0.0, 0

		for x := x0; x <= x1; x++ {
			for y := y0; y < y1; y++ {
				if pos, ok := breakGradient(img.NRGBAAt(x, y)); ok {
					sum += pos
					n++
				}
			}
		}

		if n == 0 {
			return math.NaN()
		}

		return sum / float64(n)
	}

	line.atLeft, line.atRight = mean(line.left, line.left+win), mean(line.right-win, line.right)

	return line
}

// htmlFillDist is how far a pixel is from the box color.
func htmlFillDist(c color.NRGBA) float64 {
	return math.Abs(float64(c.R)-float64(htmlFillBG.R)) + math.Abs(float64(c.G)-float64(htmlFillBG.G)) +
		math.Abs(float64(c.B)-float64(htmlFillBG.B))
}

// htmlFillInkColor is the mean color of the solid ink of a box: the quarter of
// the ink pixels farthest from the box color, which leaves out antialiased
// edges that mix in the box.
func htmlFillInkColor(img *image.NRGBA, box image.Rectangle) [3]float64 {
	var ink []color.NRGBA

	for y := box.Min.Y; y < box.Max.Y; y++ {
		for x := box.Min.X; x < box.Max.X; x++ {
			if c := img.NRGBAAt(x, y); htmlFillInk(c) {
				ink = append(ink, c)
			}
		}
	}

	if len(ink) == 0 {
		return [3]float64{-1, -1, -1}
	}

	sort.Slice(ink, func(a, b int) bool { return htmlFillDist(ink[a]) > htmlFillDist(ink[b]) })

	top := ink[:max(1, len(ink)/4)]

	var sum [3]float64

	for _, c := range top {
		sum[0] += float64(c.R)
		sum[1] += float64(c.G)
		sum[2] += float64(c.B)
	}

	n := float64(len(top))

	return [3]float64{sum[0] / n, sum[1] / n, sum[2] / n}
}

func htmlFillWithin(t *testing.T, what string, got, want, tol float64) {
	t.Helper()

	if math.IsNaN(got) || math.Abs(got-want) > tol {
		t.Errorf("%s: gradient position %.2f, want %.2f (+-%.2f)", what, got, want, tol)
	}
}

// TestHTMLTextFillBreakModes reads the four paragraphs of the break row from
// the picture: the control is flat, and the three modes put the gradient
// where fill-break says on the same four lines.
func TestHTMLTextFillBreakModes(t *testing.T) {
	img, boxes := htmlFillPicture(t)

	control := htmlFillLines(t, img, boxes["tf-control"], 3)
	if len(control) != 4 {
		t.Fatalf("the control paragraph wrapped into %d lines, want 4", len(control))
	}

	for i, line := range control {
		if !math.IsNaN(line.atLeft) || !math.IsNaN(line.atRight) {
			t.Errorf("control line %d has gradient pixels", i)
		}
	}

	for _, mode := range []string{"bounding-box", "slice", "clone"} {
		id := map[string]string{"bounding-box": "tf-box", "slice": "tf-slice", "clone": "tf-clone"}[mode]
		lines := htmlFillLines(t, img, boxes[id], 3)

		if len(lines) != 4 {
			t.Fatalf("%s paragraph wrapped into %d lines, want 4", mode, len(lines))
		}

		widest, total := 0.0, 0.0
		for _, l := range lines {
			w := float64(l.right - l.left)
			widest = math.Max(widest, w)
			total += w
		}

		done := 0.0

		for i, l := range lines {
			w := float64(l.right - l.left)

			var start, end float64

			switch mode {
			case "bounding-box":
				start, end = 0, w/widest
			case "slice":
				start, end = done/total, (done+w)/total
			default:
				start, end = 0, 1
			}

			done += w

			htmlFillWithin(t, mode+" line "+string(rune('1'+i))+" start", l.atLeft, start, 0.14)
			htmlFillWithin(t, mode+" line "+string(rune('1'+i))+" end", l.atRight, end, 0.14)
		}
	}
}

// TestHTMLTextFillKeepsTheGlyphs: the gradient recolors the same glyphs, so
// every paragraph has the control's lines, at the same ends and with about the
// same amount of ink.
func TestHTMLTextFillKeepsTheGlyphs(t *testing.T) {
	img, boxes := htmlFillPicture(t)
	control := htmlFillLines(t, img, boxes["tf-control"], 3)

	inkOf := func(box image.Rectangle) int {
		n := 0

		for y := box.Min.Y; y < box.Max.Y; y++ {
			for x := box.Min.X; x < box.Max.X; x++ {
				if htmlFillInk(img.NRGBAAt(x, y)) {
					n++
				}
			}
		}

		return n
	}

	base := inkOf(boxes["tf-control"])

	for _, id := range []string{"tf-box", "tf-slice", "tf-clone", "tf-radial", "tf-color", "tf-own"} {
		lines := htmlFillLines(t, img, boxes[id], 3)
		if len(lines) != len(control) {
			t.Fatalf("%s has %d lines, the control %d", id, len(lines), len(control))
		}

		for i, l := range lines {
			dl := l.left - boxes[id].Min.X - (control[i].left - boxes["tf-control"].Min.X)
			dr := l.right - boxes[id].Min.X - (control[i].right - boxes["tf-control"].Min.X)

			if dl < -1 || dl > 1 || dr < -1 || dr > 1 {
				t.Errorf("%s line %d ends differ from the control by %d and %d px", id, i+1, dl, dr)
			}
		}

		if got := inkOf(boxes[id]); math.Abs(float64(got-base)) > 0.2*float64(base) {
			t.Errorf("%s has %d ink pixels, the control %d", id, got, base)
		}
	}
}

func TestHTMLTextFillModesDiffer(t *testing.T) {
	img, boxes := htmlFillPicture(t)

	ids := []string{"tf-control", "tf-box", "tf-slice", "tf-clone"}
	for i := range ids {
		for j := i + 1; j < len(ids); j++ {
			a, b := boxes[ids[i]], boxes[ids[j]]
			same := true

			for y := 0; y < a.Dy() && same; y++ {
				for x := 0; x < a.Dx(); x++ {
					if img.NRGBAAt(a.Min.X+x, a.Min.Y+y) != img.NRGBAAt(b.Min.X+x, b.Min.Y+y) {
						same = false

						break
					}
				}
			}

			if same {
				t.Errorf("%s and %s are the same picture", ids[i], ids[j])
			}
		}
	}
}

func TestHTMLTextFillRadial(t *testing.T) {
	img, boxes := htmlFillPicture(t)
	box := boxes["tf-radial"]
	mid := image.Rect(box.Min.X+box.Dx()*35/100, box.Min.Y, box.Min.X+box.Dx()*65/100, box.Max.Y)
	edge := image.Rect(box.Min.X, box.Min.Y, box.Min.X+box.Dx()*12/100, box.Max.Y)

	centre, outer := htmlFillInkColor(img, mid), htmlFillInkColor(img, edge)
	if centre[1] < outer[1]+30 {
		t.Errorf("radial centre green %.0f, edge green %.0f: want a yellow middle and a crimson edge", centre[1], outer[1])
	}
}

func TestHTMLTextFillColorPrecedence(t *testing.T) {
	img, boxes := htmlFillPicture(t)

	near := func(got, want [3]float64) bool {
		return math.Abs(got[0]-want[0])+math.Abs(got[1]-want[1])+math.Abs(got[2]-want[2]) < 40
	}

	if got, want := htmlFillInkColor(img, boxes["tf-color"]), [3]float64{0x08, 0x91, 0xb2}; !near(got, want) {
		t.Errorf("fill-color text is %v, want teal %v", got, want)
	}

	if got, want := htmlFillInkColor(img, boxes["tf-own"]), [3]float64{0xbe, 0x12, 0x3c}; !near(got, want) {
		t.Errorf("fill-color beside an own color is %v, want the crimson color %v", got, want)
	}

	if got, want := htmlFillInkColor(img, boxes["tf-control"]), [3]float64{0x33, 0x41, 0x55}; !near(got, want) {
		t.Errorf("control text is %v, want slate %v", got, want)
	}
}

func TestHTMLTextStrokePaint(t *testing.T) {
	img, boxes := htmlFillPicture(t)

	count := func(box image.Rectangle, want [3]float64, tol float64) int {
		n := 0

		for y := box.Min.Y; y < box.Max.Y; y++ {
			for x := box.Min.X; x < box.Max.X; x++ {
				c := img.NRGBAAt(x, y)
				if math.Abs(float64(c.R)-want[0])+math.Abs(float64(c.G)-want[1])+math.Abs(float64(c.B)-want[2]) < tol {
					n++
				}
			}
		}

		return n
	}

	if n := count(boxes["tf-stroke"], [3]float64{0x16, 0xa3, 0x4a}, 40); n < 300 {
		t.Errorf("stroke-color outline has %d green pixels, want an outline", n)
	}

	if n := count(boxes["tf-stroke"], [3]float64{0xe2, 0xe8, 0xf0}, 24); n < 300 {
		t.Errorf("the text fill under the outline has %d pale pixels, want it kept", n)
	}

	// stroke-image with stroke-break:clone: each line's outline runs the whole
	// way from red to blue.
	lines := htmlFillLines(t, img, boxes["tf-stroke-grad"], 9)
	if len(lines) != 4 {
		t.Fatalf("outlined paragraph wrapped into %d lines, want 4", len(lines))
	}

	for i, l := range lines {
		htmlFillWithin(t, "stroke clone line "+string(rune('1'+i))+" start", l.atLeft, 0, 0.25)
		htmlFillWithin(t, "stroke clone line "+string(rune('1'+i))+" end", l.atRight, 1, 0.25)
	}
}

func TestHTMLTextFillBadges(t *testing.T) {
	app := newTestApp(t)

	for _, name := range []string{"fill-image", "stroke-image"} {
		if got := app.rowStatus(name); got != StatusImplemented {
			t.Errorf("rowStatus(%q) = %q, want %q", name, got, StatusImplemented)
		}
	}
}

// TestHTMLTextFillRowPaintsInTheTab renders the whole tab as the window does
// and looks for the row's picture: the demo box is on the page, with gradient
// text inside it.
func TestHTMLTextFillRowPaintsInTheTab(t *testing.T) {
	app := newTestApp(t)

	page, err := app.NewPage(context.Background(), "svg-paint", 1000, 800)
	if err != nil {
		t.Fatal(err)
	}

	data := page.Probe().PNG()
	if dir := os.Getenv("HTMLFILL_DUMP"); dir != "" {
		_ = os.WriteFile(filepath.Join(dir, "svg-paint-tab.png"), data, 0o600) //nolint:gosec // dev-only dump into a directory the developer names
	}

	decoded, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}

	d := page.Probe().Display()
	scale := float64(decoded.Bounds().Dx()) / float64(d.Width)

	var demo image.Rectangle

	for _, b := range d.Boxes {
		if b.ID == "demo-fill-image" {
			demo = image.Rect(int(b.X*scale), int(b.Y*scale), int((b.X+b.W)*scale), int((b.Y+b.H)*scale))
		}
	}

	if demo.Empty() {
		t.Fatal("the fill-image row has no demo box on the tab page")
	}

	gradient := 0

	for y := demo.Min.Y; y < demo.Max.Y; y++ {
		for x := demo.Min.X; x < demo.Max.X; x++ {
			if _, ok := breakGradient(color.NRGBAModel.Convert(decoded.At(x, y)).(color.NRGBA)); ok {
				gradient++
			}
		}
	}

	if gradient < 500 {
		t.Errorf("the demo box holds %d gradient pixels, want painted gradient text", gradient)
	}
}

// htmlFillStripe returns the index of the fill-stripes band a color is closest
// to, or -1 when it is not near any of them.
func htmlFillStripe(c [3]float64) int {
	best, bestDist := -1, 60.0

	for i, band := range fillStripeColors {
		d := math.Abs(c[0]-float64(band.R)) + math.Abs(c[1]-float64(band.G)) + math.Abs(c[2]-float64(band.B))
		if d < bestDist {
			best, bestDist = i, d
		}
	}

	return best
}

// htmlFillEndsStripes reads the stripe under the first and the last stretch of
// ink of one wrapped line.
func htmlFillEndsStripes(img *image.NRGBA, line htmlFillLine) (first, last int) {
	span := max(line.right-line.left, 8)
	cut := max(span*12/100, 4)

	head := image.Rect(line.left, line.y0, line.left+cut, line.y1)
	tail := image.Rect(line.right-cut, line.y0, line.right+1, line.y1)

	return htmlFillStripe(htmlFillInkColor(img, head)), htmlFillStripe(htmlFillInkColor(img, tail))
}

// TestHTMLTextFillColorImage: a plain color fill-image is flat, like
// fill-color, and keeps the glyphs of the control.
func TestHTMLTextFillColorImage(t *testing.T) {
	img, boxes := htmlFillPicture(t)

	if got, want := htmlFillInkColor(img, boxes["tf-color-image"]), [3]float64{0xef, 0x44, 0x44}; math.Abs(got[0]-want[0])+math.Abs(got[1]-want[1])+math.Abs(got[2]-want[2]) > 40 {
		t.Errorf("fill-image:#ef4444 text is %v, want red %v", got, want)
	}

	control := htmlFillLines(t, img, boxes["tf-control"], 3)
	lines := htmlFillLines(t, img, boxes["tf-color-image"], 3)

	if len(lines) != len(control) {
		t.Fatalf("color fill-image has %d lines, the control %d", len(lines), len(control))
	}

	for i, l := range lines {
		for _, d := range []int{
			l.left - boxes["tf-color-image"].Min.X - (control[i].left - boxes["tf-control"].Min.X),
			l.right - boxes["tf-color-image"].Min.X - (control[i].right - boxes["tf-control"].Min.X),
		} {
			if d < -1 || d > 1 {
				t.Errorf("color fill-image line %d ends differ from the control by %d px", i+1, d)
			}
		}
	}
}

// TestHTMLTextFillURLImage reads the four-band image off the picture: with
// bounding-box the bands run over the widest line, with clone every line has
// all four, left to right.
func TestHTMLTextFillURLImage(t *testing.T) {
	img, boxes := htmlFillPicture(t)

	boxed := htmlFillLines(t, img, boxes["tf-url"], 3)
	if len(boxed) != 4 {
		t.Fatalf("url() paragraph wrapped into %d lines, want 4", len(boxed))
	}

	widest := 0

	for i, l := range boxed {
		if l.right-l.left > boxed[widest].right-boxed[widest].left {
			widest = i
		}
	}

	if first, last := htmlFillEndsStripes(img, boxed[widest]); first != 0 || last != 3 {
		t.Errorf("bounding-box widest line starts in band %d and ends in band %d, want amber (0) to cyan (3)", first, last)
	}

	// The short last line stops before the widest line does, so it never
	// reaches the cyan end of the one image.
	if _, last := htmlFillEndsStripes(img, boxed[len(boxed)-1]); last >= 3 {
		t.Errorf("bounding-box short last line ends in band %d, want an earlier band than cyan", last)
	}

	for i, l := range htmlFillLines(t, img, boxes["tf-url-clone"], 3) {
		if first, last := htmlFillEndsStripes(img, l); first != 0 || last != 3 {
			t.Errorf("clone line %d starts in band %d and ends in band %d, want amber (0) to cyan (3)", i+1, first, last)
		}
	}
}

// TestHTMLTextFillShadowKeepsOneGradient: a text-shadow does not split the
// gradient group, so the shadowed paragraph takes the gradient the plain
// bounding-box paragraph does, line by line, and the shadow stays slate.
func TestHTMLTextFillShadowKeepsOneGradient(t *testing.T) {
	img, boxes := htmlFillPicture(t)

	plain := htmlFillLines(t, img, boxes["tf-box"], 9)
	shadowed := htmlFillLines(t, img, boxes["tf-shadow"], 9)

	if len(shadowed) != len(plain) {
		t.Fatalf("shadowed paragraph has %d lines, the plain one %d", len(shadowed), len(plain))
	}

	// The shadow sits 3px right and down, so the ink ends move a little; the
	// gradient the glyphs show must not, and a split group would send every
	// line, the short last one too, the whole way to blue.
	for i := range plain {
		htmlFillWithin(t, "shadowed line "+string(rune('1'+i))+" start", shadowed[i].atLeft, plain[i].atLeft, 0.2)
		htmlFillWithin(t, "shadowed line "+string(rune('1'+i))+" end", shadowed[i].atRight, plain[i].atRight, 0.2)
	}

	if last := shadowed[len(shadowed)-1]; last.atRight > 0.5 {
		t.Errorf("shadowed short last line reaches gradient position %.2f, want it near the red end", last.atRight)
	}

	slate, box := 0, boxes["tf-shadow"]

	for y := box.Min.Y; y < box.Max.Y; y++ {
		for x := box.Min.X; x < box.Max.X; x++ {
			c := img.NRGBAAt(x, y)
			if math.Abs(float64(c.R)-0x94)+math.Abs(float64(c.G)-0xa3)+math.Abs(float64(c.B)-0xb8) < 24 {
				slate++
			}
		}
	}

	if slate < 300 {
		t.Errorf("the shadowed paragraph has %d slate shadow pixels, want a flat shadow", slate)
	}
}

// htmlFillSolidInk is the mean color of the solid ink of a box over a backdrop
// of one color: the quarter of the pixels farthest from it. A box with no pixel
// that far from the backdrop gives -1 channels.
func htmlFillSolidInk(img *image.NRGBA, box image.Rectangle, backdrop [3]float64) [3]float64 {
	type pixel struct {
		c    [3]float64
		dist float64
	}

	var ink []pixel

	for y := box.Min.Y; y < box.Max.Y; y++ {
		for x := box.Min.X; x < box.Max.X; x++ {
			c := img.NRGBAAt(x, y)
			got := [3]float64{float64(c.R), float64(c.G), float64(c.B)}
			dist := math.Abs(got[0]-backdrop[0]) + math.Abs(got[1]-backdrop[1]) + math.Abs(got[2]-backdrop[2])

			if dist > 60 {
				ink = append(ink, pixel{got, dist})
			}
		}
	}

	if len(ink) == 0 {
		return [3]float64{-1, -1, -1}
	}

	sort.Slice(ink, func(a, b int) bool { return ink[a].dist > ink[b].dist })

	top := ink[:max(1, len(ink)/4)]

	var sum [3]float64

	for _, p := range top {
		sum[0] += p.c[0]
		sum[1] += p.c[1]
		sum[2] += p.c[2]
	}

	n := float64(len(top))

	return [3]float64{sum[0] / n, sum[1] / n, sum[2] / n}
}

var htmlFillBGRGB = [3]float64{0xf8, 0xfa, 0xfc}

// htmlFillWindow is the ink color of the columns [x0, x1) and rows [y0, y1) of
// a paragraph box, in CSS px from its top-left corner.
func htmlFillWindow(img *image.NRGBA, box image.Rectangle, x0, x1, y0, y1 int) [3]float64 {
	scale := float64(box.Dx()) / htmlFillW

	win := image.Rect(
		box.Min.X+int(float64(x0)*scale), box.Min.Y+int(float64(y0)*scale),
		box.Min.X+int(float64(x1)*scale), box.Min.Y+int(float64(y1)*scale),
	)

	return htmlFillSolidInk(img, win.Intersect(box), htmlFillBGRGB)
}

// htmlFillSlate is the color the no-repeat, cover and contain cells keep where
// the image does not reach.
var htmlFillSlate = [3]float64{0x33, 0x41, 0x55}

func htmlFillIsColor(got, want [3]float64) bool {
	return math.Abs(got[0]-want[0])+math.Abs(got[1]-want[1])+math.Abs(got[2]-want[2]) < 45
}

// TestHTMLTextFillTileRepeat: fill-size:32px 16px with fill-repeat:repeat
// restarts the four 8px bands every 32px, so the band under a column follows
// the column across the whole width of every line.
func TestHTMLTextFillTileRepeat(t *testing.T) {
	img, boxes := htmlFillPicture(t)
	box := boxes["tf-tile"]

	for col := range 6 {
		got := htmlFillWindow(img, box, col*8+2, col*8+6, 0, 120)
		if band := htmlFillStripe(got); band != col%4 {
			t.Errorf("column %d (%d px from the left): band %d (color %v), want band %d", col, col*8, band, got, col%4)
		}
	}

	// The same paragraph with the image stretched shows each band once over
	// the widest line: the tiling is what repeats it.
	stretched := htmlFillWindow(img, boxes["tf-url"], 2, 6, 0, 120)
	again := htmlFillWindow(img, boxes["tf-url"], 8*8+2, 8*8+6, 0, 120)

	if htmlFillStripe(stretched) == htmlFillStripe(again) && htmlFillStripe(stretched) >= 0 {
		t.Errorf("the stretched control shows band %d at 2px and at 66px, want different bands", htmlFillStripe(again))
	}
}

// TestHTMLTextFillNoRepeatPosition: one 100px by 30px tile at 20px, 30px shows
// the four 25px bands across the second line, and every other glyph keeps the
// slate color of the element.
func TestHTMLTextFillNoRepeatPosition(t *testing.T) {
	img, boxes := htmlFillPicture(t)
	box := boxes["tf-norepeat"]

	// Rows 40 to 56 are the body of the second line, inside the tile.
	for band := range 4 {
		x0 := 20 + band*25
		got := htmlFillWindow(img, box, x0+3, x0+22, 40, 56)

		if htmlFillStripe(got) != band {
			t.Errorf("tile band %d (x %d..%d): color %v reads as band %d", band, x0, x0+25, got, htmlFillStripe(got))
		}
	}

	for _, probe := range []struct {
		what           string
		x0, x1, y0, y1 int
	}{
		{"first line above the tile", 0, 214, 0, 24},
		{"second line left of the tile", 0, 17, 40, 56},
		{"second line right of the tile", 126, 214, 40, 56},
		{"last line below the tile", 0, 214, 96, 118},
	} {
		if got := htmlFillWindow(img, box, probe.x0, probe.x1, probe.y0, probe.y1); !htmlFillIsColor(got, htmlFillSlate) {
			t.Errorf("%s: ink %v, want the element's slate %v", probe.what, got, htmlFillSlate)
		}
	}
}

// TestHTMLTextFillCoverContain: the 4:1 image at fill-size:cover fills the
// paragraph height, so the paragraph shows only its left bands, 116px wide
// each. At contain the whole image fits the paragraph width, 53px tall, so
// only the top lines show it and the lines below keep the slate color.
func TestHTMLTextFillCoverContain(t *testing.T) {
	img, boxes := htmlFillPicture(t)

	cover := boxes["tf-cover"]
	if got := htmlFillStripe(htmlFillWindow(img, cover, 6, 100, 0, 120)); got != 0 {
		t.Errorf("cover, left of the paragraph: band %d, want amber (0)", got)
	}

	if got := htmlFillStripe(htmlFillWindow(img, cover, 132, 205, 0, 120)); got != 1 {
		t.Errorf("cover, right of the paragraph: band %d, want pink (1)", got)
	}

	// Every line has bands: the image reaches the bottom of the paragraph.
	if got := htmlFillStripe(htmlFillWindow(img, cover, 6, 60, 96, 118)); got != 0 {
		t.Errorf("cover, last line: band %d, want amber (0)", got)
	}

	contain := boxes["tf-contain"]

	// The image fits the width of the widest line, the union box of the
	// paragraph, so a band is a quarter of that line.
	widest := 0

	for _, l := range htmlFillLines(t, img, boxes["tf-control"], 3) {
		widest = max(widest, l.right-l.left)
	}

	for band := range 3 {
		centre := int((float64(band) + 0.5) * float64(widest) / 4)
		if got := htmlFillStripe(htmlFillWindow(img, contain, centre-6, centre+6, 6, 28)); got != band {
			t.Errorf("contain, first line at x %d: band %d, want %d", centre, got, band)
		}
	}

	for _, probe := range []struct {
		what   string
		y0, y1 int
	}{{"third line", 68, 88}, {"last line", 96, 118}} {
		if got := htmlFillWindow(img, contain, 0, 214, probe.y0, probe.y1); !htmlFillIsColor(got, htmlFillSlate) {
			t.Errorf("contain, %s below the image: ink %v, want slate %v", probe.what, got, htmlFillSlate)
		}
	}
}

// TestHTMLTextFillSpaceSeparatedColors: the space-separated forms paint the
// same flat colors as the comma and hex forms.
func TestHTMLTextFillSpaceSeparatedColors(t *testing.T) {
	img, boxes := htmlFillPicture(t)

	if got, want := htmlFillInkColor(img, boxes["tf-rgb-space"]), [3]float64{8, 145, 178}; !htmlFillIsColor(got, want) {
		t.Errorf("fill-color:rgb(8 145 178) text is %v, want teal %v", got, want)
	}

	// The same teal as the hex cell.
	if a, b := htmlFillInkColor(img, boxes["tf-rgb-space"]), htmlFillInkColor(img, boxes["tf-color"]); !htmlFillIsColor(a, b) {
		t.Errorf("rgb(8 145 178) text %v differs from fill-color:#0891b2 text %v", a, b)
	}

	if got, want := htmlFillInkColor(img, boxes["tf-hsl-space"]), [3]float64{124, 58, 237}; !htmlFillIsColor(got, want) {
		t.Errorf("fill-color:hsl(262 83%% 58%%) text is %v, want violet %v", got, want)
	}
}

// TestHTMLTextFillAlphaOverBackdrop: a translucent fill-color lets the green
// box show through the glyphs. Half black over green is dark green, half white
// is pale green; an ignored alpha would paint solid black and solid white.
func TestHTMLTextFillAlphaOverBackdrop(t *testing.T) {
	img, boxes := htmlFillPicture(t)
	green := [3]float64{0x16, 0xa3, 0x4a}

	black := htmlFillSolidInk(img, boxes["tf-alpha-black"], green)
	if want := [3]float64{11, 81, 37}; !htmlFillIsColor(black, want) {
		t.Errorf("rgba(0,0,0,.5) text is %v over green, want about %v", black, want)
	}

	white := htmlFillSolidInk(img, boxes["tf-alpha-white"], green)
	if want := [3]float64{139, 209, 165}; !htmlFillIsColor(white, want) {
		t.Errorf("rgb(255 255 255 / 50%%) text is %v over green, want about %v", white, want)
	}

	// The display list carries the alpha, so the picture is not a painter accident.
	page, err := ownframe.New(ownframe.Config{
		HTML: shapesHead() + `<body style="margin:8px">` + demoHTMLTextFill() + `</body>`, Width: htmlFillPageW, Height: htmlFillPageH,
	})
	if err != nil {
		t.Fatal(err)
	}

	if err = page.Redraw(context.Background()); err != nil {
		t.Fatal(err)
	}

	translucent := 0

	for _, op := range page.Probe().Display().Ops {
		if op.Kind == layout.DisplayOpText && op.Text != "" {
			if o := op.Opacity(); o > 0.49 && o < 0.51 {
				translucent++
			}
		}
	}

	if translucent < 8 {
		t.Errorf("%d text runs have opacity 0.5, want the 8 lines of the two alpha cells", translucent)
	}
}

// TestHTMLTextStrokeAlphaReachesTheDisplay: the engine carries the alpha of a
// stroke color on the op (TextStrokeAlpha), and the software painter draws the
// outline with it: a 25% red outline over a white page is pink, a 100% one red.
func TestHTMLTextStrokeAlphaReachesTheDisplay(t *testing.T) {
	outline := func(alpha string) (float64, *image.NRGBA) {
		t.Helper()

		page, err := ownframe.New(ownframe.Config{
			HTML: `<body style="margin:8px;background:#fff"><p style="margin:0;font-size:40px;color:#fff;` +
				`-webkit-text-stroke-width:3px;stroke-color:rgb(220 38 38 / ` + alpha + `)">outline</p></body>`,
			Width: 300, Height: 100,
		})
		if err != nil {
			t.Fatal(err)
		}

		if err = page.Redraw(context.Background()); err != nil {
			t.Fatal(err)
		}

		got := 0.0

		for _, op := range page.Probe().Display().Ops {
			if op.Kind == layout.DisplayOpText && op.Text != "" {
				got = op.TextStrokeAlpha()

				if _, c, ok := op.TextStroke(); !ok || math.Abs(c[0]-220.0/255) > 0.01 {
					t.Errorf("outline color %v ok=%v, want the red of rgb(220 38 38)", c, ok)
				}
			}
		}

		img, err := png.Decode(bytes.NewReader(page.Probe().PNG()))
		if err != nil {
			t.Fatal(err)
		}

		out := image.NewNRGBA(img.Bounds())
		draw.Draw(out, out.Bounds(), img, img.Bounds().Min, draw.Src)

		return got, out
	}

	// reddest is the strongest red any pixel of the picture reaches, as the
	// distance of green from white: opaque red is far from white, 25% red close.
	reddest := func(img *image.NRGBA) int {
		best := 0

		for y := img.Bounds().Min.Y; y < img.Bounds().Max.Y; y++ {
			for x := img.Bounds().Min.X; x < img.Bounds().Max.X; x++ {
				c := img.NRGBAAt(x, y)
				if int(c.R) > 200 && 255-int(c.G) > best {
					best = 255 - int(c.G)
				}
			}
		}

		return best
	}

	faint, faintImg := outline("25%")
	if faint < 0.24 || faint > 0.26 {
		t.Errorf("outline alpha %.3f, want 0.25", faint)
	}

	solid, solidImg := outline("100%")
	if solid != 1 {
		t.Errorf("outline alpha %.3f, want 1", solid)
	}

	weak, strong := reddest(faintImg), reddest(solidImg)
	if strong < 150 {
		t.Fatalf("the opaque outline reaches only %d of red, the test cannot tell the difference", strong)
	}

	if weak > strong/2 {
		t.Errorf("a 25%% outline is as red as an opaque one (%d against %d): the painter ignores the stroke alpha", weak, strong)
	}
}
