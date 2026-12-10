package springs

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/png"
	"math"
	"testing"
	"time"

	"github.com/chinmay-sawant/ownframe"
)

// shot decodes the page's current picture.
func shot(t *testing.T, a *App) image.Image {
	t.Helper()
	img, err := png.Decode(bytes.NewReader(a.Page().Probe().PNG()))
	if err != nil {
		t.Fatal(err)
	}

	return img
}

// at reads the picture at a point in CSS pixels, whatever the picture's scale.
func at(img image.Image, x, y float64) color.RGBA {
	k := float64(img.Bounds().Dx()) / float64(DefaultWidth)
	// The page paints an opaque background, so premultiplied and plain agree.
	c, _ := color.RGBAModel.Convert(img.At(int(x*k), int(y*k))).(color.RGBA)

	return color.RGBA{R: c.R, G: c.G, B: c.B, A: 0xff}
}

func nearRGB(a, b color.RGBA, tol int) bool {
	d := func(x, y uint8) int { return int(math.Abs(float64(x) - float64(y))) }

	return d(a.R, b.R) <= tol && d(a.G, b.G) <= tol && d(a.B, b.B) <= tol
}

// countNear counts the pixels of a box that are within tol of c.
func countNear(img image.Image, x, y, w, h float64, c color.RGBA, tol int) int {
	n := 0
	for py := y; py < y+h; py++ {
		for px := x; px < x+w; px++ {
			if nearRGB(at(img, px, py), c, tol) {
				n++
			}
		}
	}

	return n
}

// The Color lane's chip changes in the picture, not only in the ops: its fill,
// its border and its text each end on the tint, and a second click puts the
// declared colors back.
func TestColorLanePicturePaintsTheTintAndTheDeclaredColors(t *testing.T) {
	a := newApp(t)
	chip, ok := a.Page().BoxByID("tint")
	if !ok {
		t.Fatal("no tint chip")
	}
	blue := color.RGBA{R: 0x25, G: 0x63, B: 0xeb, A: 0xff}
	white := color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
	amber := color.RGBA{R: fillR, G: fillG, B: fillB, A: opaque}
	ink := color.RGBA{R: inkR, G: inkG, B: inkB, A: opaque}
	edge := color.RGBA{R: borderR, G: borderG, B: borderB, A: opaque}
	// A pixel of plain fill, away from the text and the border.
	fillX, fillY := chip.X+6, chip.Y+chip.H/2
	// A pixel on the 2 px border, which is part of the box.
	edgeX, edgeY := chip.X+chip.W/2, chip.Y+0.5

	img := shot(t, a)
	if !nearRGB(at(img, fillX, fillY), blue, 6) {
		t.Fatalf("declared fill = %v, want blue %v", at(img, fillX, fillY), blue)
	}
	if countNear(img, chip.X, chip.Y, chip.W, chip.H, white, 40) == 0 {
		t.Fatal("the declared text should be white")
	}

	click(t, a, "lane-tint")
	now := settle(t, a, time.Unix(1, 0))
	img = shot(t, a)
	if got := at(img, fillX, fillY); !nearRGB(got, amber, 6) {
		t.Errorf("fill = %v, want amber %v", got, amber)
	}
	if got := at(img, edgeX, edgeY); !nearRGB(got, edge, 12) {
		t.Errorf("border = %v, want %v", got, edge)
	}
	if countNear(img, chip.X, chip.Y, chip.W, chip.H, ink, 40) == 0 {
		t.Error("no dark text pixel: the text did not take the tint")
	}
	if n := countNear(img, chip.X, chip.Y, chip.W, chip.H, white, 8); n != 0 {
		t.Errorf("%d white pixels left in the chip, want none", n)
	}

	click(t, a, "tint")
	settle(t, a, now)
	img = shot(t, a)
	if got := at(img, fillX, fillY); !nearRGB(got, blue, 6) {
		t.Errorf("fill after restoring = %v, want blue %v", got, blue)
	}
	if countNear(img, chip.X, chip.Y, chip.W, chip.H, white, 40) == 0 {
		t.Error("the text did not go back to white")
	}
}

// A skewed bar leans: its top edge moves left of where it was laid out and its
// bottom edge moves right, so a corner the bar covered is bare lane afterward.
func TestSkewLanePictureLeansTheBar(t *testing.T) {
	a := newApp(t)
	bar, ok := a.Page().BoxByID("lean")
	if !ok {
		t.Fatal("no lean bar")
	}
	paint := color.RGBA{R: 0x03, G: 0x69, B: 0xa1, A: 0xff}
	topLeft := func(img image.Image) color.RGBA { return at(img, bar.X-3, bar.Y+1.5) }
	bottomLeft := func(img image.Image) color.RGBA { return at(img, bar.X+1.5, bar.Y+bar.H-1.5) }

	img := shot(t, a)
	if nearRGB(topLeft(img), paint, 6) || !nearRGB(bottomLeft(img), paint, 6) {
		t.Fatalf("declared bar: top-left %v, bottom-left %v", topLeft(img), bottomLeft(img))
	}
	click(t, a, "lane-lean")
	now := settle(t, a, time.Unix(1, 0))
	img = shot(t, a)
	if !nearRGB(topLeft(img), paint, 6) {
		t.Errorf("skewed top-left = %v, want the bar %v to lean over it", topLeft(img), paint)
	}
	if nearRGB(bottomLeft(img), paint, 6) {
		t.Errorf("skewed bottom-left = %v, want it bare: the bottom edge moved right", bottomLeft(img))
	}
	click(t, a, "lean")
	settle(t, a, now)
	img = shot(t, a)
	if nearRGB(topLeft(img), paint, 6) || !nearRGB(bottomLeft(img), paint, 6) {
		t.Errorf("after returning: top-left %v, bottom-left %v, want the declared bar", topLeft(img), bottomLeft(img))
	}
}

// The CSS skew lane shears the same bar as the Skew spring lane, so its
// picture must match: once the keyframes have run, the bar's top-left corner
// leans over bare lane and its bottom-left corner is bare.
func TestCSSSkewLanePictureLeansTheBar(t *testing.T) {
	a := newApp(t)
	bar, ok := a.Page().BoxByID("css-lean")
	if !ok {
		t.Fatal("no css lean bar")
	}
	paint := color.RGBA{R: 0x03, G: 0x69, B: 0xa1, A: 0xff}
	topLeft := func(img image.Image) color.RGBA { return at(img, bar.X-3, bar.Y+1.5) }
	bottomLeft := func(img image.Image) color.RGBA { return at(img, bar.X+1.5, bar.Y+bar.H-1.5) }

	img := shot(t, a)
	if nearRGB(topLeft(img), paint, 6) || !nearRGB(bottomLeft(img), paint, 6) {
		t.Fatalf("declared bar: top-left %v, bottom-left %v", topLeft(img), bottomLeft(img))
	}
	click(t, a, "css-lane-lean")
	time.Sleep(1200 * time.Millisecond)
	if err := a.Page().Testing().Tick(context.Background()); err != nil {
		t.Fatal(err)
	}
	img = shot(t, a)
	if !nearRGB(topLeft(img), paint, 6) || nearRGB(bottomLeft(img), paint, 6) {
		t.Errorf("after the animation: top-left %v, bottom-left %v, want a leaning bar", topLeft(img), bottomLeft(img))
	}
}

func TestPlayStartsLanesAndRejectsUnknownNames(t *testing.T) {
	a := newApp(t)
	if err := a.Play("lean", "nope"); err == nil || a.Springs().Active() {
		t.Fatalf("an unknown lane must start nothing: err=%v active=%v", err, a.Springs().Active())
	}
	if err := a.Play("lean", "tint"); err != nil {
		t.Fatal(err)
	}
	settle(t, a, time.Unix(1, 0))
	if got := a.Springs().Value("lean", ownframe.SpringSkewX); math.Abs(got-leanDegrees) > 0.1 {
		t.Fatalf("lean skew = %v, want %v", got, leanDegrees)
	}
	for _, n := range Lanes() {
		if showcaseElement("lane-"+n) == "" {
			t.Errorf("lane %q does not map to an element", n)
		}
	}
}

// The Height lane's bar grows over its marker, so the dark floor under it moves
// down in the picture: the pixel the floor covered is bare lane afterward, and
// the pixel just under the grown bar is floor.
func TestHeightLanePictureShowsTheFloorPushedDown(t *testing.T) {
	a := newApp(t)
	floor, ok := a.Page().BoxByID("floor")
	if !ok {
		t.Fatal("no floor")
	}
	ink := color.RGBA{R: 0x1c, G: 0x19, B: 0x15, A: 0xff}
	atFloor := func(img image.Image) color.RGBA { return at(img, floor.X+60, floor.Y+floor.H/2) }
	pushed := func(img image.Image) color.RGBA { return at(img, floor.X+60, floor.Y+heightDelta+floor.H/2) }

	img := shot(t, a)
	if !nearRGB(atFloor(img), ink, 8) || nearRGB(pushed(img), ink, 8) {
		t.Fatalf("declared: floor pixel %v, pushed-down pixel %v", atFloor(img), pushed(img))
	}
	click(t, a, "lane-height")
	tickIdle(t, a)
	img = shot(t, a)
	if nearRGB(atFloor(img), ink, 8) || !nearRGB(pushed(img), ink, 8) {
		t.Errorf("grown: floor pixel %v, pushed-down pixel %v, want the floor moved down", atFloor(img), pushed(img))
	}
	click(t, a, "grow")
	tickIdle(t, a)
	img = shot(t, a)
	if !nearRGB(atFloor(img), ink, 8) || nearRGB(pushed(img), ink, 8) {
		t.Errorf("returned: floor pixel %v, pushed-down pixel %v", atFloor(img), pushed(img))
	}
}

// While a layout spring relays its element out every frame, the rest of the
// page must stay in the picture: the rows above the Height lane do not move, so
// their ink must match the declared page on every tick.
func TestPictureKeepsTheStaticRowsWhileALayoutSpringRuns(t *testing.T) {
	a := newApp(t)
	grow, ok := a.Page().BoxByID("grow")
	if !ok {
		t.Fatal("no grow bar")
	}
	region := func(img image.Image) int {
		n := 0
		for y := 0.0; y < grow.Y-4; y += 2 {
			for x := 0.0; x < DefaultWidth; x += 2 {
				if !nearRGB(at(img, x, y), color.RGBA{R: 0xf6, G: 0xf3, B: 0xee, A: 0xff}, 4) {
					n++
				}
			}
		}

		return n
	}
	want := region(shot(t, a))
	if want == 0 {
		t.Fatal("the rows above the Height lane paint nothing")
	}
	click(t, a, "lane-height")
	for i := 0; a.Springs().Active() || i < 4; i++ {
		if i > 800 {
			t.Fatal("springs never settled")
		}
		time.Sleep(5 * time.Millisecond)
		if err := a.Page().Testing().Tick(context.Background()); err != nil {
			t.Fatal(err)
		}
		if got := region(shot(t, a)); got != want {
			t.Fatalf("tick %d: %d inked samples above the Height lane, want %d: a frame showed the page without its spring poses", i, got, want)
		}
	}
}
