package window

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The layout is asked for in bursts, so only the first ask may spawn xrandr.
func TestXrandrLayoutSpawnsOncePerTTL(t *testing.T) {
	dir := t.TempDir()
	calls := filepath.Join(dir, "calls")
	script := "#!/bin/sh\necho x >> '" + calls + "'\necho ' 0: +*S 800/200x600/150+0+0  S'\n"
	if err := os.WriteFile(filepath.Join(dir, "xrandr"), []byte(script), 0o700); err != nil { //nolint:gosec // reason: the fake xrandr must be executable
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	layoutCache.rects = nil
	t.Cleanup(func() { layoutCache.rects = nil })

	for range 4 {
		rects, ok := xrandrLayout()
		if !ok || len(rects) != 1 || rects[0].w != 800 {
			t.Fatalf("layout = %v %v", rects, ok)
		}
		rects[0].w = 1 // a caller's edit must not reach the cache
	}

	out, err := os.ReadFile(calls) //nolint:gosec // reason: a path inside the test's own temp dir
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(string(out), "x"); n != 1 {
		t.Fatalf("xrandr ran %d times, want 1", n)
	}
}
