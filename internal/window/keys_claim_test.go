package window

import (
	"context"
	"slices"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

type claimScreen struct {
	orderScreen
	claim bool
	focus string
}

func (s *claimScreen) ClaimKey(string) bool { return s.claim }
func (s *claimScreen) FocusID() string      { return s.focus }

func (s *claimScreen) Focus(_ context.Context, id string) error {
	s.focus = id
	s.got = append(s.got, "focus "+id)

	return nil
}

func (s *claimScreen) FocusNext(ctx context.Context) error { return s.Focus(ctx, "next") }
func (s *claimScreen) FocusPrev(ctx context.Context) error { return s.Focus(ctx, "prev") }

// A claimed Tab or Escape reaches KeyDown with the focus left as it was.
func TestClaimedTabAndEscapeReachTheScreen(t *testing.T) {
	cases := []struct {
		name  string
		key   ebiten.Key
		claim bool
		focus string
		want  []string
	}{
		{"tab", ebiten.KeyTab, false, "", []string{"focus next"}},
		{"claimed tab", ebiten.KeyTab, true, "", []string{"down tab"}},
		{"escape", ebiten.KeyEscape, false, "name", []string{"focus ", "down escape"}},
		{"claimed escape", ebiten.KeyEscape, true, "name", []string{"down escape"}},
	}

	for _, tc := range cases {
		screen := &claimScreen{claim: tc.claim, focus: tc.focus}
		s := &shell{app: screen, ctx: context.Background(), watched: newKeyWatch()}
		s.input = tickInput{
			pressed:     func(key ebiten.Key) bool { return key == tc.key },
			justPressed: func(ebiten.Key) bool { return false },
			chars:       func(buf []rune) []rune { return buf },
		}

		if err := s.keys(); err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}

		if !slices.Equal(screen.got, tc.want) {
			t.Errorf("%s: screen got %q, want %q", tc.name, screen.got, tc.want)
		}
	}
}
