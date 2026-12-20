package page

import "testing"

func TestResizeAxes(t *testing.T) {
	t.Parallel()

	for _, c := range []struct {
		in   string
		h, v bool
	}{
		{"both", true, true}, {" Horizontal ", true, false}, {"vertical", false, true},
		{"block", false, true}, {"inline", true, false}, {"none", false, false}, {"", false, false},
	} {
		if h, v := resizeAxes(c.in); h != c.h || v != c.v {
			t.Errorf("resizeAxes(%q) = %v,%v want %v,%v", c.in, h, v, c.h, c.v)
		}
	}
}

func TestGripRectAndHit(t *testing.T) {
	t.Parallel()

	gx, gy, gw, gh := gripRect(10, 20, 200, 60)
	if gx != 196 || gy != 66 || gw != 14 || gh != 14 {
		t.Fatalf("gripRect = %v %v %v %v", gx, gy, gw, gh)
	}
	if gx, gy, gw, gh = gripRect(0, 0, 8, 6); gx != 0 || gy != 0 || gw != 8 || gh != 6 {
		t.Fatalf("small gripRect = %v %v %v %v", gx, gy, gw, gh)
	}
	for _, c := range []struct {
		x, y float64
		want bool
	}{{209, 79, true}, {196, 66, true}, {195, 70, false}, {150, 70, false}, {210, 79, false}} {
		if got := inGrip(c.x, c.y, 10, 20, 200, 60); got != c.want {
			t.Errorf("inGrip(%v,%v) = %v want %v", c.x, c.y, got, c.want)
		}
	}
}

func TestClampAndRule(t *testing.T) {
	t.Parallel()

	if got := clampSize(100, -90); got != resizeMin {
		t.Errorf("clampSize = %v", got)
	}
	if got := clampSize(100, 25); got != 125 {
		t.Errorf("clampSize = %v", got)
	}
	if got, want := sizeRule("a", 120, -1), `[id="a"]{box-sizing:border-box !important;width:120.00px !important;}`+"\n"; got != want {
		t.Errorf("sizeRule = %q", got)
	}
	if got := cssIDSelector(`x"y`); got != `[id="x\"y"]` {
		t.Errorf("selector = %q", got)
	}
	if gripShape(true, true) != 3 || gripShape(true, false) != 1 || gripShape(false, true) != 2 || gripShape(false, false) != 0 {
		t.Error("gripShape")
	}
}
