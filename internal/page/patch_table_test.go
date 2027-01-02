package page

import (
	"fmt"
	"strings"
	"testing"
)

func cellPatchHTML(name string) string {
	var out strings.Builder
	out.WriteString(`<style>*{box-sizing:border-box}body{margin:0;font:14px sans-serif}
table{width:100%;border-collapse:collapse}td{padding:5px 10px;border-bottom:1px solid #dde0e6;text-align:left}
</style><div><p>title</p><table>`)
	for row := range 250 {
		text := fmt.Sprintf("Entry %04d", row)
		if row == 2 {
			text = name
		}
		fmt.Fprintf(&out, `<tr><td id="t%d">%s</td>`, row, text)
		for cell := range 3 {
			fmt.Fprintf(&out, `<td>%d.%02d</td>`, (row*37+cell*11)%900, (row*13+cell)%100)
		}
		out.WriteString(`</tr>`)
	}

	return out.String() + `</table></div>`
}

// TestPatchTableCell edits a cell of a data grid without a full layout, both
// with text that fits the column and with text that moves every column.
func TestPatchTableCell(t *testing.T) {
	t.Parallel()

	p := stickyPatchPage(t, cellPatchHTML("Entry 0002"), 0)
	full := p.Stats().FullLayouts

	for _, name := range []string{"Entry 9999", "a name wider than the others", "short", "", "Entry 0002"} {
		if err := p.PatchElement(t.Context(), "t2", ElementEdit{Text: &name}); err != nil {
			t.Fatalf("%q: %v", name, err)
		}
		assertSamePage(t, name, p, stickyPatchPage(t, cellPatchHTML(name), 0), 0)
	}

	if got := p.Stats().FullLayouts; got != full {
		t.Fatalf("the cell edits ran %d full layouts", got-full)
	}
}
