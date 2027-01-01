package window

import (
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

func TestDragRunsOneUpdatePerFrame(t *testing.T) {
	var applied []int
	g := &paceGame{shell: &shell{}, maxFPS: 60, setTPS: func(tps int) { applied = append(applied, tps) }}
	step := func(held bool) {
		g.shell.gesture.active = held
		g.syncDragRate()
	}
	step(false)
	step(true)
	step(true) // reapplied: an idle wake may have restored the loop rate
	step(false)
	step(false)
	want := []int{ebiten.SyncWithFPS, ebiten.SyncWithFPS, LoopFPS(60)}
	if len(applied) != len(want) {
		t.Fatalf("applied %v, want %v", applied, want)
	}
	for i := range want {
		if applied[i] != want[i] {
			t.Fatalf("applied %v, want %v", applied, want)
		}
	}
	applied, g.maxFPS = nil, 0
	step(true)
	step(false)
	if len(applied) != 0 {
		t.Fatalf("uncapped already updates once per frame, applied %v", applied)
	}
}
