package springs

import (
	"context"
	"math"
	"testing"
	"time"

	"github.com/chinmay-sawant/ownframe"
)

func TestCSSLanesBindKeyframesWithoutGaps(t *testing.T) {
	for _, key := range []string{"move", "spin", "pop", "fade", "combo", "lean", "bounce", "color", "tcolor", "width"} {
		a := newApp(t)
		click(t, a, "css-lane-"+key)
		if got := a.view.CSS[key]; got != classOn {
			t.Fatalf("%s: class after one click = %q, want %q", key, got, classOn)
		}
		m := a.Page().Probe().Motion()
		if m.Bound+m.TransitionsBound < 1 {
			t.Errorf("%s: no CSS animation or transition bound (Bound = %d, TransitionsBound = %d)", key, m.Bound, m.TransitionsBound)
		}
		if m.LastError != "" || len(m.Gaps) != 0 {
			t.Errorf("%s: LastError %q, Gaps %v", key, m.LastError, m.Gaps)
		}
		click(t, a, "css-"+key) // the element itself flips it back
		if got := a.view.CSS[key]; got != classOff {
			t.Fatalf("%s: class after two clicks = %q, want %q", key, got, classOff)
		}
	}
}

func TestCSSLanesLeaveTheSpringsAlone(t *testing.T) {
	a := newApp(t)
	click(t, a, "css-lane-combo")
	if a.Springs().Active() || a.Springs().Tracked() != 2 {
		t.Fatalf("a CSS lane touched the springs: active=%v tracked=%d", a.Springs().Active(), a.Springs().Tracked())
	}
}

// The Overshoot lane's cubic-bezier passes its end pose and comes back, on a
// fixed curve. The test samples the bar while the keyframes run and compares
// the farthest it got with where it rests.
func TestCSSOvershootLanePassesItsEndPose(t *testing.T) {
	a := newApp(t)
	click(t, a, "css-lane-bounce")
	farthest := 0.0
	end := time.Now().Add(1300 * time.Millisecond)
	for time.Now().Before(end) {
		time.Sleep(10 * time.Millisecond)
		if err := a.Page().Testing().Tick(context.Background()); err != nil {
			t.Fatal(err)
		}
		farthest = math.Max(farthest, firstOp(t, a, "css-bounce").Transform().E)
	}
	rest := firstOp(t, a, "css-bounce").Transform().E
	if rest <= 0 {
		t.Fatalf("the bar rests at %v, want it moved right", rest)
	}
	if farthest < rest*1.03 {
		t.Fatalf("farthest %v, rest %v: the curve did not overshoot", farthest, rest)
	}
}

func TestCSSLaneKeyIgnoresOtherBoxes(t *testing.T) {
	if got := cssLane("lane-spin"); got != "" {
		t.Fatalf("a spring lane read as a CSS lane: %q", got)
	}
}

// A CSS lane click republishes the page, which replaces the display list. A
// spring that is mid-flight must carry on and still reach its target.
func TestSpringSurvivesACSSLaneRedraw(t *testing.T) {
	a := newApp(t)
	click(t, a, "lane-combo")
	now := time.Unix(1, 0)
	for range 10 {
		now = now.Add(frame)
		a.Springs().Step(now)
	}
	click(t, a, "css-lane-width")
	if !a.Springs().Active() {
		t.Fatal("the redraw stopped the spring")
	}
	settle(t, a, now)
	if got := a.Springs().Value("combo", ownframe.SpringX); math.Abs(got-comboTravel) > 0.1 {
		t.Fatalf("combo rests at %v after the redraw, want %v", got, float64(comboTravel))
	}
}
