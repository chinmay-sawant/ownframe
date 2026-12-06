package video

import (
	"bytes"
	"image/png"
)

// pngFast leaves the data uncompressed: a page takes one picture per frame and
// the bytes never leave the process, so the 0.2 ms it takes beats the 5 ms of
// the fastest deflate level. The picture is lossless.
var pngFast = png.Encoder{CompressionLevel: png.NoCompression} //nolint:gochecknoglobals // reason: read-only encoder settings.

// PNG encodes the picture for a page, which takes images as encoded bytes.
func (f Frame) PNG() []byte {
	var buf bytes.Buffer

	buf.Grow(len(f.Image.Pix) + len(f.Image.Pix)/16) //nolint:mnd // reason: room for the PNG framing around raw rows.

	if err := pngFast.Encode(&buf, f.Image); err != nil {
		return nil
	}

	return buf.Bytes()
}
