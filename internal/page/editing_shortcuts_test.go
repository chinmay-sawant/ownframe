package page

import (
	"context"
	"strings"
	"testing"

	"github.com/chinmay-sawant/ownframe/internal/page/form"
)

func TestSelectAllHighlightSpan(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	p := bftPage(t, `<input id="ob-address" type="text" value="https://example.com"`+bedWide+`>`)
	bftDraw(t, p, nil)
	bftClick(t, p, "ob-address")

	if err := p.SelectAll(ctx); err != nil {
		t.Fatal(err)
	}

	if !p.FormSelected("ob-address") {
		t.Fatal("expected ob-address to report FormSelected")
	}

	caret, start, end := CaretState(p)
	wantLen := len("https://example.com")
	if caret != wantLen || start != 0 || end != wantLen {
		t.Fatalf("CaretState = (%d, %d, %d), want (%d, 0, %d)", caret, start, end, wantLen, wantLen)
	}

	if !strings.Contains(p.source, `data-ownframe-selection="1"`) {
		t.Fatalf("expected selection span in rendered source, got %q", p.source)
	}
	if !strings.Contains(p.source, `#d6e2ff`) {
		t.Fatalf("expected #d6e2ff highlight rule in rendered source, got %q", p.source)
	}
}

func TestCopyCutPasteShortcuts(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	p := bftPage(t, `<input id="ob-address" type="text" value="https://example.com"`+bedWide+`>`)
	bftDraw(t, p, nil)
	bftClick(t, p, "ob-address")

	if err := p.SelectAll(ctx); err != nil {
		t.Fatal(err)
	}

	got, ok, err := p.Copy(ctx)
	if err != nil || !ok || got != "https://example.com" {
		t.Fatalf("Copy = (%q, %v, %v)", got, ok, err)
	}

	cut, ok, err := p.Cut(ctx)
	if err != nil || !ok || cut != "https://example.com" {
		t.Fatalf("Cut = (%q, %v, %v)", cut, ok, err)
	}
	if p.FormValue("ob-address") != "" {
		t.Fatalf("after Cut value = %q, want empty", p.FormValue("ob-address"))
	}

	if err := p.Paste(ctx, "https://go.dev"); err != nil {
		t.Fatal(err)
	}
	if p.FormValue("ob-address") != "https://go.dev" {
		t.Fatalf("after Paste value = %q, want https://go.dev", p.FormValue("ob-address"))
	}
}

func TestForwardDeleteAndDeleteWordForward(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	p := bftPage(t, `<input id="t" type="text" value="alpha beta gamma"`+bedWide+`>`)
	bftDraw(t, p, nil)
	bftClick(t, p, "t")
	setCaret(p, 0, false)

	if err := p.Delete(ctx); err != nil {
		t.Fatal(err)
	}
	if p.FormValue("t") != "lpha beta gamma" || formState(p).Caret != 0 {
		t.Fatalf("after Delete: value=%q caret=%d", p.FormValue("t"), formState(p).Caret)
	}

	if err := p.DeleteWordForward(ctx); err != nil {
		t.Fatal(err)
	}
	if p.FormValue("t") != "beta gamma" || formState(p).Caret != 0 {
		t.Fatalf("after DeleteWordForward: value=%q caret=%d", p.FormValue("t"), formState(p).Caret)
	}

	if err := p.SelectAll(ctx); err != nil {
		t.Fatal(err)
	}
	if err := p.Delete(ctx); err != nil {
		t.Fatal(err)
	}
	if p.FormValue("t") != "" || formState(p).Caret != 0 {
		t.Fatalf("after Delete selection: value=%q caret=%d", p.FormValue("t"), formState(p).Caret)
	}
}

func TestFieldUndoRedoAndFallback(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	p := bftPage(t, `<input id="a" type="text" value="one"`+bedWide+`><input id="b" type="text" value="two"`+bedWide+`>`)
	bftDraw(t, p, nil)

	changes := 0
	fallbackUndo := 0
	fallbackRedo := 0
	p.Handle(Handlers{
		Change: func(context.Context, Box) error { changes++; return nil },
		Undo:   func(context.Context) error { fallbackUndo++; return nil },
		Redo:   func(context.Context) error { fallbackRedo++; return nil },
	})

	bftClick(t, p, "a")

	// Empty history falls back to handler.
	if err := p.Undo(ctx); err != nil {
		t.Fatal(err)
	}
	if fallbackUndo != 1 {
		t.Fatalf("fallbackUndo = %d, want 1", fallbackUndo)
	}

	// Type, Paste, Delete, Cut.
	if err := p.Type(ctx, "!"); err != nil {
		t.Fatal(err)
	}
	if err := p.Paste(ctx, " two"); err != nil {
		t.Fatal(err)
	}
	setCaret(p, 0, false)
	if err := p.Delete(ctx); err != nil {
		t.Fatal(err)
	}
	if p.FormValue("a") != "ne! two" {
		t.Fatalf("value = %q, want ne! two", p.FormValue("a"))
	}

	// Edit field b independently to verify per-field stacks.
	bftClick(t, p, "b")
	if err := p.Type(ctx, "2"); err != nil {
		t.Fatal(err)
	}
	if err := p.Undo(ctx); err != nil {
		t.Fatal(err)
	}
	if p.FormValue("b") != "two" || p.FormValue("a") != "ne! two" {
		t.Fatalf("per-field undo: a=%q b=%q", p.FormValue("a"), p.FormValue("b"))
	}

	// Switch back to a and undo through Delete -> Paste -> Type.
	bftClick(t, p, "a")
	changesBefore := changes

	if err := p.Undo(ctx); err != nil {
		t.Fatal(err)
	}
	if p.FormValue("a") != "one! two" || formState(p).Caret != 0 {
		t.Fatalf("undo 1: value=%q caret=%d", p.FormValue("a"), formState(p).Caret)
	}
	if changes != changesBefore+1 {
		t.Fatalf("undo did not emit Change: changes=%d before=%d", changes, changesBefore)
	}

	if err := p.Undo(ctx); err != nil {
		t.Fatal(err)
	}
	if p.FormValue("a") != "one!" {
		t.Fatalf("undo 2: value=%q, want one!", p.FormValue("a"))
	}

	// Redo restores "one! two".
	if err := p.Redo(ctx); err != nil {
		t.Fatal(err)
	}
	if p.FormValue("a") != "one! two" {
		t.Fatalf("redo 1: value=%q, want one! two", p.FormValue("a"))
	}

	// New edit clears redo stack.
	if err := p.Type(ctx, "?"); err != nil {
		t.Fatal(err)
	}
	if err := p.Redo(ctx); err != nil {
		t.Fatal(err)
	}
	if fallbackRedo != 1 {
		t.Fatalf("redo after new edit should fall back to handler: fallbackRedo=%d", fallbackRedo)
	}

	// SelectAll + Cut + Undo restores value AND selection (All=true).
	if err := p.SelectAll(ctx); err != nil {
		t.Fatal(err)
	}
	if _, ok, err := p.Cut(ctx); err != nil || !ok {
		t.Fatalf("Cut failed: ok=%v err=%v", ok, err)
	}
	if p.FormValue("a") != "" {
		t.Fatalf("after Cut value=%q, want empty", p.FormValue("a"))
	}
	if err := p.Undo(ctx); err != nil {
		t.Fatal(err)
	}
	if p.FormValue("a") != "?one! two" || !formState(p).All {
		t.Fatalf("undo after Cut: value=%q all=%v", p.FormValue("a"), formState(p).All)
	}

	// Cap check: pushing > MaxFieldHistory edits caps undo depth at MaxFieldHistory.
	for i := 0; i < form.MaxFieldHistory+10; i++ {
		if err := p.Type(ctx, "x"); err != nil {
			t.Fatal(err)
		}
	}
	undone := 0
	prevFallback := fallbackUndo
	for i := 0; i < form.MaxFieldHistory+10; i++ {
		if err := p.Undo(ctx); err != nil {
			t.Fatal(err)
		}
		if fallbackUndo > prevFallback {
			break
		}
		undone++
	}
	if undone != form.MaxFieldHistory {
		t.Fatalf("undone = %d, want %d", undone, form.MaxFieldHistory)
	}
}
