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

func TestSetBallPhysicsSlowsTheTrip(t *testing.T) {
	fast, slow := newApp(t), newApp(t)
	slow.SetBallPhysics(3*time.Second, 0.5)
	slow.SetBallPhysics(0, 0.9) // a non-positive period keeps the last physics
	for _, a := range []*App{fast, slow} {
		click(t, a, "right")
	}
	now := time.Unix(1, 0)
	for range 240 { // four seconds at 60 FPS
		now = now.Add(time.Second / 60)
		fast.Springs().Step(now)
		slow.Springs().Step(now)
	}
	if fast.Springs().Active() {
		t.Fatal("the default trip should be over after four seconds")
	}
	if !slow.Springs().Active() {
		t.Fatal("the slow trip should still be moving after four seconds")
	}
}

func TestStartTripMovesTheBallsWithoutInput(t *testing.T) {
	a := newApp(t)
	if a.Springs().Active() {
		t.Fatal("the app must start still")
	}
	a.StartTrip()
	if !a.Springs().Active() {
		t.Fatal("StartTrip did not start the balls")
	}
}
