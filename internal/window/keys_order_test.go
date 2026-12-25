package window

import (
	"context"
	"slices"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

type orderScreen struct {
	fakeScreen
	got []string
}

func (s *orderScreen) Type(_ context.Context, text string) error {
	s.got = append(s.got, "type "+text)

	return nil
}

func (s *orderScreen) KeyDown(_ context.Context, key string) error {
	s.got = append(s.got, "down "+key)

	return nil
}

func (s *orderScreen) Submit(context.Context) error {
	s.got = append(s.got, "submit")

	return nil
}

// One tick carries characters and Enter with no order between them.
func TestEnterInTheSameTickAsCharacters(t *testing.T) {
	cases := []struct {
		name, chars string
		want        []string
	}{
		// "s" then Enter, the quick end of a word. Enter, then "s", reads the
		// same here and also comes out in this order.
		{"one character", "s", []string{"type s", "down enter", "submit"}},
		// A stalled tick keeps keys first, so text typed after Enter never
		// joins the line before it.
		{"several characters", "cd", []string{"down enter", "type cd", "submit"}},
		{"no characters", "", []string{"down enter", "submit"}},
	}

	for _, tc := range cases {
		screen := &orderScreen{}
		enter := func(key ebiten.Key) bool { return key == ebiten.KeyEnter }
		s := &shell{app: screen, ctx: context.Background(), watched: newKeyWatch()}
		s.input = tickInput{
			pressed:     enter,
			justPressed: enter,
			chars:       func(buf []rune) []rune { return append(buf, []rune(tc.chars)...) },
		}

		if err := s.keys(); err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}

		if !slices.Equal(screen.got, tc.want) {
			t.Errorf("%s: screen got %q, want %q", tc.name, screen.got, tc.want)
		}
	}
}
