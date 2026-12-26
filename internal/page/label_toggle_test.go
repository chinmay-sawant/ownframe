package page

import "testing"

// A label over a zero-height checkbox is how sites build CSS-only menus.
func TestLabelClickOpensCheckboxMenu(t *testing.T) {
	p, err := New(Config{Width: 300, Height: 200, HTML: `<style>body{margin:0}input{position:absolute;opacity:0;height:0}
label{display:block;width:80px;height:30px}#m{display:none;height:20px}input:checked ~ #m{display:block}</style>
<input type="checkbox" id="c"><label for="c">Menu</label><div id="m">Item</div>`})
	if err != nil {
		t.Fatal(err)
	}
	if err := p.Redraw(t.Context()); err != nil {
		t.Fatal(err)
	}
	for _, want := range []bool{true, false} {
		if err := p.Click(t.Context(), 10, 10); err != nil {
			t.Fatal(err)
		}
		box, _ := p.BoxByID("m")
		if p.FormChecked("c") != want || (box.H > 0) != want {
			t.Fatalf("checked = %v, menu height %v, want open %v", p.FormChecked("c"), box.H, want)
		}
	}
}
