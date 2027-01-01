package dirty

import (
	"image"
	"sync/atomic"
)

// Set collects the rectangles one display diff found. It keeps at most
// MaxRects of them: past the cap it unions the closest pair. The bounding
// box must stay under a third of the frame, so a distant outlier still
// forces a full frame. Rects beyond N are unused.
type Set struct {
	Rects   [MaxRects]image.Rectangle
	N       int
	Added   int
	Removed int

	union image.Rectangle
	frame image.Rectangle
	full  bool
	// late holds the boxes that met none of the kept ones once the cap was
	// reached. finish merges them, and a set that turns full drops them.
	late *[]image.Rectangle
}

// lateCache keeps the backing of one late list between diffs, like
// diffArenaCache.
//
//nolint:gochecknoglobals // reason: process-wide single reusable list, not shared state beyond the atomic slot.
var lateCache atomic.Pointer[[]image.Rectangle]

// Bounds is the box covering every rectangle added, including ones later
// merged away. It is not recomputed from the live list.
func (d *Set) Bounds() image.Rectangle {
	return d.union
}

// newSet prepares an empty set for a w by h frame.
func newSet(w, h int) Set {
	return Set{frame: image.Rect(0, 0, w, h)}
}

// add inserts one changed op's bounds. Once the bounding box crosses a
// third of the frame the set turns full and later adds are ignored.
func (d *Set) add(r image.Rectangle) {
	if d.full || r.Empty() {
		return
	}

	u := d.union.Union(r)
	if u.Dx()*u.Dy() > d.frame.Dx()*d.frame.Dy()/frameThird {
		d.full = true

		return
	}

	d.union = u

	// No two kept rectangles meet, so only r can start a merge. A grown
	// rectangle can reach others, and then the walk starts over.
	rs := d.Rects[:d.N]
	merged := false
	for i := 0; i < len(rs); {
		if !touches(rs[i], r, Gap) {
			i++

			continue
		}
		if r.In(rs[i]) && !merged {
			return
		}

		r = r.Union(rs[i])
		rs[i] = rs[len(rs)-1]
		rs = rs[:len(rs)-1]
		merged = true
		i = 0
	}
	d.N = len(rs)

	if d.N < len(d.Rects) {
		d.Rects[d.N] = r
		d.N++

		return
	}

	// Merging at the cap compares every pair. Most large changes turn the set
	// full a few operations later, so that work waits for finish.
	if d.late == nil {
		if d.late = lateCache.Swap(nil); d.late == nil {
			d.late = new([]image.Rectangle)
		}
	}
	*d.late = append(*d.late, r)
}

// finish merges the boxes that waited. A diff calls it once after its last add.
func (d *Set) finish() {
	if d.late == nil {
		return
	}

	waiting := *d.late
	if d.full {
		waiting = nil
	}

	for _, r := range joinRuns(waiting, maxLateMerges) {
		// The closest pair becomes one box, which can reach any other.
		if d.N == len(d.Rects) {
			d.mergeClosest()
		}
		d.Rects[d.N] = r
		d.N++
		d.coalesce()
	}

	if cap(*d.late) <= maxPooledArenaCap {
		*d.late = (*d.late)[:0]
		lateCache.Store(d.late)
	}
	d.late = nil
}

// maxLateMerges caps how many boxes finish merges one by one. Each costs a
// look at every pair of kept boxes.
const maxLateMerges = 4 * MaxRects

// joinRuns shortens rects to at most limit boxes by joining neighbors of the
// list, in place. Operations follow the document, so neighbors are near each
// other on the page.
func joinRuns(rects []image.Rectangle, limit int) []image.Rectangle {
	if len(rects) <= limit {
		return rects
	}

	run := (len(rects) + limit - 1) / limit
	out := rects[:0]
	for at := 0; at < len(rects); at += run {
		out = append(out, BoundingBox(rects[at:min(at+run, len(rects))]))
	}

	return out
}

// coalesce merges every pair that meets within Gap.
func (d *Set) coalesce() {
	d.N = len(CoalesceRects(d.Rects[:d.N], Gap))
}

// mergeClosest unions the pair whose union is smallest, so the cap costs
// the least extra area.
func (d *Set) mergeClosest() {
	rs := d.Rects[:d.N]
	bi, bj := 0, 1
	best := unionArea(rs[0], rs[1])

	for i := range rs {
		for j := i + 1; j < len(rs); j++ {
			if a := unionArea(rs[i], rs[j]); a < best {
				best, bi, bj = a, i, j
			}
		}
	}

	rs[bi] = rs[bi].Union(rs[bj])
	rs[bj] = rs[len(rs)-1]
	d.N--
}

// unionArea is the area of the box covering a and b.
func unionArea(a, b image.Rectangle) int {
	u := a.Union(b)

	return u.Dx() * u.Dy()
}
