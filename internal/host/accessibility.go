package host

import (
	"context"
	"errors"
)

// Accessible exposes a detached semantic tree and actions for it.
type Accessible interface {
	AccessibilityTree() (AccessibilityTree, error)
	AccessibilityPerform(ctx context.Context, request AccessibilityRequest) error
}

// AccessibilityRequest identifies one supported action on a tree node.
type AccessibilityRequest struct {
	Document uint64
	Node     AccessibilityNodeID
	Kind     AccessibilityActionKind
	Value    string
	TextEdit *AccessibilityTextEdit
}

// AccessibilityTextEdit describes an edit at Unicode character offsets.
type AccessibilityTextEdit struct {
	Kind       AccessibilityTextEditKind
	Start, End int
}

type AccessibilityTextEditKind uint8

const (
	AccessibilityReplaceText AccessibilityTextEditKind = iota + 1
	AccessibilityCopyText
	AccessibilityCutText
	AccessibilityPasteText
)

var (
	ErrAccessibilityUnavailable = errors.New("ownframe: accessibility tree unavailable")
	ErrAccessibilityStale       = errors.New("ownframe: stale accessibility document")
	ErrAccessibilityNode        = errors.New("ownframe: accessibility node unavailable")
	ErrAccessibilityAction      = errors.New("ownframe: accessibility action unsupported")
	ErrAccessibilityDisabled    = errors.New("ownframe: accessibility node disabled")
	ErrAccessibilityRange       = errors.New("ownframe: invalid accessibility value")
)

type AccessibilityNodeID string
type AccessibilityRole string
type AccessibilityActionKind uint8

const (
	AccessibilityDocument   AccessibilityRole = "document"
	AccessibilityMain       AccessibilityRole = "main"
	AccessibilityNavigation AccessibilityRole = "navigation"
	AccessibilityGroup      AccessibilityRole = "group"
	AccessibilityHeading    AccessibilityRole = "heading"
	AccessibilityParagraph  AccessibilityRole = "paragraph"
	AccessibilityText       AccessibilityRole = "text"
	AccessibilityImage      AccessibilityRole = "image"
	AccessibilityLink       AccessibilityRole = "link"
	AccessibilityButton     AccessibilityRole = "button"
	AccessibilityTextbox    AccessibilityRole = "textbox"
	AccessibilityCheckbox   AccessibilityRole = "checkbox"
	AccessibilityRadio      AccessibilityRole = "radio"
	AccessibilityCombobox   AccessibilityRole = "combobox"
	AccessibilityList       AccessibilityRole = "list"
	AccessibilityListItem   AccessibilityRole = "listitem"
)

const (
	AccessibilityFocus AccessibilityActionKind = iota + 1
	AccessibilityActivate
	AccessibilitySetValue
)

// AccessibilityBounds are CSS pixels in the page content coordinate space.
type AccessibilityBounds struct{ X, Y, W, H float64 }

// AccessibilityNode is one semantic element in document order.
type AccessibilityNode struct {
	ID, Parent                             AccessibilityNodeID
	Children                               []AccessibilityNodeID
	ElementID                              string
	Role                                   AccessibilityRole
	Name, Description, Value               string
	Bounds                                 AccessibilityBounds
	HasBounds                              bool
	Disabled, Focusable, Focused, Password bool
	Checked, HasChecked                    bool
	Actions                                []AccessibilityActionKind
}

// AccessibilityTree is a detached snapshot. Document changes on navigation;
// Revision follows successful page redraws.
type AccessibilityTree struct {
	Document, Revision uint64
	Root, Focused      AccessibilityNodeID
	Nodes              []AccessibilityNode
}
