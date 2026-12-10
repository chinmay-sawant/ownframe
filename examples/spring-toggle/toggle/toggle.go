// Package toggle is the spring toggle example: three switches whose knob and
// track color are driven by ownframe.Springs, each with its own physics.
package toggle

import (
	"context"
	_ "embed"
	"image/color"
	"time"

	"github.com/chinmay-sawant/ownframe"
)

//go:embed toggle.html
var toggleHTML string

const (
	// DefaultWidth and DefaultHeight are the size of a newly opened window.
	DefaultWidth  = 420
	DefaultHeight = 260

	knobTravel = 24 // CSS pixels from the off place to the on place
)

// The spring periods of the three switches, and the bounce of the two that
// overshoot.
const (
	periodSoft   = 350 * time.Millisecond
	periodBouncy = 450 * time.Millisecond
	periodSlow   = 800 * time.Millisecond
	bounceMid    = 0.35
	bounceHigh   = 0.5
)

// The track color an open switch mixes toward, a green.
const (
	onRed   = 22
	onGreen = 163
	onBlue  = 74
	opaque  = 255
)

// onColor is the track color an open switch mixes toward.
func onColor() color.RGBA { return color.RGBA{R: onRed, G: onGreen, B: onBlue, A: opaque} }

// sw is one switch: the ids of its parts and the physics of its spring.
type sw struct {
	track, knob string
	cfg         ownframe.SpringConfig
	on          bool
}

// App is the three-switch screen.
type App struct {
	page    *ownframe.Page
	springs *ownframe.Springs
	sw      []*sw
}

// New parses the embedded template and wires the switches.
func New() (*App, error) {
	page, err := ownframe.New(ownframe.Config{Title: "Spring toggle", HTML: toggleHTML, Width: DefaultWidth, Height: DefaultHeight})
	if err != nil {
		return nil, err
	}

	app := &App{
		page:    page,
		springs: ownframe.NewSprings(page, ownframe.SpringFromDuration(periodSoft, 0)),
		sw: []*sw{
			{track: "track-wifi", knob: "knob-wifi", cfg: ownframe.SpringFromDuration(periodSoft, 0)},
			{track: "track-dark", knob: "knob-dark", cfg: ownframe.SpringFromDuration(periodBouncy, bounceMid)},
			{track: "track-notify", knob: "knob-notify", cfg: ownframe.SpringFromDuration(periodSlow, bounceHigh)},
		},
	}
	page.Handle(ownframe.Handlers{Click: app.click})
	if err := page.Redraw(context.Background()); err != nil {
		return nil, err
	}

	return app, nil
}

// Page returns the ownframe page Run and Serve display.
func (a *App) Page() *ownframe.Page { return a.page }

// Springs returns the spring set, for tests and tools.
func (a *App) Springs() *ownframe.Springs { return a.springs }

// On reports whether the switch with the given track id is on.
func (a *App) On(track string) bool {
	for _, s := range a.sw {
		if s.track == track {
			return s.on
		}
	}

	return false
}

func (a *App) click(_ context.Context, box ownframe.Box) error {
	for _, s := range a.sw {
		if box.ID == s.track || box.ID == s.knob {
			a.flip(s)
		}
	}

	return nil
}

// flip toggles one switch. The knob and the track share one physics, and a
// click while they move bends the motion instead of restarting it.
func (a *App) flip(s *sw) {
	s.on = !s.on
	a.springs.Configure(s.knob, s.cfg)
	a.springs.Configure(s.track, s.cfg)
	if s.on {
		a.springs.Target(s.knob, ownframe.SpringX, knobTravel)
		a.springs.BackgroundTo(s.track, onColor())

		return
	}
	a.springs.Target(s.knob, ownframe.SpringX, 0)
	a.springs.RestoreColors(s.track)
}
