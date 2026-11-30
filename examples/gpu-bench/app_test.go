package main

import (
	"context"
	"testing"

	"github.com/chinmay-sawant/ownframe"
)

// TestBindFindsEveryAnimatedOp checks the ids buildHTML writes reach the
// display list: a card has a fill and a border, a bar and an orb a fill.
func TestBindFindsEveryAnimatedOp(t *testing.T) {
	for _, elements := range []int{240, 1200} {
		app, err := newApp(elements, false, 6, true)
		if err != nil {
			t.Fatal(err)
		}
		if err := app.page.Redraw(context.Background()); err != nil {
			t.Fatal(err)
		}
		if err := app.tick(context.Background()); err != nil {
			t.Fatal(err)
		}

		scale := scaleFor(elements)
		if got, want := len(app.cards), 2*cardCount; got != want {
			t.Errorf("%d elements: %d card ops, want %d", elements, got, want)
		}
		if got, want := len(app.bars), barsPerScale*scale; got != want {
			t.Errorf("%d elements: %d bar ops, want %d", elements, got, want)
		}
		if got, want := len(app.orbs), orbsPerScale*scale; got != want {
			t.Errorf("%d elements: %d orb ops, want %d", elements, got, want)
		}
		if app.mode == nil || app.fps == nil || app.ms == nil || app.count == nil || app.result == nil {
			t.Errorf("%d elements: a header label was not found", elements)
		}
	}
}

// TestTickMovesShapesInPlace checks the tick changes geometry without a redraw.
func TestTickMovesShapesInPlace(t *testing.T) {
	app, err := newApp(240, false, 6, true)
	if err != nil {
		t.Fatal(err)
	}
	if err := app.page.Redraw(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := app.tick(context.Background()); err != nil {
		t.Fatal(err)
	}
	generation := app.page.Probe().Generation()
	before := app.orbs[0].op.X

	app.start = app.start.Add(-1e9)
	if err := app.tick(context.Background()); err != nil {
		t.Fatal(err)
	}
	if app.orbs[0].op.X == before {
		t.Fatal("an orb did not move")
	}
	if app.page.Probe().Generation() != generation {
		t.Fatal("the tick redrew the page")
	}
}

func TestToggleSwitchesTheWindowPainter(t *testing.T) {
	app, err := newApp(240, false, 6, true)
	if err != nil {
		t.Fatal(err)
	}
	if !app.page.Window().GPUBatching() {
		t.Fatal("batching should start on")
	}
	app.toggle()
	if app.batched || app.page.Window().GPUBatching() {
		t.Fatal("toggle should switch to the legacy painters")
	}
	app.toggle()
	if !app.page.Window().GPUBatching() {
		t.Fatal("second toggle should switch back")
	}

	legacy, err := newApp(240, false, 6, false)
	if err != nil {
		t.Fatal(err)
	}
	if legacy.page.Window().GPUBatching() {
		t.Fatal("-legacy should start with batching off")
	}
}

// TestAutoIgnoresManualSwitching checks that -auto keeps the mode to itself,
// so a key press cannot mix the two painters into one average.
func TestAutoIgnoresManualSwitching(t *testing.T) {
	app, err := newApp(240, true, 6, true)
	if err != nil {
		t.Fatal(err)
	}
	if err := app.onKey(context.Background(), "b"); err != nil {
		t.Fatal(err)
	}
	if err := app.onClick(context.Background(), ownframe.Box{ID: "mode"}); err != nil {
		t.Fatal(err)
	}
	if !app.batched || !app.page.Window().GPUBatching() {
		t.Fatal("a key or click changed the mode during -auto")
	}

	manual, err := newApp(240, false, 6, true)
	if err != nil {
		t.Fatal(err)
	}
	if err := manual.onKey(context.Background(), "b"); err != nil {
		t.Fatal(err)
	}
	if manual.batched {
		t.Fatal("B should switch the mode when -auto is off")
	}
}
