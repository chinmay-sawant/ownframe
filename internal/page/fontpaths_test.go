package page

import (
	"slices"
	"testing"
)

func TestFontPathsReachRenderState(t *testing.T) {
	paths := []string{"/fonts/symbols.ttf"}
	p, err := New(Config{HTML: "<p>x</p>", Width: 200, Height: 100, FontPaths: paths})
	if err != nil {
		t.Fatal(err)
	}
	paths[0] = "changed"
	if got := renderState(p).FontPaths; !slices.Equal(got, []string{"/fonts/symbols.ttf"}) {
		t.Fatalf("FontPaths = %q", got)
	}
}
