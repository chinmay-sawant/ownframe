package source

import (
	"errors"
	"strings"
	"testing"
)

func TestCheckDOMUnmatchedCloseDoesNotPop(t *testing.T) {
	doc := strings.Repeat("<div>", 200) + strings.Repeat("</span>", 200) + strings.Repeat("<div>", 200)
	if err := CheckDOM(doc, MaxDOMDepth, MaxDOMNodes); !errors.Is(err, ErrDOMTooDeep) {
		t.Fatalf("err = %v, want ErrDOMTooDeep", err)
	}
	ok := strings.Repeat("<div>", 200) + strings.Repeat("</DIV>", 200) + strings.Repeat("<div>", 200)
	if err := CheckDOM(ok, MaxDOMDepth, MaxDOMNodes); err != nil {
		t.Fatalf("balanced doc rejected: %v", err)
	}
}

func TestImageSrcDataChecks(t *testing.T) {
	bad := errors.New("unsupported")
	if err := ImageSrc("DATA:IMAGE/png;base64,AAAA", 100, bad); err != nil {
		t.Fatal(err)
	}
	if err := ImageSrc("data:image/png;base64,"+strings.Repeat("A", 200), 100, bad); !errors.Is(err, ErrImageTooLarge) {
		t.Fatalf("err = %v", err)
	}
	if err := ImageSrc("data:text/html,x", 100, bad); !errors.Is(err, bad) {
		t.Fatalf("err = %v", err)
	}
}
