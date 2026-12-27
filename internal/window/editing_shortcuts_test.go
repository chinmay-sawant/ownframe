package window

import (
	"context"
	"slices"
	"testing"

	"github.com/chinmay-sawant/ownframe/internal/page"
	"github.com/hajimehoshi/ebiten/v2"
)

func TestHasFocusedEditableWithRealPage(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	p, err := page.New(page.Config{
		HTML:   `<html><body><p>Page text</p><input id="ob-address" type="text" value="https://example.com"><textarea id="note">hi</textarea><button id="go">Go</button></body></html>`,
		Width:  640,
		Height: 240,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := p.Redraw(ctx); err != nil {
		t.Fatal(err)
	}

	s := &shell{app: p, ctx: ctx}

	if s.hasFocusedEditable() {
		t.Fatal("hasFocusedEditable() = true with no focus")
	}

	if err := p.Focus(ctx, "ob-address"); err != nil {
		t.Fatal(err)
	}
	if !s.hasFocusedEditable() {
		t.Fatal("hasFocusedEditable() = false when <input> is focused")
	}

	// Ctrl+A must select the focused input, not page text.
	s.display = p.Display()
	if err := s.applyChord(chordSelectAll); err != nil {
		t.Fatal(err)
	}
	if !p.FormSelected("ob-address") {
		t.Fatal("Ctrl+A did not select all inside focused #ob-address")
	}
	if s.textSel.hasRange() {
		t.Fatal("Ctrl+A selected page text instead of focused #ob-address")
	}

	if err := p.Focus(ctx, "note"); err != nil {
		t.Fatal(err)
	}
	if !s.hasFocusedEditable() {
		t.Fatal("hasFocusedEditable() = false when <textarea> is focused")
	}

	if err := p.Focus(ctx, "go"); err != nil {
		t.Fatal(err)
	}
	if s.hasFocusedEditable() {
		t.Fatal("hasFocusedEditable() = true when <button> is focused")
	}
}

func TestCtrlTabNotSwallowedByTabKey(t *testing.T) {
	t.Parallel()

	app := &focusScreen{fakeScreen: &fakeScreen{}, ids: []string{"a", "b"}}
	s := &shell{app: app, ctx: context.Background()}

	for _, mods := range []modifiers{
		{Control: true},
		{Control: true, Shift: true},
		{Meta: true},
		{Alt: true},
	} {
		taken, err := s.tabKey(true, mods)
		if err != nil {
			t.Fatalf("tabKey(%+v) err = %v", mods, err)
		}
		if taken {
			t.Fatalf("tabKey(%+v) swallowed Tab, want passthrough", mods)
		}
		if app.nexts != 0 || app.prevs != 0 {
			t.Fatalf("tabKey(%+v) moved focus: nexts=%d prevs=%d", mods, app.nexts, app.prevs)
		}
	}
}

func TestKeyEventNameBrowserShortcuts(t *testing.T) {
	t.Parallel()

	cases := []struct {
		key  ebiten.Key
		mods modifiers
		want string
	}{
		{ebiten.KeyTab, modifiers{}, "tab"},
		{ebiten.KeyTab, modifiers{Shift: true}, "shift+tab"},
		{ebiten.KeyTab, modifiers{Control: true}, "ctrl+tab"},
		{ebiten.KeyTab, modifiers{Control: true, Shift: true}, "ctrl+shift+tab"},
		{ebiten.KeyPageDown, modifiers{}, "pagedown"},
		{ebiten.KeyPageDown, modifiers{Control: true}, "ctrl+pagedown"},
		{ebiten.KeyPageUp, modifiers{}, "pageup"},
		{ebiten.KeyPageUp, modifiers{Control: true}, "ctrl+pageup"},
		{ebiten.KeyD, modifiers{}, "d"},
		{ebiten.KeyD, modifiers{Alt: true}, "alt+d"},
		{ebiten.KeyDigit1, modifiers{}, "1"},
		{ebiten.KeyDigit1, modifiers{Control: true}, "ctrl+1"},
		{ebiten.KeyDigit9, modifiers{Control: true}, "ctrl+9"},
		{ebiten.KeyF6, modifiers{}, "f6"},
		{ebiten.KeyF12, modifiers{}, "f12"},
	}

	for _, c := range cases {
		if got := keyEventName(c.key, c.mods); got != c.want {
			t.Fatalf("keyEventName(%v, %+v) = %q, want %q", c.key, c.mods, got, c.want)
		}
	}
}

type forwardDeleteScreen struct {
	fakeScreen
	got []string
}

func (f *forwardDeleteScreen) Delete(context.Context) error {
	f.got = append(f.got, "delete")
	return nil
}

func (f *forwardDeleteScreen) DeleteWordForward(context.Context) error {
	f.got = append(f.got, "delete-word-forward")
	return nil
}

func TestDeleteAndCtrlDeleteDelivery(t *testing.T) {
	t.Parallel()

	screen := &forwardDeleteScreen{}
	s := &shell{app: screen, ctx: context.Background(), watched: newKeyWatch()}

	// Plain Delete on first frame (duration 1).
	s.input = tickInput{
		pressed:       func(k ebiten.Key) bool { return k == ebiten.KeyDelete },
		pressDuration: func(k ebiten.Key) int { if k == ebiten.KeyDelete { return 1 }; return 0 },
	}
	if err := s.keys(); err != nil {
		t.Fatal(err)
	}

	// Ctrl+Delete on repeat tick (duration backspaceRepeatAt + backspaceRepeatEvery).
	s.input = tickInput{
		pressed: func(k ebiten.Key) bool {
			return k == ebiten.KeyDelete || k == ebiten.KeyControl
		},
		pressDuration: func(k ebiten.Key) int {
			if k == ebiten.KeyDelete {
				return backspaceRepeatAt + backspaceRepeatEvery
			}
			return 0
		},
	}
	if err := s.keys(); err != nil {
		t.Fatal(err)
	}

	// Shift+Delete must not trigger forward Delete.
	s.input = tickInput{
		pressed: func(k ebiten.Key) bool {
			return k == ebiten.KeyDelete || k == ebiten.KeyShift
		},
		pressDuration: func(k ebiten.Key) int {
			if k == ebiten.KeyDelete {
				return 1
			}
			return 0
		},
	}
	if err := s.keys(); err != nil {
		t.Fatal(err)
	}

	want := []string{"delete", "delete-word-forward"}
	if !slices.Equal(screen.got, want) {
		t.Fatalf("got %q, want %q", screen.got, want)
	}
}
