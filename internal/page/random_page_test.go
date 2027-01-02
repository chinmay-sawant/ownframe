package page

import (
	"fmt"
	"math"
	"math/rand/v2"
	"reflect"
	"slices"
	"testing"

	"github.com/chinmay-sawant/blinkless/layout"
)

// randomModel is the data of the random pages.
type randomModel struct {
	Label, Note string
	Dark, Extra bool
	Rows        []randomRow
}

type randomRow struct {
	ID        int
	Text      string
	Hot, Pane bool
}

const randomDot = "data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg=="

const randomRules = `<style>*{box-sizing:border-box}body{margin:0;font:14px sans-serif;background:#f4f5f7;color:#223}
.dark{background:#15171c;color:#e6e8ee}.bar{position:sticky;top:0;height:32px;background:#fff;z-index:3}.dark .bar{background:#222}
.card{display:flex;gap:8px;margin:10px 0;padding:8px;border:1px solid #ccd;border-radius:8px;background:#fff}
.dark .card{background:#1f222a}.card:hover{background:#eef3ff}.hot{border-color:#e33}.body{flex:1}
.pane{backdrop-filter:blur(8px);box-shadow:0 4px 12px rgba(0,0,0,.3)}.abs{position:relative}.abs i{position:absolute;right:4px;top:2px}
table{width:100%;border-collapse:collapse}td{padding:5px;border-bottom:1px solid #dde}td:hover{background:#fe9}
.spin{width:20px;height:20px;background:#38f;animation:turn 2s linear infinite}@keyframes turn{to{transform:rotate(360deg)}}
.grad{height:24px;background:linear-gradient(90deg,#f80,#08f)}</style>`

func randomPages() map[string]string {
	const head = `<div class="{{if .Dark}}dark{{end}}" id="root"><div class="bar" id="bar">{{.Label}}</div>`
	const tail = `{{if .Extra}}<div class="grad" id="extra"></div>{{end}}<p id="note">{{.Note}}</p></div>`

	return map[string]string{
		"cards": randomRules + head + `{{range .Rows}}<div class="card abs{{if .Hot}} hot{{end}}{{if .Pane}} pane{{end}}" id="r{{.ID}}"><img src="` + randomDot +
			`" width="24" height="24"><div class="body"><b>{{.ID}}</b><p id="t{{.ID}}">{{.Text}}</p></div><i>x</i></div>{{end}}` + tail,
		"table": randomRules + head + `<table><thead><tr><th>Id</th><th>Text</th></tr></thead><tbody>{{range .Rows}}<tr id="r{{.ID}}"{{if .Hot}} class="hot"{{end}}><td id="c{{.ID}}">{{.ID}}</td><td id="t{{.ID}}">{{.Text}}</td></tr>{{end}}</tbody></table>` + tail,
		"glass": randomRules + head + `<div class="pane" id="glass">{{range .Rows}}<div class="card{{if .Hot}} hot{{end}}" id="r{{.ID}}"><p id="t{{.ID}}">{{.Text}}</p></div>{{end}}</div>` + tail,
		"media": randomRules + head + `<div class="spin" id="spin"></div><svg id="art" width="60" height="30"><rect width="60" height="30" fill="#48a"/><circle cx="15" cy="15" r="9" fill="#fc0"/></svg>` +
			`{{range .Rows}}<div class="card" id="r{{.ID}}"><img src="` + randomDot + `" width="16" height="16"><svg width="16" height="16"><path d="M0 0L16 16" stroke="#e33"/></svg><p id="t{{.ID}}">{{.Text}}</p></div>{{end}}` + tail,
	}
}

func randomWords(rng *rand.Rand) string {
	words := []string{"build", "a", "review & merge", "<queued>", "42", "caf\u00e9", "follow-up checks", "\U0001F600", "done"}

	out := ""
	for range 1 + rng.IntN(9) {
		out += words[rng.IntN(len(words))] + " "
	}

	return out
}

// randomChange edits the data the way an app does between two frames.
func randomChange(rng *rand.Rand, m *randomModel, next *int) string {
	row := func() *randomRow { return &m.Rows[rng.IntN(len(m.Rows))] }

	switch rng.IntN(10) {
	case 0, 1:
		m.Label = fmt.Sprintf("Status %d", rng.IntN(200000))
		return "label"
	case 2:
		m.Note = randomWords(rng)
		return "note"
	case 3:
		m.Dark = !m.Dark
		return "theme"
	case 4:
		m.Extra = !m.Extra
		return "extra"
	case 5:
		row().Text = randomWords(rng)
		return "row text"
	case 6:
		r := row()
		r.Hot, r.Pane = rng.IntN(2) == 0, rng.IntN(3) == 0
		return "row class"
	case 7:
		*next++
		m.Rows = append(slices.Clone(m.Rows[1:]), randomRow{ID: *next, Text: randomWords(rng)})
		return "stream"
	case 8:
		*next++
		m.Rows = slices.Insert(slices.Clone(m.Rows), rng.IntN(len(m.Rows)+1), randomRow{ID: *next, Text: randomWords(rng)})
		if len(m.Rows) > 24 {
			m.Rows = m.Rows[4:]
		}
		return "insert"
	default:
		i, j := rng.IntN(len(m.Rows)), rng.IntN(len(m.Rows))
		m.Rows = slices.Clone(m.Rows)
		m.Rows[i], m.Rows[j] = m.Rows[j], m.Rows[i]
		return "swap"
	}
}

func randomPage(t *testing.T, source string, m randomModel, width, height int, hover string) *Page {
	t.Helper()
	p, err := New(Config{HTML: source, Width: width, Height: height, RetainState: true})
	if err != nil {
		t.Fatal(err)
	}
	p.ff.hover = hover
	m.Rows = slices.Clone(m.Rows)
	p.SetData(m)
	if err := p.Redraw(t.Context()); err != nil {
		t.Fatal(err)
	}

	return p
}

// samePaint compares two displays by what a host paints and hits. Operation
// ids, sticky ids and positioned numbers only have to agree in what they pair.
func samePaint(got, want *layout.Display) error {
	if got.Width != want.Width || got.Height != want.Height || len(got.Ops) != len(want.Ops) || len(got.Boxes) != len(want.Boxes) {
		return fmt.Errorf("%dx%d with %d ops and %d boxes, want %dx%d with %d and %d",
			got.Width, got.Height, len(got.Ops), len(got.Boxes), want.Width, want.Height, len(want.Ops), len(want.Boxes))
	}
	if !slices.Equal(got.Order, want.Order) || !slices.Equal(got.OpOwners, want.OpOwners) {
		return fmt.Errorf("paint order or owners differ")
	}

	sticky := map[int]int{}
	for i := range want.Ops {
		a, b := &got.Ops[i], &want.Ops[i]
		if id, seen := sticky[a.StickyID]; seen && id != b.StickyID {
			return fmt.Errorf("op %d (%q) is in another sticky group", i, b.Text)
		}
		sticky[a.StickyID] = b.StickyID
		if same, _ := a.SameExtra(b); !same || !reflect.DeepEqual(a.Grid, b.Grid) {
			return fmt.Errorf("op %d (%q) has another payload", i, b.Text)
		}

		left, right := reflect.ValueOf(a).Elem(), reflect.ValueOf(b).Elem()
		for f := range left.NumField() {
			info := left.Type().Field(f)
			switch info.Name {
			case "ID", "StickyID", "PositionedSeq", "Grid":
				continue
			}
			if info.IsExported() && !sameValue(left.Field(f), right.Field(f)) {
				return fmt.Errorf("op %d (%q) %s = %v, want %v", i, b.Text, info.Name, left.Field(f), right.Field(f))
			}
		}
	}

	for i := range want.Boxes {
		left, right := reflect.ValueOf(got.Boxes[i]), reflect.ValueOf(want.Boxes[i])
		for f := range left.NumField() {
			info := left.Type().Field(f)
			if !info.IsExported() || info.Name == "OperationIDs" || info.Name == "Sticky" {
				continue
			}
			if !sameValue(left.Field(f), right.Field(f)) {
				return fmt.Errorf("box %d (%s#%s) %s = %v, want %v", i, want.Boxes[i].Tag, want.Boxes[i].ID, info.Name, left.Field(f), right.Field(f))
			}
		}
	}

	return nil
}

func sameValue(a, b reflect.Value) bool {
	if a.Kind() == reflect.Float64 {
		return math.Abs(a.Float()-b.Float()) < 1e-6
	}

	return reflect.DeepEqual(a.Interface(), b.Interface())
}

// TestRandomPageMatchesFreshPage changes data, hover, size, and scroll in
// random order and compares every frame with a page rendered from nothing.
func TestRandomPageMatchesFreshPage(t *testing.T) {
	t.Parallel()

	for name, source := range randomPages() {
		for seed := range uint64(6) {
			t.Run(fmt.Sprintf("%s/%d", name, seed), func(t *testing.T) {
				t.Parallel()

				rng := rand.New(rand.NewPCG(seed, 7)) //nolint:gosec // reason: a fixed seed repeats the same edits.
				m := randomModel{Label: "Status", Note: "note"}
				for i := range 12 {
					m.Rows = append(m.Rows, randomRow{ID: i, Text: randomWords(rng), Pane: i%5 == 0})
				}
				next, width, height := 100, 500, 400
				p := randomPage(t, source, m, width, height, "")

				var trail []string
				for range 150 {
					var step string
					switch rng.IntN(8) {
					case 0, 1:
						x, y := rng.Float64()*float64(width), rng.Float64()*float64(p.Display().Height)
						step = fmt.Sprintf("hover %.0f,%.0f", x, y)
						if err := p.Hover(t.Context(), x, y); err != nil {
							t.Fatal(err)
						}
						step += " = " + p.HoverID()
					case 2:
						width, height = 320+rng.IntN(5)*90, 300+rng.IntN(3)*100
						step = fmt.Sprintf("size %dx%d", width, height)
						p.SetSize(width, height)
					case 3:
						step = "scroll"
						p.ScrollTo(0, rng.IntN(600))
					default:
						step = randomChange(rng, &m, &next)
						frame := m
						frame.Rows = slices.Clone(m.Rows)
						p.SetData(frame)
					}
					trail = append(trail, step)
					if err := p.RedrawIfChanged(t.Context()); err != nil {
						t.Fatal(err)
					}
					fresh := randomPage(t, source, m, width, height, p.HoverID())
					if err := samePaint(p.Display(), fresh.Display()); err != nil {
						i := 0
						for i < min(len(p.source), len(fresh.source)) && p.source[i] == fresh.source[i] {
							i++
						}
						if i < len(p.source) || i < len(fresh.source) {
							t.Fatalf("step %d, after %q: source\n got %.160q\nwant %.160q", len(trail), trail[max(0, len(trail)-4):], p.source[max(0, i-60):], fresh.source[max(0, i-60):])
						}
						t.Fatalf("step %d, after %q: %v", len(trail), trail[max(0, len(trail)-6):], err)
					}
				}
			})
		}
	}
}

// TestLongRunKeepsPositions moves the rows of a page thousands of times. A
// moved row is copied with its old place plus a shift, so a rounding error in
// one shift would add up over the frames.
func TestLongRunKeepsPositions(t *testing.T) {
	t.Parallel()

	const frames = 5000

	for _, name := range []string{"cards", "table"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			source := randomPages()[name]
			rng := rand.New(rand.NewPCG(11, 13)) //nolint:gosec // reason: a fixed seed repeats the same edits.
			m := randomModel{Label: "Status", Note: "note"}
			for i := range 12 {
				m.Rows = append(m.Rows, randomRow{ID: i, Text: randomWords(rng)})
			}
			p := randomPage(t, source, m, 500, 400, "")

			// The same twelve rows go round, so each one is copied every frame.
			for frame := range frames {
				m.Rows = slices.Concat(m.Rows[1:], m.Rows[:1])
				m.Label = fmt.Sprintf("Status %d", frame)
				p.SetData(m)
				if err := p.RedrawIfChanged(t.Context()); err != nil {
					t.Fatal(err)
				}
			}

			if err := samePaint(p.Display(), randomPage(t, source, m, 500, 400, "").Display()); err != nil {
				t.Fatalf("after %d frames: %v", frames, err)
			}
		})
	}
}
