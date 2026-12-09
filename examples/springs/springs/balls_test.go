package springs

import (
	"math"
	"testing"
	"time"

	"github.com/chinmay-sawant/ownframe"
)

func TestBallsUseDifferentPhysics(t *testing.T) {
	a := newApp(t)
	click(t, a, "right")
	soft, bouncy := 0.0, 0.0
	now := time.Unix(1, 0)
	for i := 0; i < 600 && a.Springs().Active(); i++ {
		now = now.Add(frame)
		a.Springs().Step(now)
		soft = math.Max(soft, a.Springs().Value("ball-soft", ownframe.SpringX))
		bouncy = math.Max(bouncy, a.Springs().Value("ball-bouncy", ownframe.SpringX))
	}
	if soft > laneTravel+0.05 {
		t.Fatalf("the no-overshoot ball peaked at %v, past %v", soft, float64(laneTravel))
	}
	if bouncy < laneTravel*1.02 {
		t.Fatalf("the bouncy ball peaked at %v, want a clear overshoot of %v", bouncy, float64(laneTravel))
	}
}
