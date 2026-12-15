package player

import (
	"bytes"
	"image"
	"image/jpeg"
	"testing"
)

func TestCropCoverAspectRatios(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 64, 64))
	var src bytes.Buffer
	if err := jpeg.Encode(&src, img, nil); err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		name  string
		w, h  int
		wantW int
		wantH int
	}{
		{"shelf", shelfCoverAspectW, shelfCoverAspectH, 64, 48},
		{"hero", heroCoverAspectW, heroCoverAspectH, 64, 36},
	} {
		out := cropCover(src.Bytes(), tc.w, tc.h)
		cfg, err := jpeg.DecodeConfig(bytes.NewReader(out))
		if err != nil {
			t.Fatalf("%s: decode config: %v", tc.name, err)
		}
		if cfg.Width != tc.wantW || cfg.Height != tc.wantH {
			t.Fatalf("%s = %dx%d, want %dx%d", tc.name, cfg.Width, cfg.Height, tc.wantW, tc.wantH)
		}
	}
}
