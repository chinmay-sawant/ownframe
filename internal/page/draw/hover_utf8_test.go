package draw

import "testing"

func TestExtractIdentifierUTF8(t *testing.T) {
	if got := extractIdentifier("café:hover"); got != "café" {
		t.Fatalf("got %q", got)
	}
}
