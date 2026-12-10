package springs

import "strings"

// The CSS lanes repeat the spring properties with plain @keyframes. They use
// elements the springs never touch, so the two motion drivers do not write the
// same operations. A click flips the lane's class between "on" and "off"; the
// click handler republishes the page and the automatic CSS driver plays the
// animation that class names.

const (
	classOn  = "on"
	classOff = "off"
)

// cssLane returns the lane key of a clicked lane or element, or "" for a box
// that is not a CSS lane.
func cssLane(clicked string) string {
	key, ok := strings.CutPrefix(clicked, "css-lane-")
	if !ok {
		key, ok = strings.CutPrefix(clicked, "css-")
	}
	if !ok {
		return ""
	}

	return key
}

func (a *App) toggleCSS(clicked string) {
	key := cssLane(clicked)
	if key == "" {
		return
	}
	if a.view.CSS[key] == classOn {
		a.view.CSS[key] = classOff
	} else {
		a.view.CSS[key] = classOn
	}
}
