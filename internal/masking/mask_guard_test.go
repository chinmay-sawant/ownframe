package masking

import (
	"bytes"
	"encoding/binary"
	"hash/crc32"
	"image"
	"image/color"
	"image/png"
	"testing"

	"github.com/chinmay-sawant/blinkless/layout"
)

func TestImageRejectsNilAndEmpty(t *testing.T) {
	b := image.Rect(0, 0, 4, 4)
	if _, err := Image(b, nil); err == nil {
		t.Fatal("nil desc must err")
	}
	if _, err := Image(b, &layout.MaskDescriptor{}); err == nil {
		t.Fatal("empty layers must err")
	}
}

func oversizedHeaderPNG(t *testing.T, w, h uint32) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, 1, 1))
	img.SetNRGBA(0, 0, color.NRGBA{A: 255})
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	raw := buf.Bytes()
	// PNG signature (8) + IHDR length (4) + "IHDR" (4) = offset 16.
	binary.BigEndian.PutUint32(raw[16:20], w)
	binary.BigEndian.PutUint32(raw[20:24], h)
	crc := crc32.ChecksumIEEE(raw[12:29])
	binary.BigEndian.PutUint32(raw[29:33], crc)
	return raw
}

func TestMaskOversizedImageRejectedBeforeDecode(t *testing.T) {
	t.Parallel()
	huge := oversizedHeaderPNG(t, 30000, 30000)
	desc := &layout.MaskDescriptor{
		Layers: []layout.MaskLayer{{
			Source:     "url(huge.png)",
			ImageBytes: huge,
			Size:       "auto",
			Position:   "0 0",
		}},
	}
	if err := validateSources(desc); err == nil {
		t.Fatal("validateSources must reject oversized PNG header")
	}
	if _, err := maskLayerPixels(image.Rect(0, 0, 16, 16), desc.Layers[0], desc); err == nil {
		t.Fatal("maskLayerPixels must reject oversized PNG header before decode")
	}
}

func TestMaskPositionAxesAndNonFinite(t *testing.T) {
	t.Parallel()
	cases := []struct {
		in    string
		wantX float64
		wantY float64
	}{
		{"top", 0.5, 0},
		{"bottom", 0.5, 1},
		{"TOP", 0.5, 0},
		{"top left", 0, 0},
		{"bottom right", 1, 1},
		{"top center", 0.5, 0},
		{"center left", 0, 0.5},
	}
	for _, tc := range cases {
		x, y, err := maskPosition(tc.in)
		if err != nil {
			t.Fatalf("maskPosition(%q) unexpected err: %v", tc.in, err)
		}
		if x.value != tc.wantX || y.value != tc.wantY || !x.percent || !y.percent {
			t.Fatalf("maskPosition(%q) = (%v/%v, %v/%v), want (%v/true, %v/true)",
				tc.in, x.value, x.percent, y.value, y.percent, tc.wantX, tc.wantY)
		}
	}

	for _, bad := range []string{"NaN% 0%", "0% Inf%", "-Inf% 50%", "NaN%", "Inf%"} {
		if _, _, err := maskPosition(bad); err == nil {
			t.Fatalf("maskPosition(%q) must reject non-finite percentage", bad)
		}
	}
}
