package bitmap_test

import (
	"context"
	"fmt"
	"image"
	"image/color"
	"math"
	"testing"

	"github.com/chinmay-sawant/blinkless/layout"
	"github.com/chinmay-sawant/ownframe/internal/bitmap"
	"github.com/chinmay-sawant/ownframe/internal/masking"
	"github.com/chinmay-sawant/ownframe/internal/render"
)

// The software painter draws gradient text through a 3D projection and in
// vertical writing the way the window painter does (the replay tests
// TestGPUTextFillPerspective and TestGPUTextFillVertical compare the two).
// These checks need no graphics session: the run must be as long as its
// matrix says, the gradient must run along the matrix's text axis, and a
// vertical run must read down from the top of its box.

const projectedFillGrad = "fill-image:linear-gradient(90deg,#ef4444,#2563eb);"

// gradientRun returns the first "Gradient" text op of a display list.
func gradientRun(t *testing.T, d *layout.Display) *layout.DisplayOp {
	t.Helper()

	for i := range d.Ops {
		if d.Ops[i].Kind == layout.DisplayOpText && d.Ops[i].Text == "Gradient" {
			return &d.Ops[i]
		}
	}

	t.Fatal("no Gradient text op")

	return nil
}

// fillInk reads the picture: the bounding box of every non-white pixel, the
// span of those pixels along axis, and the correlation between the gradient
// position of the on-gradient ones and their distance along axis.
func fillInk(img image.Image, axis [2]float64) (image.Rectangle, float64, float64) {
	b := img.Bounds()
	lo, hi := math.Inf(1), math.Inf(-1)

	var ink image.Rectangle

	var n, sp, sa, spp, saa, spa float64

	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			c := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
			if int(c.R)+int(c.G)+int(c.B) > 700 {
				continue
			}

			ink = ink.Union(image.Rect(x, y, x+1, y+1))
			along := float64(x)*axis[0] + float64(y)*axis[1]
			lo, hi = math.Min(lo, along), math.Max(hi, along)

			if pos, ok := textFillGrad(c); ok {
				n++
				sp += pos
				sa += along
				spp += pos * pos
				saa += along * along
				spa += pos * along
			}
		}
	}

	corr := 0.0
	if n > 100 {
		corr = (n*spa - sp*sa) / math.Sqrt((n*spp-sp*sp)*(n*saa-sa*sa))
	}

	return ink, hi - lo, corr
}

// TestSoftwarePainterGradientTextPerspective: a run under rotateY is
// foreshortened to the matrix's scale, a run under translateZ grows, and the
// gradient follows the projected axis in both.
func TestSoftwarePainterGradientTextPerspective(t *testing.T) {
	t.Parallel()

	for _, c := range []struct{ name, transform string }{
		{"rotateY(50deg)", "rotateY(50deg)"},
		{"rotateY(35deg) rotateX(25deg)", "rotateY(35deg) rotateX(25deg)"},
		{"translateZ(60px)", "translateZ(60px)"},
		{"perspective(250px) rotateY(45deg)", "perspective(250px) rotateY(45deg)"},
	} {
		persp := "perspective:300px;"
		if c.name[0] == 'p' {
			persp = ""
		}

		page := fmt.Sprintf(`<body style="margin:0;background:#fff"><div style="position:absolute;left:40px;top:20px;`+
			`width:230px;height:90px;%s"><div style="white-space:nowrap;font-size:34px;font-weight:700;%s`+
			`transform:%s">Gradient</div></div></body>`, persp, projectedFillGrad, c.transform)

		d, err := render.DisplayList(context.Background(), page, 320, 130)
		if err != nil {
			t.Fatal(err)
		}

		run := gradientRun(t, d)

		m, ok := masking.TextMatrix(run)
		if !ok {
			t.Fatalf("%s: the run carries no projection", c.name)
		}

		img, err := bitmap.Paint(d)
		if err != nil {
			t.Fatal(err)
		}

		scale := math.Hypot(m.A, m.B)
		axis := [2]float64{m.A / scale, m.B / scale}
		_, extent, corr := fillInk(img, axis)
		want := run.W * 96 / 72 * scale

		if extent < want*0.85 || extent > want*1.12 {
			t.Errorf("%s: ink is %.0f px long along the text axis, want about %.0f (matrix scale %.2f)", c.name, extent, want, scale)
		}

		if corr < 0.8 {
			t.Errorf("%s: gradient correlates %.2f with the projected text axis, want > 0.8", c.name, corr)
		}
	}
}

// TestSoftwarePainterGradientTextVertical: a vertical-rl or vertical-lr run
// reads down from the top of its box, inside it, and its gradient runs down
// the column with the glyphs.
func TestSoftwarePainterGradientTextVertical(t *testing.T) {
	t.Parallel()

	for _, mode := range []string{"vertical-rl", "vertical-lr"} {
		page := fmt.Sprintf(`<body style="margin:0;background:#fff"><div style="position:absolute;left:40px;top:30px;`+
			`width:60px;height:230px;font-size:34px;font-weight:700;writing-mode:%s;%s">Gradient</div></body>`,
			mode, projectedFillGrad)

		d, err := render.DisplayList(context.Background(), page, 200, 290)
		if err != nil {
			t.Fatal(err)
		}

		run := gradientRun(t, d)
		if run.RotateDeg != -90 {
			t.Fatalf("%s: RotateDeg = %v, want -90", mode, run.RotateDeg)
		}

		img, err := bitmap.Paint(d)
		if err != nil {
			t.Fatal(err)
		}

		ink, extent, corr := fillInk(img, [2]float64{0, 1})
		box := image.Rect(40, 30, 100, 260)

		if !ink.In(box.Inset(-8)) {
			t.Errorf("%s: ink %v leaves the box %v", mode, ink, box)
		}

		if want := run.W * 96 / 72; extent < want*0.88 || extent > want*1.12 {
			t.Errorf("%s: ink is %.0f px tall, want about %.0f", mode, extent, want)
		}

		if corr < 0.8 {
			t.Errorf("%s: gradient correlates %.2f with the down-the-page axis, want > 0.8", mode, corr)
		}
	}
}
