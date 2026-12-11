//go:build ownframe_debug

package window

import (
	"bytes"
	"context"
	"encoding/json"
	"image/png"
	"io"

	"github.com/chinmay-sawant/blinkless/layout"
	"github.com/chinmay-sawant/ownframe/internal/localhttp"
	"net/http"
	"testing"
	"time"
)

func TestCheckDebugBindAddr(t *testing.T) {
	for _, addr := range []string{"127.0.0.1:8128", "localhost:8128", "[::1]:8128", "127.0.0.1:0"} {
		if err := localhttp.ValidateBindAddr(addr, true); err != nil {
			t.Fatalf("%s: %v, want nil", addr, err)
		}
	}
	for _, addr := range []string{"", "127.0.0.1", ":8128", "0.0.0.0:8128", "[::]:8128", "192.168.1.10:8128", "example.com:8128"} {
		if err := localhttp.ValidateBindAddr(addr, true); err == nil {
			t.Fatalf("%s: nil error, want a rejection", addr)
		}
	}
}

func TestDebugAllowedHost(t *testing.T) {
	if !localhttp.AllowedHost("127.0.0.1:8128", "") {
		t.Fatal("loopback host rejected")
	}
	if !localhttp.AllowedHost("localhost:8128", "") {
		t.Fatal("localhost rejected")
	}
	if localhttp.AllowedHost("example.com:8128", "127.0.0.1") {
		t.Fatal("foreign host passed")
	}
	if !localhttp.AllowedHost("example.com:8128", "example.com") {
		t.Fatal("configured host rejected")
	}
}

// TestDebugServerServesState starts the real listener on an ephemeral
// loopback port, publishes one snapshot, and reads it back with the field
// names the sampler expects.
func TestDebugServerServesState(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	game := newDevShell(newDevScreen())
	game.debugEnabled = true
	game.perf = true
	bound, stop, err := startDebugServer(ctx, game, "127.0.0.1:0")
	if err != nil {
		t.Fatalf("start: %v", err)
	}
	defer stop()
	game.maybePublishDebug()
	client := &http.Client{Timeout: 5 * time.Second}
	state, err := fetchDebugJSON(client, "http://"+bound+"/debug/state")
	if err != nil {
		t.Fatalf("state: %v", err)
	}
	stats, ok := state["stats"].(map[string]any)
	if !ok {
		t.Fatalf("state = %v, want a stats object", state)
	}
	for _, key := range []string{"Redraws", "Parses", "Cascades", "Layouts", "Repaints"} {
		if _, ok := stats[key]; !ok {
			t.Fatalf("stats = %v, want %s", stats, key)
		}
	}
	runtime, ok := state["runtime"].(map[string]any)
	if !ok {
		t.Fatalf("state = %v, want a runtime object", state)
	}
	for _, key := range []string{"heap_alloc", "goroutines"} {
		if _, ok := runtime[key]; !ok {
			t.Fatalf("runtime = %v, want %s", runtime, key)
		}
	}
	if _, ok := state["frame"].(map[string]any); !ok {
		t.Fatalf("state = %v, want a frame object", state)
	}
	for _, key := range []string{"window_info", "rendering", "pacing", "devtools"} {
		if _, ok := state[key].(map[string]any); !ok {
			t.Fatalf("state = %v, want a %s object", state, key)
		}
	}
	dev, err := fetchDebugJSON(client, "http://"+bound+"/debug/devtools")
	if err != nil {
		t.Fatalf("devtools: %v", err)
	}
	if d, ok := dev["devtools"].(map[string]any); !ok || d["tab"] != "Frame" {
		t.Fatalf("devtools = %v, want tab Frame", dev)
	}
	if status := fetchDebugStatus(client, "http://"+bound+"/debug/pprof/"); status != http.StatusOK {
		t.Fatalf("pprof index = %d, want 200", status)
	}
	if status := fetchDebugStatus(client, "http://"+bound+"/debug/state"); status != http.StatusOK {
		t.Fatalf("state status = %d, want 200", status)
	}
}

func fetchDebugJSON(client *http.Client, url string) (map[string]any, error) {
	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	var state map[string]any
	if err := json.Unmarshal(body, &state); err != nil {
		return nil, err
	}
	return state, nil
}

func fetchDebugStatus(client *http.Client, url string) int {
	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, url, nil)
	if err != nil {
		return 0
	}
	resp, err := client.Do(req)
	if err != nil {
		return 0
	}
	defer func() { _ = resp.Body.Close() }()
	_, _ = io.Copy(io.Discard, resp.Body)
	return resp.StatusCode
}

func TestDebugWriteDeadlineCoversProfileCapture(t *testing.T) {
	req := func(target string) *http.Request {
		r, err := http.NewRequestWithContext(context.Background(), http.MethodGet, "http://127.0.0.1"+target, nil)
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	if d := debugWriteDeadline(req("/debug/pprof/profile")); d <= 30*time.Second {
		t.Fatalf("default profile deadline %v does not outlast the 30 s capture", d)
	}
	if d := debugWriteDeadline(req("/debug/pprof/profile?seconds=60")); d <= 60*time.Second {
		t.Fatalf("seconds=60 deadline %v", d)
	}
	if d := debugWriteDeadline(req("/debug/pprof/trace?seconds=1000000")); d > debugProfileMax+debugProfileSlack {
		t.Fatalf("deadline %v is not capped", d)
	}
	if d := debugWriteDeadline(req("/debug/pprof/profile?seconds=9223372036854775807")); d != debugProfileMax+debugProfileSlack {
		t.Fatalf("max-int64 seconds overflowed deadline: %v", d)
	}
	if d := debugWriteDeadline(req("/debug/state")); d != debugWriteTimeout {
		t.Fatalf("state deadline %v", d)
	}
}

// TestDebugServerShutdownBoundedByOpenRequest starts a profile that would run
// for 20 s and expects stop to return within the shutdown grace period.
func TestDebugServerShutdownBoundedByOpenRequest(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	game := newDevShell(newDevScreen())
	bound, stop, err := startDebugServer(ctx, game, "127.0.0.1:0")
	if err != nil {
		t.Fatalf("start: %v", err)
	}
	reqCtx, reqCancel := context.WithCancel(ctx)
	defer reqCancel()
	go func() {
		r, rerr := http.NewRequestWithContext(reqCtx, http.MethodGet, "http://"+bound+"/debug/pprof/profile?seconds=20", nil)
		if rerr != nil {
			return
		}
		if resp, derr := http.DefaultClient.Do(r); derr == nil {
			_ = resp.Body.Close()
		}
	}()
	time.Sleep(300 * time.Millisecond)

	start := time.Now()
	stop()
	if elapsed := time.Since(start); elapsed > debugShutdownTimeout+2*time.Second {
		t.Fatalf("stop took %v with an open request", elapsed)
	}
}

// TestDebugServerServesFramePNG fetches GET /debug/frame.png from the real
// listener and checks it is a PNG of the window's current page.
func TestDebugServerServesFramePNG(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	screen := &dirtyScreen{fakeScreen: &fakeScreen{width: 100, height: 200}, display: pinDisplay(), gen: 1}
	game := &shell{app: screen, ctx: context.Background(), screenW: 100, screenH: 200, dev: devState{watch: newKeyWatch()}}
	game.debugEnabled = true
	bound, stop, err := startDebugServer(ctx, game, "127.0.0.1:0")
	if err != nil {
		t.Fatalf("start: %v", err)
	}
	defer stop()
	client := &http.Client{Timeout: 5 * time.Second}
	url := "http://" + bound + "/debug/frame.png"
	if status := fetchDebugStatus(client, url); status != http.StatusServiceUnavailable {
		t.Fatalf("before any snapshot = %d, want 503", status)
	}
	game.maybePublishDebug()
	resp, err := client.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK || resp.Header.Get("Content-Type") != "image/png" {
		t.Fatalf("frame = %d %q body %q, want 200 image/png", resp.StatusCode, resp.Header.Get("Content-Type"), body)
	}
	if _, err := png.Decode(bytes.NewReader(body)); err != nil {
		t.Fatalf("not a decodable PNG: %v", err)
	}
}

func debugTestShell(display *layout.Display) *shell {
	screen := &dirtyScreen{fakeScreen: &fakeScreen{width: 100, height: 200}, display: display, gen: 1}
	game := &shell{app: screen, ctx: context.Background(), screenW: 100, screenH: 200, dev: devState{watch: newKeyWatch()}}
	game.debugEnabled = true
	return game
}

// TestDebugServerFramePNGHonorsOverflowClip guards the capture path: a rect
// whose recorded overflow clip covers only its top strip must not paint below
// the clip, exactly as the GPU renderer scissors it.
func TestDebugServerFramePNGHonorsOverflowClip(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	display := pinDisplay()
	// Op 1 is a green rect at points (10,80) 80x40. Clip it to its top 10pt.
	display.Ops[1].SetOverflowClip(10, 80, 80, 10)
	game := debugTestShell(display)
	bound, stop, err := startDebugServer(ctx, game, "127.0.0.1:0")
	if err != nil {
		t.Fatalf("start: %v", err)
	}
	defer stop()
	game.maybePublishDebug()
	resp, err := (&http.Client{Timeout: 5 * time.Second}).Get("http://" + bound + "/debug/frame.png")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	img, err := png.Decode(resp.Body)
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	isGreen := func(x, y int) bool {
		r, g, b, _ := img.At(x, y).RGBA()
		return g > 0xC000 && r < 0x4000 && b < 0x4000
	}
	// 82.5pt is inside the clip, 105pt is inside the rect but below the clip.
	if !isGreen(50, 110) {
		t.Fatal("pixel inside the clip is not green")
	}
	if isGreen(50, 140) {
		t.Fatal("pixel below the overflow clip is green: the clip was ignored")
	}
}

// TestDebugServerFramePNGSurvivesTheDisplayBeingReleased guards the snapshot's
// ownership. The page releases a superseded display list to the engine pool,
// which clears its ops, on every frame of a layout-driven motion. The HTTP
// thread paints a snapshot later, so a snapshot that only points at the live
// list paints an empty page. The picture must come from the snapshot's own
// copy.
func TestDebugServerFramePNGSurvivesTheDisplayBeingReleased(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	display := pinDisplay()
	game := debugTestShell(display)
	bound, stop, err := startDebugServer(ctx, game, "127.0.0.1:0")
	if err != nil {
		t.Fatalf("start: %v", err)
	}
	defer stop()
	game.maybePublishDebug()
	// What the engine's Release does: zero the ops and hand the array back.
	clear(display.Ops)
	display.Ops = nil
	display.Order = nil
	resp, err := (&http.Client{Timeout: 5 * time.Second}).Get("http://" + bound + "/debug/frame.png")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	img, err := png.Decode(resp.Body)
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	r, g, b, _ := img.At(50, 110).RGBA()
	if g < 0xC000 || r > 0x4000 || b > 0x4000 {
		t.Fatalf("pixel inside the green rect is %x %x %x after the live display was released: the snapshot painted the released list", r, g, b)
	}
}

// TestDebugServerServesOps reads the op listing, filtered by text and by
// vertical range, and checks the recorded overflow clip is reported.
func TestDebugServerServesOps(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	display := pinDisplay()
	display.Ops = append(display.Ops, layout.DisplayOp{Kind: layout.DisplayOpText, Text: "needle line", X: 6, Y: 60, W: 40, H: 12, Alpha: 1})
	display.Ops[4].SetOverflowClip(0, 0, 100, 30)
	display.Order = append(display.Order, 4)
	game := debugTestShell(display)
	bound, stop, err := startDebugServer(ctx, game, "127.0.0.1:0")
	if err != nil {
		t.Fatalf("start: %v", err)
	}
	defer stop()
	client := &http.Client{Timeout: 5 * time.Second}
	base := "http://" + bound + "/debug/ops"
	if status := fetchDebugStatus(client, base); status != http.StatusServiceUnavailable {
		t.Fatalf("before any snapshot = %d, want 503", status)
	}
	game.maybePublishDebug()
	got, err := fetchDebugJSON(client, base+"?contains=needle")
	if err != nil {
		t.Fatal(err)
	}
	ops, _ := got["ops"].([]any)
	if len(ops) != 1 {
		t.Fatalf("contains filter returned %d ops, want 1: %v", len(ops), got)
	}
	op, _ := ops[0].(map[string]any)
	if op["text"] != "needle line" || op["kind"] != "text" {
		t.Fatalf("op = %v, want the needle text op", op)
	}
	if clip, ok := op["clip"].([]any); !ok || len(clip) != 4 || clip[3].(float64) < 39 || clip[3].(float64) > 41 {
		t.Fatalf("clip = %v, want a 4-number box 40px tall (30pt)", op["clip"])
	}
	if total, _ := got["total_ops"].(float64); total != 5 {
		t.Fatalf("total_ops = %v, want 5", got["total_ops"])
	}
	all, err := fetchDebugJSON(client, base+"?y0=0&y1=1")
	if err != nil {
		t.Fatal(err)
	}
	if ops, _ := all["ops"].([]any); len(ops) == 0 || len(ops) > 4 {
		t.Fatalf("y-range filter returned %d ops, want the top-of-page ops only", len(ops))
	}
}

// TestDebugServerServesAllOps checks the unfiltered listing returns every op,
// including more than the filtered route's cap, with indexes into the full list.
func TestDebugServerServesAllOps(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	display := pinDisplay()
	for range debugOpsMax + 50 {
		display.Ops = append(display.Ops, pinOp(0, 0, 10, 10, 0, 0, 0, 0))
		display.Order = append(display.Order, len(display.Ops)-1)
	}
	display.Ops = append(display.Ops, layout.DisplayOp{Kind: layout.DisplayOpNoop})
	game := debugTestShell(display)
	bound, stop, err := startDebugServer(ctx, game, "127.0.0.1:0")
	if err != nil {
		t.Fatalf("start: %v", err)
	}
	defer stop()
	client := &http.Client{Timeout: 5 * time.Second}
	base := "http://" + bound + "/debug/ops/all"
	if status := fetchDebugStatus(client, base); status != http.StatusServiceUnavailable {
		t.Fatalf("before any snapshot = %d, want 503", status)
	}
	game.maybePublishDebug()
	want := len(display.Ops) - 1 // the trailing noop is left out
	all, err := fetchDebugJSON(client, base)
	if err != nil {
		t.Fatal(err)
	}
	ops, _ := all["ops"].([]any)
	if len(ops) != want || len(ops) <= debugOpsMax {
		t.Fatalf("/debug/ops/all returned %d ops, want all %d (more than the %d cap)", len(ops), want, debugOpsMax)
	}
	if total, _ := all["total_ops"].(float64); int(total) != len(display.Ops) {
		t.Fatalf("total_ops = %v, want %d", all["total_ops"], len(display.Ops))
	}
	last, _ := ops[len(ops)-1].(map[string]any)
	if idx, _ := last["index"].(float64); int(idx) != len(display.Ops)-2 {
		t.Fatalf("last index = %v, want %d: the index must address the full list", last["index"], len(display.Ops)-2)
	}
	if all["truncated"] != false {
		t.Fatalf("unlimited call reported truncated = %v", all["truncated"])
	}
	counts, _ := all["counts"].(map[string]any)
	if fill, _ := counts["fill"].(float64); int(fill) != want {
		t.Fatalf("counts = %v, want fill = %d (the dock's tally)", counts, want)
	}
	limited, err := fetchDebugJSON(client, base+"?limit=7")
	if err != nil {
		t.Fatal(err)
	}
	if ops, _ := limited["ops"].([]any); len(ops) != 7 || limited["truncated"] != true {
		t.Fatalf("limit=7 returned %d ops (truncated=%v), want 7 and truncated", len(ops), limited["truncated"])
	}
	withNoop, err := fetchDebugJSON(client, base+"?noop=1")
	if err != nil {
		t.Fatal(err)
	}
	if ops, _ := withNoop["ops"].([]any); len(ops) != len(display.Ops) {
		t.Fatalf("?noop=1 returned %d ops, want %d", len(ops), len(display.Ops))
	}
}

// TestDebugOpsReportOwnerFontAndScale checks the fields that explain a caret
// drawn in the wrong place: each op's owner box, a text op's font flag, and the
// display's owner-table length and scale.
func TestDebugOpsReportOwnerFontAndScale(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	display := pinDisplay()
	display.Boxes = []layout.Box{{ID: "outer", X: 0, Y: 0, W: 100, H: 400}, {ID: "field", X: 10, Y: 80, W: 80, H: 40}}
	display.PixelPerPoint = 4.0 / 3
	display.Ops = append(display.Ops, layout.DisplayOp{Kind: layout.DisplayOpText, Text: "typed", X: 12, Y: 90, W: 30, H: 12, Alpha: 1})
	display.Order = append(display.Order, 4)
	// Ops 0..3 belong to the outer box, the text op to the field; one entry is left out on purpose.
	display.OpOwners = []int{0, 0, 0, 1}
	game := debugTestShell(display)
	bound, stop, err := startDebugServer(ctx, game, "127.0.0.1:0")
	if err != nil {
		t.Fatalf("start: %v", err)
	}
	defer stop()
	game.maybePublishDebug()
	client := &http.Client{Timeout: 5 * time.Second}
	all, err := fetchDebugJSON(client, "http://"+bound+"/debug/ops/all")
	if err != nil {
		t.Fatal(err)
	}
	if n, _ := all["op_owners_len"].(float64); int(n) != 4 {
		t.Fatalf("op_owners_len = %v, want 4 (one op has no owner entry)", all["op_owners_len"])
	}
	if ppp, _ := all["pixel_per_point"].(float64); ppp < 1.3 || ppp > 1.4 {
		t.Fatalf("pixel_per_point = %v, want 4/3", all["pixel_per_point"])
	}
	ops, _ := all["ops"].([]any)
	byIndex := map[int]map[string]any{}
	for _, o := range ops {
		m, _ := o.(map[string]any)
		idx, _ := m["index"].(float64)
		byIndex[int(idx)] = m
	}
	if byIndex[0]["owner"] != "outer" {
		t.Fatalf("op 0 owner = %v, want outer", byIndex[0]["owner"])
	}
	if byIndex[3]["owner"] != "field" {
		t.Fatalf("op 3 owner = %v, want field", byIndex[3]["owner"])
	}
	if owner, has := byIndex[4]["owner"]; has && owner != "" {
		t.Fatalf("op 4 has no owner entry, got %v", owner)
	}
	if font, ok := byIndex[4]["font"].(bool); !ok || font {
		t.Fatalf("text op without a font: font = %v, want false", byIndex[4]["font"])
	}
}
