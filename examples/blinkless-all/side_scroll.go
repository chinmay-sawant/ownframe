package main

import (
	"context"
	"fmt"
	"regexp"

	"github.com/chinmay-sawant/ownframe"
)

// sideWheelStep is how many CSS pixels one wheel notch moves the tab list.
const sideWheelStep = 40

// sideWheel scrolls the fixed tab list when the pointer is over it. The window
// only pans the page on a wheel event, so the pinned list, which has more tabs
// than a short window shows, moves its own content through a relative top
// offset and draws a thumb. preserveSideScroll carries that offset across tab
// loads so clicking a scrolled tab keeps the list positioned on the selection.
func sideWheel(page *ownframe.Page) func(context.Context, float64, float64, float64, float64) (bool, error) {
	return func(ctx context.Context, x, y, _, dy float64) (bool, error) {
		side, in := sideScrollBoxes(page)
		if side == nil || in == nil {
			return false, nil
		}

		_, scrollY := page.Scroll().ScrollOffset()
		vy := y - float64(scrollY)

		if x < side.X || x > side.X+side.W || vy < side.Y || vy > side.Y+side.H {
			return false, nil
		}

		limit := in.H - side.H
		if limit <= 0 {
			return true, nil
		}

		off := side.Y - in.Y
		nextOff := min(max(off-dy*sideWheelStep, 0), limit)
		inStyle, barStyle := sideScrollStyles(nextOff, side.H, in.H)

		// Include #side in the patch batch so RelayoutElements lays out
		// #side-in from #side's fixed origin (0) rather than #side-in's
		// previous relative-offset box Y.
		err := page.PatchElements(ctx, []ownframe.ElementPatch{
			{ID: "side-in", Edits: []ownframe.ElementEdit{{Attribute: "style", Value: inStyle}}},
			{ID: "side-bar", Edits: []ownframe.ElementEdit{{Attribute: "style", Value: barStyle}}},
			{ID: "side", Edits: []ownframe.ElementEdit{{Attribute: "data-scroll", Value: fmt.Sprintf("%d", int(nextOff))}}},
		})
		if err == nil {
			return true, nil
		}

		// The engine refuses a subtree patch on a page with anchored boxes, so
		// rewrite the two styles in the source and reload it in place.
		src := applySideScroll(page.HTML(), inStyle, barStyle)

		return true, page.Load(ctx, src, ownframe.LoadOptions{ReplaceCurrent: true})
	}
}

func sideScrollBoxes(page *ownframe.Page) (side, in *ownframe.Box) {
	boxes := page.Boxes()
	for i := range boxes {
		switch boxes[i].ID {
		case "side":
			side = &boxes[i]
		case "side-in":
			in = &boxes[i]
		}
	}

	return side, in
}

func sideScrollStyles(off, sideH, inH float64) (inStyle, barStyle string) {
	limit := inH - sideH
	off = min(max(off, 0), limit)

	thumb := sideH * sideH / inH
	thumbTop := off / limit * (sideH - thumb)

	if int(off) == 0 {
		inStyle = "position:relative;top:0px"
	} else {
		inStyle = fmt.Sprintf("position:relative;top:-%dpx", int(off))
	}

	barStyle = fmt.Sprintf("top:%dpx;height:%dpx", int(thumbTop), int(thumb))

	return inStyle, barStyle
}

func applySideScroll(src, inStyle, barStyle string) string {
	src = sideInStyle.ReplaceAllString(src, `${1}`+inStyle+`"`)
	src = sideBarStyle.ReplaceAllString(src, `${1}`+barStyle+`"`)

	return src
}

// preserveSideScroll copies the current right-side tab list scroll position
// into nextHTML so switching tabs does not reset the sidebar back to the top.
func preserveSideScroll(page *ownframe.Page, nextHTML string) string {
	side, in := sideScrollBoxes(page)
	if side == nil || in == nil {
		return nextHTML
	}

	if in.H <= side.H {
		return nextHTML
	}

	off := side.Y - in.Y
	if off <= 0 {
		return nextHTML
	}

	inStyle, barStyle := sideScrollStyles(off, side.H, in.H)

	return applySideScroll(nextHTML, inStyle, barStyle)
}

var (
	sideInStyle  = regexp.MustCompile(`(id="side-in" style=")[^"]*"`)
	sideBarStyle = regexp.MustCompile(`(id="side-bar" class="sidebar" style=")[^"]*"`)
)
