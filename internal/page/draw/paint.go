package draw

import (
	"context"
	"image"

	"github.com/chinmay-sawant/blinkless/layout"

	"github.com/chinmay-sawant/ownframe/internal/render"
	"github.com/chinmay-sawant/skialess/bitmap"
)

// Picture paints d to a bitmap. A nil or empty list returns nil, nil.
func Picture(d *layout.Display) (image.Image, error) {
	return bitmap.Paint(d)
}

// PictureViewport paints only the rect region of d to a bitmap, allocating a
// canvas sized to rect rather than the full display.
func PictureViewport(d *layout.Display, rect image.Rectangle) (image.Image, error) {
	return bitmap.Viewport(d, rect, 1)
}

// PaintSource lays source out and paints it. PNG uses it when the page
// has no retained picture yet.
func PaintSource(
	ctx context.Context,
	source string,
	w, h int,
	state render.State,
) (image.Image, error) {
	display, err := render.DisplayListState(ctx, source, w, h, state)
	if err != nil {
		return nil, err
	}

	return bitmap.Paint(display)
}
