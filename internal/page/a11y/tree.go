package a11y

import (
	"github.com/chinmay-sawant/blinkless/layout"
	"github.com/chinmay-sawant/blinkless/markup"
	"github.com/chinmay-sawant/ownframe/internal/host"
)

// View is the page data one tree reads.
type View struct {
	Title    string
	Boxes    []layout.Box
	Controls map[string]Control
	Focused  string
	Document uint64
	Revision uint64
}

// Tree returns the current snapshot. A missing state or a zero document
// is unavailable. The parsed root is cached on s.
func Tree(s *State, view View) (host.AccessibilityTree, error) {
	if s == nil || s.document == 0 {
		return host.AccessibilityTree{}, host.ErrAccessibilityUnavailable
	}
	root, err := s.ensureRoot()
	if err != nil {
		return host.AccessibilityTree{}, err
	}
	view.Document = s.document
	tree := build(root, view, s.index(), s.nodeCount)
	s.nodeCount = len(tree.Nodes)
	return tree, nil
}

type builder struct {
	controls map[string]Control
	focusID  string
	tree     host.AccessibilityTree
	focused  host.AccessibilityNodeID
	names    Names
	boxes    map[string]*layout.Box
	counts   map[string]int
	nodeBox  map[*markup.Node]layout.Box
}

func newBuilder(root *markup.Node, view View, names Names, capacity int) *builder {
	boxes, counts := UniqueBoxes(view.Boxes)
	b := &builder{
		controls: view.Controls,
		focusID:  view.Focused,
		names:    names,
		boxes:    boxes,
		counts:   counts,
		nodeBox:  nodeBoxesForRoles(root, view.Boxes),
	}
	b.tree.Nodes = make([]host.AccessibilityNode, 1, max(1, capacity))
	b.tree.Nodes[0] = host.AccessibilityNode{
		ID:   "document",
		Role: host.AccessibilityDocument,
		Name: view.Title,
	}
	return b
}

func build(root *markup.Node, view View, names Names, capacity int) host.AccessibilityTree {
	b := newBuilder(root, view, names, capacity)
	b.walk(root, 0, "")
	b.tree.Document = view.Document
	b.tree.Revision = view.Revision
	b.tree.Root = "document"
	b.tree.Focused = b.focused
	return b.tree
}

func (b *builder) walk(n *markup.Node, parent int, path string) {
	if n == nil {
		return
	}
	if n.Type == markup.TypeText {
		b.appendText(n, parent, path)
		return
	}
	if n.Type != markup.TypeElement || Hidden(n) {
		return
	}
	role, ok := Role(n)
	if ok {
		id := ID(n, path, b.names.IDs)
		node := b.makeNode(
			n,
			id,
			b.tree.Nodes[parent].ID,
			role,
		)
		b.tree.Nodes = append(b.tree.Nodes, node)
		b.tree.Nodes[parent].Children = append(b.tree.Nodes[parent].Children, id)
		if node.Focused {
			b.focused = id
		}
		parent = len(b.tree.Nodes) - 1
	}
	for i, child := range n.Children {
		b.walk(child, parent, ChildPath(path, i))
	}
}

func (b *builder) appendText(n *markup.Node, parent int, path string) {
	name := collapseSpaces(n.Text)
	if name == "" || TextNamedByParent(b.tree.Nodes[parent].Role) {
		return
	}
	id := host.AccessibilityNodeID("path:" + path)
	node := host.AccessibilityNode{
		ID:     id,
		Parent: b.tree.Nodes[parent].ID,
		Role:   host.AccessibilityText,
		Name:   name,
	}
	b.tree.Nodes = append(b.tree.Nodes, node)
	b.tree.Nodes[parent].Children = append(b.tree.Nodes[parent].Children, id)
}
