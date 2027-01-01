//go:build !js && !android && !ios

package window

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/chinmay-sawant/ownframe/internal/page"
)

// Application shapes for the FPS suite. Each one stands for a family of apps
// rather than one example: what differs is how many boxes, glyphs, effects and
// animated operations a frame holds, and which interactions the app performs.

const (
	fpsWidth  = 1920
	fpsHeight = 1080
	// fpsScrollStep is a fast wheel scroll at 144 Hz, about 3,500 px/s.
	fpsScrollStep = 24
)

type fpsRow struct {
	ID    int
	Name  string
	Text  string
	Cells []string
}

// fpsModel is the template data every shape shares.
type fpsModel struct {
	Value string   // one label that changes
	Dark  bool     // root theme class
	Rows  []fpsRow // full content
	View  []fpsRow // visible slice of an inner pane
	Side  []fpsRow
}

func fpsRows(n int) []fpsRow {
	rows := make([]fpsRow, n)
	for i := range rows {
		cells := make([]string, 8)
		for c := range cells {
			cells[c] = fmt.Sprintf("%d.%02d", (i*37+c*11)%900, (i*13+c)%100)
		}
		rows[i] = fpsRow{
			ID:    i,
			Name:  fmt.Sprintf("Entry %04d", i),
			Text:  fmt.Sprintf("Update %d: the build finished and the %d follow-up checks are queued for review", i, i%9+2),
			Cells: cells,
		}
	}
	return rows
}

type fpsApp struct {
	name  string
	about string
	html  string
	rows  int
	view  int    // rows an inner pane shows; zero means no inner pane
	patch string // element whose text PatchElement edits
	hover [2]string
	input string // control to type into
	// stream moves the row list by one each frame, like a log or a chat.
	stream bool
	// motion marks a page that animates by itself.
	motion bool
}

const fpsBase = `<!doctype html><html><head><style>
*{box-sizing:border-box}
body{margin:0;font:14px sans-serif;background:#f4f5f7;color:#1f2430}
.dark{background:#15171c;color:#e6e8ee}
.card{background:#fff;border:1px solid #dde0e6;border-radius:10px;padding:14px}
.dark .card{background:#1f222a;border-color:#333845}
.muted{color:#6b7280}
`

func fpsApps() []fpsApp {
	return []fpsApp{
		{
			name: "form", about: "settings screen, 48 labelled controls", rows: 48,
			patch: "value", hover: [2]string{"f1", "f2"}, input: "q",
			html: fpsBase + `.wrap{width:1100px;margin:0 auto;padding:24px}
.f{display:flex;gap:16px;align-items:center;padding:8px 12px;border-bottom:1px solid #e3e5ea}
.f:hover{background:#e8efff}.f label{width:280px}.f input{width:320px;padding:6px;border:1px solid #c5cad3;border-radius:6px}
</style></head><body><div class="{{if .Dark}}dark{{end}}"><div class="wrap"><h1>Settings</h1><p id="value">{{.Value}}</p>
<input id="q" type="text" value="">
{{range .Rows}}<div class="f" id="f{{.ID}}"><label>{{.Name}}</label><input type="text" id="i{{.ID}}" value="{{.ID}}"><span class="muted">Applies to new sessions</span></div>{{end}}
</div></div></body></html>`,
		},
		{
			name: "dashboard", about: "KPI cards, gradient bar charts, a small table", rows: 60,
			patch: "value", hover: [2]string{"c1", "c2"},
			html: fpsBase + `.shell{display:flex}.side{width:220px;height:1080px;padding:16px;background:#20242e;color:#cfd4e0}
.side div{padding:9px 10px;border-radius:6px}.main{flex:1;padding:20px}
.kpis{display:grid;grid-template-columns:repeat(4,1fr);gap:14px}.grid{display:grid;grid-template-columns:repeat(4,1fr);gap:14px;margin-top:14px}
.big{font-size:30px;font-weight:bold}.card{box-shadow:0 2px 8px rgba(20,24,40,.12)}.card:hover{border-color:#5b8def;background:#f1f6ff}
.chart{display:flex;gap:4px;align-items:flex-end;height:120px;margin-top:10px}
.bar{flex:1;border-radius:3px;background:linear-gradient(#5b8def,#9b6bf2)}
.t{display:flex;gap:10px;padding:6px 0;border-bottom:1px solid #e3e5ea}.t span{width:120px}
</style></head><body><div class="{{if .Dark}}dark{{end}}"><div class="shell"><div class="side"><div>Overview</div><div>Revenue</div><div>Customers</div><div>Alerts</div><div>Settings</div></div>
<div class="main"><div class="kpis"><div class="card"><div class="muted">Revenue</div><div class="big" id="value">{{.Value}}</div></div><div class="card"><div class="muted">Orders</div><div class="big">8,214</div></div><div class="card"><div class="muted">Latency</div><div class="big">18 ms</div></div><div class="card"><div class="muted">Errors</div><div class="big">0.03%</div></div></div>
<div class="grid">` + fpsCharts(12) + `</div>
<div class="card" style="margin-top:14px">{{range .Rows}}<div class="t"><span>{{.Name}}</span>{{range .Cells}}<span>{{.}}</span>{{end}}</div>{{end}}</div>
</div></div></div></body></html>`,
		},
		{
			name: "feed", about: "300 social cards, sticky header", rows: 300,
			patch: "t2", hover: [2]string{"r1", "r2"}, stream: true,
			html: fpsBase + `.top{position:sticky;top:0;height:56px;padding:16px 24px;background:#fff;border-bottom:1px solid #dde0e6;z-index:5}
.list{width:900px;margin:0 auto}.card{display:flex;gap:14px;margin:12px 0;box-shadow:0 1px 4px rgba(20,24,40,.10)}.card:hover{background:#eef3ff}
.av{width:44px;height:44px;border-radius:22px;background:linear-gradient(135deg,#ff8a5b,#b05bff)}.body{flex:1}
.tag{display:inline-block;padding:3px 9px;border-radius:10px;background:#e7ebf5;margin-right:6px;font-size:12px}
</style></head><body><div class="{{if .Dark}}dark{{end}}"><div class="top" id="value">{{.Value}}</div><div class="list">
{{range .Rows}}<div class="card" id="r{{.ID}}"><div class="av"></div><div class="body"><b>{{.Name}}</b><p id="t{{.ID}}">{{.Text}}</p><span class="tag">design</span><span class="tag">release</span><span class="tag">review</span></div></div>{{end}}
</div></div></body></html>`,
		},
		{
			name: "table", about: "250 x 9 data grid, every row in the page", rows: 250,
			patch: "value", hover: [2]string{"t1", "t2"}, stream: true,
			html: fpsBase + `table{width:100%;border-collapse:collapse}td,th{padding:5px 10px;border-bottom:1px solid #dde0e6;text-align:left}tr:hover{background:#e8efff}
</style></head><body><div class="{{if .Dark}}dark{{end}}"><p id="value">{{.Value}}</p><table><tr><th>Name</th><th>A</th><th>B</th><th>C</th><th>D</th><th>E</th><th>F</th><th>G</th><th>H</th></tr>
{{range .Rows}}<tr id="r{{.ID}}"><td id="t{{.ID}}">{{.Name}}</td>{{range .Cells}}<td>{{.}}</td>{{end}}</tr>{{end}}</table></div></body></html>`,
		},
		{
			name: "editor", about: "IDE: file tree, virtualised code pane, status bar", rows: 2000, view: 46,
			patch: "value", hover: [2]string{"s1", "s2"}, input: "q",
			html: fpsBase + `body{background:#1e1e1e;color:#d4d4d4}.shell{display:flex;height:1050px}.side{width:280px;background:#252526;padding:8px}
.side div{padding:3px 8px}.side div:hover{background:#37373d}.code{flex:1;font:13px monospace;padding:6px 0}
.ln{display:flex;height:22px;white-space:pre}.no{width:60px;color:#858585;text-align:right;padding-right:14px}.k{color:#569cd6}.s{color:#ce9178}.c{color:#6a9955}
.bar{height:30px;background:#007acc;color:#fff;padding:6px 12px}
</style></head><body><div class="{{if .Dark}}dark{{end}}"><div class="shell"><div class="side"><input id="q" type="text" value="">{{range .Side}}<div id="s{{.ID}}">{{.Name}}.go</div>{{end}}</div>
<div class="code">{{range .View}}<div class="ln"><span class="no">{{.ID}}</span><span class="k">func </span><span>handle{{.ID}}(ctx context.Context, </span><span class="s">"{{.Name}}"</span><span>) error { </span><span class="k">return </span><span>nil } </span><span class="c">// {{.Text}}</span></div>{{end}}</div></div>
<div class="bar" id="value">{{.Value}}</div></div></body></html>`,
		},
		{
			name: "chat", about: "channel list, virtualised messages, composer", rows: 2000, view: 16,
			patch: "value", hover: [2]string{"s1", "s2"}, input: "q",
			html: fpsBase + `.shell{display:flex;height:1080px}.side{width:260px;background:#3f0e40;color:#e0d3e0;padding:10px}.side div{padding:5px 10px;border-radius:6px}.side div:hover{background:#611f69}
.main{flex:1;display:flex;flex-direction:column}.head{height:52px;padding:16px;border-bottom:1px solid #dde0e6}.msgs{height:950px;padding:10px 20px}
.m{display:flex;gap:12px;height:56px}.av{width:36px;height:36px;border-radius:8px;background:#5b8def}.foot{padding:12px 20px}.foot input{width:900px;padding:9px;border:1px solid #b9bfca;border-radius:8px}
</style></head><body><div class="{{if .Dark}}dark{{end}}"><div class="shell"><div class="side">{{range .Side}}<div id="s{{.ID}}"># {{.Name}}</div>{{end}}</div>
<div class="main"><div class="head" id="value">{{.Value}}</div><div class="msgs">{{range .View}}<div class="m"><div class="av"></div><div><b>{{.Name}}</b> <span class="muted">10:42</span><div>{{.Text}}</div></div></div>{{end}}</div>
<div class="foot"><input id="q" type="text" value=""></div></div></div></div></body></html>`,
		},
		{
			name: "glass", about: "backdrop blur, large shadows, gradients", rows: 24,
			patch: "value", hover: [2]string{"g1", "g2"},
			html: fpsBase + `body{background:#1b1f3a;color:#fff}.over{height:1080px;padding:40px;background:linear-gradient(135deg,#3a1c71,#d76d77,#ffaf7b)}.pane{backdrop-filter:blur(16px);background:rgba(255,255,255,.18);border:1px solid rgba(255,255,255,.35);border-radius:18px;padding:22px;margin-bottom:20px}
.grid{display:grid;grid-template-columns:repeat(6,1fr);gap:16px}.g{padding:20px;border-radius:14px;background:rgba(20,20,50,.45);box-shadow:0 10px 30px rgba(0,0,0,.35)}.g:hover{background:rgba(90,90,170,.6)}
</style></head><body><div class="{{if .Dark}}dark{{end}}"><div class="over"><div class="pane"><h1 id="value">{{.Value}}</h1><p>Frosted panel over a gradient</p></div>
<div class="pane"><div class="grid">{{range .Rows}}<div class="g" id="g{{.ID}}"><b>{{.Name}}</b><p>Ready</p></div>{{end}}</div></div></div></div></body></html>`,
		},
		{
			name: "motion", about: "80 elements on looping CSS keyframes", rows: 80, motion: true,
			patch: "value", hover: [2]string{"m1", "m2"},
			html: fpsBase + `@keyframes spin{from{transform:rotate(0deg)}to{transform:rotate(360deg)}}@keyframes slide{0%{transform:translateX(0)}50%{transform:translateX(60px)}100%{transform:translateX(0)}}@keyframes fade{0%{opacity:.2}50%{opacity:1}100%{opacity:.2}}
.grid{display:grid;grid-template-columns:repeat(10,1fr);gap:18px;padding:24px}.m{height:96px;border-radius:12px;background:#5b8def;color:#fff;padding:10px}.m:hover{background:#2456c4}
.a0{animation:spin 2s linear infinite}.a1{animation:slide 1.6s ease-in-out infinite}.a2{animation:fade 1.2s linear infinite}
</style></head><body><div class="{{if .Dark}}dark{{end}}"><p id="value">{{.Value}}</p><div class="grid">` + fpsMotionTiles(80) + `</div></div></body></html>`,
		},
	}
}

func fpsCharts(n int) string {
	var b strings.Builder
	for c := range n {
		fmt.Fprintf(&b, `<div class="card" id="c%d"><b>Series %d</b><div class="chart">`, c, c)
		for i := range 18 {
			fmt.Fprintf(&b, `<div class="bar" style="height:%dpx"></div>`, 20+(i*29+c*17)%100)
		}
		b.WriteString(`</div></div>`)
	}
	return b.String()
}

func fpsMotionTiles(n int) string {
	var b strings.Builder
	for i := range n {
		fmt.Fprintf(&b, `<div class="m a%d" id="m%d">Tile %d</div>`, i%3, i, i)
	}
	return b.String()
}

// fpsScenario is one interaction. step performs it once per drawn frame.
type fpsScenario struct {
	name string
	step func(i int) error
	// changes reports that every step must produce a new page generation, so a
	// step that silently does nothing cannot look fast.
	changes bool
	// headless marks a step the window loop owns, such as a resize.
	headless bool
	// flashes marks a step that alternates the whole screen between light and
	// dark. The window suite skips it unless OWNFRAME_FPS_FLASH=1, because full
	// screen flashing is unpleasant and can be unsafe to look at.
	flashes bool
}

func newFPSPage(tb testing.TB, app fpsApp) (*page.Page, *fpsModel) {
	tb.Helper()
	p, err := page.New(page.Config{HTML: app.html, Width: fpsWidth, Height: fpsHeight, RetainState: true})
	if err != nil {
		tb.Fatal(err)
	}
	model := &fpsModel{Value: "Status 1000", Rows: fpsRows(app.rows), Side: fpsRows(36)}
	if app.view > 0 {
		model.View = model.Rows[:app.view]
	}
	p.SetData(*model)
	if err := p.Redraw(context.Background()); err != nil {
		tb.Fatal(err)
	}
	if d := p.Display(); d == nil || len(d.Ops) < 20 {
		tb.Fatalf("%s drew no display list", app.name)
	}
	return p, model
}

// fpsScenarios returns the interactions that apply to app, in an order where
// each one starts from an unscrolled page.
func fpsScenarios(tb testing.TB, app fpsApp, p *page.Page, m *fpsModel) []fpsScenario {
	tb.Helper()
	ctx := context.Background()
	commit := func() error {
		p.SetData(*m)
		return p.RedrawIfChanged(ctx)
	}
	text := func(i int) string { return fmt.Sprintf("Status %d", 1000+i%2000) }

	still := fpsScenario{name: "present", step: func(int) error { return nil }}
	if app.motion {
		still.name = "animate"
	}
	out := []fpsScenario{still}

	var at [2][2]float64
	for i, id := range app.hover {
		box, ok := p.BoxByID(id)
		if !ok {
			tb.Fatalf("%s has no box %q", app.name, id)
		}
		// The edge of the box, clear of a child that carries its own id.
		at[i] = [2]float64{box.X + 3, box.Y + 3}
	}
	out = append(out,
		fpsScenario{name: "hover", changes: true, step: func(i int) error {
			return p.Hover(ctx, at[i%2][0], at[i%2][1])
		}},
		fpsScenario{name: "patch", changes: true, step: func(i int) error {
			s := text(i)
			return p.PatchElement(ctx, app.patch, page.ElementEdit{Text: &s})
		}},
		fpsScenario{name: "update", changes: true, step: func(i int) error {
			m.Value = text(i)
			return commit()
		}},
	)
	if app.stream {
		out = append(out, fpsScenario{name: "stream", changes: true, step: func(int) error {
			rows := make([]fpsRow, len(m.Rows))
			copy(rows, m.Rows[1:])
			rows[len(rows)-1] = m.Rows[0]
			m.Rows = rows
			return commit()
		}})
	}
	if app.view > 0 {
		out = append(out, fpsScenario{name: "innerScroll", changes: true, step: func(i int) error {
			top := i % (len(m.Rows) - app.view)
			m.View = m.Rows[top : top+app.view]
			return commit()
		}})
	}
	if app.input != "" {
		out = append(out, fpsScenario{name: "type", changes: true, step: func(i int) error {
			if i == 0 {
				if err := p.Focus(ctx, app.input); err != nil {
					return err
				}
			}
			if i%24 < 12 {
				return p.Type(ctx, "a")
			}
			return p.Backspace(ctx)
		}})
	}
	out = append(out,
		fpsScenario{name: "restyle", changes: true, flashes: true, step: func(i int) error {
			m.Dark = i%2 == 0
			return commit()
		}},
		fpsScenario{name: "resize", changes: true, headless: true, step: func(i int) error {
			p.SetSize(fpsWidth-40*(i%2+1), fpsHeight)
			return p.Redraw(ctx)
		}},
	)
	if fpsScrolls(p) {
		last := 0
		out = append(out, fpsScenario{name: "scroll", step: func(i int) error {
			if _, y := p.ScrollOffset(); i > 1 && y != last {
				return fmt.Errorf("scroll reached %d, want %d", y, last)
			}
			phase := (i + 1) % 80
			last = min(phase, 80-phase) * fpsScrollStep
			p.ScrollTo(0, last)
			return nil
		}})
	}
	return out
}

// fpsScrolls reports a page tall enough for the whole scroll sweep.
func fpsScrolls(p *page.Page) bool {
	d := p.Display()
	return d != nil && d.Height > fpsHeight+40*fpsScrollStep
}
