package window

import (
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/chinmay-sawant/blinkless/layout"
)

const (
	smoothScrollDuration   = 220 * time.Millisecond
	snapProximityMinPx     = 48
	snapProximityViewRatio = 5
	cssPairFields          = 2
	cssTripleFields        = 3
	cssQuadFields          = 4
)

type smoothScrollState struct {
	active   bool
	startX   int
	startY   int
	targetX  int
	targetY  int
	startAt  time.Time
	duration time.Duration
}

func (m *smoothScrollState) start(curX, curY, targetX, targetY int, now time.Time) {
	if curX == targetX && curY == targetY {
		m.cancel()
		return
	}

	m.active = true
	m.startX = curX
	m.startY = curY
	m.targetX = targetX
	m.targetY = targetY
	m.startAt = now
	m.duration = smoothScrollDuration
}

func (m *smoothScrollState) cancel() {
	m.active = false
}

// step advances an in-flight smooth scroll and returns the new (x, y) offset
// and whether the offset changed.
func (m *smoothScrollState) step(now time.Time) (int, int, bool) {
	if !m.active {
		return 0, 0, false
	}

	if m.duration <= 0 || !now.After(m.startAt) {
		return m.startX, m.startY, false
	}

	t := float64(now.Sub(m.startAt)) / float64(m.duration)
	if t >= 1 {
		m.active = false
		return m.targetX, m.targetY, true
	}

	// Cubic ease-out: 1 - (1 - t)^3.
	inv := 1 - t
	ease := 1 - inv*inv*inv
	x := int(math.Round(float64(m.startX) + float64(m.targetX-m.startX)*ease))
	y := int(math.Round(float64(m.startY) + float64(m.targetY-m.startY)*ease))

	return x, y, true
}

func (s *shell) stepSmoothScroll(now time.Time) {
	if !s.smoothScroll.active {
		return
	}

	if !s.allowPageScroll() || s.stretched() {
		s.smoothScroll.cancel()
		return
	}

	x, y, ok := s.smoothScroll.step(now)
	if !ok {
		return
	}

	contentW, contentH := s.contentSize()
	viewW, viewH := s.viewSize()
	s.scrollX, s.scrollY = clampScroll(x, y, contentW, contentH, viewW, viewH)
}

// isSmoothScroll reports whether the viewport declares scroll-behavior: smooth.
func isSmoothScroll(boxes []layout.Box) bool {
	return strings.EqualFold(viewportDeclared(boxes, "scroll-behavior"), "smooth")
}

type snapAxis uint8

const (
	snapAxisNone snapAxis = iota
	snapAxisX
	snapAxisY
	snapAxisBoth
)

type snapStrictness uint8

const (
	snapProximity snapStrictness = iota
	snapMandatory
)

type snapConfig struct {
	axis       snapAxis
	strictness snapStrictness
	padTop     float64
	padRight   float64
	padBottom  float64
	padLeft    float64
}

func resolveSnapConfig(boxes []layout.Box) snapConfig {
	raw := strings.ToLower(viewportDeclared(boxes, "scroll-snap-type"))
	if raw == "" || raw == "none" {
		return snapConfig{}
	}

	cfg := snapConfig{strictness: snapProximity}
	for _, tok := range strings.Fields(raw) {
		switch tok {
		case "x", "inline":
			cfg.axis = snapAxisX
		case "y", "block":
			cfg.axis = snapAxisY
		case "both":
			cfg.axis = snapAxisBoth
		case "mandatory":
			cfg.strictness = snapMandatory
		case "proximity":
			cfg.strictness = snapProximity
		}
	}

	if cfg.axis == snapAxisNone {
		return snapConfig{}
	}

	cfg.padTop, cfg.padRight, cfg.padBottom, cfg.padLeft = resolveScrollPadding(boxes)

	return cfg
}

func resolveScrollPadding(boxes []layout.Box) (top, right, bottom, left float64) {
	if raw := viewportDeclared(boxes, "scroll-padding"); raw != "" {
		top, right, bottom, left = parseBoxLengths(raw)
	}
	if v, ok := parsePx(viewportDeclared(boxes, "scroll-padding-top")); ok {
		top = v
	}
	if v, ok := parsePx(viewportDeclared(boxes, "scroll-padding-right")); ok {
		right = v
	}
	if v, ok := parsePx(viewportDeclared(boxes, "scroll-padding-bottom")); ok {
		bottom = v
	}
	if v, ok := parsePx(viewportDeclared(boxes, "scroll-padding-left")); ok {
		left = v
	}
	if v, ok := parsePx(viewportDeclared(boxes, "scroll-padding-block-start")); ok {
		top = v
	}
	if v, ok := parsePx(viewportDeclared(boxes, "scroll-padding-block-end")); ok {
		bottom = v
	}
	if v, ok := parsePx(viewportDeclared(boxes, "scroll-padding-inline-start")); ok {
		left = v
	}
	if v, ok := parsePx(viewportDeclared(boxes, "scroll-padding-inline-end")); ok {
		right = v
	}

	return top, right, bottom, left
}

type snapPoint struct {
	pos    int
	always bool
}

// resolveScrollSnap adjusts (targetX, targetY) according to scroll-snap-type,
// scroll-snap-align, scroll-snap-stop, scroll-padding-*, and scroll-margin-*.
func resolveScrollSnap(boxes []layout.Box, curX, curY, targetX, targetY, viewW, viewH, contentW, contentH int) (int, int) {
	cfg := resolveSnapConfig(boxes)
	if cfg.axis == snapAxisNone {
		return targetX, targetY
	}

	maxX := max(0, contentW-viewW)
	maxY := max(0, contentH-viewH)

	var xPts, yPts []snapPoint
	for _, b := range boxes {
		if len(b.Declared) == 0 {
			continue
		}

		alignRaw := strings.ToLower(strings.TrimSpace(b.Declared["scroll-snap-align"]))
		if alignRaw == "" || alignRaw == "none" {
			continue
		}

		fields := strings.Fields(alignRaw)
		alignY := fields[0]
		alignX := fields[0]
		if len(fields) >= cssPairFields {
			alignX = fields[1]
		}

		always := strings.EqualFold(strings.TrimSpace(b.Declared["scroll-snap-stop"]), "always")
		mTop, mRight, mBottom, mLeft := boxScrollMargins(b.Declared)

		if (cfg.axis == snapAxisY || cfg.axis == snapAxisBoth) && alignY != "none" {
			if pos, ok := snapCoord(alignY, b.Y-mTop, b.Y+b.H+mBottom, cfg.padTop, float64(viewH)-cfg.padBottom); ok {
				yPts = append(yPts, snapPoint{pos: clampAxis(int(math.Round(pos)), maxY), always: always})
			}
		}

		if (cfg.axis == snapAxisX || cfg.axis == snapAxisBoth) && alignX != "none" {
			if pos, ok := snapCoord(alignX, b.X-mLeft, b.X+b.W+mRight, cfg.padLeft, float64(viewW)-cfg.padRight); ok {
				xPts = append(xPts, snapPoint{pos: clampAxis(int(math.Round(pos)), maxX), always: always})
			}
		}
	}

	outX, outY := targetX, targetY
	if len(xPts) > 0 {
		outX = pickSnapPoint(xPts, curX, targetX, viewW, cfg.strictness)
	}
	if len(yPts) > 0 {
		outY = pickSnapPoint(yPts, curY, targetY, viewH, cfg.strictness)
	}

	return outX, outY
}

func snapCoord(align string, boxStart, boxEnd, portStart, portEnd float64) (float64, bool) {
	switch align {
	case "start":
		return boxStart - portStart, true
	case "end":
		return boxEnd - portEnd, true
	case "center":
		return (boxStart+boxEnd)/2 - (portStart+portEnd)/2, true
	default:
		return 0, false
	}
}

func pickSnapPoint(pts []snapPoint, cur, target, viewSize int, strictness snapStrictness) int {
	// Respect scroll-snap-stop: always by stopping at the first always point
	// strictly between cur and target along the direction of travel.
	if target != cur {
		dir := 1
		if target < cur {
			dir = -1
		}

		bestAlways := -1
		bestDist := math.MaxInt
		for _, p := range pts {
			if !p.always {
				continue
			}

			if (dir > 0 && p.pos > cur && p.pos < target) || (dir < 0 && p.pos < cur && p.pos > target) {
				d := absInt(p.pos - cur)
				if d < bestDist {
					bestDist = d
					bestAlways = p.pos
				}
			}
		}

		if bestAlways >= 0 {
			return bestAlways
		}
	}

	// When actively scrolling in a direction, prefer snap points along the
	// direction of travel so a small wheel step away from the current snap
	// point never pulls the user backward and traps them on it.
	best := target
	bestDist := math.MaxInt
	dir := 0
	if target > cur {
		dir = 1
	} else if target < cur {
		dir = -1
	}

	pick := func(directionalOnly bool) (int, int, bool) {
		chosen := target
		dist := math.MaxInt
		found := false
		for _, p := range pts {
			if directionalOnly {
				if dir > 0 && p.pos <= cur {
					continue
				}
				if dir < 0 && p.pos >= cur {
					continue
				}
			}

			d := absInt(p.pos - target)
			if d < dist {
				dist = d
				chosen = p.pos
				found = true
			}
		}

		return chosen, dist, found
	}

	if dir != 0 {
		if chosen, dist, ok := pick(true); ok {
			best, bestDist = chosen, dist
		} else if strictness == snapMandatory {
			// No snap points further in the travel direction; stay clamped to
			// the nearest valid mandatory snap point.
			best, bestDist, _ = pick(false)
		} else {
			return target
		}
	} else {
		best, bestDist, _ = pick(false)
	}

	if strictness == snapProximity {
		threshold := max(snapProximityMinPx, viewSize/snapProximityViewRatio)
		if bestDist > threshold {
			return target
		}
	}

	return best
}

func boxScrollMargins(decl map[string]string) (top, right, bottom, left float64) {
	if v, ok := parsePx(decl["scroll-margin-top"]); ok {
		top = v
	}
	if v, ok := parsePx(decl["scroll-margin-right"]); ok {
		right = v
	}
	if v, ok := parsePx(decl["scroll-margin-bottom"]); ok {
		bottom = v
	}
	if v, ok := parsePx(decl["scroll-margin-left"]); ok {
		left = v
	}
	if v, ok := parsePx(decl["scroll-margin-block-start"]); ok {
		top = v
	}
	if v, ok := parsePx(decl["scroll-margin-block-end"]); ok {
		bottom = v
	}
	if v, ok := parsePx(decl["scroll-margin-inline-start"]); ok {
		left = v
	}
	if v, ok := parsePx(decl["scroll-margin-inline-end"]); ok {
		right = v
	}

	return top, right, bottom, left
}

func parseBoxLengths(raw string) (top, right, bottom, left float64) {
	fields := strings.Fields(raw)
	vals := make([]float64, 0, len(fields))
	for _, f := range fields {
		if v, ok := parsePx(f); ok {
			vals = append(vals, v)
		}
	}

	switch len(vals) {
	case 1:
		return vals[0], vals[0], vals[0], vals[0]
	case cssPairFields:
		return vals[0], vals[1], vals[0], vals[1]
	case cssTripleFields:
		return vals[0], vals[1], vals[2], vals[1]
	case cssQuadFields:
		return vals[0], vals[1], vals[2], vals[3]
	default:
		return 0, 0, 0, 0
	}
}

func parsePx(raw string) (float64, bool) {
	s := strings.ToLower(strings.TrimSpace(raw))
	if s == "" || s == "auto" {
		return 0, false
	}

	s = strings.TrimSuffix(s, "px")
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0, false
	}

	return v, true
}

// overscrollBehavior resolves the overscroll-behavior for X and Y on a box's
// declared properties ("auto", "contain", or "none").
func overscrollBehavior(decl map[string]string) (xVal, yVal string) {
	xVal, yVal = "auto", "auto"
	if len(decl) == 0 {
		return xVal, yVal
	}

	if raw := strings.ToLower(strings.TrimSpace(decl["overscroll-behavior"])); raw != "" {
		fields := strings.Fields(raw)
		if len(fields) == 1 {
			xVal, yVal = fields[0], fields[0]
		} else if len(fields) >= cssPairFields {
			xVal, yVal = fields[0], fields[1]
		}
	}

	if v := strings.ToLower(strings.TrimSpace(decl["overscroll-behavior-x"])); v != "" {
		xVal = v
	}
	if v := strings.ToLower(strings.TrimSpace(decl["overscroll-behavior-y"])); v != "" {
		yVal = v
	}
	if v := strings.ToLower(strings.TrimSpace(decl["overscroll-behavior-inline"])); v != "" {
		xVal = v
	}
	if v := strings.ToLower(strings.TrimSpace(decl["overscroll-behavior-block"])); v != "" {
		yVal = v
	}

	return xVal, yVal
}

// overscrollBlocksChain reports whether a non-viewport box under (px, py)
// declares overscroll-behavior: contain or none on the scrolled axis,
// preventing wheel deltas from chaining to the page viewport.
func overscrollBlocksChain(boxes []layout.Box, px, py, wheelX, wheelY float64) bool {
	for i := len(boxes) - 1; i >= 0; i-- {
		b := boxes[i]
		tag := strings.ToLower(b.Tag)
		if tag == "html" || tag == "body" {
			continue
		}

		if px < b.X || px > b.X+b.W || py < b.Y || py > b.Y+b.H {
			continue
		}

		ox, oy := overscrollBehavior(b.Declared)
		if wheelY != 0 && (oy == "contain" || oy == "none") {
			return true
		}
		if wheelX != 0 && (ox == "contain" || ox == "none") {
			return true
		}
	}

	return false
}
