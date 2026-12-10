package springs

import (
	"fmt"
	"image/color"
	"slices"
	"time"

	"github.com/chinmay-sawant/ownframe"
)

// The showcase rows give each spring property a lane of its own, then combine
// them in the last one. A click toggles the element between its two poses, and
// a click while it is moving retargets it from the speed it has.
const (
	slideTravelX     = 250 // CSS pixels the Translate lane moves right
	slideTravelY     = 30  // and down, to the far corner of its taller lane
	slideBounce      = 0.5
	showcaseSlide    = 600 * time.Millisecond
	widthDelta       = 190 // CSS pixels the Width lane's bar grows by
	widthBounce      = 0.4
	showcaseWidth    = 650 * time.Millisecond
	spinDegrees      = 135  // rotation of the Rotate lane
	popScale         = 1.7  // scale of the Scale lane
	ghostOpacity     = 0.15 // opacity of the Opacity lane
	comboTravel      = 225  // CSS pixels the combined element moves
	comboDegrees     = 90   // rotation of the combined element
	comboScale       = 1.4  // scale of the combined element
	comboOpacity     = 0.55 // opacity of the combined element
	showcaseSpin     = 650 * time.Millisecond
	showcasePop      = 450 * time.Millisecond
	showcaseGhost    = 500 * time.Millisecond
	showcaseCombo    = 800 * time.Millisecond
	heightDelta      = 16 // CSS pixels the Height lane's bar grows by
	heightBounce     = 0.4
	showcaseGrow     = 650 * time.Millisecond
	leanDegrees      = 35 // skew of the Skew lane
	leanBounce       = 0.5
	showcaseLean     = 600 * time.Millisecond
	tintBounce       = 0.3
	showcaseTint     = 600 * time.Millisecond
	marginDelta      = 50 // CSS pixels the Margin lane's bar moves by
	marginBounce     = 0.4
	showcaseGap      = 650 * time.Millisecond
	paddingDelta     = 20 // CSS pixels of padding added at each side of the Padding lane's box
	paddingBounce    = 0.4
	showcasePad      = 650 * time.Millisecond
	sibADelta        = 30 // CSS pixels the Siblings lane's two bars grow by
	sibBDelta        = 20
	sibBounce        = 0.4
	showcaseSib      = 650 * time.Millisecond
	gradientBounce   = 0.3
	showcaseGradient = 600 * time.Millisecond

	spinBounce  = 0.45
	popBounce   = 0.6
	ghostBounce = 0 // opacity past 1 is clamped, so a soft fade reads best
	comboBounce = 0.4
)

// showcaseElement maps a clicked lane or element to the element it drives, or
// "" for anything else.
func showcaseElement(clicked string) string {
	switch clicked {
	case "lane-slide", "slide":
		return "slide"
	case "lane-width", "stretch":
		return "stretch"
	case "lane-spin", "spin":
		return "spin"
	case "lane-pop", "pop":
		return "pop"
	case "lane-fade", "ghost":
		return "ghost"
	case "lane-combo", "combo":
		return "combo"
	case "lane-height", "grow":
		return "grow"
	case "lane-margin", "shift":
		return "shift"
	case "lane-padding", "pad":
		return "pad"
	case "lane-siblings", "sib-a", "sib-b":
		return "sib"
	case "lane-gradient", "gradient":
		return "gradient"
	case "lane-lean", "lean":
		return "lean"
	case "lane-tint", "tint":
		return "tint"
	}

	return ""
}

// Lanes are the showcase lanes Play accepts, in page order.
func Lanes() []string {
	return []string{"slide", "spin", "pop", "fade", "combo", "width", "height", "lean", "tint", "margin", "padding", "siblings", "gradient"}
}

// Play clicks the named showcase lanes, as if the lane had been clicked once,
// so a frame-rate or picture run can start them without any input. An unknown
// name is an error and nothing starts.
func (a *App) Play(names ...string) error {
	for _, n := range names {
		if !slices.Contains(Lanes(), n) {
			return fmt.Errorf("springs: unknown lane %q, want one of %v", n, Lanes())
		}
	}
	for _, n := range names {
		a.toggleShowcase("lane-" + n)
	}

	return nil
}

func (a *App) toggleShowcase(clicked string) {
	id := showcaseElement(clicked)
	if id == "" {
		return
	}
	on := !a.showcaseOn[id]
	a.showcaseOn[id] = on

	switch id {
	case "slide":
		a.springs.Configure(id, ownframe.SpringFromDuration(showcaseSlide, slideBounce))
		a.springs.MoveTo(id, pick(on, slideTravelX, 0), pick(on, slideTravelY, 0))
	case "stretch":
		a.springs.Configure(id, ownframe.SpringFromDuration(showcaseWidth, widthBounce))
		a.springs.WidthTo(id, pick(on, widthDelta, 0))
	case "spin":
		a.springs.Configure(id, ownframe.SpringFromDuration(showcaseSpin, spinBounce))
		a.springs.RotateTo(id, pick(on, spinDegrees, 0))
	case "pop":
		a.springs.Configure(id, ownframe.SpringFromDuration(showcasePop, popBounce))
		a.springs.ScaleTo(id, pick(on, popScale, 1))
	case "ghost":
		a.springs.Configure(id, ownframe.SpringFromDuration(showcaseGhost, ghostBounce))
		a.springs.FadeTo(id, pick(on, ghostOpacity, 1))
	case "grow":
		a.springs.Configure(id, ownframe.SpringFromDuration(showcaseGrow, heightBounce))
		a.springs.HeightTo(id, pick(on, heightDelta, 0))
	case "lean":
		a.springs.Configure(id, ownframe.SpringFromDuration(showcaseLean, leanBounce))
		a.springs.SkewTo(id, pick(on, leanDegrees, 0), 0)
	case "tint":
		a.tintTo(id, on)
	case "shift":
		a.springs.Configure(id, ownframe.SpringFromDuration(showcaseGap, marginBounce))
		a.springs.MarginTo(id, 0, 0, 0, pick(on, marginDelta, 0))
	case "pad":
		a.springs.Configure(id, ownframe.SpringFromDuration(showcasePad, paddingBounce))
		a.springs.PaddingTo(id, 0, pick(on, paddingDelta, 0), 0, pick(on, paddingDelta, 0))
	case "sib":
		// Two sprung siblings in one container: the page relays both out in one pass.
		a.springs.Configure("sib-a", ownframe.SpringFromDuration(showcaseSib, sibBounce))
		a.springs.Configure("sib-b", ownframe.SpringFromDuration(showcaseSib, sibBounce))
		a.springs.WidthTo("sib-a", pick(on, sibADelta, 0))
		a.springs.WidthTo("sib-b", pick(on, sibBDelta, 0))
	case "gradient":
		a.gradientTo(id, on)
	case "combo":
		a.springs.Configure(id, ownframe.SpringFromDuration(showcaseCombo, comboBounce))
		a.springs.MoveTo(id, pick(on, comboTravel, 0), 0)
		a.springs.RotateTo(id, pick(on, comboDegrees, 0))
		a.springs.ScaleTo(id, pick(on, comboScale, 1))
		a.springs.FadeTo(id, pick(on, comboOpacity, 1))
	}
}

// The Color lane mixes the chip's fill, text and border toward amber and back.
// A mix overshoots 1 and the springs clamp it, so a bouncy spring flashes a
// little brighter than the tint before it settles.
const (
	opaque = 0xff

	fillR, fillG, fillB       = 0xf5, 0x9e, 0x0b // amber
	inkR, inkG, inkB          = 0x1c, 0x19, 0x15 // near black
	borderR, borderG, borderB = 0xb4, 0x53, 0x09 // dark amber
)

func tintColors() (fill, ink, border color.RGBA) {
	return color.RGBA{R: fillR, G: fillG, B: fillB, A: opaque},
		color.RGBA{R: inkR, G: inkG, B: inkB, A: opaque},
		color.RGBA{R: borderR, G: borderG, B: borderB, A: opaque}
}

func (a *App) tintTo(id string, on bool) {
	a.springs.Configure(id, ownframe.SpringFromDuration(showcaseTint, tintBounce))
	if !on {
		a.springs.RestoreColors(id)

		return
	}
	fill, ink, border := tintColors()
	a.springs.BackgroundTo(id, fill)
	a.springs.TextColorTo(id, ink)
	a.springs.BorderColorTo(id, border)
}

// The Gradient lane's text is painted with a gradient. Its color spring
// cross-fades the painted gradient toward a pink and back.
func (a *App) gradientTo(id string, on bool) {
	a.springs.Configure(id, ownframe.SpringFromDuration(showcaseGradient, gradientBounce))
	if !on {
		a.springs.RestoreColors(id)

		return
	}
	a.springs.TextColorTo(id, color.RGBA{R: gradientR, G: gradientG, B: gradientB, A: opaque})
}

const gradientR, gradientG, gradientB = 0xbe, 0x18, 0x5d // pink

func pick(on bool, whenOn, whenOff float64) float64 {
	if on {
		return whenOn
	}

	return whenOff
}
