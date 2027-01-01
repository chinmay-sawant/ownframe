//go:build !js && !android && !ios

package window

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"math/rand/v2"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/chinmay-sawant/ownframe/internal/page"
	"github.com/chinmay-sawant/skialess/ebiten/replay"
	"github.com/hajimehoshi/ebiten/v2"
)

// TestGlassFramesMatchWholePaint changes pages with backdrop filters the way
// an app does and compares every window frame, byte for byte, with the whole
// page painted by a renderer that keeps nothing.
func TestGlassFramesMatchWholePaint(t *testing.T) {
	if os.Getenv("OWNFRAME_FRAME_GPU_TEST") != "1" {
		t.Skip("run make graphics-check for an isolated graphics session")
	}
	g := &glassGame{t: t}
	defer g.close()
	ebiten.SetWindowSize(320, 240)
	if err := ebiten.RunGame(g); err != nil {
		t.Fatal(err)
	}
	if g.steps == 0 {
		t.Fatal("no frame was compared")
	}
}

type glassGame struct {
	t     *testing.T
	ran   bool
	steps int
	page  *page.Page
	shell *shell
}

func (g *glassGame) Layout(int, int) (int, int) { return fpsWidth, fpsHeight }

func (g *glassGame) Draw(*ebiten.Image) {}

func (g *glassGame) show(p *page.Page) {
	g.close()
	g.page, g.shell = p, newShell(context.Background(), p)
}

func (g *glassGame) close() {
	if g.shell != nil {
		g.shell.cancel()
		g.shell.renderer.Close()
	}
}

func (g *glassGame) Update() error {
	if g.ran {
		return ebiten.Termination
	}
	g.ran = true
	g.suite()
	g.random(glassPage, surfaceBackdrop)
	// A frosted bar that sticks to the top while the page scrolls below it.
	g.random(strings.Replace(glassPage, `<body>`, `<body><div class="pane" style="position:sticky;top:0;z-index:5">bar</div>`, 1), surfaceSticky)
	return nil
}

// suite runs the glass page of the FPS suite and logs what each change costs.
func (g *glassGame) suite() {
	apps := fpsApps()
	app := apps[slices.IndexFunc(apps, func(a fpsApp) bool { return a.name == "glass" })]
	p, model := newFPSPage(g.t, app)
	g.show(p)
	dst := ebiten.NewImage(fpsWidth, fpsHeight)
	defer dst.Deallocate()
	for _, s := range fpsScenarios(g.t, app, p, model) {
		if s.name == "resize" {
			continue // the page no longer fits dst, and a stretched page has its own surface
		}
		for i := range 5 {
			if err := s.step(i); err != nil {
				g.t.Error(err)
				return
			}
			g.shell.renderer.ResetBackdropStats()
			if !g.compare(dst, s.name, surfaceBackdrop) {
				return
			}
		}
		stats := g.shell.renderer.BackdropStats()
		g.t.Logf("%s: %+v", s.name, stats)
		inside := s.name == "hover" || s.name == "patch" || s.name == "update"
		if inside && (stats.Partial != 1 || stats.Filters != 0) {
			g.t.Errorf("%s inside a pane cost %+v", s.name, stats)
		}
	}
}

type glassModel struct {
	Title, Behind, Over string
	Left, Blur          int
	Dark, Second        bool
}

const glassPage = `<html><head><style>body{margin:0;color:#fff;background:#202040}.page{height:2200px;padding:20px;background:linear-gradient(135deg,#3a1c71,#ffaf7b)}
.dark{background:linear-gradient(135deg,#101418,#304050)}.dot{position:absolute;top:60px;width:80px;height:80px;background:#e04060}
.pane{position:relative;backdrop-filter:blur({{.Blur}}px);background:rgba(255,255,255,.18);border-radius:14px;padding:20px;margin-bottom:16px}
.c{display:inline-block;width:120px;padding:12px;margin:6px;border-radius:8px;background:rgba(20,20,50,.45);box-shadow:0 8px 20px rgba(0,0,0,.35)}.c:hover{background:rgba(90,90,170,.6)}
.fix{position:fixed;right:20px;top:300px;width:200px;height:120px;backdrop-filter:blur(8px);background:rgba(0,0,0,.2)}
</style></head><body><div class="page{{if .Dark}} dark{{end}}"><div class="dot" style="left:{{.Left}}px">{{.Behind}}</div>
<div class="pane"><b id="title">{{.Title}}</b></div>{{if .Second}}<div class="pane"><div class="c" id="c1">one</div><div class="c" id="c2">two</div></div>{{end}}
<p id="over">{{.Over}}</p></div><div class="fix">fixed</div></body></html>`

func (g *glassGame) random(source string, surface paintSurface) {
	p, err := page.New(page.Config{Width: fpsWidth, Height: fpsHeight, HTML: source})
	if err != nil {
		g.t.Error(err)
		return
	}
	ctx := context.Background()
	model := glassModel{Title: "a", Behind: "b", Over: "c", Left: 40, Blur: 16, Second: true}
	p.SetData(model)
	if err = p.Redraw(ctx); err != nil {
		g.t.Error(err)
		return
	}
	g.show(p)
	dst := ebiten.NewImage(fpsWidth, fpsHeight)
	defer dst.Deallocate()
	rng := rand.New(rand.NewPCG(5, 6)) //nolint:gosec // reason: a fixed seed repeats the same page.
	for step := range 90 {
		word, redraw := fmt.Sprintf("v%d", step), true
		what := rng.IntN(13)
		switch what {
		case 0, 1:
			model.Title = word
		case 2, 3, 4:
			err = glassHover(ctx, p, []string{"c1", "c2", ""}[what-2])
			redraw = false
		case 5:
			model.Behind = word
		case 6:
			model.Left = rng.IntN(300)
		case 7:
			model.Over = word
		case 8:
			model.Blur = 4 + rng.IntN(16)
		case 9:
			model.Dark = !model.Dark
		case 10:
			model.Second = !model.Second
		case 11:
			p.ScrollTo(0, rng.IntN(300))
			redraw = false
		default:
			p.ScrollTo(0, 0)
			redraw = false
		}
		if redraw {
			p.SetData(model)
			err = p.Redraw(ctx)
		}
		if err != nil {
			g.t.Error(err)
			return
		}
		if !g.compare(dst, fmt.Sprintf("step %d, change %d", step, what), surface) {
			return
		}
	}
	stats := g.shell.renderer.BackdropStats()
	g.t.Logf("random on the %s surface: %+v", fpsSurface(surface), stats)
	if surface == surfaceBackdrop && stats.Partial < 10 || stats.Full < 10 || stats.Reuses < 10 {
		g.t.Errorf("random changes gave %+v", stats)
	}
}

func (g *glassGame) compare(dst *ebiten.Image, what string, surface paintSurface) bool {
	s := g.shell
	if err := s.syncImage(); err != nil {
		g.t.Error(err)
		return false
	}
	s.scrollX, s.scrollY = g.page.ScrollOffset()
	s.drawContent(dst)
	s.frameCommit()
	// A sticky page at the top of its scroll range needs no projection.
	if s.surface != surface && (surface != surfaceSticky || s.surface != surfaceBackdrop || s.scrollY != 0) {
		g.t.Errorf("%s: surface %v", what, s.surface)
		return false
	}
	var plain replay.Renderer
	defer plain.Close()
	want := ebiten.NewImage(fpsWidth, fpsHeight)
	defer want.Deallocate()
	want.Fill(s.pageBackground())
	display := s.display
	if s.surface == surfaceSticky {
		display = s.stickyDisplay()
	}
	plain.DrawVisiblePinned(want, display, -float64(s.scrollX), -float64(s.scrollY),
		s.viewportPinZ(), -float64(s.redrawX), -float64(s.redrawY))
	gotPix, wantPix := make([]byte, 4*fpsWidth*fpsHeight), make([]byte, 4*fpsWidth*fpsHeight)
	dst.ReadPixels(gotPix)
	want.ReadPixels(wantPix)
	g.steps++
	if bytes.Equal(gotPix, wantPix) {
		return true
	}
	count, where := 0, image.Rectangle{}
	for i := range gotPix {
		if gotPix[i] != wantPix[i] {
			count++
			at := image.Pt(i/4%fpsWidth, i/4/fpsWidth)
			where = where.Union(image.Rectangle{Min: at, Max: at.Add(image.Pt(1, 1))})
		}
	}
	g.t.Errorf("%s: %d bytes differ in %v, %+v", what, count, where, s.renderer.BackdropStats())
	return false
}

// glassHover moves the pointer onto an element, or off every one.
func glassHover(ctx context.Context, p *page.Page, id string) error {
	box, ok := p.BoxByID(id)
	if !ok {
		return p.Hover(ctx, 1, 1)
	}
	return p.Hover(ctx, box.X+box.W/2, box.Y+box.H/2)
}
