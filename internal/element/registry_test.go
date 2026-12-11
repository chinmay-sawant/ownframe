package element

import "testing"

func TestRegistryDisposeRemovesOrder(t *testing.T) {
	r := NewRegistry()
	r.GetOrCreate("row-1", "div")
	r.Dispose("row-1")
	r.GetOrCreate("row-1", "div")
	if got := len(r.All()); got != 1 {
		t.Fatalf("All() len = %d, want 1", got)
	}
}

func TestAttachUndoNilMetadataKeepsEpoch(t *testing.T) {
	n := &Node{}
	n.AttachUndo(UndoRef{Identity: "x", Epoch: 3})
	n.Metadata = nil
	if ref, ok := n.UndoReference(); !ok || ref.Epoch != 3 {
		t.Fatalf("ref = %+v ok=%v", ref, ok)
	}
}
