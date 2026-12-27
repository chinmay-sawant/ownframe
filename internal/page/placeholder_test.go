package page

import (
	"bytes"
	"context"
	"image"
	"image/png"
	"math"
	"strings"
	"testing"

	"github.com/chinmay-sawant/blinkless/layout"
)

func displayTextOps(d *layout.Display) []layout.DisplayOp {
	if d == nil {
		return nil
	}
	var out []layout.DisplayOp
	for _, op := range d.Ops {
		if op.Kind == DisplayOpText && op.Text != "" {
			out = append(out, op)
		}
	}
	return out
}

func displayContainsText(d *layout.Display, needle string) bool {
	var b strings.Builder
	for _, op := range displayTextOps(d) {
		b.WriteString(op.Text)
	}
	return strings.Contains(b.String(), needle)
}

func hasNonWhitePixels(img image.Image, rect image.Rectangle) bool {
	bounds := img.Bounds().Intersect(rect)
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			r, g, b, a := img.At(x, y).RGBA()
			if a > 0 && (r < 0xf000 || g < 0xf000 || b < 0xf000) {
				return true
			}
		}
	}
	return false
}

func isMutedGray(op layout.DisplayOp) bool {
	const want = float64(0x75) / 255.0
	const tol = 0.08
	return math.Abs(op.R-want) <= tol &&
		math.Abs(op.G-want) <= tol &&
		math.Abs(op.B-want) <= tol
}

func TestPlaceholderInputSearchWithoutID(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	html := `<!doctype html><html><body style="margin:0;padding:16px;background:#fff">` +
		`<input type="search" placeholder="Search Wikipedia" style="width:240px;height:32px;padding:4px 8px;background:#fff;color:#000;border:1px solid #a2a9b1">` +
		`</body></html>`
	p, err := New(Config{HTML: html, StaticHTML: true, Width: 400, Height: 120})
	if err != nil {
		t.Fatal(err)
	}
	if err := p.Redraw(ctx); err != nil {
		t.Fatal(err)
	}

	if got := p.FormValue(""); got != "" {
		t.Fatalf("FormValue(\"\") = %q, want empty", got)
	}
	if fs := formState(p); fs != nil && len(fs.ByID) != 0 {
		t.Fatalf("id-less placeholder polluted form controls: %+v", fs.ByID)
	}

	d := p.draw.Display
	if !displayContainsText(d, "Search Wikipedia") {
		t.Fatalf("display list missing placeholder text, ops=%+v", displayTextOps(d))
	}

	var matchedColor bool
	for _, op := range displayTextOps(d) {
		if strings.Contains(op.Text, "Search") || strings.Contains(op.Text, "Wikipedia") {
			if !isMutedGray(op) {
				t.Fatalf("placeholder op %q color = (%.3f, %.3f, %.3f), want muted gray", op.Text, op.R, op.G, op.B)
			}
			matchedColor = true
		}
	}
	if !matchedColor {
		t.Fatal("no placeholder text op found")
	}

	img, err := png.Decode(bytes.NewReader(p.PNG()))
	if err != nil {
		t.Fatalf("png decode: %v", err)
	}
	// Interior of the input box (excluding the 1px border at x=16, y=16).
	if !hasNonWhitePixels(img, image.Rect(20, 20, 240, 44)) {
		t.Fatal("input box interior is completely white; placeholder not rendered to PNG pixels")
	}
}

func TestPlaceholderTypingHidesAndClearingRestores(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	p := editPage(t, `<input id="search" type="search" placeholder="Search Wikipedia" style="width:240px;height:32px;padding:4px 8px;color:#000">`)

	if got := p.FormValue("search"); got != "" {
		t.Fatalf("initial FormValue = %q, want empty", got)
	}
	if !displayContainsText(p.draw.Display, "Search Wikipedia") {
		t.Fatalf("initial display missing placeholder, ops=%+v", displayTextOps(p.draw.Display))
	}

	// Focus and type "Go": placeholder must disappear and value must show.
	if err := p.Focus(ctx, "search"); err != nil {
		t.Fatal(err)
	}
	if err := p.Type(ctx, "Go"); err != nil {
		t.Fatal(err)
	}
	if got := p.FormValue("search"); got != "Go" {
		t.Fatalf("FormValue after Type = %q, want Go", got)
	}
	if displayContainsText(p.draw.Display, "Search Wikipedia") {
		t.Fatal("placeholder still visible after typing")
	}
	if !displayContainsText(p.draw.Display, "Go") {
		t.Fatalf("typed value missing from display, ops=%+v", displayTextOps(p.draw.Display))
	}

	// Clear back to empty with Backspace: placeholder must return.
	if err := p.Backspace(ctx); err != nil {
		t.Fatal(err)
	}
	if err := p.Backspace(ctx); err != nil {
		t.Fatal(err)
	}
	if got := p.FormValue("search"); got != "" {
		t.Fatalf("FormValue after clearing = %q, want empty", got)
	}
	if !displayContainsText(p.draw.Display, "Search Wikipedia") {
		t.Fatalf("placeholder not restored after clearing, ops=%+v", displayTextOps(p.draw.Display))
	}

	// Blur and update via SetFormValue + Redraw: placeholder hides then restores.
	if err := p.KeyDown(ctx, "escape"); err != nil {
		t.Fatal(err)
	}
	p.SetFormValue("search", "Wiki")
	if err := p.Redraw(ctx); err != nil {
		t.Fatal(err)
	}
	if displayContainsText(p.draw.Display, "Search Wikipedia") || !displayContainsText(p.draw.Display, "Wiki") {
		t.Fatalf("SetFormValue did not replace placeholder, ops=%+v", displayTextOps(p.draw.Display))
	}

	p.SetFormValue("search", "")
	if err := p.Redraw(ctx); err != nil {
		t.Fatal(err)
	}
	if !displayContainsText(p.draw.Display, "Search Wikipedia") {
		t.Fatalf("SetFormValue(\"\") did not restore placeholder, ops=%+v", displayTextOps(p.draw.Display))
	}
}

func TestPlaceholderAllTextLikeTypesAndTextarea(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	html := `<!doctype html><html><body>` +
		`<input id="f1" placeholder="Default type">` +
		`<input id="f2" type="text" placeholder="Text type">` +
		`<input id="f3" type="search" placeholder="Search type">` +
		`<input id="f4" type="url" placeholder="URL type">` +
		`<input id="f5" type="email" placeholder="Email type">` +
		`<input id="f6" type="tel" placeholder="Tel type">` +
		`<input id="f7" type="password" placeholder="Password type">` +
		`<textarea id="f8" placeholder="Textarea with id"></textarea>` +
		`<textarea placeholder="Textarea no id"></textarea>` +
		`</body></html>`
	p, err := New(Config{HTML: html, StaticHTML: true, Width: 600, Height: 400})
	if err != nil {
		t.Fatal(err)
	}
	if err := p.Redraw(ctx); err != nil {
		t.Fatal(err)
	}

	for _, id := range []string{"f1", "f2", "f3", "f4", "f5", "f6", "f7", "f8"} {
		if got := p.FormValue(id); got != "" {
			t.Fatalf("FormValue(%q) = %q, want empty", id, got)
		}
	}
	for _, want := range []string{
		"Default type",
		"Text type",
		"Search type",
		"URL type",
		"Email type",
		"Tel type",
		"Password type",
		"Textarea with id",
		"Textarea no id",
	} {
		if !displayContainsText(p.draw.Display, want) {
			t.Fatalf("display missing placeholder %q, ops=%+v", want, displayTextOps(p.draw.Display))
		}
	}
}

func TestPlaceholderPathBitmapFallback(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	html := `<!doctype html><html><body style="margin:0;padding:16px;background:#fff">` +
		`<input type="search" placeholder="Search Wikipedia" style="width:240px;height:32px;padding:4px 8px;background:#fff;border:1px solid #a2a9b1">` +
		`<div style="margin-top:8px;width:40px;height:20px;background:#00f;border-radius:50% / 20%;mix-blend-mode:hue"></div>` +
		`</body></html>`
	p, err := New(Config{HTML: html, StaticHTML: true, Width: 400, Height: 160})
	if err != nil {
		t.Fatal(err)
	}
	if err := p.Redraw(ctx); err != nil {
		t.Fatal(err)
	}

	if p.draw.Img == nil || p.draw.FallbackDisplay == nil {
		t.Fatal("expected PathBitmap fallback image to be populated")
	}
	if !hasNonWhitePixels(p.draw.Img, image.Rect(20, 20, 240, 44)) {
		t.Fatal("PathBitmap fallback input interior is completely white; placeholder missing")
	}
}
