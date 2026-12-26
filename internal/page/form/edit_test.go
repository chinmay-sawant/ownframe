package form

import "testing"

func TestInsertBackspaceDelete(t *testing.T) {
	t.Parallel()

	c := Control{Value: "abcd", MaxLength: 8}
	next, pos, _, ok := InsertValue(c, 2, 2, "X")
	if !ok || next.Value != "abXcd" || pos != 3 {
		t.Fatalf("insert %q %d %v", next.Value, pos, ok)
	}
	next, pos, _, ok = BackspaceValue(next, 3, 3)
	if !ok || next.Value != "abcd" || pos != 2 {
		t.Fatalf("backspace %q %d %v", next.Value, pos, ok)
	}
	next, pos, _, ok = DeleteWordValue(next, 2, 2)
	if !ok || next.Value != "cd" || pos != 0 {
		t.Fatalf("delete %q %d %v", next.Value, pos, ok)
	}
	c = Control{MaxLength: 2}
	next, pos, _, ok = InsertValue(c, 0, 0, "abcdef")
	if !ok || next.Value != "ab" || pos != 2 {
		t.Fatalf("clamp insert %q %d %v", next.Value, pos, ok)
	}
}

func TestDeleteValueAndDeleteWordForward(t *testing.T) {
	t.Parallel()

	c := Control{Value: "hello world"}
	next, pos, _, ok := DeleteValue(c, 0, 0)
	if !ok || next.Value != "ello world" || pos != 0 {
		t.Fatalf("delete at 0: %q %d %v", next.Value, pos, ok)
	}

	next, pos, _, ok = DeleteValue(next, 2, 5)
	if !ok || next.Value != "elworld" || pos != 2 {
		t.Fatalf("delete selection: %q %d %v", next.Value, pos, ok)
	}

	if _, _, _, ok := DeleteValue(next, len(next.Value), len(next.Value)); ok {
		t.Fatal("delete at end should be a no-op")
	}

	w := Control{Value: "hello world again"}
	next, pos, _, ok = DeleteWordForwardValue(w, 0, 0)
	if !ok || next.Value != "world again" || pos != 0 {
		t.Fatalf("delete word forward at 0: %q %d %v", next.Value, pos, ok)
	}

	next, pos, _, ok = DeleteWordForwardValue(next, 5, 5)
	if !ok || next.Value != "world" || pos != 5 {
		t.Fatalf("delete word forward at space: %q %d %v", next.Value, pos, ok)
	}

	if _, _, _, ok := DeleteWordForwardValue(next, 5, 5); ok {
		t.Fatal("delete word forward at end should be a no-op")
	}
}

func TestFieldHistoryCapAndStacks(t *testing.T) {
	t.Parallel()

	s := NewDoc(1)
	for i := 0; i < MaxFieldHistory+10; i++ {
		s.PushUndo("a", EditSnapshot{Value: "v", Caret: i, Anchor: i})
	}
	count := 0
	for s.CanUndo("a") {
		snap, ok := s.PopUndo("a", EditSnapshot{Value: "cur"})
		if !ok {
			t.Fatal("expected undo snapshot")
		}
		if count == 0 && snap.Caret != MaxFieldHistory+9 {
			t.Fatalf("top caret = %d, want %d", snap.Caret, MaxFieldHistory+9)
		}
		count++
	}
	if count != MaxFieldHistory {
		t.Fatalf("undo depth = %d, want %d", count, MaxFieldHistory)
	}
}
