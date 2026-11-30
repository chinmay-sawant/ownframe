package bench

import (
	"context"
	"fmt"
	"log"
	"math"
	"time"

	"github.com/chinmay-sawant/blinkless/layout"
	"github.com/chinmay-sawant/ownframe"
	"github.com/hajimehoshi/ebiten/v2"
)

// Timing of the readout and of -auto.
const (
	readoutEvery = 250 * time.Millisecond
	warmup       = 1500 * time.Millisecond
	minSeconds   = 2
	msPerSecond  = 1000
)

// Animation constants. The scene matches the benchmark in plans/v0.0.13.
const (
	timeScale    = 2.0 // scene seconds per wall second
	breatheDepth = 0.04
	breatheRate  = 0.5
	barFloor     = 0.35
	barSpan      = 0.65
	barPhase     = 0.3
	orbSpeed     = 0.4
	ringBase     = 80.0
	ringSpan     = 140.0
	ringSteps    = 4.0
	ringKinds    = 5
	orbFlatten   = 0.5
	orbLift      = 90.0
	halfSize     = 2.0
	fullTurn     = 2 * math.Pi
)

// shape is one animated display op with its first geometry, in points.
type shape struct {
	op         *ownframe.DisplayOp
	x, y, w, h float64
	cx, cy     float64
	baseline   float64
	cardIndex  int
}

// modeStats accumulates frame-rate samples for one painter.
type modeStats struct {
	sum     float64
	samples int
}

func (m modeStats) average() float64 {
	if m.samples == 0 {
		return 0
	}

	return m.sum / float64(m.samples)
}

// App is the benchmark window.
type App struct {
	page     *ownframe.Page
	reported bool
	scale    int
	elements int
	start    time.Time

	auto    bool
	seconds int
	phase   time.Time

	batched bool
	stats   [2]modeStats // 0 legacy, 1 batched

	bound   uint64
	cards   []shape
	bars    []shape
	orbs    []shape
	mode    *ownframe.DisplayOp
	fps     *ownframe.DisplayOp
	ms      *ownframe.DisplayOp
	count   *ownframe.DisplayOp
	result  *ownframe.DisplayOp
	readout time.Time
}

// New builds the benchmark page. elements is 240, 1200 or 2400; auto runs both
// painters in turn and reports the averages.
func New(elements int, auto bool, seconds int, batched bool) (*App, error) {
	scale := scaleFor(elements)
	page, err := ownframe.NewWithOptions(ownframe.Config{
		Title: "GPU batch benchmark", HTML: buildHTML(scale),
		Width: sceneWidth, Height: sceneHeight, MinWidth: sceneWidth, MinHeight: sceneHeight,
	}, ownframe.WithPerf(true))
	if err != nil {
		return nil, err
	}

	a := &App{
		page: page, scale: scale, auto: auto, seconds: max(seconds, minSeconds), batched: batched,
		elements: cardCount + (barsPerScale+orbsPerScale)*scale,
		start:    time.Now(), phase: time.Now(),
	}
	page.Window().SetGPUBatching(batched)
	page.Handle(ownframe.Handlers{Click: a.onClick, KeyDown: a.onKey})
	page.SetTick(a.tick)
	page.SetData(struct{}{})

	return a, nil
}

func (a *App) onClick(_ context.Context, box ownframe.Box) error {
	// -auto owns the mode: a manual switch would mix both painters into one
	// average and leave the other with too few samples.
	if a.auto {
		return nil
	}
	if box.ID == "mode" || box.ID == "modeText" {
		a.toggle()
	}

	return nil
}

func (a *App) onKey(_ context.Context, key string) error {
	if a.auto {
		return nil
	}
	if key == "b" {
		a.toggle()
	}

	return nil
}

// toggle switches the painter and restarts the sampling window.
func (a *App) toggle() {
	a.batched = !a.batched
	a.page.Window().SetGPUBatching(a.batched)
	a.phase = time.Now()
	a.setMode()
}

func (a *App) setMode() {
	if a.mode == nil {
		return
	}
	if a.batched {
		a.mode.Text = "Mode: batched GPU (B to switch)"
	} else {
		a.mode.Text = "Mode: legacy per-op (B to switch)"
	}
}

// bind finds the animated ops again after a redraw replaced the display list.
func (a *App) bind(d *ownframe.Display) {
	ids := make(map[uint64]*ownframe.DisplayOp, len(d.Ops))
	for i := range d.Ops {
		ids[d.Ops[i].ID] = &d.Ops[i]
	}

	a.cards, a.bars, a.orbs = a.cards[:0], a.bars[:0], a.orbs[:0]
	for _, box := range a.page.Boxes() {
		switch {
		case hasPrefix(box.ID, "card-"):
			index := atoi(box.ID[len("card-"):])
			for _, id := range box.OperationIDs {
				if op := ids[id]; op != nil && isShape(op) {
					a.cards = append(a.cards, newShape(op, index))
				}
			}
		case hasPrefix(box.ID, "bar-"):
			a.bars = append(a.bars, a.shapesOf(ids, box, atoi(box.ID[len("bar-"):]))...)
		case hasPrefix(box.ID, "orb-"):
			a.orbs = append(a.orbs, a.shapesOf(ids, box, atoi(box.ID[len("orb-"):]))...)
		case box.ID == "modeText":
			a.mode = ownframe.Text(d, box)
		case box.ID == "fps":
			a.fps = ownframe.Text(d, box)
		case box.ID == "ms":
			a.ms = ownframe.Text(d, box)
		case box.ID == "count":
			a.count = ownframe.Text(d, box)
		case box.ID == "result":
			a.result = ownframe.Text(d, box)
		}
	}
	if a.count != nil {
		a.count.Text = fmt.Sprintf("%d animated elements", a.elements)
	}
	a.setMode()
	a.bound = a.page.Probe().Generation()
}

func (a *App) shapesOf(ids map[uint64]*ownframe.DisplayOp, box ownframe.Box, index int) []shape {
	var out []shape
	for _, id := range box.OperationIDs {
		if op := ids[id]; op != nil && isShape(op) {
			out = append(out, newShape(op, index))
		}
	}

	return out
}

func isShape(op *ownframe.DisplayOp) bool {
	return op.Kind == layout.DisplayOpFillRect || op.Kind == layout.DisplayOpStrokeRect
}

func newShape(op *ownframe.DisplayOp, index int) shape {
	s := shape{op: op, x: op.X, y: op.Y, w: op.W, h: op.H, cardIndex: index}
	s.cx, s.cy = op.X+op.W/halfSize, op.Y+op.H/halfSize
	s.baseline = op.Y + op.H

	return s
}

// tick moves every shape in place, so a frame needs no layout and no redraw.
func (a *App) tick(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	d := a.page.Probe().Display()
	if d == nil {
		return nil
	}
	if a.page.Probe().Generation() != a.bound {
		a.bind(d)
	}

	t := time.Since(a.start).Seconds() * timeScale
	ppt := d.PointsPerPixel
	for i := range a.cards {
		s := &a.cards[i]
		f := 1 + breatheDepth*math.Sin(t*breatheRate+float64(s.cardIndex))
		s.op.W, s.op.H = s.w*f, s.h*f
		s.op.X, s.op.Y = s.cx-s.w*f/halfSize, s.cy-s.h*f/halfSize
	}
	for i := range a.bars {
		s := &a.bars[i]
		f := barFloor + barSpan*math.Abs(math.Sin(t+float64(s.cardIndex)*barPhase))
		s.op.H = s.h * f
		s.op.Y = s.baseline - s.h*f
	}
	orbs := float64(max(len(a.orbs), 1))
	for i := range a.orbs {
		s := &a.orbs[i]
		angle := t*orbSpeed + float64(s.cardIndex)*fullTurn/orbs
		ring := (ringBase + ringSpan*float64(s.cardIndex%ringKinds)/ringSteps) * ppt
		s.op.X = s.x + ring*math.Cos(angle)
		s.op.Y = s.y + ring*orbFlatten*math.Sin(angle) - orbLift*ppt
	}

	a.readoutAndAuto()

	return nil
}

// readoutAndAuto refreshes the header and runs the -auto sequence.
func (a *App) readoutAndAuto() {
	now := time.Now()
	if now.Sub(a.readout) < readoutEvery {
		return
	}
	a.readout = now

	fps := ebiten.ActualFPS()
	if a.fps != nil {
		a.fps.Text = fmt.Sprintf("%.0f FPS", fps)
	}
	if a.ms != nil && fps > 0 {
		a.ms.Text = fmt.Sprintf("%.2f ms per frame", msPerSecond/fps)
	}

	if now.Sub(a.phase) > warmup {
		i := 0
		if a.batched {
			i = 1
		}
		a.stats[i].sum += fps
		a.stats[i].samples++
	}
	a.showResult()

	if a.auto && now.Sub(a.phase) > time.Duration(a.seconds)*time.Second {
		a.autoStep()
	}
}

func (a *App) showResult() {
	if a.result == nil || a.stats[0].samples == 0 || a.stats[1].samples == 0 {
		return
	}
	legacy, batched := a.stats[0].average(), a.stats[1].average()
	a.result.Text = fmt.Sprintf("Average: legacy %.0f FPS, batched %.0f FPS, %.1fx", legacy, batched, batched/legacy)
}

// autoStep switches mode, and closes the window after both modes ran.
func (a *App) autoStep() {
	if a.stats[0].samples > 0 && a.stats[1].samples > 0 {
		a.Report()
		a.page.Window().Close()

		return
	}
	a.toggle()
}

// Page is the page to run in a window or bind to a phone.
func (a *App) Page() *ownframe.Page { return a.page }

// Report logs the averages the window collected, once.
func (a *App) Report() {
	if a.reported {
		return
	}
	legacy, batched := a.stats[0], a.stats[1]
	if legacy.samples == 0 && batched.samples == 0 {
		return
	}
	a.reported = true
	log.Printf("elements=%d legacy=%.1f FPS (%d samples) batched=%.1f FPS (%d samples)",
		a.elements, legacy.average(), legacy.samples, batched.average(), batched.samples)
	if legacy.samples > 0 && batched.samples > 0 {
		log.Printf("batched is %.1fx faster", batched.average()/legacy.average())
	}
}
