package a11y

import (
	"slices"
	"strings"

	"github.com/chinmay-sawant/blinkless/layout"
	"github.com/chinmay-sawant/blinkless/markup"
	"github.com/chinmay-sawant/ownframe/internal/host"
)

// snapshot owns the semantic nodes. A caller can keep or mutate a returned
// tree while later edits update this copy on the page loop.
type snapshot struct {
	tree       host.AccessibilityTree
	slots      map[*markup.Node]int
	roles      []roleSlot
	dependents map[*markup.Node][]int
	dirty      map[int]bool
	anonymous  bool
}

type roleSlot struct {
	source     *markup.Node
	at         int
	control    Control
	controlled bool
}

func newSnapshot(capacity int) *snapshot {
	return &snapshot{slots: make(map[*markup.Node]int, capacity), dependents: make(map[*markup.Node][]int), dirty: make(map[int]bool)}
}

// Password changes never affect the exposed value. Keep secrets out of
// the retained comparison state as well as the detached tree.
func snapshotControl(controls map[string]Control, id string) (Control, bool) {
	c, ok := controls[id]
	if strings.EqualFold(c.Type, "password") {
		c.Value = ""
	}
	return c, ok
}

func (s *snapshot) bind(n *markup.Node, at int, b *builder) {
	s.slots[n] = at
	id := n.Attrs["id"]
	if id == "" {
		s.anonymous = true
	}
	c, ok := snapshotControl(b.controls, id)
	s.roles = append(s.roles, roleSlot{n, at, c, ok})
	// Referenced text, explicit labels and wrapping labels can all name
	// elements outside the edited subtree.
	for _, attr := range []string{"aria-labelledby", "aria-describedby"} {
		for _, key := range strings.Fields(n.Attrs[attr]) {
			if nodes := b.names.IDs[key]; len(nodes) == 1 {
				s.dependents[nodes[0]] = append(s.dependents[nodes[0]], at)
			}
		}
	}
	for _, label := range b.names.Labels[id] {
		s.dependents[label] = append(s.dependents[label], at)
	}
	for parent := b.names.Parents[n]; parent != nil; parent = b.names.Parents[parent] {
		if parent.Name == "label" {
			s.dependents[parent] = append(s.dependents[parent], at)
		}
	}
}

func (s *State) changeText(leaf *markup.Node, value string) {
	cache := s.snapshot
	if cache != nil && leaf.Text != value {
		if (strings.TrimSpace(leaf.Text) == "") != (strings.TrimSpace(value) == "") {
			// A text node entered or left the tree, changing child lists.
			s.snapshot = nil
		} else {
			if i, ok := cache.slots[leaf]; ok {
				cache.tree.Nodes[i].Name = collapseSpaces(value)
			}
			for n := s.names.Parents[leaf]; n != nil; n = s.names.Parents[n] {
				if i, ok := cache.slots[n]; ok {
					cache.dirty[i] = true
				}
				for _, i := range cache.dependents[n] {
					cache.dirty[i] = true
				}
			}
		}
	}
	leaf.Text = value
}

// refresh resolves current layout and form state without regenerating paths.
// Anonymous roles still need a markup walk to match text and tag to boxes.
func (s *snapshot) refresh(root *markup.Node, names Names, v View) {
	b := builder{names: names, controls: v.Controls, focusID: v.Focused}
	b.boxes = make(map[string]*layout.Box, len(s.roles))
	b.counts = make(map[string]int, len(s.roles))
	for _, slot := range s.roles {
		if id := s.tree.Nodes[slot.at].ElementID; id != "" {
			b.boxes[id] = nil
		}
	}
	for i := range v.Boxes {
		box := &v.Boxes[i]
		if _, ok := b.boxes[box.ID]; ok {
			b.boxes[box.ID] = box
			b.counts[box.ID]++
		}
	}
	if s.anonymous {
		b.nodeBox = nodeBoxesForRoles(root, v.Boxes)
	}
	s.tree.Nodes[0].Name = v.Title
	s.tree.Focused = ""
	for i := range s.roles {
		slot := &s.roles[i]
		n := &s.tree.Nodes[slot.at]
		c, ok := snapshotControl(v.Controls, n.ElementID)
		if s.dirty[slot.at] || slot.controlled != ok || slot.control != c || n.Focused != (ok && c.ID == v.Focused) {
			children := n.Children
			*n = b.makeNode(slot.source, n.ID, n.Parent, n.Role)
			n.Children = children
			slot.control, slot.controlled = c, ok
		} else {
			b.setBounds(n, slot.source)
		}
		if n.Focused {
			s.tree.Focused = n.ID
		}
	}
	clear(s.dirty)
}

func (s *snapshot) detach(v View) host.AccessibilityTree {
	tree := s.tree
	tree.Document, tree.Revision = v.Document, v.Revision
	tree.Nodes = slices.Clone(tree.Nodes)
	for i := range tree.Nodes {
		n := &tree.Nodes[i]
		n.Children = slices.Clone(n.Children)
		n.Actions = slices.Clone(n.Actions)
	}
	return tree
}

// CommitText advances the parsed source using the same plain-text changes
// accepted by retained layout. A direct patch can diverge from the source,
// so only an exact baseline with unambiguous text leaves is eligible.
func (s *State) CommitText(previous, source string, edits []Edit) bool {
	if !s.Attached() || s.patched || s.retire || s.source != previous || len(edits) == 0 {
		return false
	}
	names := s.index()
	for _, e := range edits {
		nodes := names.IDs[e.ID]
		if e.Text == nil || *e.Text == "" || len(nodes) != 1 || len(nodes[0].Children) != 1 || nodes[0].Children[0].Type != markup.TypeText {
			return false
		}
	}
	for _, e := range edits {
		s.changeText(names.IDs[e.ID][0].Children[0], *e.Text)
	}
	s.source = source
	return true
}
