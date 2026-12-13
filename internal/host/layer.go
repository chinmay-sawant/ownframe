package host

import (
	"github.com/chinmay-sawant/blinkless/layout"
	"github.com/chinmay-sawant/skialess/layer"
)

// LayerSpec asks the renderer to composite one element as a retained layer.
// A page supplies these through LayerSource; the renderer owns resolution,
// caching, and damage.
type LayerSpec = layer.LayerSpec

// LayerSource is the optional screen role the window asks for this frame's
// promoted elements. A screen without it keeps the direct replay path.
type LayerSource = layer.LayerSource

// InvertLayerMatrix returns the inverse of a 2D layer matrix. It is exported
// so a page can derive LayerSpec.Base from the sampled operation matrix.
func InvertLayerMatrix(m layout.Matrix2D) (layout.Matrix2D, bool) {
	return layer.InvertLayerMatrix(m)
}
