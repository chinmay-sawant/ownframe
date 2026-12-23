package render

import (
	"context"
	"fmt"

	"github.com/chinmay-sawant/blinkless/css"
	"github.com/chinmay-sawant/blinkless/layout"
	"github.com/chinmay-sawant/ownframe/internal/host"
)

// DisplayListDocument turns an already styled document into vector
// operations. It is the layout half of DisplayListState, without the parse
// and the cascade.
func DisplayListDocument(
	ctx context.Context,
	styled *css.Document,
	images func(src string) ([]byte, error),
) (*Display, error) {
	return DisplayListDocumentOptions(ctx, styled, layout.Options{
		Images:                 images,
		HostRoundedBackgrounds: true,
	})
}

// DisplayListDocumentOptions turns an already styled document into vector
// operations with the given engine options. The RetainState option keeps the
// layout state a single element patch needs.
func DisplayListDocumentOptions(
	ctx context.Context,
	styled *css.Document,
	options layout.Options,
) (*Display, error) {
	if ctx == nil {
		return nil, host.ErrNilContext
	}
	display, err := layout.DisplayListOptions(ctx, styled, options)
	if err != nil {
		return nil, fmt.Errorf("render: display: %w", err)
	}

	return display, nil
}

// ReleaseDisplay returns a superseded display list to the engine pool. The
// caller must not read display.Boxes or display.Ops afterwards: the next
// DisplayListOptions call may reuse the pooled backing arrays.
func ReleaseDisplay(d *Display) {
	if d == nil {
		return
	}
	d.Release()
}
