//go:build !js && !android && !ios

package window

import (
	"context"
	"fmt"
	"image"
	"os"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/chinmay-sawant/ownframe/internal/page"
	"github.com/hajimehoshi/ebiten/v2"
)

const (
	fpsLeadIn = 900 * time.Millisecond // shader and glyph warm-up, once per process
	fpsWarmup = 300 * time.Millisecond
	fpsPhase  = 1500 * time.Millisecond
	// fpsTarget is the rate the suite grades against.
	fpsTarget = 144
)

const fpsHeader = "app,scenario,cap,frames,fps,int_p50,int_p95,int_p99,late_pct," +
	"op_mean,update_mean,draw_mean,work_mean,work_p95,work_p99,backend_mean,alloc_kb,gcs,surface,ops,boxes,fallback"

// TestFPSSuite drives one application shape through its interactions in a real
// window on a 1920x1080 monitor. Ebiten allows one RunGame per process, so run
// one shape per process:
//
//	OWNFRAME_FPS_APP=dashboard OWNFRAME_FPS_CAP=-1 go test ./internal/window -run '^TestFPSSuite$' -count=1 -v
//
// OWNFRAME_FPS_CAP is Options.MaxFPS: -1 uncapped (default), 0 the monitor
// rate that Run uses by default, or a positive cap. OWNFRAME_FPS_ONLY selects
// scenarios by name and OWNFRAME_FPS_OUT appends CSV rows to a file.
func TestFPSSuite(t *testing.T) {
	name := os.Getenv("OWNFRAME_FPS_APP")
	if name == "" {
		t.Skip("set OWNFRAME_FPS_APP in a graphics session")
	}
	idx := slices.IndexFunc(fpsApps(), func(a fpsApp) bool { return a.name == name })
	if idx < 0 {
		t.Fatalf("unknown app %q", name)
	}
	app := fpsApps()[idx]
	limit := -1
	if v := os.Getenv("OWNFRAME_FPS_CAP"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil {
			t.Fatal(err)
		}
		limit = n
	}

	var target *ebiten.MonitorType
	for _, m := range ebiten.AppendMonitors(nil) {
		if w, h := m.Size(); w == fpsWidth && h == fpsHeight && m.DeviceScaleFactor() == 1 {
			target = m
		}
	}
	if target == nil && os.Getenv("OWNFRAME_FPS_ANY_MONITOR") == "" {
		t.Fatal("no 1920x1080 monitor at 100% scaling")
	}
	if target != nil {
		ebiten.SetMonitor(target)
	}
	ebiten.SetWindowDecorated(false)
	ebiten.SetWindowPosition(0, 0)
	ebiten.SetWindowSize(fpsWidth, fpsHeight)
	ebiten.SetWindowTitle("OwnFrame FPS suite: " + name)
	setupScreenClear()

	p, model := newFPSPage(t, app)
	only := os.Getenv("OWNFRAME_FPS_ONLY")
	flash := os.Getenv("OWNFRAME_FPS_FLASH") == "1"
	scenarios := slices.DeleteFunc(fpsScenarios(t, app, p, model), func(s fpsScenario) bool {
		return s.headless || s.flashes && !flash || only != "" && !strings.Contains(","+only+",", ","+s.name+",")
	})
	if len(scenarios) == 0 {
		t.Fatalf("%s has no scenario in %q", name, only)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	sh := newShell(ctx, p)
	defer sh.cancel()
	defer sh.renderer.Close()
	game, stop := paceWindow(ctx, sh, Options{MaxFPS: limit, NoIdlePace: true})
	defer stop()

	g := &fpsGame{Game: game, shell: sh, page: p, target: target, scenarios: scenarios, samples: make([]fpsSample, len(scenarios))}
	if os.Getenv("OWNFRAME_FPS_CHECK") == "1" {
		// With ONLY=hover the two hovered boxes may change, otherwise the label.
		ids := []string{"value"}
		if os.Getenv("OWNFRAME_FPS_ONLY") == "hover" {
			ids = app.hover[:]
		}
		g.check = &fpsFlashCheck{}
		for _, id := range ids {
			box, ok := p.BoxByID(id)
			if !ok {
				t.Fatalf("no box %q to check", id)
			}
			g.check.allowed = append(g.check.allowed,
				image.Rect(int(box.X)-4, int(box.Y)-4, int(box.X+box.W)+4, int(box.Y+box.H)+4))
		}
	}
	if err := ebiten.RunGame(g); err != nil {
		t.Fatal(err)
	}
	if c := g.check; c != nil {
		t.Logf("flash check: %d frames, %d changed the expected boxes, %d changed pixels outside them (worst %d, in %v, by up to %d of 255)",
			c.frames, c.inside, c.outside, c.worst, c.where, c.delta)
		if c.inside == 0 || c.outside > 0 {
			t.Errorf("%s: an update must repaint its label and nothing else", name)
		}
	}
	var info ebiten.DebugInfo
	ebiten.ReadDebugInfo(&info)
	monitorHz := 0
	if pace, ok := game.(*paceGame); ok {
		monitorHz = pace.maxFPS
	}
	t.Logf("%s (%s), graphics %v, cap %d, pacer %d Hz", app.name, app.about, info.GraphicsLibrary, limit, monitorHz)

	rows := make([]string, 0, len(scenarios))
	for i := range g.samples {
		s := &g.samples[i]
		if len(s.interval) < 5 {
			t.Errorf("%s/%s drew %d frames", name, scenarios[i].name, len(s.interval))
			continue
		}
		if scenarios[i].changes && s.changed*10 < s.steps*9 {
			t.Errorf("%s/%s changed the page on %d of %d steps", name, scenarios[i].name, s.changed, s.steps)
		}
		rows = append(rows, s.row(name, scenarios[i].name, limit))
	}
	t.Log("\n" + fpsHeader + "\n" + strings.Join(rows, "\n"))
	if path := os.Getenv("OWNFRAME_FPS_OUT"); path != "" {
		f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600) //nolint:gosec // reason: the person who runs the suite names the file.
		if err != nil {
			t.Fatal(err)
		}
		_, err = f.WriteString(strings.Join(rows, "\n") + "\n")
		if cerr := f.Close(); err == nil {
			err = cerr
		}
		if err != nil {
			t.Fatal(err)
		}
	}
}

type fpsSample struct {
	// op is the app's own call, update and draw the shell's, interval the time
	// between two finished Draw calls. What remains of an interval is Ebiten
	// submitting and presenting, the GPU, and the pacer's sleep.
	op, update, draw, work, interval []time.Duration
	steps, changed                   int
	before, after                    runtime.MemStats
	surface                          paintSurface
	ops, boxes                       int
	fallback                         bool
}

type fpsGame struct {
	ebiten.Game
	shell     *shell
	page      *page.Page
	target    *ebiten.MonitorType
	scenarios []fpsScenario
	samples   []fpsSample
	started   time.Duration
	phase     time.Duration
	current   int
	steps     int
	sampling  bool
	drawn     bool
	check     *fpsFlashCheck
	pending   time.Duration
	pendOp    time.Duration
	lastDraw  time.Duration
}

func (g *fpsGame) Update() error {
	now := fpsNow()
	if g.started == 0 {
		g.started = now
	}
	if now-g.started < fpsLeadIn {
		return g.Game.Update()
	}
	if g.phase == 0 {
		g.phase = now
	}
	if now-g.phase > fpsPhase {
		g.finish()
		g.current++
		g.phase, g.steps, g.lastDraw, g.pending, g.pendOp = now, 0, 0, 0, 0
		g.page.ScrollTo(0, 0)
	}
	if g.current >= len(g.scenarios) {
		return ebiten.Termination
	}
	s := &g.samples[g.current]
	if g.target != nil && g.steps == 0 && ebiten.Monitor() != g.target {
		return fmt.Errorf("window left the requested monitor")
	}
	if !g.sampling && now-g.phase > fpsWarmup {
		g.sampling = true
		runtime.ReadMemStats(&s.before)
	}
	// A capped loop can run Update twice before one Draw. Change the page once
	// per drawn frame so both modes do the same work per picture.
	begin := fpsNow()
	if g.steps == 0 || g.drawn {
		g.drawn = false
		gen := g.page.Generation()
		if err := g.scenarios[g.current].step(g.steps); err != nil {
			return fmt.Errorf("%s: %w", g.scenarios[g.current].name, err)
		}
		g.steps++
		s.steps++
		if g.page.Generation() != gen {
			s.changed++
		}
	}
	stepped := fpsNow()
	err := g.Game.Update()
	g.pendOp += stepped - begin
	g.pending += fpsNow() - stepped
	return err
}

func (g *fpsGame) Draw(screen *ebiten.Image) {
	begin := fpsNow()
	g.Game.Draw(screen)
	end := fpsNow()
	g.drawn = true
	if g.check != nil && g.phase != 0 {
		g.check.frame(screen)
	}
	if g.sampling && g.current < len(g.samples) {
		s := &g.samples[g.current]
		if g.lastDraw != 0 {
			s.op = append(s.op, g.pendOp)
			s.update = append(s.update, g.pending)
			s.draw = append(s.draw, end-begin)
			s.work = append(s.work, g.pendOp+g.pending+end-begin)
			s.interval = append(s.interval, end-g.lastDraw)
		}
		g.lastDraw = end
	}
	g.pending, g.pendOp = 0, 0
}

// fpsFlashCheck compares each finished frame with the one before. Use it with
// OWNFRAME_FPS_ONLY=update, where only the label may differ, or with hover, where
// only the two hovered boxes may. Reading pixels stalls the GPU, so timings from a checked run mean nothing.
type fpsFlashCheck struct {
	allowed                        []image.Rectangle
	prev, next                     []byte
	frames, inside, outside, worst int
	// where bounds the unexpected changes, and delta is the largest of them in
	// one color channel.
	where image.Rectangle
	delta int
}

func (c *fpsFlashCheck) frame(screen *ebiten.Image) {
	w, h := screen.Bounds().Dx(), screen.Bounds().Dy()
	if len(c.next) != 4*w*h {
		c.prev, c.next = nil, make([]byte, 4*w*h)
	}
	screen.ReadPixels(c.next)
	if c.prev != nil {
		in, out := 0, 0
		for i := 0; i < len(c.next); i += 4 {
			if c.next[i] == c.prev[i] && c.next[i+1] == c.prev[i+1] && c.next[i+2] == c.prev[i+2] {
				continue
			}
			at := image.Pt(i/4%w, i/4/w)
			if slices.ContainsFunc(c.allowed, at.In) {
				in++
			} else {
				out++
				c.where = c.where.Union(image.Rectangle{Min: at, Max: at.Add(image.Pt(1, 1))})
				for k := range 3 {
					c.delta = max(c.delta, int(c.next[i+k])-int(c.prev[i+k]), int(c.prev[i+k])-int(c.next[i+k]))
				}
			}
		}
		if in > 0 {
			c.inside++
		}
		if out > 0 {
			c.outside++
		}
		c.worst = max(c.worst, out)
	} else {
		c.prev = make([]byte, len(c.next))
	}
	c.frames++
	c.prev, c.next = c.next, c.prev
}

// finish records what the phase that just ended looked like.
func (g *fpsGame) finish() {
	s := &g.samples[g.current]
	runtime.ReadMemStats(&s.after)
	g.sampling = false
	s.surface, s.fallback = g.shell.surface, g.shell.fallback
	if d := g.page.Display(); d != nil {
		s.ops, s.boxes = len(d.Ops), len(d.Boxes)
	}
}

func (s *fpsSample) row(app, scenario string, limit int) string {
	var total time.Duration
	late := 0
	for _, v := range s.interval {
		total += v
		// Half a frame past the slot means a 144 Hz display repeated a picture.
		if v > time.Second/fpsTarget*3/2 {
			late++
		}
	}
	n := len(s.interval)
	work := fpsMean(s.work)
	return fmt.Sprintf("%s,%s,%d,%d,%.1f,%s,%s,%s,%.1f,%s,%s,%s,%s,%s,%s,%s,%.0f,%d,%s,%d,%d,%t",
		app, scenario, limit, n, float64(n)/total.Seconds(),
		fpsMS(fpsPct(s.interval, 50)), fpsMS(fpsPct(s.interval, 95)), fpsMS(fpsPct(s.interval, 99)),
		float64(late)*100/float64(n),
		fpsMS(fpsMean(s.op)), fpsMS(fpsMean(s.update)), fpsMS(fpsMean(s.draw)),
		fpsMS(work), fpsMS(fpsPct(s.work, 95)), fpsMS(fpsPct(s.work, 99)),
		fpsMS(total/time.Duration(n)-work),
		float64(s.after.TotalAlloc-s.before.TotalAlloc)/1024/float64(n), s.after.NumGC-s.before.NumGC,
		fpsSurface(s.surface), s.ops, s.boxes, s.fallback)
}

func fpsMS(d time.Duration) string { return strconv.FormatFloat(d.Seconds()*1000, 'f', 2, 64) }

func fpsMean(d []time.Duration) time.Duration {
	var total time.Duration
	for _, v := range d {
		total += v
	}
	return total / time.Duration(max(1, len(d)))
}

func fpsPct(d []time.Duration, p int) time.Duration {
	sorted := slices.Sorted(slices.Values(d))
	return sorted[(len(sorted)-1)*p/100]
}

func fpsSurface(s paintSurface) string {
	switch s {
	case surfaceDirect:
		return "direct"
	case surfaceTiles:
		return "tiles"
	case surfaceViewport:
		return "viewport"
	case surfaceBackdrop:
		return "backdrop"
	case surfaceSticky:
		return "sticky"
	default:
		return fmt.Sprintf("other%d", s)
	}
}

// BenchmarkFPSApps times each interaction's page work without a window, so a
// CPU profile names the stage behind a slow row of TestFPSSuite.
//
//	go test ./internal/window -run '^$' -bench 'FPSApps/editor/innerScroll' -cpuprofile cpu.out
func BenchmarkFPSApps(b *testing.B) {
	for _, app := range fpsApps() {
		b.Run(app.name, func(b *testing.B) {
			p, model := newFPSPage(b, app)
			for _, s := range fpsScenarios(b, app, p, model) {
				if s.name == "scroll" || !s.changes {
					continue // the window owns this work
				}
				b.Run(s.name, func(b *testing.B) {
					p.SetPerf(true)
					var tmpl, style, lay, other time.Duration
					b.ReportAllocs()
					redraws := p.Stats().Redraws
					b.ResetTimer()
					for i := range b.N {
						if err := s.step(i); err != nil {
							b.Fatal(err)
						}
						st := p.Stats()
						if st.Redraws != redraws {
							redraws = st.Redraws
							tmpl += st.LastTemplate
							style += st.StyleTime
							lay += st.LayoutTime
							other += st.OtherTime
						}
					}
					b.StopTimer()
					per := func(d time.Duration) float64 { return float64(d.Microseconds()) / float64(b.N) }
					b.ReportMetric(per(tmpl), "template-us")
					b.ReportMetric(per(style), "style-us")
					b.ReportMetric(per(lay), "layout-us")
					b.ReportMetric(per(other), "other-us")
				})
			}
		})
	}
}
