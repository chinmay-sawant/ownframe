package page

import (
	"context"

	"github.com/chinmay-sawant/ownframe/internal/host"
	"github.com/chinmay-sawant/ownframe/internal/page/a11y"
)

// accessibilityState is the document formFocusState stores.
// The type lives in a11y. The alias keeps the name those files already use.
type accessibilityState = a11y.State

// AccessibilityTree returns current semantics in document order. Call it on
// the page's owning loop; native adapters must queue actions back to that loop.
func (p *Page) AccessibilityTree() (host.AccessibilityTree, error) {
	return a11y.Tree(a11yState(p), accessibilityView(p))
}

func accessibilityView(p *Page) a11y.View {
	controls := map[string]a11y.Control{}
	if st := formState(p); st != nil {
		controls = make(map[string]a11y.Control, len(st.ByID))
		for id, c := range st.ByID {
			controls[id] = accessibilityControl(c)
		}
	}
	return a11y.View{
		Title:    p.title,
		Boxes:    p.boxes,
		Controls: controls,
		Focused:  p.FocusID(),
		Revision: p.generation,
	}
}

func accessibilityControl(c Control) a11y.Control {
	return a11y.Control{
		ID:       c.ID,
		Tag:      c.Tag,
		Type:     c.Type,
		Value:    c.Value,
		Checked:  c.Checked,
		Disabled: c.Disabled,
		Editable: canEdit(c),
	}
}

// AccessibilityPerform runs an advertised action on the page-owning loop.
func (p *Page) AccessibilityPerform(ctx context.Context, request host.AccessibilityRequest) error {
	if err := useContext(ctx); err != nil {
		return err
	}
	tree, err := p.AccessibilityTree()
	if err != nil {
		return err
	}
	return a11y.Perform(
		ctx,
		tree,
		request,
		accessibilityActor{p},
	)
}

// accessibilityActor adapts Page to a11y.Actor.
type accessibilityActor struct{ p *Page }

func (a accessibilityActor) Focus(ctx context.Context, id string) error {
	return a.p.Focus(ctx, id)
}

func (a accessibilityActor) FocusID() string { return a.p.FocusID() }

func (a accessibilityActor) Control(id string) (a11y.Control, bool) {
	c, ok := control(a.p, id)
	if !ok {
		return a11y.Control{}, false
	}
	return accessibilityControl(c), true
}

func (a accessibilityActor) BoxByID(id string) Box { return boxByID(a.p, id) }

func (a accessibilityActor) Lookup(action string) (string, bool) {
	return a.p.nav.Lookup(action)
}

func (a accessibilityActor) Load(ctx context.Context, html string) error {
	return a.p.Load(ctx, html)
}

func (a accessibilityActor) ClickControl(ctx context.Context, box Box) error {
	return clickControl(ctx, a.p, box)
}

func (a accessibilityActor) IMEReplace(ctx context.Context, start, end int, insert string, caret int) error {
	return a.p.IMEReplace(
		ctx,
		start,
		end,
		insert,
		caret,
	)
}

func commitAccessibility(p *Page, source string) {
	s := a11yState(p)
	if s == nil {
		s = &accessibilityState{}
		setA11yState(p, s)
	}
	s.Commit(source)
}

func invalidateAccessibilityDocument(p *Page) {
	a11yState(p).Invalidate()
}

// refreshAccessibility puts the patch's edits into the accessibility tree and
// retires the document, so an old tree is not served as current. A tree no
// client asked for yet has no parsed root to edit, so the patch is skipped and
// the next client parses the committed source. A tree that is attached walks
// only the edited root.
func refreshAccessibility(p *Page, id string, edits []ElementEdit) {
	s := a11yState(p)
	if s == nil || !s.Attached() {
		return
	}
	s.Apply(id, accessibilityEdits(edits))
	invalidateAccessibilityDocument(p)
	commitAccessibility(p, s.Source())
}

func accessibilityEdits(edits []ElementEdit) []a11y.Edit {
	out := make([]a11y.Edit, len(edits))
	for i, e := range edits {
		out[i] = a11y.Edit{
			ID:              e.ID,
			Attribute:       e.Attribute,
			Value:           e.Value,
			Text:            e.Text,
			RemoveAttribute: e.RemoveAttribute,
			AddClass:        e.AddClass,
			RemoveClass:     e.RemoveClass,
			ToggleClass:     e.ToggleClass,
			Remove:          e.Remove,
			InnerHTML:       e.InnerHTML,
			AppendHTML:      e.AppendHTML,
		}
	}
	return out
}

func commitAccessibilityChanges(p *Page, previous, executed string, plan *subtreePatchPlan) {
	s := a11yState(p)
	if s.Attached() && plan.source == executed && previous == s.Source() {
		edits := make([]a11y.Edit, 0, len(plan.patches))
		for _, patch := range plan.patches {
			if len(patch.Edits) != 1 || patch.Edits[0].Text == nil {
				commitAccessibility(p, executed)
				return
			}
			edits = append(edits, a11y.Edit{ID: patch.ID, Text: patch.Edits[0].Text})
		}
		if s.CommitText(previous, executed, edits) {
			return
		}
	}
	commitAccessibility(p, executed)
}
