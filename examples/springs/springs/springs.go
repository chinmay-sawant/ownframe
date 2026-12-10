// Package springs is the spring motion example: a toggle, two balls with
// different physics, a drawer and a bottom sheet. Each animates an element's
// retained paint with ownframe.Springs, so a click while a panel is moving
// bends the motion instead of restarting it.
package springs

import (
	"context"
	_ "embed"
	"time"

	"github.com/chinmay-sawant/ownframe"
)

//go:embed springs.html
var springsHTML string

const (
	// DefaultWidth and DefaultHeight are the size of a newly opened window.
	DefaultWidth  = 640
	DefaultHeight = 980

	// DefaultBallBounce is the bounce of the bouncy ball.
	DefaultBallBounce = 0.55

	knobTravel   = 24  // CSS pixels the toggle knob moves
	laneTravel   = 250 // CSS pixels a ball moves from left to right
	drawerOffset = 210 // CSS pixels the drawer sits off the right edge
	sheetOffset  = 150 // CSS pixels the sheet sits below the bottom edge
	sheetScale   = 0.96
	springPeriod = 450 * time.Millisecond
	ballPeriod   = 600 * time.Millisecond
	panelBounce  = 0.25
)

// View is the data the template prints.
type View struct {
	Reduce string
	// CSS holds the class of each CSS keyframe lane: "" at rest, then "on" or
	// "off" for the animation that is playing or last played.
	CSS map[string]string
}

// App is the springs screen. Its state is a few booleans; every visible
// change is a spring target.
type App struct {
	page    *ownframe.Page
	springs *ownframe.Springs
	view    View

	toggleOn     bool
	ballsRight   bool
	showcaseOn   map[string]bool
	drawerOpen   bool
	sheetOpen    bool
	reduceMotion bool

	ballPeriod time.Duration
	ballBounce float64
}

// New parses the embedded template and places the hidden panels.
func New() (*App, error) {
	page, err := ownframe.New(ownframe.Config{
		Title:  "Springs",
		HTML:   springsHTML,
		Width:  DefaultWidth,
		Height: DefaultHeight,
	})
	if err != nil {
		return nil, err
	}

	app := &App{page: page, view: View{Reduce: "off", CSS: map[string]string{}}, ballPeriod: ballPeriod, ballBounce: DefaultBallBounce, showcaseOn: map[string]bool{}}
	app.springs = ownframe.NewSprings(page, ownframe.SpringFromDuration(springPeriod, panelBounce))
	page.SetData(&app.view)
	page.Handle(ownframe.Handlers{Click: app.click})

	if err := page.Redraw(context.Background()); err != nil {
		return nil, err
	}
	app.placeHidden()

	return app, nil
}

// placeHidden starts the drawer and the sheet in their hidden pose. They are
// laid out at their open place, so the springs animate the offset. Hit testing
// keeps that laid-out place, which is why the template puts them where no
// control sits.
func (a *App) placeHidden() {
	a.springs.Jump("drawer", ownframe.SpringX, drawerOffset)
	a.springs.Jump("sheet", ownframe.SpringY, sheetOffset)
	a.springs.Jump("sheet", ownframe.SpringScale, sheetScale)
	a.springs.Jump("sheet", ownframe.SpringOpacity, 0)
}

// Page returns the ownframe page Run and Serve display.
func (a *App) Page() *ownframe.Page { return a.page }

// Springs returns the spring set, for tests and tools.
func (a *App) Springs() *ownframe.Springs { return a.springs }

func (a *App) click(_ context.Context, box ownframe.Box) error {
	switch box.ID {
	case "track", "knob":
		a.toggleOn = !a.toggleOn
		a.springs.Target("knob", ownframe.SpringX, knobX(a.toggleOn))
	case "lane-soft", "lane-bouncy", "ball-soft", "ball-bouncy":
		a.moveBalls(!a.ballsRight)
	case "lane-slide", "slide", "lane-width", "stretch", "lane-spin", "spin", "lane-pop", "pop", "lane-fade", "ghost", "lane-combo", "combo",
		"lane-lean", "lean", "lane-tint", "tint", "lane-height", "grow",
		"lane-margin", "shift", "lane-padding", "pad", "lane-siblings", "sib-a", "sib-b", "lane-gradient", "gradient":
		a.toggleShowcase(box.ID)
	case "css-lane-move", "css-move", "css-lane-spin", "css-spin", "css-lane-pop", "css-pop",
		"css-lane-fade", "css-fade", "css-lane-combo", "css-combo", "css-lane-lean", "css-lean", "css-lane-bounce", "css-bounce", "css-lane-color", "css-color",
		"css-lane-width", "css-width", "css-lane-tcolor", "css-tcolor":
		a.toggleCSS(box.ID)
	case "left":
		a.moveBalls(false)
	case "right":
		a.moveBalls(true)
	case "open-drawer":
		a.setDrawer(true)
	case "close-drawer":
		a.setDrawer(false)
	case "open-sheet":
		a.setSheet(true)
	case "close-sheet":
		if a.sheetOpen {
			a.setSheet(false)
		}
	case "reduce":
		a.reduceMotion = !a.reduceMotion
		a.springs.SetReducedMotion(a.reduceMotion)
		a.view.Reduce = "off"
		if a.reduceMotion {
			a.view.Reduce = "on"
		}
	}

	return nil
}

func knobX(on bool) float64 {
	if on {
		return knobTravel
	}

	return 0
}

func (a *App) moveBalls(right bool) {
	a.ballsRight = right
	x := 0.0
	if right {
		x = laneTravel
	}
	// A critically damped spring never overshoots; the bouncy one does. Both
	// keep their velocity when the button is pressed again mid-flight.
	a.springs.Configure("ball-soft", ownframe.SpringFromDuration(a.ballPeriod, 0))
	a.springs.Configure("ball-bouncy", ownframe.SpringFromDuration(a.ballPeriod, a.ballBounce))
	a.springs.Target("ball-soft", ownframe.SpringX, x)
	a.springs.Target("ball-bouncy", ownframe.SpringX, x)
}

// StartTrip sends both balls to the right, as if Right had been clicked. A
// frame-rate run uses it to start the motion without any input.
func (a *App) StartTrip() { a.moveBalls(true) }

// SetBallPhysics sets the period and bounce of the bouncy ball, for example to
// make one click move it for several seconds while measuring frame rates. A
// non-positive period keeps the current physics.
func (a *App) SetBallPhysics(period time.Duration, bounce float64) {
	if period > 0 {
		a.ballPeriod, a.ballBounce = period, bounce
	}
}

func (a *App) setDrawer(open bool) {
	a.drawerOpen = open
	x := float64(drawerOffset)
	if open {
		x = 0
	}
	a.springs.Target("drawer", ownframe.SpringX, x)
}

func (a *App) setSheet(open bool) {
	a.sheetOpen = open
	y, scale, opacity := float64(sheetOffset), sheetScale, 0.0
	if open {
		y, scale, opacity = 0, 1, 1
	}
	a.springs.Target("sheet", ownframe.SpringY, y)
	a.springs.Target("sheet", ownframe.SpringScale, scale)
	a.springs.Target("sheet", ownframe.SpringOpacity, opacity)
}
