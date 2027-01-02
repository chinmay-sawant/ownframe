package page

import (
	"errors"
	"math/rand/v2"
	"reflect"
	"strings"
	"testing"

	"github.com/chinmay-sawant/ownframe/internal/emoji"
	"github.com/chinmay-sawant/ownframe/internal/page/draw"
	"github.com/chinmay-sawant/ownframe/internal/page/form"
	"github.com/chinmay-sawant/ownframe/internal/page/source"
)

// labelModel is the data of the label pages: one label at each end of the
// page, one in the middle, and one attribute.
type labelModel struct {
	First, Middle, Last, Class string
	Rows                       []int
}

const labelRules = `<style>*{box-sizing:border-box}body{margin:0;font:14px sans-serif}
table{width:100%;border-collapse:collapse}td{padding:5px;border-bottom:1px solid #dde0e6}
.card{display:flex;gap:8px;margin:12px 0;border:1px solid #ccc}.body{flex:1}.hot{background:#fdd}.pin{position:sticky;top:0;height:30px}</style>`

func labelPages() map[string]string {
	return map[string]string{
		"table": labelRules + `<div><p id="first">{{.First}}</p><table>{{range .Rows}}<tr id="r{{.}}"><td>row {{.}}</td><td>x</td></tr>{{end}}</table>` +
			`<p id="mid" class="{{.Class}}">{{.Middle}}</p><div id="tail"><p id="last">{{.Last}}</p></div></div>`,
		"cards": labelRules + `<div class="pin" id="first">{{.First}}</div>{{range .Rows}}<div class="card" id="r{{.}}"><div class="body"><p>card {{.}}</p></div></div>{{end}}` +
			`<div class="card {{.Class}}" id="c"><div class="body"><p id="mid">{{.Middle}}</p></div></div><div id="last">{{.Last}}</div>`,
		"form": labelRules + `<p id="first">{{.First}}</p><input id="q" type="text" value="keep">{{range .Rows}}<div id="r{{.}}">{{.}}</div>{{end}}` +
			`<p id="mid" class="{{.Class}}">{{.Middle}}</p><p id="last">{{.Last}}</p>`,
		"grip": labelRules + `<p id="first">{{.First}}</p><div id="g" style="resize:both;overflow:auto;width:200px;height:60px">box</div>{{range .Rows}}<div id="r{{.}}">{{.}}</div>{{end}}` +
			`<p id="mid" class="{{.Class}}">{{.Middle}}</p><p id="last">{{.Last}}</p>`,
	}
}

func labelPage(t *testing.T, source string, m labelModel) *Page {
	t.Helper()
	p, err := New(Config{HTML: source, Width: 500, Height: 400, RetainState: true})
	if err != nil {
		t.Fatal(err)
	}
	p.SetData(m)
	if err := p.Redraw(t.Context()); err != nil {
		t.Fatal(err)
	}

	return p
}

// wantFresh compares p with a page that renders the same data from nothing.
func wantFresh(t *testing.T, p, fresh *Page) {
	t.Helper()
	got, want := p.draw.Display, fresh.draw.Display
	if p.source != fresh.source {
		t.Fatalf("source differs:\n%s\nwant\n%s", p.source, fresh.source)
	}
	if got.Width != want.Width || got.Height != want.Height || len(got.Ops) != len(want.Ops) || len(got.Boxes) != len(want.Boxes) {
		t.Fatalf("%dx%d with %d ops and %d boxes, want %dx%d with %d and %d",
			got.Width, got.Height, len(got.Ops), len(got.Boxes), want.Width, want.Height, len(want.Ops), len(want.Boxes))
	}
	for i := range want.Ops {
		a, b := got.Ops[i], want.Ops[i]
		a.ID, b.ID = 0, 0
		if !reflect.DeepEqual(a, b) {
			t.Fatalf("op %d:\n%+v\nwant\n%+v", i, a, b)
		}
	}
	for i := range want.Boxes {
		a, b := got.Boxes[i], want.Boxes[i]
		if len(a.OperationIDs) != len(b.OperationIDs) {
			t.Fatalf("box %d (%s) has %d operations, want %d", i, a.ID, len(a.OperationIDs), len(b.OperationIDs))
		}
		a.OperationIDs, b.OperationIDs = nil, nil
		if !reflect.DeepEqual(a, b) {
			t.Fatalf("box %d:\n%+v\nwant\n%+v", i, a, b)
		}
	}
	if !reflect.DeepEqual(got.Order, want.Order) || !reflect.DeepEqual(got.OpOwners, want.OpOwners) {
		t.Fatal("paint order or owners differ")
	}
	if p.resize.have != fresh.resize.have {
		t.Fatalf("resize grips = %v, want %v", p.resize.have, fresh.resize.have)
	}
}

// TestLabelRedrawMatchesFreshPage updates labels at the start, the middle, and
// the end of a page, alone and together, with text that needs escaping, and
// compares every frame with a page rendered from nothing. Strings taken from
// earlier frames must keep their bytes, whatever buffers later ones reuse.
func TestLabelRedrawMatchesFreshPage(t *testing.T) {
	t.Parallel()

	steps := []func(m *labelModel){
		func(m *labelModel) { m.First = "Status 1001" },
		func(m *labelModel) { m.First = "Status 1002" },
		func(m *labelModel) { m.First = "Status 1001" },
		func(m *labelModel) { m.First = "Status 99" },
		func(m *labelModel) { m.First = "Status 100000" },
		func(m *labelModel) { m.Last = "End 2" },
		func(m *labelModel) { m.Last = "End 3" },
		func(m *labelModel) { m.Last = "End 2" },
		func(m *labelModel) { m.Last = "" },
		func(m *labelModel) { m.Last = "End 4" },
		func(m *labelModel) { m.First, m.Last = "Status 7", "End 7" },
		func(m *labelModel) { m.First, m.Last = "Status 8", "End 8" },
		func(m *labelModel) { m.Middle = `a < b & "c" 'd' > e` },
		func(m *labelModel) { m.Middle = `a < b & "c" 'd' > f` },
		func(m *labelModel) { m.Middle = `a < b & "c" 'd' > e` },
		func(m *labelModel) { m.Middle = "--> <b>x</b> id=last" },
		func(m *labelModel) { m.Middle = "--> <b>x</b> id=mid" },
		func(m *labelModel) { m.Class = "hot" },
		func(m *labelModel) { m.Class = "" },
		func(m *labelModel) { m.Class = "hot"; m.Middle = "hot now" },
		func(m *labelModel) { m.Middle = "caf\u00e9 1" },
		func(m *labelModel) { m.Middle = "caf\u00e9 2" },
		func(m *labelModel) { m.Middle = "smile \U0001F600" },
		func(m *labelModel) { m.Middle = "smile 3" },
		func(m *labelModel) { m.Middle = "a much longer label " + strings.Repeat("that wraps ", 12) },
		func(m *labelModel) { m.Middle = "short" },
		func(m *labelModel) { m.Rows = append([]int{90}, m.Rows...) },
		func(m *labelModel) { m.First = "Status 9" },
	}

	for name, source := range labelPages() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			m := labelModel{First: "Status 1000", Middle: "middle", Last: "End 1", Rows: make([]int, 30)}
			for i := range m.Rows {
				m.Rows[i] = i
			}
			p := labelPage(t, source, m)

			type held struct{ live, copied string }
			var kept []held
			keep := func(s string) { kept = append(kept, held{s, strings.Clone(s)}) }

			for _, step := range steps {
				keep(p.source)
				keep(p.cache.Source())
				for i := range p.draw.Display.Ops {
					keep(p.draw.Display.Ops[i].Text)
				}
				step(&m)
				p.SetData(m)
				if err := p.RedrawIfChanged(t.Context()); err != nil {
					t.Fatal(err)
				}
				wantFresh(t, p, labelPage(t, source, m))
			}
			for _, h := range kept {
				if h.live != h.copied {
					t.Fatalf("a string from an earlier frame changed: %q, was %q", h.live, h.copied)
				}
			}
		})
	}
}

// TestLabelRedrawSkipsWholePagePasses pins the work a label change no longer
// does, and that the template still runs on every one.
func TestLabelRedrawSkipsWholePagePasses(t *testing.T) {
	calls := 0
	tick := func() string { calls++; return "tick" }
	p, err := New(Config{
		HTML:  `<div><p id="v">{{.Text}} {{call .Tick}}</p><p>tail</p></div><div id="w">w</div>`,
		Width: 300, Height: 200, RetainState: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	draws := func(text string) {
		t.Helper()
		p.SetData(map[string]any{"Text": text, "Tick": tick})
		if err := p.Redraw(t.Context()); err != nil {
			t.Fatal(err)
		}
	}
	draws("aaa 1")
	draws("aaa 2")

	before, scans, probes, full := calls, form.Telemetry(), draw.EmojiStats(), p.stats.fullLayouts
	buf, boxes := p.execBuf, &p.draw.Display.Boxes[0]
	for _, text := range []string{"aaa 3", "aaa 4", "aaa 3", "bbb 5"} {
		draws(text)
	}
	if calls != before+4 {
		t.Errorf("template ran %d times for 4 updates", calls-before)
	}
	if got := form.Telemetry(); got != scans {
		t.Errorf("control scans moved: %+v, was %+v", got, scans)
	}
	if got := draw.EmojiStats(); got != probes {
		t.Errorf("emoji passes moved: %+v, was %+v", got, probes)
	}
	if p.stats.fullLayouts != full {
		t.Error("a label update ran a full layout")
	}
	if p.execBuf != buf || buf == nil {
		t.Error("the template buffer was not reused")
	}
	if &p.draw.Display.Boxes[0] != boxes {
		t.Error("a label under a collapsed margin left the paint-only path")
	}
	if p.subtreeRiskRev != p.cacheRev {
		t.Error("the style sheets will be scanned again")
	}
}

// TestPlainTextChangeEdges lists the pairs the rule is about.
func TestPlainTextChangeEdges(t *testing.T) {
	t.Parallel()

	for _, c := range []struct {
		name, prev, next string
		want             bool
	}{
		{"same", "<p>a</p>", "<p>a</p>", true},
		{"text", "<p>a 1</p>", "<p>a 2</p>", true},
		{"grows", "<p>9</p>", "<p>10</p>", true},
		{"emptied", "<p>9</p>", "<p></p>", true},
		{"entity", "<p>a &amp; 1</p>", "<p>a &amp; 2</p>", true},
		{"two labels", "<p>1</p><p>1</p>", "<p>2</p><p>2</p>", false},
		{"tag name", "<b>x</b>", "<br>x</b>", false},
		{"attribute", `<p class="a">x</p>`, `<p class="b">x</p>`, false},
		{"markup", "<p>a</p>", "<p><b>a</b></p>", false},
		{"no tag before", "a<p>x</p>", "b<p>x</p>", false},
		{"end of source", "<p>a", "<p>b", false},
		{"comment closes", `<!-- >a><input id="q" type="text">-->`, `<!-- >--><input id="q" type="text">-->`, false},
		{"comment closes late", `<!-- >a->x-->`, `<!-- >-->x-->`, false},
		{"emoji joins", "<p>\u2764a\ufe0f</p>", "<p>\u2764\ufe0f</p>", false},
		{"emoji text", "<p>a</p>", "<p>\U0001F600</p>", false},
	} {
		if got := plainTextChange(c.prev, c.next); got != c.want {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
		}
	}
}

// labelTokens build random sources full of the boundaries plainTextChange has
// to respect.
func labelTokens() []string {
	return []string{
		"<", ">", `"`, "'", "-", "--", "-->", "<!--", "/", "=", "a", "1", " ", "b2", "&amp;", "&",
		"<p>", "</p>", `<p id="k">`, `<a title="`, "<div>", "</div>", "<script>", "</script>", "<style>", "</style>",
		`<input id="q" type="text">`, "<input type=submit>", `<b id="t" tabindex="0">`, "<textarea>", "é", "\U0001F600", "\u26a0", "\ufe0f",
		"<br/", "<br", "script", "input", "tabindex=0",
	}
}

func randomSource(rng *rand.Rand, tokens []string, n int) string {
	var b strings.Builder
	for range n {
		b.WriteString(tokens[rng.IntN(len(tokens))])
	}

	return b.String()
}

// TestPlainTextChangeKeepsVerdicts proves the claim plainTextChange makes: a
// body it accepts has the verdicts of the body before it.
func TestPlainTextChangeKeepsVerdicts(t *testing.T) {
	t.Parallel()

	rng := rand.New(rand.NewPCG(1, 2)) //nolint:gosec // reason: a fixed seed repeats the same edits.
	tokens := labelTokens()
	accepted := 0
	for range 400_000 {
		head, tail := randomSource(rng, tokens, 1+rng.IntN(6)), randomSource(rng, tokens, rng.IntN(5))
		prev := head + randomSource(rng, tokens, rng.IntN(3)) + tail
		next := head + randomSource(rng, tokens, rng.IntN(3)) + tail
		if !plainTextChange(prev, next) {
			continue
		}
		if got, want := checkDOMLimits(next), checkDOMLimits(prev); !errors.Is(got, want) {
			t.Fatalf("DOM limits %v, was %v\n%q\n%q", got, want, prev, next)
		}
		for _, depth := range []int{1, 2} {
			if got, want := source.CheckDOM(next, depth, 2), source.CheckDOM(prev, depth, 2); !errors.Is(got, want) {
				t.Fatalf("depth %d: %v, was %v\n%q\n%q", depth, got, want, prev, next)
			}
		}
		if has, _, _, _ := form.ScanAllCached(prev, form.HashSource(prev)); !has {
			if now, _, _, _ := form.ScanAllCached(next, form.HashSource(next)); now {
				t.Fatalf("a control appeared\n%q\n%q", prev, next)
			}
		}
		if _, changed := emoji.Replace(prev); !changed {
			if _, now := emoji.Replace(next); now {
				t.Fatalf("an emoji appeared\n%q\n%q", prev, next)
			}
		}
		accepted++
	}
	if accepted < 1000 {
		t.Fatalf("only %d pairs were accepted", accepted)
	}
}

// TestLabelDiffMatchesFullDiff runs random edit series through the remembered
// diff and the plain one.
func TestLabelDiffMatchesFullDiff(t *testing.T) {
	t.Parallel()

	rng := rand.New(rand.NewPCG(3, 4)) //nolint:gosec // reason: a fixed seed repeats the same edits.
	tokens := []string{"a", "1", " ", "&amp;", "=", ">", "id=\"k\"", "<b>x</b>", `<i id="n">y</i>`, "<svg></svg>", "-"}
	remembered := 0
	for range 3000 {
		var l labelDiff
		parts := []string{`<div id="o"><p>h</p>`, `<p id="k">`, "1", `</p><p id="m">`, "2", `</p></div><p id="z">`, "3", "</p>"}
		prev := strings.Join(parts, "")
		at := 2
		for range 12 {
			if rng.IntN(4) == 0 {
				at = []int{2, 4, 6}[rng.IntN(3)]
			}
			parts[at] = randomSource(rng, tokens, rng.IntN(4))
			next := strings.Join(parts, "")
			if next == prev {
				continue
			}
			if _, ok := l.again(prev, next); ok {
				remembered++
				l.source, l.end = prev, l.end+len(prev)-len(next)
			}
			want, wantOK := diffIDSubtrees(prev, next)
			got, gotOK := l.diff(prev, next)
			if gotOK != wantOK || !reflect.DeepEqual(got, want) {
				t.Fatalf("%q -> %q\n%+v %v\nwant\n%+v %v", prev, next, got, gotOK, want, wantOK)
			}
			prev = next
		}
	}
	if remembered < 1000 {
		t.Fatalf("only %d diffs were remembered", remembered)
	}
}
