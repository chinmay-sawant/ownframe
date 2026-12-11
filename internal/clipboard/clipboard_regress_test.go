package clipboard

import "testing"

func TestClipTooBig(t *testing.T) {
	if clipTooBig(maxWinClipBytes) || !clipTooBig(maxWinClipBytes+1) {
		t.Fatal("clipTooBig boundary wrong")
	}
}
