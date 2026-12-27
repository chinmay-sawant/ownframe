package form

// MaxFieldHistory caps the number of undo or redo entries kept per field ID.
const MaxFieldHistory = 64

// EditSnapshot holds one field value and its caret/selection state for undo/redo.
type EditSnapshot struct {
	Value  string
	Caret  int
	Anchor int
	All    bool
}

// FieldHistory holds bounded undo and redo stacks for one editable field.
type FieldHistory struct {
	undo []EditSnapshot
	redo []EditSnapshot
}

func (s *State) fieldHistory(id string, create bool) *FieldHistory {
	if s == nil || id == "" {
		return nil
	}
	if s.History == nil {
		if !create {
			return nil
		}
		s.History = make(map[string]*FieldHistory)
	}
	h := s.History[id]
	if h == nil && create {
		h = &FieldHistory{}
		s.History[id] = h
	}
	return h
}

func appendCapped(stack []EditSnapshot, snap EditSnapshot) []EditSnapshot {
	stack = append(stack, snap)
	if len(stack) > MaxFieldHistory {
		copy(stack, stack[len(stack)-MaxFieldHistory:])
		stack = stack[:MaxFieldHistory]
	}
	return stack
}

// PushUndo records a pre-edit snapshot for id and clears its redo stack.
func (s *State) PushUndo(id string, snap EditSnapshot) {
	h := s.fieldHistory(id, true)
	if h == nil {
		return
	}
	h.undo = appendCapped(h.undo, snap)
	h.redo = h.redo[:0]
}

// CanUndo reports whether id has at least one undo snapshot.
func (s *State) CanUndo(id string) bool {
	h := s.fieldHistory(id, false)
	return h != nil && len(h.undo) > 0
}

// CanRedo reports whether id has at least one redo snapshot.
func (s *State) CanRedo(id string) bool {
	h := s.fieldHistory(id, false)
	return h != nil && len(h.redo) > 0
}

// PopUndo pops the most recent undo snapshot for id and pushes current onto
// its redo stack.
func (s *State) PopUndo(id string, current EditSnapshot) (EditSnapshot, bool) {
	h := s.fieldHistory(id, false)
	if h == nil || len(h.undo) == 0 {
		return EditSnapshot{}, false
	}
	last := h.undo[len(h.undo)-1]
	h.undo = h.undo[:len(h.undo)-1]
	h.redo = appendCapped(h.redo, current)
	return last, true
}

// PopRedo pops the most recent redo snapshot for id and pushes current onto
// its undo stack.
func (s *State) PopRedo(id string, current EditSnapshot) (EditSnapshot, bool) {
	h := s.fieldHistory(id, false)
	if h == nil || len(h.redo) == 0 {
		return EditSnapshot{}, false
	}
	last := h.redo[len(h.redo)-1]
	h.redo = h.redo[:len(h.redo)-1]
	h.undo = appendCapped(h.undo, current)
	return last, true
}
