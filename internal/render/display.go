// Package render reads a placement from layout.DisplayList. blinkless returns
// that list and no page bitmap. Fallback pages and Page.PNG fill pixels with
// bitmap.Paint, and the window fills them with internal/replay. DisplayList
// keeps the operations. This package never imports replay; replay imports
// render. It does not build a PDF.
package render

import (
	"context"
	"fmt"

	"github.com/chinmay-sawant/blinkless/css"
	"github.com/chinmay-sawant/blinkless/html"
	"github.com/chinmay-sawant/blinkless/layout"
	"github.com/chinmay-sawant/ownframe/internal/host"
	"github.com/chinmay-sawant/skialess/replayable"
)

// Replayable reports whether the replay painter can draw every operation in
// display without falling back to the bitmap rasterizer.
func Replayable(display *layout.Display) bool {
	return replayable.Replayable(display)
}

// DisplayOp is one vector op from layout under a local name.
// Read payloads via accessors; zero value has none.
type DisplayOp = layout.DisplayOp

// Display is a retained display list plus its canvas size.
type Display = layout.Display

// DisplayList parses source and returns vector ops for width, height.
// Paint stays the entry for pictures, including GET /frame.png.
func DisplayList(ctx context.Context, source string, width, height int) (*Display, error) {
	return DisplayListState(ctx, source, width, height, State{})
}

// DisplayListState is DisplayList with pointer and focus state.
func DisplayListState(ctx context.Context, source string, width, height int, state State) (*Display, error) {
	if ctx == nil {
		return nil, host.ErrNilContext
	}
	doc, err := html.Parse([]byte(source))
	if err != nil {
		return nil, fmt.Errorf("render: parse: %w", err)
	}

	styled, err := css.Apply(ctx, doc, state.options(width, height))
	if err != nil {
		return nil, fmt.Errorf("render: css: %w", err)
	}

	display, err := layout.DisplayListOptions(ctx, styled, layout.Options{
		Images:                 state.Images,
		RetainState:            state.RetainState,
		CullWindow:             state.CullWindow,
		HostRoundedBackgrounds: true,
	})
	if err != nil {
		return nil, fmt.Errorf("render: display: %w", err)
	}

	return display, nil
}
