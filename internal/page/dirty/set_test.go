package dirty

import (
	"image"
	"math/rand/v2"
	"testing"
)

// TestSetAddKeepsRectsApart adds random boxes and checks what a repaint relies
// on: every box is covered, no two kept boxes meet, and the cap holds.
func TestSetAddKeepsRectsApart(t *testing.T) {
	t.Parallel()

	rng := rand.New(rand.NewPCG(5, 6)) //nolint:gosec // reason: a fixed seed repeats the same boxes.
	for round := range 400 {
		set := newSet(4000, 4000)
		var added []image.Rectangle
		size := 8 + round%120
		for range 100 + round {
			at := image.Pt(rng.IntN(2000), rng.IntN(2000))
			r := image.Rectangle{Min: at, Max: at.Add(image.Pt(rng.IntN(size), rng.IntN(size)))}
			set.add(r)
			if set.full {
				break
			}
			added = append(added, r)
			if set.N > MaxRects {
				t.Fatalf("round %d: %d rectangles", round, set.N)
			}
		}
		set.finish()
		if set.full {
			continue
		}
		for _, r := range added {
			covered := r.Empty()
			for _, kept := range set.Rects[:set.N] {
				covered = covered || r.In(kept)
			}
			if !covered {
				t.Fatalf("round %d: %v is not covered by %v", round, r, set.Rects[:set.N])
			}
		}
		for i := range set.N {
			for j := range i {
				if touches(set.Rects[i], set.Rects[j], Gap) {
					t.Fatalf("round %d: %v meets %v", round, set.Rects[i], set.Rects[j])
				}
			}
		}
	}
}
