package render

import (
	"context"
	"fmt"

	"github.com/chinmay-sawant/blinkless/css"
	"github.com/chinmay-sawant/blinkless/layout"
)

// RelayoutElement lays one retained element out again.
// The error is the one layout.RelayoutElement returned, with no extra wrap.
func RelayoutElement(
	ctx context.Context,
	doc *css.Document,
	prev *layout.Display,
	elementID string,
	options layout.Options,
) (patch *layout.ElementPatch, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("render: relayout element %s panic: %v", elementID, r)
		}
	}()

	options.HostRoundedBackgrounds = true

	return layout.RelayoutElement(ctx, doc, prev, elementID, options)
}

// RelayoutElements lays several retained elements out in one engine pass and
// builds the patched display once.
func RelayoutElements(
	ctx context.Context,
	doc *css.Document,
	prev *layout.Display,
	elementIDs []string,
	options layout.Options,
) (disp *layout.Display, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("render: relayout elements panic: %v", r)
		}
	}()

	options.HostRoundedBackgrounds = true

	return layout.RelayoutElements(ctx, doc, prev, elementIDs, options)
}

// RelayoutElementWithOverrides lays one retained element out again with
// sampled CSS overrides, recovering engine panics.
func RelayoutElementWithOverrides(
	ctx context.Context,
	doc *css.Document,
	prev *layout.Display,
	elementID string,
	overrides []layout.Override,
	options layout.Options,
) (patch *layout.ElementPatch, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("render: relayout element %s with overrides panic: %v", elementID, r)
		}
	}()

	options.HostRoundedBackgrounds = true

	return layout.RelayoutElementWithOverrides(ctx, doc, prev, elementID, overrides, options)
}

// RelayoutElementsWithOverrides lays several retained elements out again in one
// engine pass, each with its own sampled CSS overrides, recovering engine
// panics. A non-nil display with an error means the engine patched some
// containing blocks before one failed; see layout.ErrPartialRelayout.
func RelayoutElementsWithOverrides(
	ctx context.Context,
	doc *css.Document,
	prev *layout.Display,
	overrides []layout.Override,
	options layout.Options,
) (disp *layout.Display, err error) {
	defer func() {
		if r := recover(); r != nil {
			disp, err = nil, fmt.Errorf("render: relayout elements with overrides panic: %v", r)
		}
	}()

	options.HostRoundedBackgrounds = true

	return layout.RelayoutElementsWithOverrides(ctx, doc, prev, overrides, options)
}

// RestampTransforms re-projects retained 3D transforms and perspectives,
// recovering engine panics.
func RestampTransforms(
	ctx context.Context,
	doc *css.Document,
	prev *layout.Display,
	overrides []layout.TransformOverride,
	options layout.Options,
) (patch *layout.ElementPatch, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("render: restamp transforms panic: %v", r)
		}
	}()

	return layout.RestampTransforms(ctx, doc, prev, overrides, options)
}

// RestyleInlineSVG applies inline SVG paint overrides,
// recovering engine panics.
func RestyleInlineSVG(
	ctx context.Context,
	doc *css.Document,
	prev *layout.Display,
	overrides []layout.SVGPaintOverride,
	options layout.Options,
) (patch *layout.ElementPatch, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("render: restyle inline svg panic: %v", r)
		}
	}()

	return layout.RestyleInlineSVG(ctx, doc, prev, overrides, options)
}
