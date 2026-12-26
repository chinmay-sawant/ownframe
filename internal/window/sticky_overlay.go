package window

import (
	"image"
	"math"

	"github.com/chinmay-sawant/blinkless/layout"
	"github.com/chinmay-sawant/skialess/ebiten/replay"
	"github.com/hajimehoshi/ebiten/v2"
)

type stickyOverlayBox struct {
	boxIndex   int
	x, y, w, h float64
	constraint layout.StickyConstraint
}

type stickyOverlayOp struct {
	sourceIndex int
	stickyBoxes []int
}

type stickyOverlayKey struct {
	display  *layout.Display
	layerGen uint64
	pinZ     int
}

// stickyOverlayState splits a z-order-safe viewport-sticky display into:
//   - base: a shallow Display clone whose Order omits only the sticky ops, so
//     the ~6,000 non-sticky ops stay cached in s.renderer and surfaceViewport.
//   - overlay: a tiny Display holding only the sticky ops in paint order,
//     translated in place per scroll frame and composited right before fixed
//     chrome.
type stickyOverlayState struct {
	key      stickyOverlayKey
	checked  bool
	eligible bool

	base    *layout.Display
	overlay *layout.Display

	boxes  []stickyOverlayBox
	ops    []stickyOverlayOp
	deltas [][2]float64
}

// evictStickyOverlay drops the cached sticky base/overlay displays and evicts
// any renderer plans built for them.
func (s *shell) evictStickyOverlay() {
	if s.stickyComp.base != nil {
		s.renderer.EvictDisplay(s.stickyComp.base)
	}
	if s.stickyComp.overlay != nil {
		s.renderer.EvictDisplay(s.stickyComp.overlay)
	}
	s.stickyComp = stickyOverlayState{}
}

// prepareStickyOverlay ensures the composited sticky overlay state is built
// for the current display and reports whether it is safe to use on
// surfaceViewport.
func (s *shell) prepareStickyOverlay() bool {
	if !s.viewportSticky || s.display == nil {
		return false
	}
	key := stickyOverlayKey{
		display:  s.display,
		layerGen: s.displayLayerGen,
		pinZ:     s.viewportPinZ(),
	}
	if s.stickyComp.checked && s.stickyComp.key == key {
		return s.stickyComp.eligible
	}

	s.evictStickyOverlay()
	s.stickyComp.key = key
	s.stickyComp.checked = true
	s.stickyComp.eligible = buildStickyOverlay(&s.stickyComp, s.display, key.pinZ)
	return s.stickyComp.eligible
}

func buildStickyOverlay(st *stickyOverlayState, source *layout.Display, pinZ int) bool {
	if source == nil || len(source.Ops) == 0 || len(source.Order) == 0 || source.PointsPerPixel <= 0 {
		return false
	}

	var boxes []stickyOverlayBox
	opIDBoxes := make(map[uint64][]int)
	for i := range source.Boxes {
		b := &source.Boxes[i]
		if b.Sticky == nil || !b.Sticky.Viewport || !stickyHasAnyInset(b.Sticky) {
			continue
		}
		boxSlot := len(boxes)
		boxes = append(boxes, stickyOverlayBox{
			boxIndex:   i,
			x:          b.X,
			y:          b.Y,
			w:          b.W,
			h:          b.H,
			constraint: *b.Sticky,
		})
		for _, id := range b.OperationIDs {
			opIDBoxes[id] = append(opIDBoxes[id], boxSlot)
		}
	}
	if len(boxes) == 0 || len(opIDBoxes) == 0 {
		return false
	}

	isStickyOp := make([]bool, len(source.Ops))
	stickyOps := make([]stickyOverlayOp, 0, len(opIDBoxes))
	stickyRanks := make([]int, 0, len(opIDBoxes))
	stickyTravel := make([]image.Rectangle, 0, len(opIDBoxes))

	for rank, idx := range source.Order {
		if idx < 0 || idx >= len(source.Ops) {
			continue
		}
		op := &source.Ops[idx]
		if op.Fixed {
			continue
		}
		boxSlots, ok := opIDBoxes[op.ID]
		if !ok {
			continue
		}

		// Any sticky op inside a compositing/blend/filter/backdrop/mask/isolation
		// group or carrying a non-normal blend mode falls back to surfaceSticky.
		if op.Group() != nil || op.GroupBoundary() != 0 {
			return false
		}
		if mode := op.BlendModeName(); mode != "" && mode != "normal" {
			return false
		}
		if pinZ > 0 && op.ZIndexSet && int(op.ZIndex) >= pinZ {
			return false
		}
		if op.IsCanvasBackground() {
			return false
		}
		if op.Kind == layout.DisplayOpNoop || op.Kind == layout.DisplayOpLinkURI {
			continue
		}

		opRect, ok := replay.PaintBounds(op, source.PointsPerPixel)
		if !ok {
			return false
		}
		travel := stickyOpTravelRect(opRect, boxes, boxSlots)

		isStickyOp[idx] = true
		stickyOps = append(stickyOps, stickyOverlayOp{
			sourceIndex: idx,
			stickyBoxes: boxSlots,
		})
		stickyRanks = append(stickyRanks, rank)
		stickyTravel = append(stickyTravel, travel)
	}
	if len(stickyOps) == 0 {
		return false
	}

	// Z-order safety check: no non-sticky, non-fixed, non-pinnedZ op painted
	// after a sticky op may intersect that sticky op's travel bounding box.
	var activeUnion image.Rectangle
	activeEnd := 0
	for rank := stickyRanks[0] + 1; rank < len(source.Order); rank++ {
		for activeEnd < len(stickyRanks) && stickyRanks[activeEnd] < rank {
			if activeUnion.Empty() {
				activeUnion = stickyTravel[activeEnd]
			} else {
				activeUnion = activeUnion.Union(stickyTravel[activeEnd])
			}
			activeEnd++
		}
		idx := source.Order[rank]
		if idx < 0 || idx >= len(source.Ops) || isStickyOp[idx] {
			continue
		}
		op := &source.Ops[idx]
		if op.Fixed || (pinZ > 0 && op.ZIndexSet && int(op.ZIndex) >= pinZ) {
			continue
		}
		if op.Kind == layout.DisplayOpNoop || op.Kind == layout.DisplayOpLinkURI || op.GroupBoundary() != 0 {
			continue
		}

		otherRect, ok := replay.PaintBounds(op, source.PointsPerPixel)
		if !ok {
			return false
		}
		if !otherRect.Overlaps(activeUnion) {
			continue
		}
		for k := 0; k < activeEnd; k++ {
			if otherRect.Overlaps(stickyTravel[k]) {
				return false
			}
		}
	}

	baseOrder := make([]int, 0, len(source.Order)-len(stickyOps))
	for _, idx := range source.Order {
		if idx >= 0 && idx < len(isStickyOp) && isStickyOp[idx] {
			continue
		}
		baseOrder = append(baseOrder, idx)
	}
	base := new(layout.Display)
	*base = *source
	base.Order = baseOrder

	overlayOps := make([]layout.DisplayOp, len(stickyOps))
	overlayOrder := make([]int, len(stickyOps))
	for i, so := range stickyOps {
		overlayOps[i] = source.Ops[so.sourceIndex].Clone()
		overlayOrder[i] = i
	}
	overlay := &layout.Display{
		Ops:            overlayOps,
		Order:          overlayOrder,
		Width:          source.Width,
		Height:         source.Height,
		PointsPerPixel: source.PointsPerPixel,
		PixelPerPoint:  source.PixelPerPoint,
	}

	st.base = base
	st.overlay = overlay
	st.boxes = boxes
	st.ops = stickyOps
	return true
}

func (s *shell) drawStickyOverlay(clip *ebiten.Image) {
	st := &s.stickyComp
	if clip == nil || !st.eligible || st.overlay == nil || s.display == nil {
		return
	}

	width, height := s.viewSize()
	scrollX, scrollY := float64(s.scrollX), float64(s.scrollY)
	viewW, viewH := float64(width), float64(height)
	validViewport := viewW > 0 && viewH > 0 &&
		!math.IsNaN(scrollX) && !math.IsInf(scrollX, 0) &&
		!math.IsNaN(scrollY) && !math.IsInf(scrollY, 0)

	if cap(st.deltas) < len(st.boxes) {
		st.deltas = make([][2]float64, len(st.boxes))
	} else {
		st.deltas = st.deltas[:len(st.boxes)]
	}
	for i := range st.boxes {
		if !validViewport {
			st.deltas[i] = [2]float64{}
			continue
		}
		b := &st.boxes[i]
		c := &b.constraint
		dx := stickyAxisOffset(
			b.x, b.w, scrollX, viewW, c.Insets[3], c.Insets[1],
			c.Set[3], c.Set[1], c.Bounds[0], c.Bounds[2],
		)
		dy := stickyAxisOffset(
			b.y, b.h, scrollY, viewH, c.Insets[0], c.Insets[2],
			c.Set[0], c.Set[2], c.Bounds[1], c.Bounds[3],
		)
		st.deltas[i] = [2]float64{dx, dy}
	}

	ppt := s.display.PointsPerPixel
	for i, so := range st.ops {
		if so.sourceIndex < 0 || so.sourceIndex >= len(s.display.Ops) {
			continue
		}
		var dx, dy float64
		for _, slot := range so.stickyBoxes {
			dx += st.deltas[slot][0]
			dy += st.deltas[slot][1]
		}
		srcOp := &s.display.Ops[so.sourceIndex]
		if dx == 0 && dy == 0 {
			st.overlay.Ops[i] = *srcOp
			continue
		}
		translation := layout.Matrix2D{
			A: 1, B: 0, C: 0, D: 1,
			E: dx * ppt,
			F: dy * ppt,
		}
		matrix := layout.IdentityMatrix()
		if srcOp.XformSet {
			matrix = srcOp.XformValue()
		}
		translated := srcOp.Clone()
		translated.SetXform(translation.Mul(matrix))
		st.overlay.Ops[i] = translated
	}

	// st.overlay has no blend/filter groups, so DrawUnfixed replays the tiny
	// op slice directly without touching s.renderer's plan cache.
	s.renderer.DrawUnfixed(clip, st.overlay, -scrollX, -scrollY)
}

func stickyHasAnyInset(c *layout.StickyConstraint) bool {
	if c == nil {
		return false
	}
	for _, set := range c.Set {
		if set {
			return true
		}
	}
	return false
}

func stickyAxisRange(normal, size float64, beforeSet, afterSet bool, bound, boundSize float64) (minD, maxD float64) {
	if !beforeSet && !afterSet {
		return 0, 0
	}
	low := bound
	high := bound + boundSize - size
	if high < low {
		high = low
	}
	dLow := low - normal
	dHigh := high - normal
	minD = math.Min(0, math.Min(dLow, dHigh))
	maxD = math.Max(0, math.Max(dLow, dHigh))
	return minD, maxD
}

func stickyOpTravelRect(opRect image.Rectangle, boxes []stickyOverlayBox, boxSlots []int) image.Rectangle {
	var minDX, maxDX, minDY, maxDY float64
	for _, slot := range boxSlots {
		b := &boxes[slot]
		c := &b.constraint
		loX, hiX := stickyAxisRange(b.x, b.w, c.Set[3], c.Set[1], c.Bounds[0], c.Bounds[2])
		loY, hiY := stickyAxisRange(b.y, b.h, c.Set[0], c.Set[2], c.Bounds[1], c.Bounds[3])
		minDX += loX
		maxDX += hiX
		minDY += loY
		maxDY += hiY
	}
	return image.Rect(
		int(math.Floor(float64(opRect.Min.X)+minDX))-1,
		int(math.Floor(float64(opRect.Min.Y)+minDY))-1,
		int(math.Ceil(float64(opRect.Max.X)+maxDX))+1,
		int(math.Ceil(float64(opRect.Max.Y)+maxDY))+1,
	)
}

func stickyAxisOffset(
	normal, size, scroll, viewport, before, after float64,
	beforeSet, afterSet bool, bound, boundSize float64,
) float64 {
	if !beforeSet && !afterSet {
		return 0
	}
	start, end := 0.0, 0.0
	if beforeSet {
		start = before
	}
	if afterSet {
		end = after
	}
	// The end inset shrinks when the sticky box exceeds its view rectangle.
	if viewport-start-end < size {
		end = viewport - start - size
	}
	position := normal
	if afterSet {
		position = math.Min(position, scroll+viewport-end-size)
	}
	if beforeSet {
		position = math.Max(position, scroll+start)
	}
	low, high := bound, bound+boundSize-size
	if high < low {
		high = low
	}
	position = math.Max(low, math.Min(position, high))
	return position - normal
}
