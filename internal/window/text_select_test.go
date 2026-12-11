package window

import (
	"context"
	"strings"
	"testing"

	"github.com/chinmay-sawant/blinkless/layout"
	"github.com/chinmay-sawant/ownframe/internal/clipboard"
	"github.com/chinmay-sawant/ownframe/internal/host"
	"github.com/chinmay-sawant/ownframe/internal/page"
	"github.com/hajimehoshi/ebiten/v2"
)

func sampleTextDisplay() *layout.Display {
	return &layout.Display{
		Width:          400,
		Height:         200,
		PixelPerPoint:  1,
		PointsPerPixel: 1,
		Boxes: []layout.Box{
			{Tag: "p", X: 10, Y: 10, W: 300, H: 20, ParentIndex: -1},
			{Tag: "p", X: 10, Y: 40, W: 300, H: 20, ParentIndex: -1},
			{Tag: "div", X: 10, Y: 70, W: 300, H: 20, ParentIndex: -1, Declared: map[string]string{"user-select": "none"}},
			{Tag: "button", X: 10, Y: 100, W: 100, H: 24, ParentIndex: -1, Action: "save"},
		},
		Ops: []layout.DisplayOp{
			{Kind: layout.DisplayOpText, Text: "Hello world", X: 10, Y: 26, W: 110, H: 20, Size: 16},
			{Kind: layout.DisplayOpText, Text: "Second line here", X: 10, Y: 56, W: 160, H: 20, Size: 16},
			{Kind: layout.DisplayOpText, Text: "Unselectable", X: 10, Y: 86, W: 120, H: 20, Size: 16},
			{Kind: layout.DisplayOpText, Text: "Save", X: 20, Y: 118, W: 40, H: 20, Size: 16},
		},
		OpOwners: []int{0, 1, 2, 3},
		Order:    []int{0, 1, 2, 3},
	}
}

func TestTextSelectionDragAndCopy(t *testing.T) {
	clipboard.UseMemory(true)
	t.Cleanup(func() { clipboard.UseMemory(true) })
	_ = clipboard.Write("")

	s := &shell{
		app:     &fakeScreen{},
		ctx:     context.Background(),
		display: sampleTextDisplay(),
		seq:     1,
	}

	// Lazy: index is not built until interaction.
	if s.textSel.built {
		t.Fatal("text selection index built eagerly before interaction")
	}

	// Drag across "Hello world" -> "Second line".
	if err := s.pressAt(10, 18); err != nil {
		t.Fatal(err)
	}
	if err := s.dragAt(120, 48); err != nil {
		t.Fatal(err)
	}
	if err := s.releaseAt(); err != nil {
		t.Fatal(err)
	}

	if !s.textSel.hasRange() {
		t.Fatal("expected active text selection after drag")
	}

	got := s.textSel.selectedText()
	if !strings.HasPrefix(got, "Hello world\nSecond") {
		t.Fatalf("selectedText() = %q, want prefix %q", got, "Hello world\nSecond")
	}

	// Ctrl+C copies the selected text to clipboard.
	if err := s.copy(false); err != nil {
		t.Fatal(err)
	}
	clip, err := clipboard.Read()
	if err != nil {
		t.Fatal(err)
	}
	if clip != got {
		t.Fatalf("clipboard = %q, want %q", clip, got)
	}

	// Escape clears the selection.
	if err := s.escape(); err != nil {
		t.Fatal(err)
	}
	if s.textSel.hasRange() {
		t.Fatal("expected Escape to clear text selection")
	}
}

func TestTextSelectionBackwardDrag(t *testing.T) {
	s := &shell{
		app:     &fakeScreen{},
		ctx:     context.Background(),
		display: sampleTextDisplay(),
		seq:     1,
	}

	// Drag backward from end of line 1 to start of line 1.
	if err := s.pressAt(120, 18); err != nil {
		t.Fatal(err)
	}
	if err := s.dragAt(10, 18); err != nil {
		t.Fatal(err)
	}
	if err := s.releaseAt(); err != nil {
		t.Fatal(err)
	}

	if got := s.textSel.selectedText(); got != "Hello world" {
		t.Fatalf("backward drag selectedText() = %q, want %q", got, "Hello world")
	}
}

func TestTextSelectionWordAndLineClick(t *testing.T) {
	s := &shell{
		app:     &fakeScreen{},
		ctx:     context.Background(),
		display: sampleTextDisplay(),
		seq:     1,
	}

	// Double-click on "world" (roughly x=80 on "Hello world" at x=10..120).
	if !s.beginPageTextSelect(80, 18, doubleClickCount) {
		t.Fatal("double-click did not select word")
	}
	if got := s.textSel.selectedText(); got != "world" {
		t.Fatalf("double-click selected %q, want %q", got, "world")
	}

	// Triple-click selects the full line.
	if !s.beginPageTextSelect(80, 18, tripleClickCount) {
		t.Fatal("triple-click did not select line")
	}
	if got := s.textSel.selectedText(); got != "Hello world" {
		t.Fatalf("triple-click selected %q, want %q", got, "Hello world")
	}
}

func TestTextSelectionSelectAllSkipsNonSelectable(t *testing.T) {
	s := &shell{
		app:     &fakeScreen{},
		ctx:     context.Background(),
		display: sampleTextDisplay(),
		seq:     1,
	}

	if err := s.applyChord(chordSelectAll); err != nil {
		t.Fatal(err)
	}

	got := s.textSel.selectedText()
	want := "Hello world\nSecond line here"
	if got != want {
		t.Fatalf("Ctrl+A selected %q, want %q (user-select:none and button must be skipped)", got, want)
	}
}

func TestTextSelectionContextMenuEnablement(t *testing.T) {
	s := &shell{
		app:     &fakeScreen{},
		ctx:     context.Background(),
		display: sampleTextDisplay(),
		seq:     1,
	}

	// No selection -> plain screen still returns no menu rows.
	if items := s.menuRows(20, 20); len(items) != 0 {
		t.Fatalf("expected empty menu without selection, got %v", items)
	}

	// With selection -> default Copy + Select All menu is offered.
	s.textSel.selectAll(s.display, s.seq, s.displayLayerGen)
	items := s.menuRows(20, 20)
	if len(items) != 2 || items[0].ID != "copy" || !items[0].Enabled {
		t.Fatalf("menu with selection = %+v, want enabled copy + select-all", items)
	}

	// Existing custom menu with disabled copy gets copy enabled.
	custom := s.applyTextSelectionMenu([]host.MenuItem{
		{ID: "copy", Label: "Copy", Enabled: false},
		{ID: "paste", Label: "Paste", Enabled: false},
	})
	if !custom[0].Enabled || custom[1].Enabled {
		t.Fatalf("applyTextSelectionMenu = %+v, want copy enabled and paste unchanged", custom)
	}
}

func TestTextSelectionDisplayChangeInvalidates(t *testing.T) {
	s := &shell{
		app:     &fakeScreen{},
		ctx:     context.Background(),
		display: sampleTextDisplay(),
		seq:     1,
	}

	s.textSel.selectAll(s.display, s.seq, s.displayLayerGen)
	if !s.textSel.hasRange() {
		t.Fatal("expected selection before display swap")
	}

	// Navigating to a different page (different text) must clear the selection.
	other := &layout.Display{
		Width:          400,
		Height:         200,
		PixelPerPoint:  1,
		PointsPerPixel: 1,
		Boxes:          []layout.Box{{Tag: "p", X: 10, Y: 10, W: 200, H: 20, ParentIndex: -1}},
		Ops:            []layout.DisplayOp{{Kind: layout.DisplayOpText, Text: "Different page", X: 10, Y: 26, W: 140, H: 20, Size: 16}},
		OpOwners:       []int{0},
		Order:          []int{0},
	}
	s.setDisplay(other)
	if s.textSel.hasRange() {
		t.Fatal("setDisplay with different page did not clear text selection")
	}
}

func TestTextSelectionSurvivesLivePatchRedraw(t *testing.T) {
	s := &shell{
		app:     &fakeScreen{},
		ctx:     context.Background(),
		display: sampleTextDisplay(),
		seq:     1,
	}

	// Begin dragging on "Hello world".
	if err := s.pressAt(10, 18); err != nil {
		t.Fatal(err)
	}
	if err := s.dragAt(60, 18); err != nil {
		t.Fatal(err)
	}

	// Simulate a live animation tick (like a blinking caret elsewhere on the
	// page) that builds a fresh *layout.Display where "Second line here"
	// mutated, while "Hello world" stayed in place.
	ticked := sampleTextDisplay()
	ticked.Ops[1].Text = "Second line |"
	s.setDisplay(ticked)

	if !s.textSel.dragging || !s.textSel.hasRange() {
		t.Fatal("live tick redraw cleared an in-progress drag selection")
	}

	// Continue dragging to the end of "Hello world" after the tick.
	if err := s.dragAt(120, 18); err != nil {
		t.Fatal(err)
	}
	if err := s.releaseAt(); err != nil {
		t.Fatal(err)
	}

	if got := s.textSel.selectedText(); got != "Hello world" {
		t.Fatalf("selectedText() after live tick = %q, want %q", got, "Hello world")
	}
}

func TestTextSelectionEndToEndWithRealPage(t *testing.T) {
	clipboard.UseMemory(true)
	t.Cleanup(func() { clipboard.UseMemory(true) })
	_ = clipboard.Write("")

	ctx := context.Background()
	p, err := page.New(page.Config{
		HTML:   `<!doctype html><html><body style="margin:0;padding:10px;font-size:16px"><p id="p1">Alpha beta gamma</p><p id="p2" style="-webkit-user-select:none">Hidden</p></body></html>`,
		Width:  400,
		Height: 200,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := p.Redraw(ctx); err != nil {
		t.Fatal(err)
	}

	s := &shell{
		app:     p,
		ctx:     ctx,
		display: p.Display(),
		seq:     p.Generation(),
		screenW: 400,
		screenH: 200,
	}

	if err := s.applyChord(chordSelectAll); err != nil {
		t.Fatal(err)
	}
	got := s.textSel.selectedText()
	if !strings.Contains(got, "Alpha beta gamma") {
		t.Fatalf("selectedText() = %q, want to contain %q", got, "Alpha beta gamma")
	}
	if strings.Contains(got, "Hidden") {
		t.Fatalf("selectedText() = %q, should exclude user-select:none text", got)
	}

	if err := s.copy(false); err != nil {
		t.Fatal(err)
	}
	clip, err := clipboard.Read()
	if err != nil {
		t.Fatal(err)
	}
	if clip != got {
		t.Fatalf("clipboard = %q, want %q", clip, got)
	}
}

func TestTextSelectionCursorDoesNotFlicker(t *testing.T) {
	var calls []ebiten.CursorShapeType
	s := &shell{
		app:       &cursorScreen{shape: host.ShapeDefault},
		ctx:       context.Background(),
		display:   sampleTextDisplay(),
		seq:       1,
		setCursor: func(shape ebiten.CursorShapeType) { calls = append(calls, shape) },
	}

	// Move across multiple points inside "Hello world": setCursor must fire
	// once to CursorShapeText and never bounce back to Default on the same frame.
	s.applyCursorAt(20, 18)
	s.applyCursorAt(40, 18)
	s.applyCursorAt(60, 18)

	if len(calls) != 1 || calls[0] != ebiten.CursorShapeText {
		t.Fatalf("cursor calls = %v, want single [CursorShapeText]", calls)
	}
}

func TestTextSelectionDoesNotJumpToFixedChrome(t *testing.T) {
	d := &layout.Display{
		Width:          1000,
		Height:         600,
		PixelPerPoint:  1,
		PointsPerPixel: 1,
		Boxes: []layout.Box{
			{ID: "top", Tag: "div", X: 0, Y: 0, W: 700, H: 40, ParentIndex: -1},
			{ID: "side-tab", Tag: "div", X: 750, Y: 100, W: 200, H: 200, ParentIndex: -1, Action: "tab-1"},
			{ID: "p1", Tag: "p", X: 20, Y: 120, W: 500, H: 20, ParentIndex: -1},
			{ID: "p2", Tag: "p", X: 20, Y: 180, W: 500, H: 20, ParentIndex: -1},
		},
		Ops: []layout.DisplayOp{
			{Kind: layout.DisplayOpText, Text: "Fixed Top Bar", X: 10, Y: 26, W: 140, H: 20, Size: 16, Fixed: true},
			{Kind: layout.DisplayOpText, Text: "Sidebar Tab", X: 760, Y: 160, W: 120, H: 20, Size: 16, Fixed: true},
			{Kind: layout.DisplayOpText, Text: "Center line one", X: 20, Y: 136, W: 150, H: 20, Size: 16},
			{Kind: layout.DisplayOpText, Text: "Center line two", X: 20, Y: 196, W: 150, H: 20, Size: 16},
		},
		OpOwners: []int{0, 1, 2, 3},
		Order:    []int{0, 1, 2, 3},
	}

	s := &shell{
		app:     &fakeScreen{},
		ctx:     context.Background(),
		display: d,
		seq:     1,
	}

	// Press on "Center line one", drag through the vertical gap at y=155 (same
	// vertical band as "Sidebar Tab"!) down to "Center line two".
	if err := s.pressAt(20, 128); err != nil {
		t.Fatal(err)
	}
	if err := s.dragAt(100, 155); err != nil {
		t.Fatal(err)
	}
	if got := s.textSel.selectedText(); strings.Contains(got, "Fixed Top Bar") || strings.Contains(got, "Sidebar Tab") {
		t.Fatalf("dragging through center gap jumped to fixed chrome: %q", got)
	}
	if err := s.dragAt(170, 188); err != nil {
		t.Fatal(err)
	}
	if err := s.releaseAt(); err != nil {
		t.Fatal(err)
	}

	got := s.textSel.selectedText()
	want := "Center line one\nCenter line two"
	if got != want {
		t.Fatalf("selectedText() = %q, want %q", got, want)
	}
}
