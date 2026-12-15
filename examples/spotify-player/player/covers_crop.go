package player

import (
	"bytes"
	"image"
	"image/draw"
	"image/jpeg"
	_ "image/png"
)

const (
	shelfCoverAspectW = 4
	shelfCoverAspectH = 3
	heroCoverAspectW  = 16
	heroCoverAspectH  = 9
	coverJPEGQuality  = 85
	coverCenterDiv    = 2
	coverRoundHalf    = 0.5
)

// cropCover center-crops encoded artwork to aspectW:aspectH and encodes JPEG.
// It keeps layout from re-encoding oversized background crops on every layout.
func cropCover(data []byte, aspectW, aspectH int) []byte {
	if len(data) == 0 || aspectW <= 0 || aspectH <= 0 {
		return data
	}

	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return data
	}

	bounds := img.Bounds()
	w, h := bounds.Dx(), bounds.Dy()
	if w <= 0 || h <= 0 {
		return data
	}

	target := float64(aspectW) / float64(aspectH)
	cropW, cropH := w, h
	if float64(w)/float64(h) > target {
		cropW = int(float64(h)*target + coverRoundHalf)
	} else {
		cropH = int(float64(w)/target + coverRoundHalf)
	}
	if cropW <= 0 {
		cropW = 1
	}
	if cropH <= 0 {
		cropH = 1
	}

	x0 := (w - cropW) / coverCenterDiv
	y0 := (h - cropH) / coverCenterDiv
	out := image.NewRGBA(image.Rect(0, 0, cropW, cropH))
	draw.Draw(out, out.Bounds(), img, image.Pt(bounds.Min.X+x0, bounds.Min.Y+y0), draw.Src)

	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, out, &jpeg.Options{Quality: coverJPEGQuality}); err != nil {
		return data
	}

	return buf.Bytes()
}
