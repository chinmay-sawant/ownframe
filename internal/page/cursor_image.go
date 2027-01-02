package page

import (
	"bytes"
	"image"
	"strings"

	// Decoders for the cursor image formats.
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"

	"github.com/chinmay-sawant/ownframe/internal/host"
	"github.com/chinmay-sawant/ownframe/internal/page/gesture"
	_ "golang.org/x/image/webp"
)

// maxCursorSide caps a cursor image; larger pictures are ignored.
const maxCursorSide = 128

// cursorImageEntry is one decoded cursor source, valid for one image-store
// revision. img is nil when the source failed to resolve or decode.
type cursorImageEntry struct {
	rev uint64
	img image.Image
}

// cursorImageCache keeps decoded cursor pictures by source name so the hover
// path never decodes twice and the window sees a stable image value.
type cursorImageCache struct {
	entries map[string]cursorImageEntry
}

// CursorImage returns the first usable url() picture of the hovered box's CSS
// cursor value. A box with no url() costs one map read and a substring scan.
func (p *Page) CursorImage() (host.CursorBitmap, bool) {
	if p == nil {
		return host.CursorBitmap{}, false
	}

	id := p.HoverID()
	if id == "" {
		return host.CursorBitmap{}, false
	}

	value := hoverBox(p, id).Declared["cursor"]
	if !strings.Contains(strings.ToLower(value), "url(") {
		return host.CursorBitmap{}, false
	}

	if _, grip := resizeCursor(p); grip {
		return host.CursorBitmap{}, false
	}

	cands, _ := gesture.ParseCursorImages(value)
	for _, c := range cands {
		if img := p.cursorPicture(c.Src); img != nil {
			return host.CursorBitmap{Image: img, HotX: c.HotX, HotY: c.HotY}, true
		}
	}

	return host.CursorBitmap{}, false
}

// cursorPicture decodes src once per image-store revision.
func (p *Page) cursorPicture(src string) image.Image {
	if e, ok := p.cursorImg.entries[src]; ok && e.rev == p.imagesRev {
		return e.img
	}

	img := decodeCursor(p, src)
	if p.cursorImg.entries == nil {
		p.cursorImg.entries = map[string]cursorImageEntry{}
	}
	p.cursorImg.entries[src] = cursorImageEntry{rev: p.imagesRev, img: img}

	return img
}

func decodeCursor(p *Page, src string) image.Image {
	data, err := imageBytes(p, src)
	if err != nil || len(data) == 0 {
		return nil
	}

	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || cfg.Width <= 0 || cfg.Height <= 0 ||
		cfg.Width > maxCursorSide || cfg.Height > maxCursorSide {
		return nil
	}

	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil
	}

	return img
}
