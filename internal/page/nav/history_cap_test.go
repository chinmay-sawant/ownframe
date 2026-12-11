package nav

import "testing"

func TestHistoryCapKeepsDocIndexesStable(t *testing.T) {
	h := New(Source("<p>0</p>", true))
	for i := 1; i <= MaxEntries+10; i++ {
		prev := h.Doc()
		h.Push(Source("<p>x</p>"+string(rune('a'+i%26)), true))
		if h.Doc() != prev+1 {
			t.Fatalf("Doc %d after %d", h.Doc(), prev)
		}
	}
	if len(h.past) != MaxEntries {
		t.Fatalf("len = %d", len(h.past))
	}
	h.GoTo(h.BackIndex())
	if h.At(h.Doc()).HTML != h.Current().HTML {
		t.Fatal("At/Current disagree")
	}
}
