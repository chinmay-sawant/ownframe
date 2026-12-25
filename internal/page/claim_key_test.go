package page

import (
	"context"
	"testing"
)

// ClaimKey asks the handler, and a claimed Escape still blurs the field once
// KeyDown has seen which one had focus.
func TestClaimKeyAndEscapeBlurAfterTheHandler(t *testing.T) {
	ctx := context.Background()

	p := editPage(t, `<input id="name" type="text">`)

	if p.ClaimKey("escape") {
		t.Fatal("a page with no handler claimed a key")
	}

	var seen string

	p.AddHandlers(Handlers{
		ClaimKey: func(key string) bool { return key == "escape" },
		KeyDown: func(context.Context, string) error {
			seen = p.FocusID()

			return nil
		},
	})

	if !p.ClaimKey("escape") || p.ClaimKey("tab") {
		t.Fatal("ClaimKey did not ask the handler")
	}

	if err := p.Focus(ctx, "name"); err != nil {
		t.Fatal(err)
	}

	if err := p.KeyDown(ctx, "escape"); err != nil {
		t.Fatal(err)
	}

	if seen != "name" || p.FocusID() != "" {
		t.Fatalf("handler saw %q, focus after %q", seen, p.FocusID())
	}
}
