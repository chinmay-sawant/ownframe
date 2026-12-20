package gesture

import (
	"reflect"
	"testing"
)

func TestParseCursorImages(t *testing.T) {
	tests := []struct {
		name    string
		in      string
		cands   []CursorCandidate
		keyword string
	}{
		{"empty", "", nil, ""},
		{"keyword only", "pointer", nil, "pointer"},
		{"hotspot", "url(a.png) 2 3, text", []CursorCandidate{{"a.png", 2, 3, true}}, "text"},
		{"no hotspot", "url(a.png), pointer", []CursorCandidate{{"a.png", 0, 0, false}}, "pointer"},
		{"two", "url(a.png), url(b.png) 4 5, move",
			[]CursorCandidate{{"a.png", 0, 0, false}, {"b.png", 4, 5, true}}, "move"},
		{"quoted with comma", `url("a,b.png") 1 1, Text`, []CursorCandidate{{"a,b.png", 1, 1, true}}, "text"},
		{"image-set skipped", "image-set(url(a.png) 1x), crosshair", nil, "crosshair"},
		{"bad hotspot", "url(a.png) x y, text", []CursorCandidate{{"a.png", 0, 0, false}}, "text"},
		{"empty url", "url(), text", nil, "text"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cands, kw := ParseCursorImages(tt.in)
			if !reflect.DeepEqual(cands, tt.cands) || kw != tt.keyword {
				t.Fatalf("got %v %q, want %v %q", cands, kw, tt.cands, tt.keyword)
			}
		})
	}
}
