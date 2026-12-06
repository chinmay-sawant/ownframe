package main

import (
	"context"
	"html"
	"math"
	"regexp"
	"strconv"
	"testing"
)

// rowCases lists every row of the rhythm, sizing and MathML tabs with its cases.
func rowCases() map[string][]exCase {
	rows := map[string][]exCase{
		"line-height-step": lhCases(), "flex-line-count": flexCases(), "frame-sizing": frameCases(),
		"min-intrinsic-sizing": misCases(), "interpolate-size": interpCases(),
		"math-depth": mmDepthCases(), "math-style": mmStyleCases(), "math-shift": mmShiftCases(),
	}

	for name, cases := range bsCases() {
		rows[name] = cases
	}

	for name, cases := range gridCases() {
		rows[name] = cases
	}

	return rows
}

// TestRowsHaveAboutTwelveExamplesWithUniqueIDs keeps each row rich enough and
// its element ids apart, since the pictures find their boxes by id.
func TestRowsHaveAboutTwelveExamplesWithUniqueIDs(t *testing.T) {
	seen := map[string]string{}

	for name, cases := range rowCases() {
		if len(cases) < 12 {
			t.Errorf("%s has %d examples, want at least 12", name, len(cases))
		}

		for _, c := range cases {
			if other, dup := seen[c.ID]; dup {
				t.Errorf("id %s is used by %s and %s", c.ID, name, other)
			}

			seen[c.ID] = name
		}
	}
}

// TestRowTabsDrawEveryExample opens each tab and checks that every example has
// its card and its picture on the page.
func TestRowTabsDrawEveryExample(t *testing.T) {
	app := newTestApp(t)

	for _, tab := range []string{"rhythm", "rhythm-grid", "sizing", "mathml"} {
		page, err := app.NewPage(context.Background(), tab, 1000, 1000)
		if err != nil {
			t.Fatal(err)
		}

		have := map[string]bool{}
		for _, b := range page.Boxes() {
			have[b.ID] = true
		}

		for name, cases := range rowCases() {
			if !tabHasProp(app, tab, name) {
				continue
			}

			for _, c := range cases {
				for _, id := range []string{c.ID + "-card", c.ID + "-pic", c.ID + "-sum"} {
					if !have[id] && (id != c.ID+"-sum" || c.ID[:2] != "bs") {
						t.Errorf("%s/%s: no box %q on the page", tab, name, id)
					}
				}
			}
		}
	}
}

func tabHasProp(app *App, tab, prop string) bool {
	t, ok := app.findTab(tab)
	if !ok {
		return false
	}

	for _, p := range t.Props {
		if p.Name == prop {
			return true
		}
	}

	return false
}

// TestLineHeightStepBoxesEndOnTheStep reads the painted boxes of the
// line-height-step row: each rounded line is a whole number of steps tall, and
// its original line box sits in the middle of it.
func TestLineHeightStepBoxesEndOnTheStep(t *testing.T) {
	page, err := newTestApp(t).NewPage(context.Background(), "rhythm-grid", 1000, 1000)
	if err != nil {
		t.Fatal(err)
	}

	size := map[string][2]float64{}
	pos := map[string][2]float64{}

	for _, b := range page.Boxes() {
		size[b.ID] = [2]float64{b.W, b.H}
		pos[b.ID] = [2]float64{b.X, b.Y}
	}

	steps := map[string]float64{"lh-1": 20, "lh-2": 20, "lh-3": 20, "lh-4": 20, "lh-5": 20, "lh-8": 24, "lh-9": 8, "lh-10": 18, "lh-11": 20}

	for id, step := range steps {
		got, ok := size[id+"-s-l0"]
		if !ok {
			t.Fatalf("%s: no stepped box", id)
		}

		if r := math.Mod(got[1], step); r > 0.6 && step-r > 0.6 {
			t.Errorf("%s: stepped line is %.1fpx, not a multiple of %gpx", id, got[1], step)
		}

		outer, inner := pos[id+"-s-l0"], pos[id+"-s-line0"]
		line := size[id+"-s-line0"][1]
		above, below := inner[1]-outer[1], got[1]-line-(inner[1]-outer[1])

		if math.Abs(above-below) > 0.6 {
			t.Errorf("%s: %.1fpx over the line and %.1fpx under it, want them equal", id, above, below)
		}
	}

	// A control and a dropped value leave the lines as they were.
	for _, id := range []string{"lh-0", "lh-14", "lh-16"} {
		if got := size[id+"-s-l0"][1]; math.Abs(got-18) > 0.6 {
			t.Errorf("%s: line is %.1fpx, want the unchanged 18", id, got)
		}
	}
}

// TestBlockStepFramesEndOnTheStep reads the painted block-step frames.
func TestBlockStepFramesEndOnTheStep(t *testing.T) {
	page, err := newTestApp(t).NewPage(context.Background(), "rhythm", 1000, 1000)
	if err != nil {
		t.Fatal(err)
	}

	size := map[string]float64{}
	for _, b := range page.Boxes() {
		size[b.ID] = b.H
	}

	checked := 0

	for _, c := range bsCases()["block-step-size"] {
		m := regexp.MustCompile(`block-step-size:(\d+)px`).FindStringSubmatch(c.Style)
		if m == nil {
			continue
		}

		step, _ := strconv.ParseFloat(m[1], 64)
		if step <= 0 {
			continue
		}

		h, ok := size[c.ID+"-out-frame"]
		if !ok {
			continue
		}

		checked++

		if r := math.Mod(h, step); r > 0.6 && step-r > 0.6 {
			t.Errorf("%s: frame is %.1fpx, not a multiple of %gpx", c.ID, h, step)
		}
	}

	if checked < 10 {
		t.Errorf("only %d block-step-size frames were checked", checked)
	}
}

func TestRoundingHelpers(t *testing.T) {
	for _, tc := range []struct {
		outer, step float64
		mode        string
		want        float64
	}{{50, 20, "up", 60}, {50, 20, "down", 40}, {50, 20, "nearest", 60}, {45, 20, "nearest", 40}, {60, 20, "up", 60}} {
		if got := bsRound(tc.outer, tc.step, tc.mode); got != tc.want {
			t.Errorf("bsRound(%v,%v,%s) = %v, want %v", tc.outer, tc.step, tc.mode, got, tc.want)
		}
	}

	for _, tc := range []struct{ lh, step, want float64 }{{14, 20, 20}, {20, 20, 20}, {21, 20, 40}, {30, 18, 36}, {18, 0, 18}} {
		if got := lhRound(tc.lh, tc.step); got != tc.want {
			t.Errorf("lhRound(%v,%v) = %v, want %v", tc.lh, tc.step, got, tc.want)
		}
	}

	if got := frameResolve("content-height", false, 300, 500, 0, 0); got.H != 500 || got.W != 300 {
		t.Errorf("content-height gave %vx%v, want 300x500", got.W, got.H)
	}

	if got := frameResolve("content-block-size", true, 500, 300, 0, 0); got.W != 500 || got.H != 150 {
		t.Errorf("vertical content-block-size gave %vx%v, want 500x150", got.W, got.H)
	}

	if got := (misKid{Word: 160, Overflow: "auto"}).contribution("zero-if-scroll"); got != 0 {
		t.Errorf("scroll container contributes %v, want 0", got)
	}

	if interpHeight(false, true, true, "ease", 0) != interpAuto || interpHeight(true, true, true, "ease", 0) > 0.01 {
		t.Error("numeric-only should jump to auto at once, allow-keywords start at 0")
	}

	if a, b := mmSize(0), mmSize(1); math.Abs(b/a-mmScale) > 1e-9 {
		t.Errorf("one depth step scales by %v, want %v", b/a, mmScale)
	}
}

// patchOneByOne is how navInitial used to patch the markup: one regexp per id,
// each reading the whole page. It stays here as the reference for the one-pass
// version.
func patchOneByOne(doc, id string, v navView) string {
	re := regexp.MustCompile(`(<[a-zA-Z]+[^>]*\sid="` + regexp.QuoteMeta(id) + `"[^>]*>)([^<]*)`)

	return re.ReplaceAllStringFunc(doc, func(match string) string {
		sub := re.FindStringSubmatch(match)
		tag, text := sub[1], sub[2]

		if v.Style != "" {
			tag = reStyle.ReplaceAllString(tag, ` style="`+v.Style+`"`)
		}

		if v.HasText {
			text = html.EscapeString(v.Text)
		}

		return tag + text
	})
}

// TestNavPatchMarkupMatchesTheOneByOnePatch checks the one-pass patch writes the
// same markup as patching each id on its own.
func TestNavPatchMarkupMatchesTheOneByOnePatch(t *testing.T) {
	doc := `<div id="a" style="color:red">one</div><p>x</p><span class="k" id="b">two &amp; more</span>` +
		`<button id="c" style="left:1px;top:2px">go</button><input id="d" value="v"><div id="e">untouched</div>`

	views := map[string]navView{
		"a": {Style: "color:blue"},
		"b": {HasText: true, Text: "<new> & text"},
		"c": {Style: "left:9px", HasText: true, Text: "stop"},
		"d": {Style: "width:5px"},
		"z": {Style: "never:there"},
	}

	want := doc
	for id, v := range views {
		want = patchOneByOne(want, id, v)
	}

	if got := navPatchMarkup(doc, views); got != want {
		t.Errorf("one-pass patch differs:\n got %s\nwant %s", got, want)
	}

	if got := navPatchMarkup(doc, nil); got != doc {
		t.Errorf("no views changed the markup: %s", got)
	}
}
